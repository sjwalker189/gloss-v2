# Post-port edits of the Gloss net/http: the vendored httpproxy package is
# Go's, with Go's url.URL: the proxy function converts URLs; Gloss's
# container/list returns Options.
import pathlib, sys

d = pathlib.Path(sys.argv[1])

def edit(name, old, new, count=1):
    f = d / name
    s = f.read_text()
    if s.count(old) != count:
        sys.exit(f"{name}: {s.count(old)} matches of {old[:60]!r}")
    f.write_text(s.replace(old, new))

edit("transport.gl", "envProxyFuncValue = httpproxy.fromEnvironment().proxyFunc()", """goProxy := httpproxy.fromEnvironment().proxyFunc()
		envProxyFuncValue = (u Ref[url.URL]) => {
			// (httpproxy is Go's: its URLs are Go's.)
			gu, err := gourl.Parse(u.string())
			if err != nil {
				return nil, err
			}
			p, err := goProxy(gu)
			if p == nil || err != nil {
				return nil, err
			}
			return url.parse(p.String())
		}""")
edit("transport.gl", "ele := cl.ll.back()", "ele := cl.ll.back().unwrap(nil)")
f = d / "transport.gl"
s = f.read_text()
s = s.replace("import (\n", 'import (\n\tgourl "golang/net/url"\n', 1)
f.write_text(s)

# Go's net/http reaches net/textproto's readMIMEHeader by linkname: the
# Gloss one calls Gloss's textproto.
edit("request.gl", """// readMIMEHeader is defined in package [net/textproto].
//
//go:linkname readMIMEHeader net/textproto.readMIMEHeader
fn readMIMEHeader(r Ref[textproto.Reader], maxMemory, maxHeaders int64) (textproto.MIMEHeader, error)
""", """// readMIMEHeader is textproto's.
fn readMIMEHeader(r Ref[textproto.Reader], maxMemory, maxHeaders int64) (textproto.MIMEHeader, error) {
	return textproto.readMIMEHeaderLimit(r, maxMemory, maxHeaders)
}
""")
