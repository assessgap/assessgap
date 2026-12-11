#!/bin/bash
# Flags the inflated words and stock phrases from docs/writing.md in what people read:
# templates, the website's English catalog and the report's Go strings. Prints file:line matches; exits 1 if any.
#   scripts/copycheck.sh
cd "$(dirname "$0")/.."
words='crucial|pivotal|robust|comprehensive|seamless(ly)?|empower|leverage|foster|underscore|showcase|delve|streamline|navigate the|valuable|vital|enhance|serves as|stands as|acts as|boasts|it.s important to note|keep in mind|please note|in summary|simply|easily|so you can decide|not just|rather than|—'
files=$(ls internal/web/views/*.templ; ls internal/i18n/en_*.go internal/comps/*.go internal/packet/*.go internal/web/*.go internal/cli/*.go internal/bor/*.go internal/mail/*.go | grep -v -E '_test|_templ|packet/pdf.go')
# Match only the part of each line before a // comment.
out=$(for f in $files; do awk -v f="$f" '{ l=$0; sub(/\/\/.*/, "", l); print f ":" NR ":" l }' "$f"; done | grep -i -E ":[0-9]+:.*($words)")
[ -z "$out" ] && exit 0
echo "$out"
echo "copycheck: $(echo "$out" | wc -l | tr -d ' ') line(s) use patterns docs/writing.md asks to cut" >&2
exit 1
