# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Delve helpers for Gloss programs.
#
# Load in a Delve session with
#
#	(dlv) source $GOROOT/misc/gloss/dlv/gloss.star
#
# and then print values in Gloss syntax with
#
#	(dlv) gp shape          # Shape.Rect{w: 2, h: 3}
#	(dlv) gp pair           # (1, "a")
#	(dlv) gp opt            # Some(5)
#	(dlv) gp id             # string("x")
#
# Gloss lowers enums, unions and tuples to ordinary structs, so plain
# `print` works too; `gp` just decodes the layout:
#
#	enum   struct{ <variant payload structs...>; _tag uint8 }  (tag is last)
#	union  struct{ _tag uint8; [Nil struct{}]; V1 T1; V2 T2 ... }
#	tuple  struct{ F0 T0 `gloss:"tuple"`; F1 T1 ... }

_STRUCT = 25
_STRING = 24
_PTR = 22

_CFG = {
    "FollowPointers": True,
    "MaxVariableRecurse": 6,
    "MaxStringLen": 256,
    "MaxArrayValues": 64,
    "MaxStructFields": -1,
}

def _is_tag(c):
    return c.Name == "_tag" or c.Name.endswith("._tag")

def _is_tuple(v):
    if v.Kind != _STRUCT or len(v.Children) == 0:
        return False
    if 'gloss:"tuple"' in v.RealType or 'gloss:\\"tuple\\"' in v.RealType:
        return True
    for i, c in enumerate(v.Children):
        if c.Name != "F" + str(i):
            return False
    return True

def _is_enum(v):
    return v.Kind == _STRUCT and len(v.Children) > 0 and _is_tag(v.Children[-1])

def _is_union(v):
    return v.Kind == _STRUCT and len(v.Children) > 0 and _is_tag(v.Children[0])

def _short(typ):
    # "main.Shape" -> "Shape", "gloss/core.Option[int]" -> "Option"
    t = typ.split("[")[0]
    return t.split(".")[-1].split("/")[-1]

def _fields(v):
    return ", ".join([c.Name.split(".")[-1] + ": " + _fmt(c) for c in v.Children])

def _payload(name, p):
    if len(p.Children) == 0:
        return name
    if _is_tuple(p):
        return name + "(" + ", ".join([_fmt(c) for c in p.Children]) + ")"
    return name + "{" + _fields(p) + "}"

def _fmt(v):
    if v.Unreadable:
        return "<unreadable: " + v.Unreadable + ">"
    if v.Kind == _STRING:
        return '"' + v.Value + '"'
    if v.Kind == _PTR and len(v.Children) == 1 and v.Children[0].Kind == _STRUCT:
        return "&" + _fmt(v.Children[0])
    if v.Kind != _STRUCT:
        if v.Value != "":
            return v.Value
        if len(v.Children) > 0:
            return "[" + ", ".join([_fmt(c) for c in v.Children]) + "]"
        return v.Type
    if _is_enum(v):
        tag = int(v.Children[-1].Value)
        variants = v.Children[:-1]
        if tag >= len(variants):
            return v.Type + "<bad tag " + str(tag) + ">"
        p = variants[tag]
        name = p.Name.split(".")[-1]
        typ = _short(v.Type)
        if typ in ("Option", "Result"):
            return _payload(name, p)
        return _payload(typ + "." + name, p)
    if _is_union(v):
        tag = int(v.Children[0].Value)
        arms = v.Children[1:]
        if tag >= len(arms):
            return "<bad union tag " + str(tag) + ">"
        a = arms[tag]
        if a.Name.split(".")[-1] == "Nil":
            return "nil"
        return a.Type + "(" + _fmt(a) + ")"
    if _is_tuple(v):
        return "(" + ", ".join([_fmt(c) for c in v.Children]) + ")"
    return _short(v.Type) + "{" + _fields(v) + "}"

def command_gp(args):
    "Print a Gloss value (enum, union, tuple, Option, Result) in Gloss syntax.\n\n\tgp <expr>"
    v = eval(None, args, _CFG).Variable
    print(args + " = " + _fmt(v))
