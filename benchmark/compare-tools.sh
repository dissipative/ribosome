#!/bin/sh
# Compare Ribosome with tools in other languages.
#
# Usage: sh benchmark/compare-tools.sh [output-directory]
#
# The script needs only Docker and Git. It builds the image of
# benchmark/tools/Dockerfile from this checkout. The first build downloads the
# Go image and about 450 MB more. docs/benchmarks.md lists these files. All
# tools are arm64 programs, so the script needs an arm64 machine.
# All tools run in one container without a network. The container keeps the
# inputs and the outputs in memory, up to 2 GB.
#
# Environment variables:
#   COUNT    samples for each case and command, at least 5 (default 5)
#   ONLY     regular expression for a part of the cases, for example '^translate/short'
#   GOPROXY  Go module proxy for the build of the ribo command
#   DOCKER   the docker command (default docker)
#
# The script stops at the first failed step.
set -eu

cd "$(dirname "$0")/.."

COUNT=${COUNT:-5}
ONLY=${ONLY:-}
DOCKER=${DOCKER:-docker}
IMAGE=ribosome-tools
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
OUT=${1:-benchmark/results/tools-$STAMP}

# measured runs git with the pathspec of the measured source.
measured() {
	git "$@" -- go.mod go.sum cmd/ribo pkg benchmark/go.mod benchmark/go.sum benchmark/internal/compare \
		benchmark/cmd/fastaread benchmark/cmd/orfs benchmark/cmd/revcomp benchmark/cmd/toolcompare benchmark/tools benchmark/compare-tools.sh
}

sha256_file() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1"
	else
		shasum -a 256 "$1"
	fi
}

# in_image runs a command in a new container. Only the output directory is writable.
in_image() {
	"$DOCKER" run --rm --network none --user "$(id -u):$(id -g)" --read-only \
		--tmpfs /work:size=2g,mode=1777 --tmpfs /tmp --volume "$OUT_ABS:/out" "$IMAGE" "$@"
}

# The shell reads main completely before it starts, so a change of this file
# during a run has no effect.
main() {
	case $("$DOCKER" info --format '{{.Architecture}}') in
	aarch64 | arm64) ;;
	*)
		echo "the Docker server is not an arm64 machine, and emulation makes the times invalid" >&2
		exit 1
		;;
	esac
	if [ "$COUNT" -lt 5 ]; then
		echo "COUNT must be at least 5" >&2
		exit 1
	fi
	mkdir -p "$OUT"
	OUT_ABS=$(cd "$OUT" && pwd)

	echo "== build the image"
	"$DOCKER" build --quiet --tag "$IMAGE" ${GOPROXY:+--build-arg "GOPROXY=$GOPROXY"} --file benchmark/tools/Dockerfile .

	echo "== environment: $OUT"
	{
		echo "date_utc: $STAMP"
		echo "commit: $(git rev-parse HEAD)"
		echo "branch: $(git rev-parse --abbrev-ref HEAD)"
		echo "measured_source_dirty: $(if [ -z "$(measured status --porcelain)" ]; then echo no; else echo yes; fi)"
		echo "host_os: $(uname -srm)"
		echo "cpu_model: $(sysctl -n machdep.cpu.brand_string 2>/dev/null || lscpu | sed -n 's/^Model name:[[:space:]]*//p' | head -n 1)"
		echo "host_load_before: $(uptime | sed 's/.*load average[s]*: //')"
		echo "docker: $("$DOCKER" info --format '{{.ServerVersion}}, {{.OperatingSystem}}, kernel {{.KernelVersion}}, {{.Architecture}}, {{.NCPU}} CPUs, {{.MemTotal}} bytes of memory')"
		echo "base_image: $(sed -n 's/^FROM \(.*\) AS tools$/\1/p' benchmark/tools/Dockerfile)"
		echo "image: $("$DOCKER" image inspect --format '{{.Id}}' "$IMAGE")"
		echo "count: $COUNT"
		echo "only: ${ONLY:-all cases}"
		in_image sh -c '
			echo "go: $(go env GOVERSION GOARCH | paste -s -d " " -)"
			echo "gcc: $(gcc -dumpfullversion)"
			echo "python: $(python3 -c "import platform; print(platform.python_version())")"
			echo "biopython, numpy: $(python3 -c "import Bio, numpy; print(Bio.__version__, numpy.__version__)")"
			echo "emboss: $(dpkg-query -W -f "\${Version}" emboss)"
			echo "easel: $(esl-translate -h | sed -n "s/^# Easel //p"), $(sed -n "s/^CFLAGS *= *//p" /opt/hmmer/easel/Makefile)"
			echo "rust: $(cat /opt/rust-version.txt)"
			echo "orfipy: $(orfipy --version), orfm: $(orfm --version)"
			echo "seqkit: $(seqkit version), $(go version "$(command -v seqkit)" | sed "s/.*: //")"
			measure /work/report - true && echo "peak_memory_of_true_kb: $(cut -d " " -f 4 /work/report)"
			echo "commands:"
			for name in ribo revcomp fastaread orfs measure seqkit transeq revseq esl-translate fastaread-rust orfm python3; do
				sha256sum "$(readlink -f "$(command -v "$name")")" | sed "s/^/  /"
			done'
	} > "$OUT/environment.txt"
	measured status --porcelain > "$OUT/measured-status.txt"
	measured diff --binary HEAD > "$OUT/measured.patch"
	measured ls-files -co --exclude-standard | LC_ALL=C sort | while IFS= read -r f; do
		if [ -f "$f" ]; then
			sha256_file "$f"
		fi
	done > "$OUT/source.sha256"

	in_image toolcompare -work /work -out /out -count "$COUNT" -only "$ONLY"
	echo "host_load_after: $(uptime | sed 's/.*load average[s]*: //')" >> "$OUT/environment.txt"
	echo "done: $OUT"
}

main
exit
