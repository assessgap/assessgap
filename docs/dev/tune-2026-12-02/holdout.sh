#!/bin/bash
# The pre-registered holdout of the 2026-12-02 tuning run (plan.md): one
# command sequence, run once on the full database.
#
#   docs/dev/tune-2026-12-02/holdout.sh <db> <outdir>       # tax year 2025
#   docs/dev/tune-2026-12-02/holdout.sh <db> <outdir> dry   # 2024 stands in for 2025
#
# It builds the tool and both caches, scores the shipped rule on 2026 and on
# 2025 records and each finalist in finalists.json on 2025, applies the ship
# gate and the choice rule, and writes holdout.md, gate.json, a per-appeal
# TSV and logs (prep.log, tune-holdout.log). Everything it writes, the Go
# build cache and SQLite's temp files included, goes inside <outdir>, which
# must be empty or absent, or hold only the caller's capture, holdout.log.
# The database is opened read-only.
set -euo pipefail

if [ $# -lt 2 ] || [ $# -gt 3 ]; then
	echo "usage: $0 <db> <outdir> [dry]" >&2
	exit 2
fi
mode=${3:-real}
if [ "$mode" != real ] && [ "$mode" != dry ]; then
	echo "the third argument, if given, must be: dry" >&2
	exit 2
fi
if [ ! -f "$1" ]; then
	echo "no database at $1" >&2
	exit 2
fi
db="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
mkdir -p "$2"
out="$(cd "$2" && pwd)"
# A caller may capture this script's output in <outdir>/holdout.log (the
# 2026-12-02 launcher did, and the first run stopped here with exit 2 before
# anything was built or scored). That one file is allowed; anything else means
# the directory isn't fresh. The tool's own log is tune-holdout.log, so the
# two never write the same file.
if [ -n "$(ls -A "$out" | grep -vx 'holdout.log')" ]; then
	echo "$out is not empty" >&2
	exit 2
fi
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../../.." && pwd)"

mkdir -p "$out/tmp" "$out/cache" "$out/go-build"
export GOCACHE="$out/go-build" GOTMPDIR="$out/tmp" TMPDIR="$out/tmp" SQLITE_TMPDIR="$out/tmp" GOFLAGS=-mod=readonly

year=2025
dry=()
if [ "$mode" = dry ]; then
	year=2024
	dry=(-dry)
fi

{
	echo "mode: $mode, held-out year: $year"
	echo "commit: $(git -C "$repo" rev-parse HEAD)"
	echo "uncommitted changes: $(git -C "$repo" status --porcelain --untracked-files=no | wc -l | tr -d ' ') files"
	echo "started: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
	(cd "$here" && { sha256sum finalists.json 2>/dev/null || shasum -a 256 finalists.json; })
} | tee "$out/run.txt"

(cd "$repo" && go build -o "$out/tune" ./tools/tune)
"$out/tune" prep -db "$db" -cache "$out/cache" -holdout-year "$year" 2>&1 | tee "$out/prep.log"
"$out/tune" holdout -cache "$out/cache" -finalists "$here/finalists.json" -out "$out" ${dry[@]+"${dry[@]}"} 2>&1 | tee "$out/tune-holdout.log"

echo "finished: $(date -u +%Y-%m-%dT%H:%M:%SZ)" | tee -a "$out/run.txt"
