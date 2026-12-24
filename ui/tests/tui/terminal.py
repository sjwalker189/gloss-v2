# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Runs a gloss/ui/tui program in a terminal of its own.

    python3 ui/tests/tui/terminal.py path/to/todo-tui

The program given (ui/bin/todo-tui, built) is started on a pseudo
terminal, as a terminal emulator starts one, and what tui.run does with
a real terminal is checked: it puts the terminal in raw mode and on the
alternate screen, draws, takes the keys typed, draws again when the
terminal is resized, and, when it ends (by a key, and by SIGTERM, as
gloss watch ends it), leaves the alternate screen, shows the cursor and
puts the terminal's modes back, with status 0. Without a terminal it
says so and fails.

scripts/check-ui.sh runs it where python3 is installed. It exits 1,
saying what was wrong, at the first thing that is; every wait has a
limit.
"""

import fcntl
import os
import select
import signal
import struct
import subprocess
import sys
import termios
import time
import unicodedata

LIMIT = 10.0

ENTER = b"\x1b[?1049h\x1b[?25l"  # the alternate screen; no cursor
LEAVE = b"\x1b[0m\x1b[?25h\x1b[?1049l"


class Failed(Exception):
    pass


class Screen:
    """What a terminal shows, given what the program wrote to it: the
    sequences tui writes (cursor to row;column, clear, styles, the
    alternate screen and the cursor's visibility) and characters, a wide
    one taking two cells."""

    def __init__(self, cols, rows):
        self.resize(cols, rows)
        self.pending = b""

    def resize(self, cols, rows):
        self.cols, self.rows = cols, rows
        self.cells = [[" "] * cols for _ in range(rows)]
        self.x = self.y = 0

    def feed(self, data):
        text = (self.pending + data)
        # (A read may end inside a character or a sequence.)
        try:
            text = text.decode()
            self.pending = b""
        except UnicodeDecodeError as e:
            text, self.pending = text[:e.start].decode(), text[e.start:]
        i = 0
        while i < len(text):
            c = text[i]
            if c != "\x1b":
                self.put(c)
                i += 1
                continue
            j = i + 2
            while j < len(text) and not "@" <= text[j] <= "~":
                j += 1
            if j >= len(text) or text[i + 1:i + 2] != "[":
                self.pending = text[i:].encode() + self.pending
                return
            params, final = text[i + 2:j], text[j]
            if final == "H":
                row, col = (params.split(";") + ["1"])[:2] if params else ("1", "1")
                self.y, self.x = int(row) - 1, int(col) - 1
            elif final == "J" and params == "2":
                self.cells = [[" "] * self.cols for _ in range(self.rows)]
            elif final not in "mhl":
                raise Failed("the program wrote ESC[%s%s, which tui is not known to write" % (params, final))
            i = j + 1

    def put(self, c):
        wide = 2 if unicodedata.east_asian_width(c) in "WF" else 1
        if unicodedata.combining(c):
            return
        if not (0 <= self.y < self.rows and 0 <= self.x and self.x + wide <= self.cols):
            raise Failed("the program wrote %r at column %d of row %d of a terminal of %d by %d" % (c, self.x + 1, self.y + 1, self.cols, self.rows))
        self.cells[self.y][self.x] = c
        if wide == 2:
            self.cells[self.y][self.x + 1] = ""
        self.x += wide

    def text(self):
        return "\n".join("".join(row).rstrip() for row in self.cells)


class Session:
    def __init__(self, program, cols=60, rows=16):
        self.out = b""
        self.screen = Screen(cols, rows)
        # The terminal: its size and modes are set before the program
        # has it. (tty is kept open here to ask its modes afterwards.)
        self.fd, self.tty = os.openpty()
        self.resize(cols, rows)
        self.cooked = termios.tcgetattr(self.tty)
        self.pid = os.fork()
        if self.pid == 0:
            try:
                os.setsid()
                fcntl.ioctl(self.tty, termios.TIOCSCTTY, 0)
                for fd in (0, 1, 2):
                    os.dup2(self.tty, fd)
                os.close(self.tty)
                os.close(self.fd)
                os.environ["TERM"] = "xterm-256color"
                os.execv(program, [program])
            finally:
                os._exit(127)

    def resize(self, cols, rows):
        self.screen.resize(cols, rows)
        fcntl.ioctl(self.tty, termios.TIOCSWINSZ, struct.pack("HHHH", rows, cols, 0, 0))

    def modes(self):
        # The local modes. (When the program, its session's leader, has
        # gone, the system may have taken the terminal's other end away:
        # the modes are then asked of this end.)
        try:
            return termios.tcgetattr(self.tty)[3]
        except termios.error:
            return termios.tcgetattr(self.fd)[3]

    def read(self, timeout):
        r, _, _ = select.select([self.fd], [], [], timeout)
        if not r:
            return False
        try:
            data = os.read(self.fd, 65536)
        except OSError:  # the program is gone (Linux says EIO)
            return False
        if not data:
            return False
        self.out += data
        self.screen.feed(data)
        return True

    def wait_for(self, what, cond):
        """Reads the program's output until cond holds of it."""
        end = time.monotonic() + LIMIT
        while not cond(self.out):
            left = end - time.monotonic()
            if left <= 0:
                raise Failed("waited %gs for %s; the terminal shows\n%s\nand the program last wrote %r" % (LIMIT, what, self.screen.text(), self.out[-300:]))
            self.read(min(left, 0.05))

    def shows(self, what, *texts):
        """Reads until the terminal shows each of the texts."""
        self.wait_for(what, lambda out: all(t in self.screen.text() for t in texts))

    def send(self, keys):
        os.write(self.fd, keys)

    def mark(self):
        """Forgets the output so far: what follows is new."""
        self.out = b""

    def exit_status(self):
        end = time.monotonic() + LIMIT
        while True:
            pid, status = os.waitpid(self.pid, os.WNOHANG)
            if pid != 0:
                return status
            if time.monotonic() >= end:
                os.kill(self.pid, signal.SIGKILL)
                os.waitpid(self.pid, 0)
                raise Failed("the program did not end in %gs; it wrote %r" % (LIMIT, self.out[-600:]))
            self.read(0.02)

    def close(self):
        try:
            os.kill(self.pid, signal.SIGKILL)
            os.waitpid(self.pid, 0)
        except OSError:
            pass
        os.close(self.fd)
        os.close(self.tty)


def started(program):
    s = Session(program)
    if not s.cooked[3] & termios.ICANON or not s.cooked[3] & termios.ECHO:
        raise Failed("the new terminal is not in its usual modes: this test cannot tell what the program changes")
    s.wait_for("the alternate screen and the first frame", lambda out: ENTER in out and b"Todos" in out and b"What needs doing?" in out)
    if s.out.index(ENTER) > s.out.index(b"Todos"):
        raise Failed("the program drew before it took the alternate screen: %r" % s.out[:200])
    # Raw mode: keys arrive as typed, and are not echoed.
    if s.modes() & (termios.ICANON | termios.ECHO):
        raise Failed("the terminal is not in raw mode while the program runs")
    return s


def ended(s, how):
    status = s.exit_status()
    # (The last of the output may arrive after the program has gone.)
    while s.read(0.05):
        pass
    if not os.WIFEXITED(status) or os.WEXITSTATUS(status) != 0:
        raise Failed("%s: the program ended with status %#x, want exit 0; it wrote %r" % (how, status, s.out[-300:]))
    if not s.out.endswith(LEAVE):
        raise Failed("%s: the program did not leave the terminal as it found it: its last output is %r, want %r" % (how, s.out[-60:], LEAVE))
    if s.modes() != s.cooked[3]:
        raise Failed("%s: the terminal's modes are %#x after the program, and were %#x before it" % (how, s.modes(), s.cooked[3]))


def main():
    if len(sys.argv) != 2:
        print("usage: terminal.py path/to/todo-tui", file=sys.stderr)
        return 2
    program = os.path.abspath(sys.argv[1])

    # A session: keys, a resize, and the key that ends it.
    s = started(program)
    try:
        s.mark()
        s.send(b"milk")
        s.shows("the typed text", "› milk", "0 left")
        if ENTER in s.out or b"\x1b[2J" in s.out:
            raise Failed("a key made the program draw the whole screen again: %r" % s.out[:200])
        s.send(b"\r")
        s.shows("the item and the count", "[ ] milk", "1 left", "What needs doing?")
        s.send("牛乳\r".encode())  # keys of several bytes
        s.shows("the second item", "[ ] 牛乳", "2 left")
        s.send(b"\t ")  # to the first item; tick it
        s.shows("the item ticked", "[x] milk", "[ ] 牛乳", "1 left")

        s.mark()
        s.resize(40, 10)  # the terminal tells the program (SIGWINCH)
        s.wait_for("the screen cleared for the new size", lambda out: b"\x1b[2J" in out)
        s.shows("the screen drawn again at the new size", "Todos", "[x] milk", "1 left")

        s.mark()
        s.send(b"\x1b")  # esc: the program's own key to quit
        ended(s, "after esc")
    finally:
        s.close()

    # Asked to end, as gloss watch asks: the terminal is left the same way.
    s = started(program)
    try:
        os.kill(s.pid, signal.SIGTERM)
        ended(s, "after SIGTERM")
    finally:
        s.close()

    # Ctrl-C is a key in raw mode, and ends the program.
    s = started(program)
    try:
        s.send(b"\x03")
        ended(s, "after ctrl+c")
    finally:
        s.close()

    # Without a terminal the program says so, and changes nothing.
    r = subprocess.run([program], stdin=subprocess.DEVNULL, capture_output=True, timeout=LIMIT)
    if b"not a terminal" not in r.stdout + r.stderr or b"\x1b[" in r.stdout:
        raise Failed("without a terminal the program wrote %r and %r (status %d), want it to say tui: not a terminal and draw nothing" % (r.stdout[:200], r.stderr[:200], r.returncode))

    print("terminal.py: the program took the terminal, the keys and the resize, and left the terminal as it found it three ways")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Failed as e:
        print("terminal.py: FAILED: %s" % e, file=sys.stderr)
        sys.exit(1)
