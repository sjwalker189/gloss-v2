# Post-port edits of golang.org/x/net/http/httpproxy: the forwarding
# method the port writes for the embedded config spells its result type
# with Go's pointers.
import pathlib, sys

f = pathlib.Path(sys.argv[1]) / "proxy.gl"
s = f.read_text()
old = "fn(reqURL *url.URL) (*url.URL, error)"
if old not in s:
    sys.exit("proxy.gl: no forwarded proxyFunc")
f.write_text(s.replace(old, "fn(reqURL Ref[url.URL]) (Ref[url.URL], error)"))
