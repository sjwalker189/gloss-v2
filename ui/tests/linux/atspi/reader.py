# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Reads the test app's accessibility tree through AT-SPI, as a screen
# reader does, then presses its button by its action.
import time
import pyatspi

def find_app():
    for _ in range(60):
        desk = pyatspi.Registry.getDesktop(0)
        for app in desk:
            if app is not None and app.name == "gloss":
                return app
        time.sleep(0.25)
    return None

def dump(o, depth=0):
    print("  " * depth + "%s %r" % (o.getRoleName(), o.name))
    for c in o:
        dump(c, depth + 1)

def find(o, role, name):
    if o.getRole() == role and o.name == name:
        return o
    for c in o:
        r = find(c, role, name)
        if r is not None:
            return r
    return None

app = find_app()
if app is None:
    print("no app")
else:
    dump(app)
    b = find(app, pyatspi.ROLE_PUSH_BUTTON, "go")
    if b is not None:
        a = b.queryAction()
        print("actions:", [a.getName(i) for i in range(a.nActions)])
        a.doAction(0)
        print("pressed")
    e = find(app, pyatspi.ROLE_ENTRY, "name")
    if e is not None:
        states = e.getState()
        print("entry focusable:", states.contains(pyatspi.STATE_FOCUSABLE), "editable:", states.contains(pyatspi.STATE_EDITABLE))

# Focus: move it to the entry, and hear the event the app sends.
if app is not None:
    from gi.repository import GLib
    heard = []
    def on_focus(ev):
        if ev.detail1 == 1:
            heard.append("%s %r" % (ev.source.getRoleName(), ev.source.name))
    pyatspi.Registry.registerEventListener(on_focus, "object:state-changed:focused")
    def grab():
        e = find(app, pyatspi.ROLE_ENTRY, "name")
        if e is not None:
            e.queryComponent().grabFocus()
        return False
    GLib.timeout_add(300, grab)
    GLib.timeout_add(2000, lambda: pyatspi.Registry.stop() or False)
    pyatspi.Registry.start()
    print("focus events:", heard)
