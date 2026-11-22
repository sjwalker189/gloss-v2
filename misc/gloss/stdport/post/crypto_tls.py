# Post-port edits of the Gloss crypto/tls.
#
# - Certificate's pub field Leaf and its private method leaf are both
#   "leaf" in Gloss: the method becomes leafCertificate.
# - container/list.back returns an Option in Gloss.
# - parseECHConfig and parseECHExt read into their named results through
#   pointers (&ec.version, &configID); they read into Refs instead.
import pathlib, re, sys

d = pathlib.Path(sys.argv[1])

def edit(name, pairs):
    f = d / name
    s = f.read_text()
    for old, new in pairs:
        if s.count(old) < 1:
            sys.exit(f"{name}: no match of {old[:70]!r}")
        s = s.replace(old, new)
    f.write_text(s)

# The session cache is full here, so its list has a back element: the
# Gloss list returns an Option.
edit("common.gl", [("\telem := c.q.back()\n", "\telem := c.q.back().unwrap(nil)\n")])

# leaf
for f in d.glob("*.gl"):
    s = f.read_text()
    t = re.sub(r"\) leaf\(\) \(", ") leafCertificate() (", s)
    t = t.replace(".leaf()", ".leafCertificate()")
    if t != s:
        f.write_text(t)

# parseECHConfig
f = d / "ech.gl"
s = f.read_text()
start = s.index("fn parseECHConfig(enc []byte) (skip bool, ec EchConfig, err error) {")
end = s.index("\n}\n", start) + 3
body = s[start:end]
body = body.replace("fn parseECHConfig(enc []byte) (skip bool, ec EchConfig, err error) {",
                    "fn parseECHConfig(enc []byte) (bool, EchConfig, error) {\n\tec_ := Ref(EchConfig())")
body = re.sub(r"\bec\.", "ec_.", body)
body = body.replace("return false, ec, nil", "return false, ec_.get(), nil")
s = s[:start] + body + s[end:]

# parseECHExt
start = s.index("fn parseECHExt(ext []byte) (")
end = s.index("\n}\n", start) + 3
body = s[start:end]
brace = body.index("{\n") + 2
body = body[:brace] + "\tcsR := Ref(EchCipher())\n\tvar configID0 uint8\n\tconfigIDR := Ref(configID0)\n\tvar encap0, payload0 []byte\n\tencapR, payloadR := Ref(encap0), Ref(payload0)\n" + body[brace:]
for old, new in [("&cs.KDFID", "&csR.KDFID"), ("&cs.AEADID", "&csR.AEADID"), ("&configID)", "configIDR)"),
                 ("&encap)", "encapR)"), ("&payload)", "payloadR)"),
                 ("return echType, cs, configID, bytes.duplicate(encap), bytes.duplicate(payload), nil",
                  "return echType, csR.get(), configIDR.get(), bytes.duplicate(encapR.get()), bytes.duplicate(payloadR.get()), nil")]:
    if body.count(old) < 1:
        sys.exit(f"ech.gl parseECHExt: no match of {old!r}")
    body = body.replace(old, new)
s = s[:start] + body + s[end:]
f.write_text(s)
