#!/bin/bash
# Weekly rebuild of Lake County's database (data/lake.db) from the county's
# GIS parcel layer, keeping the hand-downloaded Data Extracts and docket books
# already imported into it.
#
#   ops/refresh-lake.sh [-no-swap] [-data DIR] [-pins "PIN PIN"]
#
# 1. Fetch the GIS layer's homes into a fresh DATA/raw-lake-YYYYMMDD: about
#    225 requests, half a second apart, at most 300 (lakeingest.Fetch asks for
#    a fixed field list: no names or mailing addresses).
# 2. Load them into DATA/lake.db.new, copy the extract and docket raw tables
#    from the current DATA/lake.db (they are downloaded by hand once a year:
#    docs/dev/lake-launch-checklist.md), and build. The live lake.db is never
#    written.
# 3. Validate against the current one (db lake-validate: no table shrinks
#    more than 2%, coverage and the roll year hold), and "lake-check" known
#    PINs.
# 4. Finalize and swap with an atomic mv; the previous file stays as
#    DATA/lake.db.prev. -no-swap stops before the swap.
#
# Any failed step exits nonzero; nothing after it runs and lake.db is
# untouched. Shipping it is ops/deploy/sync-data.sh lake.
set -euo pipefail

# cron starts jobs with a minimal PATH.
export PATH=/usr/local/go/bin:$HOME/go/bin:/usr/local/bin:/usr/bin:/bin

cd "$(dirname "$0")/.."

swap=1
data=data
pins="0207401105 0207401098" # testdata/golden/lake: lake-above, lake-near

usage() {
  sed -n '2,22p' "$0" | sed 's/^# \{0,1\}//'
  exit 2
}

while [ $# -gt 0 ]; do
  case "$1" in
    -no-swap) swap=0 ;;
    -data) data=${2:?}; shift ;;
    -pins) pins=${2:?}; shift ;;
    -h|-help|--help) usage ;;
    *) echo "unknown argument: $1" >&2; usage ;;
  esac
  shift
done

db="$data/lake.db"
new="$db.new"
raw="$data/raw-lake-$(date +%Y%m%d)"
lock="$data/refresh-lake.lock"
start=$SECONDS

log() { echo "$(date '+%Y-%m-%d %H:%M:%S') $*"; }
step() {
  local name=$1 t0=$SECONDS
  shift
  log "== $name"
  "$@"
  log "== $name: done in $((SECONDS - t0))s"
}
die() { log "FAILED: $*"; exit 1; }

# One refresh at a time. The lock holds the owner's PID, so a lock left by a
# killed run (power loss, SIGKILL) doesn't block every later week.
take_lock() {
  if mkdir "$lock" 2>/dev/null; then
    echo $$ > "$lock/pid"
    return
  fi
  local pid
  pid=$(cat "$lock/pid" 2>/dev/null || true)
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    die "another Lake refresh is running (pid $pid)"
  fi
  log "removing stale lock (pid ${pid:-unknown} is gone)"
  rm -rf "$lock"
  mkdir "$lock" || die "could not take lock $lock"
  echo $$ > "$lock/pid"
}
mkdir -p "$data"
take_lock
trap 'rm -rf "$lock"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

[ -s "$db" ] || die "no $db: build the first one by hand (docs/dev/lake-launch-checklist.md)"
[ -e "$raw" ] && die "$raw already exists: one fetch a day; remove it to fetch again (e.g. after a failed run)"

step "build binary" go build -o bin/ ./cmd/assessgap
rm -f "$new" "$new-wal" "$new-shm"
step "fetch" ./bin/assessgap db lake-fetch -raw "$raw"
step "load" ./bin/assessgap db lake-load -raw "$raw" -db "$new"

# The extracts and docket books aren't fetched: carry them over.
carry() {
  local t n old
  old=${db//\'/\'\'} # the path as an SQL string
  for t in raw_lake_extract raw_lake_docket; do
    n=$(sqlite3 "$db" "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = '$t'")
    if [ "$n" = 1 ]; then
      sqlite3 "$new" "ATTACH '$old' AS old; DROP TABLE IF EXISTS main.$t; CREATE TABLE main.$t AS SELECT * FROM old.$t;"
      log "$t: $(sqlite3 "$new" "SELECT count(*) FROM $t") rows carried over"
    else
      log "$t: none in $db"
    fi
  done
}
step "carry hand-loaded inputs" carry
step "build" ./bin/assessgap db lake-build -db "$new"
step "validate" ./bin/assessgap db lake-validate -old "$db" -new "$new"

check_pins() {
  local pin out
  for pin in $pins; do
    out=$(./bin/assessgap lake-check -db "$new" -json "$pin")
    case "$out" in
      *'"verdict": "'*) log "lake-check $pin: ok" ;;
      *) die "lake-check $pin: report has no verdict" ;;
    esac
  done
}
step "check known PINs" check_pins

finalize() {
  ./bin/assessgap db finalize -db "$new"
  rm -f "$new-wal" "$new-shm"
}
step "finalize" finalize

if [ "$swap" -eq 0 ]; then
  log "-no-swap: leaving $new in place ($(du -h "$new" | cut -f1)); total $((SECONDS - start))s"
  exit 0
fi

swap_db() {
  if [ -s "$db-wal" ]; then
    die "$db-wal is not empty; not swapping"
  fi
  ln -f "$db" "$db.prev"
  mv -f "$new" "$db"
  rm -f "$db-wal" "$db-shm"
}
step "swap" swap_db

prune_raw() {
  local d
  for d in "$data"/raw-lake-*; do
    if [ -d "$d" ] && [ "$d" != "$raw" ]; then
      log "removing $d"
      rm -rf "$d"
    fi
  done
}
step "prune raw dirs" prune_raw
log "Lake refresh complete in $((SECONDS - start))s"
