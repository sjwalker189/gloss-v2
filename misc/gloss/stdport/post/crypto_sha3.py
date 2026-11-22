# Post-port edits of the Gloss crypto/sha3: Go's crypto/internal/fips140hash
# reaches a SHA3's inner digest by linkname; Gloss has no linkname, so the
# function is pub (for that package only).
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "sha3.gl"
s = f.read_text()
old = "fn fips140hash_sha3Unwrap(s Ref[SHA3]) Ref[sha3.Digest] {"
new = ("// FIPS140Unwrap returns the FIPS 140-3 implementation inside s. It is for\n"
       "// crypto/internal/fips140hash, which Go reaches it from by linkname.\n"
       "pub fn FIPS140Unwrap(s Ref[SHA3]) Ref[sha3.Digest] {")
if s.count(old) != 1:
    sys.exit("sha3.gl: no fips140hash_sha3Unwrap")
f.write_text(s.replace(old, new))
