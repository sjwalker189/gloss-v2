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
#	enum   struct{ _ [0]struct{ <variants with slot lists in tags> }; _0 T0; ...; _tag uint8 }
#
# An enum's pointer and 8-byte integer payloads may share unsafe.Pointer
# and uint64 slots, which print as such, and a string payload may be split
# into a data and a length slot, which prints as string(N bytes).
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
    return v.Kind == _STRUCT and len(v.Children) > 1 and _is_tag(v.Children[-1]) and v.Children[0].Name.split(".")[-1] == "_"

def _split_top(text, sep):
    # Splits text at sep where it isn't nested in braces or quotes.
    parts, depth, quoted, cur, i = [], 0, False, "", 0
    for _ in range(len(text)):
        if i >= len(text):
            break
        c = text[i]
        if c == "\\" and quoted:
            cur += text[i:i + 2]
            i += 2
            continue
        if c == '"':
            quoted = not quoted
        elif not quoted and c == "{":
            depth += 1
        elif not quoted and c == "}":
            depth -= 1
        if not quoted and depth == 0 and text[i:i + len(sep)] == sep:
            parts.append(cur)
            cur = ""
            i += len(sep)
            continue
        cur += c
        i += 1
    if cur.strip() != "":
        parts.append(cur)
    return parts

def _variants(v):
    # Decodes the type of the zero-size first field:
    # [0]struct { Name payload "gloss:\"variant,1,2\""; ... }
    t = v.Children[0].RealType or v.Children[0].Type
    body = t[t.find("{") + 1:t.rfind("}")]
    out = []
    for f in _split_top(body, "; "):
        f = f.strip()
        name = f.split(" ")[0].split(".")[-1]
        q = f.rfind(" \"")
        payload = f[len(f.split(" ")[0]) + 1:q] if q > 0 else f[len(f.split(" ")[0]) + 1:]
        tag = f[q:] if q > 0 else ""
        nums = tag.replace("\\", "").replace('"', "").split("variant")[-1]
        # Each payload field is in one slot, or in two ("3+4": the data
        # pointer and length of a split string).
        slots = [[int(a) for a in n.split("+") if a.strip().isdigit()] for n in nums.split(",") if n.strip() != ""]
        kind = "unit"
        fields = []
        if "tuple" in payload:
            kind = "tuple"
        elif payload.strip() != "struct {}":
            kind = "struct"
            inner = payload[payload.find("{") + 1:payload.rfind("}")]
            fields = [p.strip().split(" ")[0].split(".")[-1] for p in _split_top(inner, "; ")]
        out.append((name, kind, slots, fields))
    return out

def _is_union(v):
    return v.Kind == _STRUCT and len(v.Children) > 0 and _is_tag(v.Children[0])

def _short(typ):
    # "main.Shape" -> "Shape", "gloss/core.Option[int]" -> "Option"
    t = typ.split("[")[0]
    return t.split(".")[-1].split("/")[-1]

def _fields(v):
    return ", ".join([c.Name.split(".")[-1] + ": " + _fmt(c) for c in v.Children])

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
        variants = _variants(v)
        if tag >= len(variants):
            return v.Type + "<bad tag " + str(tag) + ">"
        name, kind, slots, fields = variants[tag]
        typ = _short(v.Type)
        if typ not in ("Option", "Result"):
            name = typ + "." + name
        vals = []
        for s in slots:
            if len(s) == 2 and s[1] < len(v.Children):
                # A split string: its bytes aren't decoded here.
                vals.append("string(" + v.Children[s[1]].Value + " bytes)")
            elif len(s) == 1 and s[0] < len(v.Children):
                vals.append(_fmt(v.Children[s[0]]))
        if kind == "unit":
            return name
        if kind == "tuple":
            return name + "(" + ", ".join(vals) + ")"
        return name + "(" + ", ".join([fields[i] + ": " + vals[i] for i in range(min(len(fields), len(vals)))]) + ")"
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
    return _short(v.Type) + "(" + _fields(v) + ")"

def command_gp(args):
    "Print a Gloss value (enum, union, tuple, Option, Result) in Gloss syntax.\n\n\tgp <expr>"
    v = eval(None, args, _CFG).Variable
    print(args + " = " + _fmt(v))
