#!/bin/bash
# Build the assessgap binary for the droplet and install it; systemd runs
# "assessgap serve", and a timer runs "assessgap mail send" hourly.
#   ops/deploy/deploy.sh
#
# Email needs /etc/assessgap/mail.env on the server (ops/deploy/mail.env.example).
# Without it the site still takes signups and sends nothing, and the timer
# stays off.
set -euo pipefail
cd "$(dirname "$0")/../.."
host=${DEPLOY_HOST:-assessgap-web}
out=$(mktemp -d)/assessgap
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$out" ./cmd/assessgap
scp -q "$out" ops/deploy/assessgap.service ops/deploy/assessgap-mail.service ops/deploy/assessgap-mail.timer \
  ops/deploy/Caddyfile "$host:/tmp/"
ssh "$host" 'set -euo pipefail
  # Check the new Caddyfile before anything restarts, so a bad one stops the
  # deploy with the old site still up.
  sudo -u caddy caddy validate --config /tmp/Caddyfile --adapter caddyfile >/dev/null
  sudo install -m 755 -o root -g root /tmp/assessgap /srv/assessgap/assessgap
  sudo install -m 644 /tmp/assessgap.service /etc/systemd/system/assessgap.service
  sudo install -m 644 /tmp/assessgap-mail.service /etc/systemd/system/assessgap-mail.service
  sudo install -m 644 /tmp/assessgap-mail.timer /etc/systemd/system/assessgap-mail.timer
  sudo install -m 644 /tmp/Caddyfile /etc/caddy/Caddyfile
  sudo install -d -o caddy -g caddy -m 755 /var/log/caddy
  sudo systemctl daemon-reload
  sudo systemctl enable -q assessgap
  # The website migrates app.db as it starts; the sender refuses an
  # unmigrated one, so the timer comes after the health check.
  sudo systemctl restart assessgap
  sudo -u caddy caddy validate --config /etc/caddy/Caddyfile >/dev/null
  sudo systemctl reload caddy
  sleep 1; curl -fsS --retry 15 --retry-connrefused --retry-delay 1 -o /dev/null -w "healthz %{http_code}\n" http://127.0.0.1:8080/healthz
  if sudo test -s /etc/assessgap/mail.env; then
    sudo systemctl enable -q --now assessgap-mail.timer
    echo "mail timer: on"
  else
    sudo systemctl disable -q --now assessgap-mail.timer 2>/dev/null || true
    echo "mail timer: off (no /etc/assessgap/mail.env)"
  fi'
