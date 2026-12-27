#!/bin/sh
# Reproduce the Ribosome benchmark baseline.
#
# Usage: sh benchmark/reproduce.sh [output-directory]
#
# The benchmark package is a nested module in benchmark/. The script runs each
# Go command there with "go -C benchmark". That module uses the library source of
# this checkout through a replace directive.
# A relative output directory is relative to the repository root.
#
# Environment variables:
#   BENCHTIME  measurement interval for each sample (default 500ms)
#   COUNT      samples for each case, at least 5 (default 6)
#   CPU        GOMAXPROCS value for the measurement (default: online logical CPUs)
#   BENCH      benchmark selection regular expression (default .)
#
# The script stops at the first failed step.
set -eu

cd "$(dirname "$0")/.."

BENCHTIME=${BENCHTIME:-500ms}
COUNT=${COUNT:-6}
BENCH=${BENCH:-.}
CPU=${CPU:-$(getconf _NPROCESSORS_ONLN)}
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
OUT=${1:-benchmark/results/$STAMP}

if [ "$COUNT" -lt 5 ]; then
	echo "COUNT must be at least 5" >&2
	exit 1
fi

mkdir -p "$OUT"
OUT_ABS=$(cd "$OUT" && pwd)

# measured runs git with the pathspec of the measured source.
# It includes the module files of the library and of the benchmark module.
measured() {
	git "$@" -- go.mod go.sum benchmark/go.mod benchmark/go.sum '*.go' benchmark/datasets benchmark/reproduce.sh
}

sha256_file() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1"
	else
		shasum -a 256 "$1"
	fi
}

cpu_model() {
	if sysctl -n machdep.cpu.brand_string >/dev/null 2>&1; then
		sysctl -n machdep.cpu.brand_string
	elif [ -r /proc/cpuinfo ]; then
		sed -n 's/^model name[[:space:]]*:[[:space:]]*//p' /proc/cpuinfo | head -n 1
	else
		echo unknown
	fi
}

echo "== environment and source identity: $OUT"
if [ -z "$(measured status --porcelain)" ]; then
	DIRTY=no
else
	DIRTY=yes
fi
{
	echo "date_utc: $STAMP"
	echo "commit: $(git rev-parse HEAD)"
	echo "branch: $(git rev-parse --abbrev-ref HEAD)"
	echo "measured_source_dirty: $DIRTY"
	echo "go_version: $(go -C benchmark version)"
	echo "goos: $(go -C benchmark env GOOS)"
	echo "goarch: $(go -C benchmark env GOARCH)"
	echo "cpu_model: $(cpu_model)"
	echo "online_logical_cpus: $(getconf _NPROCESSORS_ONLN)"
	echo "benchtime: $BENCHTIME"
	echo "count: $COUNT"
	echo "cpu_setting: $CPU"
	echo "bench_regexp: $BENCH"
	echo "gomaxprocs_env: ${GOMAXPROCS:-unset}"
	echo "goflags: $(go -C benchmark env GOFLAGS)"
	echo "module_go_versions:"
	go -C benchmark list -m -f '  {{.Path}} {{.GoVersion}}' github.com/dissipative/ribosome github.com/dissipative/ribosome/benchmark
	echo "benchmark_module_dependencies:"
	go -C benchmark list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{with .Replace}} => {{.Path}}{{end}}{{end}}{{end}}' . | sort -u | sed '/^$/d; s/^/  /'
} > "$OUT/environment.txt"
measured status --porcelain > "$OUT/measured-status.txt"
measured diff --binary HEAD > "$OUT/measured.patch"
measured ls-files -co --exclude-standard | LC_ALL=C sort | while IFS= read -r f; do
	if [ -f "$f" ]; then
		sha256_file "$f"
	fi
done > "$OUT/source.sha256"

echo "== correctness tests"
go -C benchmark test -count=1 -v ./... > "$OUT/correctness.txt" 2>&1

echo "== input identity in fresh processes and filtered selections"
go -C benchmark test -count=1 -run '^TestInputsFollowGenerationRules$' . \
	-args -manifest="$OUT_ABS/manifest-tests.tsv" > /dev/null
go -C benchmark test -count=1 -run '^$' -bench '^BenchmarkTranslate$' -benchtime=1x . \
	-args -manifest="$OUT_ABS/manifest-translate.tsv" > /dev/null
go -C benchmark test -count=1 -run '^$' -bench '^Benchmark(GCContent|ComplementInPlace|NewDNA)$' -benchtime=1x -shuffle=on . \
	-args -manifest="$OUT_ABS/manifest-shuffled.tsv" > /dev/null
cut -f1-8 "$OUT/manifest-tests.tsv" > "$OUT/input-identity.tsv"
: > "$OUT/identity-check.txt"
for m in manifest-translate.tsv manifest-shuffled.tsv; do
	if cut -f1-8 "$OUT/$m" | cmp -s - "$OUT/input-identity.tsv"; then
		echo "$m: identity columns equal to manifest-tests.tsv" >> "$OUT/identity-check.txt"
	else
		echo "$m: identity columns differ from manifest-tests.tsv" >&2
		exit 1
	fi
done

echo "== smoke run: one iteration for each case"
go -C benchmark test -count=1 -run '^$' -bench "$BENCH" -benchtime=1x -benchmem . \
	-args -manifest="$OUT_ABS/manifest-smoke.tsv" > "$OUT/smoke.txt" 2>&1
if cut -f1-8 "$OUT/manifest-smoke.tsv" | cmp -s - "$OUT/input-identity.tsv"; then
	echo "manifest-smoke.tsv: identity columns equal to manifest-tests.tsv" >> "$OUT/identity-check.txt"
else
	echo "manifest-smoke.tsv: identity columns differ from manifest-tests.tsv" >&2
	exit 1
fi

echo "== repeated measurements: count=$COUNT benchtime=$BENCHTIME cpu=$CPU"
go -C benchmark test -count="$COUNT" -run '^$' -bench "$BENCH" -benchtime="$BENCHTIME" -cpu="$CPU" -benchmem -timeout=0 . \
	-args -manifest="$OUT_ABS/manifest-measure.tsv" > "$OUT/raw.txt" 2>&1
if cut -f1-8 "$OUT/manifest-measure.tsv" | cmp -s - "$OUT/input-identity.tsv"; then
	echo "manifest-measure.tsv: identity columns equal to manifest-tests.tsv" >> "$OUT/identity-check.txt"
else
	echo "manifest-measure.tsv: identity columns differ from manifest-tests.tsv" >&2
	exit 1
fi

echo "== summary"
go -C benchmark run ./cmd/benchsummary "$OUT_ABS/raw.txt" > "$OUT/summary.md"
echo "done: $OUT"
