# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""lldb formatters for Gloss programs.

Load them in a session with

    (lldb) command script import $GLOSS_ROOT/scripts/lldb/gloss.py

(gloss env GLOSS_ROOT prints the directory), or add that line to
~/.lldbinit. Values then print as Gloss writes them:

    (lldb) frame variable shape opt pair id name xs
    (main.Shape) shape = Shape.Rect(w: 2, h: 3)
    (internal/core.Option[int]) opt = Some(5)
    (struct { F0 int ...; F1 string ... }) pair = (1, "a")
    (struct { _tag uint8 ...; V1 int; V2 string }) id = "x"
    (string) name = "gloss"
    ([]int) xs = [1, 2, 3]

and expanding one (frame variable -T, or the IDE's tree) shows the
payload of the variant it holds, not its storage.

How Gloss lays these types out (see the linker's glossVariants):

    enum   struct { _ [0]struct { V P "gloss:\\"variant,1,2+3\\""; ... }; _0 S0; ...; _tag uint8 }
    union  struct { _tag uint8; [Nil struct{}]; V1 T1; V2 T2 ... }
    tuple  struct { F0 T0 "gloss:\\"tuple\\""; F1 T1 ... }

For each enum variant V of a type T the debug information has a struct
named T.V whose fields sit at the offsets of the slots they are kept in,
so a payload is read as that struct at the enum's address. An enum whose
tag field is [0]uint8 (Option<*T>) is a bare pointer: nil is the first
variant. Maps print their length only.
"""

import lldb

_MAX_ITEMS = 64
_MAX_STRING = 256


# Recognizers.

def _fields(t):
    t = t.GetCanonicalType()
    return [t.GetFieldAtIndex(i) for i in range(t.GetNumberOfFields())]


def is_enum(t, _dict=None):
    fs = _fields(t)
    return (len(fs) >= 2 and fs[0].GetName() == "_" and fs[-1].GetName() == "_tag"
            and fs[0].GetType().GetCanonicalType().IsArrayType())


def is_union(t, _dict=None):
    fs = _fields(t)
    return (len(fs) >= 2 and fs[0].GetName() == "_tag"
            and all(f.GetName() == "Nil" or f.GetName().startswith("V") for f in fs[1:]))


def is_tuple(t, _dict=None):
    fs = _fields(t)
    return len(fs) > 0 and all(f.GetName() == "F%d" % i for i, f in enumerate(fs)) and '"tuple' in t.GetName()


def is_string(t, _dict=None):
    fs = _fields(t)
    return t.GetName() == "string" and [f.GetName() for f in fs] == ["str", "len"]


def is_slice(t, _dict=None):
    fs = _fields(t)
    return t.GetName().startswith("[]") and [f.GetName() for f in fs] == ["array", "len", "cap"]


def is_map(t, _dict=None):
    n = t.GetName()
    return n.startswith("map[") and t.IsPointerType()


# Values.

def _short(name):
    # "main.Shape" -> "Shape", "internal/core.Option[int]" -> "Option"
    base = name.split("[")[0]
    return base.split("/")[-1].split(".")[-1]


def _uint(v):
    return v.GetValueAsUnsigned(0)


def _read_string(v):
    n = _uint(v.GetChildMemberWithName("len"))
    if n == 0:
        return '""'
    p = _uint(v.GetChildMemberWithName("str"))
    err = lldb.SBError()
    data = v.GetProcess().ReadMemory(p, min(n, _MAX_STRING), err) if v.GetProcess().IsValid() else None
    if data is None or not err.Success():
        data = v.GetTarget().ReadMemory(lldb.SBAddress(p, v.GetTarget()), min(n, _MAX_STRING), err)
    if data is None or not err.Success():
        return "<string of %d bytes at 0x%x>" % (n, p)
    s = data.decode("utf-8", "replace")
    out = '"' + s.replace("\\", "\\\\").replace('"', '\\"').replace("\n", "\\n").replace("\t", "\\t") + '"'
    return out + ("..." if n > _MAX_STRING else "")


def show(v):
    """Returns v in Gloss syntax."""
    if not v.IsValid():
        return "<invalid>"
    t = v.GetType()
    if is_string(t):
        return _read_string(v)
    if is_enum(t) or is_union(t) or is_tuple(t) or is_slice(t):
        return summary(v, None)
    if t.IsPointerType():
        p = _uint(v)
        if p == 0:
            return "nil"
        return "0x%x" % p
    s = v.GetSummary()
    if s:
        return s
    val = v.GetValue()
    if val is not None:
        if t.GetCanonicalType().GetBasicType() in (lldb.eBasicTypeUnsignedChar, lldb.eBasicTypeSignedChar, lldb.eBasicTypeChar):
            return str(v.GetValueAsUnsigned(0))
        if t.GetName() == "bool" or t.GetCanonicalType().GetBasicType() == lldb.eBasicTypeBool:
            return "true" if _uint(v) else "false"
        return val
    n = v.GetNumChildren()
    if n and t.GetCanonicalType().IsAggregateType():
        return _short(t.GetName()) + "(" + ", ".join(
            v.GetChildAtIndex(i).GetName() + ": " + show(v.GetChildAtIndex(i)) for i in range(n)) + ")"
    return t.GetName()


def _variant(v):
    """Returns (variant name, payload value or None) for an enum value."""
    t = v.GetType()
    fs = _fields(t)
    variants = fs[0].GetType().GetCanonicalType().GetArrayElementType()
    names = [variants.GetFieldAtIndex(i).GetName() for i in range(variants.GetNumberOfFields())]
    tagf = fs[-1]
    if tagf.GetType().GetCanonicalType().IsArrayType():
        # A bare pointer: nil is the first variant, anything else the second.
        index = 0 if _uint(v.GetChildAtIndex(1)) == 0 else 1
    else:
        index = _uint(v.GetChildMemberWithName("_tag"))
    if index >= len(names):
        return ("<bad tag %d>" % index, None)
    name = names[index]
    payload_type = variants.GetFieldAtIndex(index).GetType()
    if payload_type.GetCanonicalType().GetNumberOfFields() == 0:
        return (name, None)
    pt = v.GetTarget().FindFirstType(t.GetName() + "." + name)
    if not pt.IsValid():
        pt = v.GetTarget().FindFirstType(t.GetCanonicalType().GetName() + "." + name)
    if not pt.IsValid():
        return (name, None)
    addr = v.GetLoadAddress()
    if addr == lldb.LLDB_INVALID_ADDRESS:
        addr = v.GetAddress().GetLoadAddress(v.GetTarget())
    if addr == lldb.LLDB_INVALID_ADDRESS:
        data = v.GetData()
        return (name, v.CreateValueFromData(name, data, pt))
    return (name, v.CreateValueFromAddress(name, addr, pt))


def _read_split_string(ptr, length):
    # A string payload kept in a data slot and a length slot.
    n = _uint(length)
    if n == 0:
        return '""'
    p = _uint(ptr)
    err = lldb.SBError()
    proc = ptr.GetProcess()
    data = proc.ReadMemory(p, min(n, _MAX_STRING), err) if proc.IsValid() else None
    if data is None or not err.Success():
        return "<string of %d bytes at 0x%x>" % (n, p)
    s = data.decode("utf-8", "replace")
    return '"' + s.replace("\\", "\\\\").replace('"', '\\"').replace("\n", "\\n") + '"' + ("..." if n > _MAX_STRING else "")


def _payload_fields(payload):
    """Returns the payload's (name, text) pairs, rejoining split strings."""
    kids = [payload.GetChildAtIndex(i) for i in range(payload.GetNumChildren())]
    out = []
    i = 0
    while i < len(kids):
        k = kids[i]
        n = k.GetName()
        if n.endswith(".ptr") and i + 1 < len(kids) and kids[i + 1].GetName() == n[:-4] + ".len":
            out.append((n[:-4], _read_split_string(k, kids[i + 1])))
            i += 2
            continue
        out.append((n, show(k)))
        i += 1
    return out


def _payload_text(name, payload, prefix):
    if payload is None:
        return prefix + name
    fields = _payload_fields(payload)
    if fields and all(n.isdigit() for n, _ in fields):
        return prefix + name + "(" + ", ".join(t for _, t in fields) + ")"
    return prefix + name + "(" + ", ".join(n + ": " + t for n, t in fields) + ")"


def summary(v, _dict):
    v = v.GetNonSyntheticValue()
    t = v.GetType()
    if is_string(t):
        return _read_string(v)
    if is_enum(t):
        name, payload = _variant(v)
        short = _short(t.GetName())
        prefix = "" if short in ("Option", "Result") else short + "."
        return _payload_text(name, payload, prefix)
    if is_union(t):
        tag = _uint(v.GetChildMemberWithName("_tag"))
        arms = [v.GetChildAtIndex(i) for i in range(1, v.GetNumChildren())]
        if tag >= len(arms):
            return "<bad union tag %d>" % tag
        arm = arms[tag]
        if arm.GetName() == "Nil":
            return "nil"
        return show(arm)
    if is_tuple(t):
        return "(" + ", ".join(show(v.GetChildAtIndex(i)) for i in range(v.GetNumChildren())) + ")"
    if is_slice(t):
        n = _uint(v.GetChildMemberWithName("len"))
        items = [show(c) for c in _slice_items(v, min(n, _MAX_ITEMS))]
        return "[" + ", ".join(items) + (", ..." if n > _MAX_ITEMS else "") + "]"
    if is_map(t):
        if _uint(v) == 0:
            return "{}"
        used = v.Dereference().GetChildMemberWithName("used")
        return "{%d entries}" % _uint(used) if used.IsValid() else None
    return None


def _slice_items(v, n):
    arr = v.GetChildMemberWithName("array")
    et = arr.GetType().GetPointeeType()
    size = et.GetByteSize()
    base = _uint(arr)
    return [v.CreateValueFromAddress("[%d]" % i, base + i * size, et) for i in range(n)]


# Children, so an expanded value shows its payload.

class Children:
    def __init__(self, v, _dict):
        self.v = v
        self.kids = []

    def update(self):
        v = self.v.GetNonSyntheticValue()
        t = v.GetType()
        self.kids = []
        if is_enum(t):
            name, payload = _variant(v)
            if payload is not None:
                self.kids = [payload.GetChildAtIndex(i) for i in range(payload.GetNumChildren())]
        elif is_union(t):
            tag = _uint(v.GetChildMemberWithName("_tag"))
            if tag + 1 < v.GetNumChildren():
                arm = v.GetChildAtIndex(tag + 1)
                if arm.GetName() != "Nil":
                    self.kids = [arm]
        elif is_tuple(t):
            self.kids = [v.GetChildAtIndex(i).Clone(str(i)) for i in range(v.GetNumChildren())]
        elif is_slice(t):
            self.kids = _slice_items(v, min(_uint(v.GetChildMemberWithName("len")), _MAX_ITEMS))
        return False

    def num_children(self):
        return len(self.kids)

    def get_child_index(self, name):
        for i, k in enumerate(self.kids):
            if k.GetName() == name:
                return i
        return -1

    def get_child_at_index(self, i):
        return self.kids[i] if 0 <= i < len(self.kids) else None

    def has_children(self):
        return len(self.kids) > 0


def __lldb_init_module(debugger, _dict):
    m = __name__
    for rec in ("is_enum", "is_union", "is_tuple", "is_slice"):
        debugger.HandleCommand("type summary add -w gloss -e -F %s.summary --recognizer-function %s.%s" % (m, m, rec))
        debugger.HandleCommand("type synthetic add -w gloss -l %s.Children --recognizer-function %s.%s" % (m, m, rec))
    debugger.HandleCommand("type summary add -w gloss -F %s.summary --recognizer-function %s.is_string" % (m, m))
    debugger.HandleCommand("type summary add -w gloss -F %s.summary --recognizer-function %s.is_map" % (m, m))
    debugger.HandleCommand("type category enable gloss")
