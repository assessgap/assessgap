#!/bin/bash
# Run on the machine that holds the full county DB: build the slim serving DB from data/cook.db and ship it to the droplet.
#   ops/deploy/sync-data.sh
#
# The tables shipped are web.ServingTables, the ones the website reads
# ("assessgap db serving-tables"); there is no second list here to drift.
set -euo pipefail
cd "$(dirname "$0")/../.."
host=${DEPLOY_HOST:-assessgap-web}
bin=$(mktemp -d)/assessgap
go build -o "$bin" ./cmd/assessgap
tables=$("$bin" db serving-tables | tr '\n' ' ')
# shellcheck disable=SC2086 # $tables is a list of names
list=$(printf "'%s'," $tables)
list=${list%,}
rm -f data/serve.db.tmp
# .dump skips a table it can't find without a word; the check below catches that.
sqlite3 data/cook.db ".dump $tables" | sqlite3 data/serve.db.tmp
# .dump with table names omits indexes; copy them explicitly.
sqlite3 data/cook.db "select sql||';' from sqlite_master where type='index' and sql is not null and tbl_name in ($list)" \
  | sqlite3 data/serve.db.tmp
sqlite3 data/serve.db.tmp "ANALYZE;" "VACUUM;"
[ "$(sqlite3 data/serve.db.tmp 'PRAGMA integrity_check')" = ok ]
[ "$(sqlite3 data/serve.db.tmp "select count(*) from sqlite_master where type='index'")" -ge 5 ]
"$bin" db serving-tables -check data/serve.db.tmp
mv data/serve.db.tmp data/serve.db
rsync -a --partial --progress data/serve.db "$host:/tmp/cook.db.new"
# The site answers /healthz 503 with the reason when a table is missing or a
# background load fails; /data answers 503 until its tables load (up to a
# couple of minutes) and for good if they fail, so wait for it, then ask again.
ssh "$host" 'set -euo pipefail
  sudo install -m 644 -o assessgap -g assessgap /tmp/cook.db.new /srv/assessgap/data/cook.db.new
  sudo mv /srv/assessgap/data/cook.db.new /srv/assessgap/data/cook.db
  rm /tmp/cook.db.new
  sudo systemctl restart assessgap
  health() {
    curl -sS --retry 15 --retry-connrefused --retry-delay 1 -o /tmp/healthz.out -w "%{http_code}" http://127.0.0.1:8080/healthz >/tmp/healthz.code || true
    echo "healthz $(cat /tmp/healthz.code)"
    [ "$(cat /tmp/healthz.code)" = 200 ] || { cat /tmp/healthz.out; exit 1; }
  }
  sleep 1; health
  curl -fsS --retry 36 --retry-delay 5 -o /dev/null -w "data %{http_code}\n" http://127.0.0.1:8080/data || true
  health'
