#!/usr/bin/env bash
# card: L-678YTF
# Probe (measure/runs/20261226-gobra-probe): does Gobra take the factory's Go packages as they are?
# Runs on CI only, from the workflow gobra-probe.yml of branch w/probe-gobra-1226 (never merged).
# $1 is the output folder; every Gobra run leaves its log there and results.txt holds the summary lines.
# Exit 1 only when a control fails (the measurement is then void); a refused package is a result.
set -u
IMAGE="${GOBRA_IMAGE:-ghcr.io/viperproject/gobra:latest}"
ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
OUT="${1:?output folder}"
mkdir -p "$OUT/ctl/ok" "$OUT/ctl/bad" "$OUT/ctl/mod/a" "$OUT/ctl/mod/b" "$OUT/accept" "$OUT/verify" "$OUT/imports" "$OUT/tmp"
RES="$OUT/results.txt"
: > "$RES"
say() { echo "$*" | tee -a "$RES"; }
first() { grep -m1 -iE 'error|exception|not found|unsupported|not supported|timed out' "$1" | cut -c1-240; }

docker pull -q "$IMAGE" > /dev/null || { echo "cannot pull $IMAGE"; exit 1; }
say "image: $(docker image inspect --format '{{index .RepoDigests 0}}' "$IMAGE")"
docker run --rm --entrypoint /bin/sh "$IMAGE" -c 'ls -la /gobra 2>&1 | head -20; command -v java z3 timeout; java -version 2>&1 | head -2; z3 --version 2>&1; echo "Z3_EXE=${Z3_EXE:-}"' 2>&1 | tee "$OUT/image-layout.txt"

# gobra <seconds> <log> <args...>: one Gobra run in the container; the repository is read-only at /w, $OUT is /out.
gobra() {
  local secs="$1" log="$2"
  shift 2
  docker run --rm -v "$ROOT:/w:ro" -v "$OUT:/out" -w /out/tmp --entrypoint timeout "$IMAGE" \
    "$secs" java -Xss128m -Dfile.encoding=UTF-8 -jar /gobra/gobra.jar --backend SILICON --gobraDirectory /out/tmp "$@" \
    > "$log" 2>&1 < /dev/null
}

# ---- controls: the same tool, flags and shapes as the measured runs
cat > "$OUT/ctl/ok/ok.go" <<'EOF'
package ctl

//@ requires 0 <= lo && lo <= hi
//@ ensures lo <= res && res <= hi
func Mid(lo, hi int) (res int) {
	return lo + (hi-lo)/2
}
EOF
cat > "$OUT/ctl/bad/bad.go" <<'EOF'
package ctl

//@ requires 0 <= lo && lo <= hi
//@ ensures res > hi
func Mid(lo, hi int) (res int) {
	return lo + (hi-lo)/2
}
EOF
cat > "$OUT/ctl/mod/go.mod" <<'EOF'
module ctlmod

go 1.26.0
EOF
cat > "$OUT/ctl/mod/b/b.go" <<'EOF'
package b

func Twice(x int) int {
	return x + x
}
EOF
cat > "$OUT/ctl/mod/a/a.go" <<'EOF'
package a

import "ctlmod/b"

func Four(x int) int {
	return b.Twice(b.Twice(x))
}
EOF

gobra 600 "$OUT/ctl/ok.log" -i /out/ctl/ok/ok.go; ok_rc=$?
gobra 600 "$OUT/ctl/bad.log" -i /out/ctl/bad/bad.go; bad_rc=$?
gobra 600 "$OUT/ctl/mod.log" --noVerify --module ctlmod -I /out/ctl/mod -i /out/ctl/mod/a/a.go; mod_rc=$?
say "gobra: $(grep -m1 -i 'gobra' "$OUT/ctl/ok.log" | cut -c1-200)"
say "control true contract (verify):          rc=$ok_rc | $(tail -n 2 "$OUT/ctl/ok.log" | tr '\n' ' ' | cut -c1-200)"
say "control false contract (verify):         rc=$bad_rc | $(first "$OUT/ctl/bad.log")"
say "control two-package module (--noVerify): rc=$mod_rc | $(tail -n 2 "$OUT/ctl/mod.log" | tr '\n' ' ' | cut -c1-200)"
if [ "$ok_rc" -ne 0 ] || [ "$bad_rc" -eq 0 ] || [ "$mod_rc" -ne 0 ]; then
  say "CONTROLS FAILED: the measurement is void"
  for f in ok bad mod; do echo "== ctl/$f.log"; tail -n 40 "$OUT/ctl/$f.log"; done
  exit 1
fi

# ---- the factory's packages, the files Go itself builds on linux, tests left out
cd "$ROOT/factory" || exit 1
go list -f '{{.ImportPath}}|{{.Dir}}|{{join .GoFiles " "}}' ./... > "$OUT/packages.txt" || { say "go list failed"; exit 1; }

# pkg_args <import path>: fills the array ARGS with the package's files as container paths
pkg_args() {
  local line dir files f
  line="$(grep -m1 "^$1|" "$OUT/packages.txt")"
  dir="$(echo "$line" | cut -d'|' -f2)"
  files="$(echo "$line" | cut -d'|' -f3)"
  ARGS=()
  for f in $files; do ARGS+=("/w${dir#"$ROOT"}/$f"); done
}

total=0
taken=0
for ip in $(cut -d'|' -f1 "$OUT/packages.txt"); do
  pkg_args "$ip"
  [ "${#ARGS[@]}" -gt 0 ] || continue
  total=$((total + 1))
  name="${ip//\//_}"
  gobra 600 "$OUT/accept/$name.log" --noVerify --module factory -I /w/factory -i "${ARGS[@]}"; rc=$?
  [ "$rc" -eq 0 ] && taken=$((taken + 1))
  say "accept rc=$rc $ip (${#ARGS[@]} files) | $(first "$OUT/accept/$name.log")"
done
say "taken as they are (--noVerify, parse and type check): $taken of $total packages"

# ---- a full verification of three small packages, no contract added
for ip in factory/tools/paths factory/tools/pages_check factory/tools/rows; do
  pkg_args "$ip"
  name="${ip//\//_}"
  gobra 600 "$OUT/verify/$name.log" --overflow --module factory -I /w/factory -i "${ARGS[@]}"; rc=$?
  say "verify rc=$rc $ip | lines with 'error': $(grep -c -i 'error' "$OUT/verify/$name.log") | $(first "$OUT/verify/$name.log")"
done

# ---- which of the imports from outside the module Gobra knows (secondary: a one-import file each)
known=0
asked=0
for imp in $(go list -f '{{join .Imports "\n"}}' ./... | grep -v '^factory/' | sort -u); do
  asked=$((asked + 1))
  d="${imp//\//_}"
  mkdir -p "$OUT/imports/$d"
  printf 'package probe\n\nimport "%s"\n' "$imp" > "$OUT/imports/$d/p.go"
  gobra 300 "$OUT/imports/$d/log.txt" --noVerify -i "/out/imports/$d/p.go"; rc=$?
  [ "$rc" -eq 0 ] && known=$((known + 1))
  say "import rc=$rc $imp | $(first "$OUT/imports/$d/log.txt")"
done
say "imports taken: $known of $asked"

echo "==== log heads and tails"
for f in "$OUT"/accept/*.log; do echo "== $f"; head -n 12 "$f" | cut -c1-300; done
for f in "$OUT"/verify/*.log; do echo "== $f"; tail -n 30 "$f" | cut -c1-300; done
echo "==== results.txt"
cat "$RES"
exit 0
