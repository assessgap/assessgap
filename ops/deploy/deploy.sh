#!/bin/bash
# Build the assessgap binary for the droplet and install it; systemd runs
# "assessgap serve", and a timer runs "assessgap mail send" hourly.
#   ops/deploy/deploy.sh
#
# Email needs /etc/assessgap/mail.env on the server (ops/deploy/mail.env.example).
# Without it the site still takes signups and sends nothing; the hourly run
# then only deletes unconfirmed signups past 30 days, and fails so that
# "systemctl --failed" shows mail isn't configured.
set -euo pipefail
cd "$(dirname "$0")/../.."
host=${DEPLOY_HOST:-assessgap-web}
out=$(mktemp -d)/assessgap
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$out" ./cmd/assessgap
scp -q "$out" ops/deploy/assessgap.service ops/deploy/assessgap-mail.service ops/deploy/assessgap-mail.timer \
  ops/deploy/Caddyfile ops/deploy/journald-retention.conf "$host:/tmp/"
ssh "$host" 'set -euo pipefail
  # Check the new Caddyfile before anything restarts, so a bad one stops the
  # deploy with the old site still up.
  sudo -u caddy caddy validate --config /tmp/Caddyfile --adapter caddyfile >/dev/null
  # A sender run in progress finishes first (stopping a oneshot waits), so
  # it never writes while the website migrates app.db, and the timer
  # can no longer start the new sender before the website has migrated it.
  sudo systemctl stop assessgap-mail.timer assessgap-mail.service 2>/dev/null || true
  # If a step below fails, the old site keeps running: so must its emails.
  trap "sudo systemctl start assessgap-mail.timer" EXIT
  sudo install -m 755 -o root -g root /tmp/assessgap /srv/assessgap/assessgap
  sudo install -m 644 /tmp/assessgap.service /etc/systemd/system/assessgap.service
  sudo install -m 644 /tmp/assessgap-mail.service /etc/systemd/system/assessgap-mail.service
  sudo install -m 644 /tmp/assessgap-mail.timer /etc/systemd/system/assessgap-mail.timer
  sudo install -m 644 /tmp/Caddyfile /etc/caddy/Caddyfile
  sudo install -d -o caddy -g caddy -m 755 /var/log/caddy
  # The journal keeps the request log about 30 days, as Privacy says.
  sudo install -D -m 644 /tmp/journald-retention.conf /etc/systemd/journald.conf.d/assessgap-retention.conf
  sudo systemctl restart systemd-journald
  sudo systemctl daemon-reload
  sudo systemctl enable -q assessgap
  # The website migrates app.db as it starts; the sender refuses an
  # unmigrated one, so the timer comes once the site answers.
  sudo systemctl restart assessgap
  trap - EXIT # from here the checks below decide when the timer comes back
  sudo -u caddy caddy validate --config /etc/caddy/Caddyfile >/dev/null
  sudo systemctl reload caddy
  # /healthz answers 503 with the reason when a table is missing or a
  # background load fails. /il/cook/data answers 503 until its tables load (up to a
  # couple of minutes) and for good if they fail, so wait for it, then ask again.
  health() {
    curl -sS --retry 15 --retry-connrefused --retry-delay 1 -o /tmp/healthz.out -w "%{http_code}" http://127.0.0.1:8080/healthz >/tmp/healthz.code || true
    echo "healthz $(cat /tmp/healthz.code)"
  }
  ok() { [ "$(cat /tmp/healthz.code)" = 200 ] || { cat /tmp/healthz.out; exit 1; }; }
  sleep 1; health
  # Any answer, even 503, means the site started and migrated app.db, so
  # the sender runs again even when the checks below stop the deploy.
  if [ "$(cat /tmp/healthz.code)" != 000 ]; then
    sudo systemctl enable -q assessgap-mail.timer
    sudo systemctl restart assessgap-mail.timer
  fi
  ok
  curl -fsS --retry 36 --retry-delay 5 -o /dev/null -w "data %{http_code}\n" http://127.0.0.1:8080/il/cook/data || true
  health; ok
  if sudo test -s /etc/assessgap/mail.env; then echo "mail: configured"; else echo "mail: NOT configured (no /etc/assessgap/mail.env); nothing is sent"; fi
  if sudo test -s /etc/assessgap/lake.env; then echo "lake: on (/etc/assessgap/lake.env)"; else echo "lake: off (no /etc/assessgap/lake.env)"; fi
  if sudo grep -Eq "^ASSESSGAP_LANGS=[a-z]" /etc/assessgap/langs.env 2>/dev/null; then echo "langs: on (/etc/assessgap/langs.env: $(sudo cat /etc/assessgap/langs.env | grep -v "^#" | tr -d "\n"))"; else echo "langs: off (no /etc/assessgap/langs.env)"; fi'
