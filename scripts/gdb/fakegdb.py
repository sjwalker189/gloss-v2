# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Loads the runtime's gdb script without gdb.

    python3 scripts/gdb/fakegdb.py runtime/lib/runtime-gdb.py

gdb loads runtime-gdb.py for a Gloss program (its .debug_gdb_scripts
section names it). This stands in for gdb's Python module with just what
the script uses when it is loaded, loads it as gdb does, and checks what
it leaves behind: its pretty printers, which must take the type names the
compiler writes in the debug information (string, []int, map[string]int)
and leave Gloss's own types alone, and its commands and functions. It is
not a session of gdb: what the printers read from a live program is
checked only for a string and a slice, on values made up here.

It exits 1, saying what is wrong, if anything is. scripts/check-debug.sh
runs it.
"""

import runpy
import sys
import types


class Error(Exception):
    pass


class Objfile:
    def __init__(self):
        self.pretty_printers = []
        self.filename = "app"


commands = []
functions = []


class Command:
    def __init__(self, name, *args):
        commands.append(name)


class Function:
    def __init__(self, name):
        functions.append(name)


class Type:
    def __init__(self, name, code=0):
        self.name = name
        self.code = code

    def __str__(self):
        return self.name

    def target(self):
        return self


class Pointer:
    """A pointer into a Python list."""

    def __init__(self, items, at=0):
        self.items = items
        self.at = at

    def __add__(self, n):
        return Pointer(self.items, self.at + n)

    def dereference(self):
        return self.items[self.at]

    def string(self, encoding, errors, length):
        return "".join(self.items)[:length]


class Value:
    def __init__(self, typ, fields=None):
        self.type = Type(typ)
        self.fields = fields or {}

    def __getitem__(self, name):
        # (gdb says a value has no such field with its own error.)
        if name not in self.fields:
            raise Error("There is no member named %s." % name)
        return self.fields[name]

    def cast(self, t):
        return self


def fake_module(objfile):
    gdb = types.ModuleType("gdb")
    gdb.error = Error
    gdb.Command = Command
    gdb.Function = Function
    gdb.Value = Value
    gdb.COMMAND_DATA = 1
    gdb.COMMAND_STACK = 2
    gdb.COMPLETE_NONE = 0
    gdb.COMPLETE_SYMBOL = 1
    gdb.TYPE_CODE_TYPEDEF = 23
    gdb.current_objfile = lambda: objfile
    gdb.objfiles = lambda: [objfile]

    # (No program is running: the script's constants take their defaults.)
    def no_program(*args, **kwargs):
        raise Error("no program")

    for name in ("parse_and_eval", "lookup_type", "execute", "block_for_pc",
                 "selected_frame", "selected_inferior", "selected_thread"):
        setattr(gdb, name, no_program)
    gdb.string_to_argv = lambda s: s.split()
    return gdb


def printer(objfile, value):
    for p in objfile.pretty_printers:
        found = p(value)
        if found is not None:
            return found
    return None


def main():
    if len(sys.argv) != 2:
        print("usage: fakegdb.py runtime-gdb.py", file=sys.stderr)
        return 2
    objfile = Objfile()
    sys.modules["gdb"] = fake_module(objfile)
    sys.dont_write_bytecode = True
    # (The script says it is loading, on standard error, as in gdb.)
    stderr, sys.stderr = sys.stderr, open("/dev/null", "w")
    try:
        runpy.run_path(sys.argv[1], run_name="runtime-gdb")
    finally:
        sys.stderr = stderr

    problems = []

    def want(ok, what):
        if not ok:
            problems.append(what)

    for name in ("len", "cap", "dtype"):
        want(name in functions, "the function $%s is not registered (have %s)" % (name, functions))
    for name in ("info gloss-tasks", "gloss-task", "iface"):
        want(name in commands, "the command %s is not registered (have %s)" % (name, commands))

    s = printer(objfile, Value("string", {"str": Pointer(list("gloss!")), "len": 5}))
    want(s is not None and s.to_string() == "gloss" and s.display_hint() == "string",
         "a string does not print as its text")

    xs = printer(objfile, Value("[]int", {"array": Pointer([1, 2, 3, 0]), "len": 3, "cap": 4}))
    want(xs is not None and xs.to_string() == "[]int" and [v for _, v in xs.children()] == [1, 2, 3],
         "a []int does not print its elements")

    m = printer(objfile, Value("map[string]int"))
    want(m is not None and m.display_hint() == "map", "a map[string]int has no printer")

    for name in ("main.Shape", "internal/core.Option[int]", "int"):
        try:
            found = printer(objfile, Value(name))
        except Exception as e:  # a printer must not raise for a type it does not know
            found = e
        want(found is None, "%s, which is not the runtime's to print, got %r" % (name, found))

    for p in problems:
        print("fakegdb.py: " + p, file=sys.stderr)
    if problems:
        return 1
    print("fakegdb.py: %s loads: %d pretty printers, %d functions, %d commands" % (
        sys.argv[1], len(objfile.pretty_printers), len(functions), len(commands)))
    return 0


if __name__ == "__main__":
    sys.exit(main())
