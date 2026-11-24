# Compares each Gloss by Example program with its Go translation in
# go/<slug>: compile time (`go tool compile` of the main package alone, no
# go command or cache), binary size, run time (wall clock of the built
# binary), lines of code (not blank or comment-only) and output.
#
# Usage, from the repository root, with GOROOT set to it:
#
#	python3 misc/gloss/perf/byexample/bench.py [-compile N] [-run N] [slug ...] > results.json
import json, os, re, statistics, subprocess, sys, tempfile, time

root = os.environ["GOROOT"]
here = os.path.dirname(os.path.abspath(__file__))
examples = os.path.join(root, "doc", "byexample", "examples")
gobin, glbin = os.path.join(root, "bin", "go"), os.path.join(root, "bin", "gloss")
env = dict(os.environ, GOROOT=root, GOFLAGS="")

args, ncompile, nrun = sys.argv[1:], 10, 20
while args and args[0].startswith("-"):
    flag, val, args = args[0], int(args[1]), args[2:]
    if flag == "-compile":
        ncompile = val
    elif flag == "-run":
        nrun = val
slugs = args or [l.strip() for l in open(os.path.join(here, "examples.txt")) if l.strip()]
tmp = tempfile.mkdtemp()


def sh(cmd, cwd):
    return subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True, check=True).stdout


def sources(d, ext):
    return sorted(os.path.join(d, f) for f in os.listdir(d) if f.endswith(ext) and not f.endswith("_test" + ext))


def code_lines(files):
    n, block = 0, False
    for f in files:
        for l in open(f):
            s = l.strip()
            if block:
                block = "*/" not in s
                continue
            if s.startswith("/*"):
                block = "*/" not in s
                continue
            if s and not s.startswith("//"):
                n += 1
    return n


def compile_cmd(tool, moddir, pkg, files, out):
    cfg = sh([tool, "list", "-export", "-deps", "-f", "{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}", pkg], moddir)
    imap = sh([tool, "list", "-f", "{{range $k, $v := .ImportMap}}importmap {{$k}}={{$v}}\n{{end}}", pkg], moddir)
    cfgfile = out + ".importcfg"
    open(cfgfile, "w").write(imap + cfg)
    return [tool, "tool", "compile", "-p", "main", "-importcfg", cfgfile, "-o", out, "-pack", "-c=1"] + files


def timed(cmd, cwd=None):
    t = time.perf_counter()
    r = subprocess.run(cmd, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    return (time.perf_counter() - t) * 1000, r


results = []
for slug in slugs:
    gldir, godir = os.path.join(examples, slug), os.path.join(here, "go", slug)
    if not os.path.exists(os.path.join(godir, "main.go")):
        print(f"skip {slug}: no Go translation", file=sys.stderr)
        continue
    sides = {
        "gloss": dict(tool=glbin, moddir=os.path.join(root, "doc", "byexample"), pkg="./examples/" + slug, files=sources(gldir, ".gl")),
        "go": dict(tool=gobin, moddir=os.path.join(here, "go"), pkg="./" + slug, files=sources(godir, ".go")),
    }
    row = {"slug": slug}
    try:
        for name, s in sides.items():
            out = os.path.join(tmp, f"{slug}.{name}")
            sh([s["tool"], "build", "-o", out, s["pkg"]], s["moddir"])
            s["bin"], s["cc"] = out, compile_cmd(s["tool"], s["moddir"], s["pkg"], s["files"], out + ".a")
            subprocess.run(s["cc"], env=env, check=True, capture_output=True)  # warm up
            _, r = timed([out], cwd=gldir)  # warm up, and the output
            s["out"], s["exit"] = r.stdout, r.returncode
            row[name] = dict(lines=code_lines(s["files"]), size=os.path.getsize(out), obj=os.path.getsize(out + ".a"), exit=r.returncode, compile=[], run=[])
        # Interleave the two sides so drift affects both alike.
        for _ in range(ncompile):
            for name, s in sides.items():
                row[name]["compile"].append(timed(s["cc"])[0])
        for _ in range(nrun):
            for name, s in sides.items():
                row[name]["run"].append(timed([s["bin"]], cwd=gldir)[0])
        for name in sides:
            for k in ("compile", "run"):
                v = row[name][k]
                row[name][k] = dict(median=round(statistics.median(v), 2), min=round(min(v), 2))
        row["same_output"] = sides["gloss"]["out"] == sides["go"]["out"] and sides["gloss"]["exit"] == sides["go"]["exit"]
        src = open(sources(gldir, ".gl")[0]).read()
        row["sleeps"] = bool(re.search(r"time\.(sleep|after|Sleep|After)|withTimeout|withDeadline|ticker|Millisecond", src))
    except subprocess.CalledProcessError as e:
        row["error"] = (e.stderr or "")[-2000:]
    results.append(row)
    g, o = row.get("gloss"), row.get("go")
    if g and o and "error" not in row:
        print(f"{slug:32} compile {g['compile']['median']:6.1f} vs {o['compile']['median']:6.1f} ms  run {g['run']['median']:7.1f} vs {o['run']['median']:7.1f} ms  size {g['size']//1024:5} vs {o['size']//1024:5} KB  lines {g['lines']:3} vs {o['lines']:3}  same={row['same_output']}", file=sys.stderr)
    else:
        print(f"{slug}: error {row.get('error', '')[:300]}", file=sys.stderr)

json.dump({"goversion": sh([gobin, "version"], root).strip(), "ncompile": ncompile, "nrun": nrun, "results": results}, sys.stdout, indent=1)
