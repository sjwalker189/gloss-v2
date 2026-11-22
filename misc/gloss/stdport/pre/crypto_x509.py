# Pre-port edits of Go's crypto/x509: the macOS and Windows platform
# verifiers call the operating system (Security.framework through
# crypto/x509/internal/macos, CryptoAPI through syscall). Gloss reaches the
# platform verifier through gloss/sys instead (root_platform.gl, written
# by the post script).
import pathlib, sys

src, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
for f in src.glob("*.go"):
    if f.name.endswith("_test.go") or f.name in ("root_darwin.go", "root_windows.go"):
        continue
    (out / f.name).write_text(f.read_text())

# A stand-in, so that the port can type-check the package for darwin and
# windows; the post script replaces it with the gloss/sys version.
(out / "root_platform.go").write_text("""//go:build darwin || windows

package x509

var certFiles, certDirectories []string

func (c *Certificate) systemVerify(opts *VerifyOptions) (chains [][]*Certificate, err error) {
	return nil, nil
}
""")
