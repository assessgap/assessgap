#!/bin/bash
# Run on the machine that holds the full county DBs: build each county's slim
# serving DB and ship it to the droplet, then restart once.
#   ops/deploy/sync-data.sh            # Cook: data/cook.db, as always
#   ops/deploy/sync-data.sh lake       # Lake County: data/lake.db
#   ops/deploy/sync-data.sh all        # both, one restart
#
# The tables shipped are each county's serving tables, the ones the website
# reads ("assessgap db serving-tables -county cook|lake"); there is no second
# list here to drift. Lake's file is served only when the service has
# ASSESSGAP_LAKE_DB (docs/dev/lake-launch-checklist.md); shipping it while
# Lake is off changes nothing a visitor sees.
set -euo pipefail
cd "$(dirname "$0")/../.."
host=${DEPLOY_HOST:-assessgap-web}
case "${1:-cook}" in
  cook) counties="cook" ;;
  lake) counties="lake" ;;
  all) counties="cook lake" ;;
  *) echo "usage: $0 [cook|lake|all]" >&2; exit 2 ;;
esac
bin=$(mktemp -d)/assessgap
go build -o "$bin" ./cmd/assessgap

# serving COUNTY MIN_INDEXES: data/COUNTY.db's serving tables into
# data/COUNTY-serve.db (Cook's is data/serve.db, as before), checked.
serving() {
  local county=$1 min=$2 src out tables list
  src=data/$county.db
  out=data/serve.db
  [ "$county" = cook ] || out=data/$county-serve.db
  [ -s "$src" ] || { echo "no $src" >&2; exit 1; }
  tables=$("$bin" db serving-tables -county "$county" | tr '\n' ' ')
  # shellcheck disable=SC2086 # $tables is a list of names
  list=$(printf "'%s'," $tables)
  list=${list%,}
  rm -f "$out.tmp"
  # .dump skips a table it can't find without a word; the check below catches that.
  sqlite3 "$src" ".dump $tables" | sqlite3 "$out.tmp"
  # .dump with table names omits indexes; copy them explicitly.
  sqlite3 "$src" "select sql||';' from sqlite_master where type='index' and sql is not null and tbl_name in ($list)" \
    | sqlite3 "$out.tmp"
  sqlite3 "$out.tmp" "ANALYZE;" "VACUUM;"
  [ "$(sqlite3 "$out.tmp" 'PRAGMA integrity_check')" = ok ]
  [ "$(sqlite3 "$out.tmp" "select count(*) from sqlite_master where type='index'")" -ge "$min" ]
  "$bin" db serving-tables -county "$county" -check "$out.tmp"
  # The build record (build_info) is one of the serving tables, so it ships
  # inside this file. A database built before builds recorded one has none:
  # say so (db build-info exits 3), and ship it anyway (the site's /version
  # says null). Any other failure stops the sync.
  local rc=0
  "$bin" db build-info -db "$out.tmp" || rc=$?
  case $rc in
    0) ;;
    3) echo "warning: $src has no build record; rebuild it to record one" >&2 ;;
    *) exit "$rc" ;;
  esac
  mv "$out.tmp" "$out"
  rsync -a --partial --progress "$out" "$host:/tmp/$county.db.new"
}

for c in $counties; do
  case $c in
    cook) serving cook 5 ;;
    lake) serving lake 4 ;; # parcel_nbhd, parcel_address, assessment_year, sale_pin
  esac
done

# The site answers /healthz 503 with the reason when a table is missing (Lake's
# too, when it is on) or a background load fails; /il/cook/data answers 503 until its
# tables load (up to a couple of minutes) and for good if they fail, so wait
# for it, then ask again.
# shellcheck disable=SC2029 # $counties expands here, on purpose
ssh "$host" "counties='$counties'"'
  set -euo pipefail
  for c in $counties; do
    sudo install -m 644 -o assessgap -g assessgap /tmp/$c.db.new /srv/assessgap/data/$c.db.new
    sudo mv /srv/assessgap/data/$c.db.new /srv/assessgap/data/$c.db
    rm /tmp/$c.db.new
  done
  sudo systemctl restart assessgap
  health() {
    curl -sS --retry 15 --retry-connrefused --retry-delay 1 -o /tmp/healthz.out -w "%{http_code}" http://127.0.0.1:8080/healthz >/tmp/healthz.code || true
    echo "healthz $(cat /tmp/healthz.code)"
    [ "$(cat /tmp/healthz.code)" = 200 ] || { cat /tmp/healthz.out; exit 1; }
  }
  sleep 1; health
  curl -fsS --retry 36 --retry-delay 5 -o /dev/null -w "data %{http_code}\n" http://127.0.0.1:8080/il/cook/data || true
  health'
