# Post-port edits of the Gloss crypto/internal/fips140/drbg: a seed that
# is assigned again (seed, err = ...) after it became a Ref.
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "entropy_fips140.gl"
if f.exists():
    s = f.read_text()
    old = "\t\tseed_.get(), err = entropy.seed(&memory)\n"
    new = "\t\ts__, e__ := entropy.seed(&memory)\n\t\tseed_.set(s__)\n\t\terr = e__\n"
    if s.count(old) != 1:
        sys.exit(f"entropy_fips140.gl: {s.count(old)} matches of the seed assignment")
    f.write_text(s.replace(old, new))
