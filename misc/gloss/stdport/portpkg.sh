# portpkg.sh PKG: pre-edit, port and post-edit Go's PKG into gloss/std/PKG.
set -e
P=$1
S=${PORTSCRATCH:-$(mktemp -d)}
G=$(cd "$(dirname "$0")/../../.." && pwd)
export GOROOT=$G PATH=$G/bin:$PATH
cd $G/src
if [ -z "$FORCE" ] && git ls-files gloss/std/$P | grep -q "^gloss/std/$P/[^/]*$"; then
  echo "gloss/std/$P is committed (and may have hand edits); set FORCE=1 to regenerate it"
  exit 2
fi
B=$(echo $P | tr / _ | tr . _)
SRC=${SRC:-$P}
rm -rf $S/pre/$B
if [ -f ../misc/gloss/stdport/pre/$B.py ]; then python3 ../misc/gloss/stdport/pre/$B.py $SRC $S/pre/$B; else mkdir -p $S/pre/$B; cp $(ls $SRC/*.go | grep -v _test.go) $S/pre/$B/; fi
(cd $S/pre/$B && printf "module $P\n\ngo 1.27\n" > go.mod)
mkdir -p gloss/std/$P
find gloss/std/$P -maxdepth 1 -name '*.gl' ! -name '*_test.gl' -delete
set +e
# Port for each GOOS (the files that depend on it keep their build
# constraints), and merge: the first port of a file wins.
portStatus=0
: > $S/port.log
for os in darwin linux windows plan9 js wasip1; do
  arch=amd64; filearch=mips64le
  case $os in js|wasip1) arch=wasm; filearch=wasm;; esac
  rm -rf $S/portout/$os && mkdir -p $S/portout/$os
  (cd $S/pre/$B && GOOS=$os GOARCH=$arch $(go env GOTOOLDIR)/glosstool port -goarch $filearch -goos $os ${PORTTAGS:+-tags $PORTTAGS} -o $S/portout/$os . >> $S/port.log 2>&1) || portStatus=1
  for f in $S/portout/$os/*.gl; do
    [ -e "$f" ] || continue
    [ -e "gloss/std/$P/$(basename $f)" ] || cp "$f" gloss/std/$P/
  done
done
set -e
grep -v "renamed" $S/port.log || true
if [ $portStatus -ne 0 ]; then
  # The tool couldn't translate a file: don't build what it did translate.
  rm -rf $S/drafts/$B-failed
  mkdir -p $S/drafts/$B-failed
  find gloss/std/$P -maxdepth 1 -type f -exec mv {} $S/drafts/$B-failed/ \;
  rmdir gloss/std/$P 2>/dev/null || true
  echo "moved the draft to $S/drafts/$B-failed (port failed)"
  exit 1
fi
postOK=1
if [ -f ../misc/gloss/stdport/post/$B.py ]; then python3 ../misc/gloss/stdport/post/$B.py gloss/std/$P || postOK=0; fi
# Calls of APIs that the Gloss std changed take Go shapes: bridge them.
# (Each pass can type more of the code: a few passes.)
for pass in 1 2 3; do
  [ $postOK = 1 ] && $(go env GOTOOLDIR)/glosstool idiom -bridge gloss/std/$P 2>&1 | grep -q "bridged 0 calls" && break
done
if [ $postOK = 0 ] || ! go build -gcflags=-e gloss/std/$P; then
  # A broken package would shadow Go's for every Gloss program: move it out.
  rm -rf $S/drafts/$B-failed
  mkdir -p $S/drafts/$B-failed
  # Only the package's own files: subdirectories hold other packages.
  find gloss/std/$P -maxdepth 1 -type f -exec mv {} $S/drafts/$B-failed/ \;
  rmdir gloss/std/$P 2>/dev/null || true
  echo "moved the draft to $S/drafts/$B-failed"
  exit 1
fi
