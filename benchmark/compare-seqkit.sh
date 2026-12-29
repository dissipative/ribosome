#!/bin/sh
# Compare "ribo translate" with "seqkit translate".
#
# Usage: sh benchmark/compare-seqkit.sh <seqkit> [output-directory]
#
# <seqkit> is the path of a SeqKit binary. The script does not download it.
# docs/benchmarks.md gives the source and the checksum of the recorded binary.
# The script builds the Ribosome command from this checkout. It writes about
# 250 MB of inputs and outputs to a temporary directory and removes them.
#
# Environment variable:
#   COUNT  samples for each case and command, at least 5 (default 5)
#
# The script stops at the first failed step.
set -eu

if [ $# -lt 1 ] || [ ! -x "$1" ]; then
	echo "usage: sh benchmark/compare-seqkit.sh <seqkit> [output-directory]" >&2
	exit 2
fi
SEQKIT=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
cd "$(dirname "$0")/.."

COUNT=${COUNT:-5}
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
OUT=${2:-benchmark/results/seqkit-$STAMP}
WORK=$(mktemp -d)
trap 'rm -r "$WORK"' EXIT
mkdir -p "$OUT"
OUT_ABS=$(cd "$OUT" && pwd)

# measured runs git with the pathspec of the measured source.
measured() {
	git "$@" -- go.mod go.sum cmd/ribo pkg benchmark/cmd/seqkitcompare benchmark/internal/compare benchmark/compare-seqkit.sh
}

sha256_files() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$@"
	else
		shasum -a 256 "$@"
	fi
}

echo "== build and environment: $OUT"
go build -trimpath -o "$WORK/ribosome" ./cmd/ribo
go -C benchmark build -o "$WORK/seqkitcompare" ./cmd/seqkitcompare
{
	echo "date_utc: $STAMP"
	echo "commit: $(git rev-parse HEAD)"
	echo "branch: $(git rev-parse --abbrev-ref HEAD)"
	echo "measured_source_dirty: $(if [ -z "$(measured status --porcelain)" ]; then echo no; else echo yes; fi)"
	echo "os: $(uname -srm)"
	echo "cpu_model: $(sysctl -n machdep.cpu.brand_string 2>/dev/null || sed -n 's/^model name[[:space:]]*:[[:space:]]*//p' /proc/cpuinfo | head -n 1)"
	echo "online_logical_cpus: $(getconf _NPROCESSORS_ONLN)"
	echo "load_before: $(uptime | sed 's/.*load average[s]*: //')"
	echo "count: $COUNT"
	echo "ribosome_build: $(go version "$WORK/ribosome" | sed 's/.*: //')"
	echo "ribosome_sha256: $(sha256_files < "$WORK/ribosome" | cut -d ' ' -f 1)"
	echo "seqkit_version: $("$SEQKIT" version)"
	echo "seqkit_build: $(go version "$SEQKIT" | sed 's/.*: //')"
	echo "seqkit_sha256: $(sha256_files < "$SEQKIT" | cut -d ' ' -f 1)"
	echo "seqkit_modules:"
	go version -m "$SEQKIT" | awk '$1 == "dep" && $2 ~ /shenwei356\/(bio|xopen)$/ { print "  " $2 " " $3 }'
} > "$OUT/environment.txt"
measured status --porcelain > "$OUT/measured-status.txt"
measured diff --binary HEAD > "$OUT/measured.patch"
measured ls-files -co --exclude-standard | LC_ALL=C sort | while IFS= read -r f; do
	if [ -f "$f" ]; then
		sha256_files "$f"
	fi
done > "$OUT/source.sha256"

echo "== documented differences for small inputs"
# difference runs both commands on one small input and records both results.
difference() {
	title=$1
	input=$2
	shift 2
	{
		echo "## $title"
		printf "$input" | sed 's/^/  input:    /'
		echo "  options:  $*"
		{ printf "$input" | "$WORK/ribosome" translate "$@" 2>&1 || echo "[nonzero exit code]"; } | sed 's/^/  ribosome: /'
		{ printf "$input" | "$SEQKIT" translate --allow-unknown-codon --threads 1 "$@" 2>&1 || echo "[nonzero exit code]"; } |
			sed "s/$(printf '\033')\[[0-9;]*m//g; s/^/  seqkit:   /"
	} >> "$OUT/differences.txt"
}
: > "$OUT/differences.txt"
difference "Ambiguity symbol in a reverse frame: the reverse complement of RAA is TTY, which is F" '>a d\nRAA\n' --frame=-1
difference "RNA in a reverse frame: the reverse complement of UUU is AAA, which is K" '>a d\nUUU\n' --frame=-1
difference "Codon of three gaps" '>a d\nATG---\n' --frame=1
difference "Record without a complete codon" '>a d\nATG\n>b d\nAT\n' --frame=1
difference "T and U in one record after the first record" '>a d\nATG\n>b d\nATU\n' --frame=1
difference "Invalid symbols after the first record" '>a d\nATG\n>b d\nA!GATG\n' --frame=1
difference "Numbered sequence line after the first record" '>a d\nATG\n>b d\n1 ATG ATG 6\n' --frame=1
difference "Frame suffix without a description: SeqKit adds a space at the end" '>a\nATG\n' --frame=1 --append-frame

"$WORK/seqkitcompare" -ribosome "$WORK/ribosome" -seqkit "$SEQKIT" -work "$WORK" -out "$OUT_ABS" -count "$COUNT"
echo "load_after: $(uptime | sed 's/.*load average[s]*: //')" >> "$OUT/environment.txt"
echo "done: $OUT"
