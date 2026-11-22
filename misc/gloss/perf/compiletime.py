# Times the compiler on one package, running `go tool compile` directly so
# only compilation is measured (no go command, no cache).
import os, statistics, subprocess, sys, tempfile, time
goroot, gobin, pkgdir, pkgpath, runs = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4], int(sys.argv[5])
env = dict(os.environ, GOROOT=goroot)
files = sorted(os.path.join(pkgdir, f) for f in os.listdir(pkgdir)
               if (f.endswith(".go") or f.endswith(".gl")) and "_test" not in f)
cfg = subprocess.run([gobin, "list", "-export", "-deps", "-f",
                      "{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}", "./" + os.path.relpath(pkgdir)],
                     env=env, capture_output=True, text=True, check=True).stdout
# A Gloss package's imports of standard packages are the gloss/std
# versions (shadowing): the go command passes them as importmap lines.
imap = subprocess.run([gobin, "list", "-f",
                       "{{range $k, $v := .ImportMap}}importmap {{$k}}={{$v}}\n{{end}}", "./" + os.path.relpath(pkgdir)],
                      env=env, capture_output=True, text=True, check=True).stdout
cfgfile = tempfile.NamedTemporaryFile("w", suffix=".cfg", delete=False)
cfgfile.write(imap + cfg); cfgfile.close()
out = tempfile.mktemp(suffix=".a")
cmd = [gobin, "tool", "compile", "-p", pkgpath, "-importcfg", cfgfile.name, "-o", out, "-pack", "-c=1"] + files
subprocess.run(cmd, env=env, check=True, capture_output=True)  # warm up
times = []
for _ in range(runs):
    t = time.perf_counter()
    subprocess.run(cmd, env=env, check=True, capture_output=True)
    times.append((time.perf_counter() - t) * 1000)
lines = sum(len(open(f).read().splitlines()) for f in files)
print(f"{pkgpath}\tlines={lines}\tmedian={statistics.median(times):.1f}ms\tmin={min(times):.1f}ms\tmax={max(times):.1f}ms\tobj={os.path.getsize(out)}")
