# Post-port edits of the Gloss crypto/ecdsa: parseSignature reads into its
# named results through pointers (&r, &s); Gloss reads into Refs.
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "ecdsa.gl"
s = f.read_text()
old = """	input := cryptobyte.String(sig)
	if !input.readASN1(inner, asn1.sequence) ||
		!input.empty() ||
		!inner.readASN1Integer(&r) ||
		!inner.readASN1Integer(&s) ||
		!inner.empty() {
		return nil, nil, errors.new("invalid ASN.1")
	}
	return r, s, nil
"""
new = """	input := cryptobyte.String(sig)
	var rb, sb []byte
	rr, sr := Ref(rb), Ref(sb)
	if !input.readASN1(inner, asn1.sequence) ||
		!input.empty() ||
		!inner.readASN1Integer(rr) ||
		!inner.readASN1Integer(sr) ||
		!inner.empty() {
		return nil, nil, errors.new("invalid ASN.1")
	}
	return rr.get(), sr.get(), nil
"""
if s.count(old) != 1:
    sys.exit("ecdsa.gl: parseSignature not found")
f.write_text(s.replace(old, new))
