#!/bin/bash
# Read-only check of a running AssessGap site after a deploy: the key routes,
# their status codes and content types, the guided check end to end, and one
# public golden home's figures.
#
#   scripts/smoke.sh [base-url]        # default https://assessgap.com
#   scripts/smoke.sh http://127.0.0.1:8121
#
# About 50 sequential GETs (62 with SMOKE_LAKE=1, about 20 more with Spanish and
# Polish on), nothing else (no POSTs, no load). Exits 0 when
# every check passes, 1 otherwise, printing one line per check.
#
# Every county's pages are under /il/<county>/ (docs/dev/county-urls.md);
# a handful of pre-move URLs must answer one 301 to their new home. With
# SMOKE_OLD_URLS=1 it also walks every URL of production's pre-move sitemap
# (internal/web/testdata/premove-sitemap-prod.txt: 691 URLs, up to 2 GETs
# each):
# run that against https://assessgap.com once, after the deploy.
#
# Spanish and Polish (docs/dev/langs-launch-checklist.md): SMOKE_LANGS=1
# requires them on (/etc/assessgap/langs.env on the server), SMOKE_LANGS=0
# off. Unset, it checks whichever /es shows and says which, so a caller that
# doesn't know the switch checks what the site serves instead of failing.
#
# Guided check: for PIN 13331030130000 (public in testdata/golden) it walks
# the five steps by the links and the form each page gives, answering "the
# size on record is wrong" on step 2, and checks that the answer reaches the
# packet and the PDF. It then opens the details page from the packet (Back
# to your appeal) and with a hostile ?from=, and walks a condo and a home
# below the median to the end of their shorter paths.
#
# Figures: step 1 and the details page for PIN 13331030130000 must show the
# building AV per sq ft for the home and the median. Against a local server
# on the frozen fixture they must equal the golden exactly. Against any other
# site they are compared with the golden too, but a difference is a warning
# unless SMOKE_STRICT=1, because a live site's database is rebuilt from
# current county data and the golden is frozen. The same goes for which kind
# of result the condo and the below-median home get.
set -euo pipefail
cd "$(dirname "$0")/.."

base=${1:-https://assessgap.com}
base=${base%/}
pin=13331030130000
golden=testdata/golden/web/well-above-mailed.txt
condo=13331120411001 # testdata/golden/web/unsupported-condo.txt
below=13331020180000 # testdata/golden/web/below-none-lower.txt

strict=${SMOKE_STRICT:-0}
case "$base" in
  http://127.0.0.1:* | http://localhost:*) strict=1 ;;
esac

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failed=0
gets=0
retry="" # curl flags for a page that answers 503 while it loads

ok() { echo "ok    $*"; }
bad() { echo "FAIL  $*"; failed=1; }
warn() { echo "warn  $*"; }

# get PATH: fetch base+PATH without following redirects into $tmp/body and
# $tmp/headers; sets status, ctype and location.
get() {
  gets=$((gets + 1))
  : >"$tmp/headers"
  # shellcheck disable=SC2086 # $retry is curl flags, or empty
  status=$(curl -sS --compressed --max-time 30 -A 'assessgap-smoke' $retry \
    -o "$tmp/body" -D "$tmp/headers" -w '%{http_code}' "$base$1") || status=000
  ctype=$(header Content-Type)
  location=$(header Location)
}

# header NAME: the value of a response header from the last get.
header() {
  local want
  want=$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]')
  tr -d '\r' <"$tmp/headers" | while IFS= read -r line; do
    name=$(printf '%s' "${line%%:*}" | tr '[:upper:]' '[:lower:]')
    if [ "$name" = "$want" ]; then
      printf '%s\n' "${line#*: }"
    fi
  done | tail -1
}

# expect PATH STATUS CONTENT-TYPE-PREFIX: one route's status and type.
expect() {
  get "$1"
  if [ "$status" != "$2" ]; then
    bad "$1: status $status, want $2"
    return 1
  fi
  case "$ctype" in
    "$3"*) ok "$1: $status $ctype" ;;
    *) bad "$1: Content-Type \"$ctype\", want $3"; return 1 ;;
  esac
}

# has LABEL ERE: the last body matches the extended regex; FAIL otherwise.
has() {
  if grep -Eq -- "$2" "$tmp/body"; then
    return 0
  fi
  bad "$1: no match for /$2/"
  return 1
}

# href PREFIX: the first link or form action in the last body whose path
# starts with PREFIX (then ? or the closing quote), as a browser would use it
# (&amp; unescaped); empty if none.
href() {
  grep -Eo "(href|action)=\"$1(\?[^\"]*)?\"" "$tmp/body" | head -1 | sed -e 's/^[a-z]*="//' -e 's/"$//' -e 's/&amp;/\&/g' || true
}

# urldecode S: percent-decoding, enough for a path and query.
urldecode() {
  local s=${1//+/ }
  printf '%b' "${s//%/\\x}"
}

# step PATH N LABEL HEADING: the last get was a guided-check screen: 200 HTML,
# the progress line "Step N of M: LABEL", and an h1 starting with HEADING.
step() {
  if [ "$status" != 200 ]; then
    bad "$1: status $status, want 200"
    return 1
  fi
  case "$ctype" in
    text/html*) ;;
    *) bad "$1: Content-Type \"$ctype\", want text/html"; return 1 ;;
  esac
  has "$1" "Step $2 of [0-9]+<span[^>]*>: $3<" || return 1
  has "$1" "<h1[^>]*>$4" || return 1
  ok "$1: 200, Step $2: $3"
}

# figures PATH: the chart's label in the last body starts with the golden's
# two figures; a gap note may follow ("; the gap: …").
figures() {
  local label got want
  label=$(grep -o 'aria-label="Your home \$[0-9.,]*/sq ft; Median \$[0-9.,]*/sq ft[";]' "$tmp/body" | head -1 || true)
  if [ -z "$label" ]; then
    bad "$1: no \"Your home \$X/sq ft; Median \$Y/sq ft\" figures"
    return
  fi
  got=${label#aria-label=\"}
  got=${got%[\";]}
  want="$(sed -n 's/^ChartLabels.Subject = "\(.*\)"$/\1/p' "$golden"); $(sed -n 's/^ChartLabels.Median = "\(.*\)"$/\1/p' "$golden")"
  if [ "$got" = "$want" ]; then
    ok "$1: $got (matches $golden)"
  elif [ "$strict" = 1 ]; then
    bad "$1: \"$got\", golden \"$want\""
  else
    warn "$1: \"$got\", golden \"$want\" (county data may have changed since the fixture)"
  fi
}

# whole_pdf PATH: the last body is a whole PDF; sets pdf_bytes.
whole_pdf() {
  pdf_bytes=$(wc -c <"$tmp/body" | tr -d ' ')
  if [ "$(head -c 7 "$tmp/body")" = "%PDF-1." ] && tail -c 32 "$tmp/body" | grep -q '%%EOF'; then
    ok "$1: $pdf_bytes bytes, whole PDF"
  else
    bad "$1: not a whole PDF"
    return 1
  fi
}

# walk PIN KIND STEP1-HEADING: a home off the evidence path, from step 1 by
# each screen's onward link or form (no answers) to the last numbered step,
# which links to "Check another home". Only the structure must hold on any
# site; STEP1-HEADING (the kind of result the fixture gives) is checked like
# the figures: exact on the fixture, a warning elsewhere.
walk() {
  local p=/il/cook/check/$1 path n total next i
  path=$p
  for i in 1 2 3 4 5; do
    get "$path"
    if [ "$status" = 303 ]; then # a screen with nothing to ask sends you on
      case "$location" in
        "$p"/*) path=$location; get "$path" ;;
      esac
    fi
    if [ "$status" != 200 ]; then
      bad "$path ($2): status $status, want 200"
      return 1
    fi
    n=$(grep -Eo 'Step [0-9]+ of [0-9]+<span' "$tmp/body" | head -1 | sed -E 's/Step ([0-9]+) of ([0-9]+).*/\1 \2/' || true)
    if [ -z "$n" ] || [ "${n% *}" != "$i" ]; then
      bad "$path ($2): progress \"Step ${n% *} of ${n#* }\", want step $i"
      return 1
    fi
    total=${n#* }
    if [ "$i" = 1 ] && ! grep -Eq "<h1[^>]*>$3" "$tmp/body"; then
      if [ "$strict" = 1 ]; then
        bad "$path ($2): step 1 heading isn't \"$3\""
      else
        warn "$path ($2): step 1 heading isn't \"$3\" (county data may have changed since the fixture)"
      fi
    fi
    if [ "$i" = "$total" ]; then
      if grep -q 'href="/"[^>]*>Check another home' "$tmp/body"; then
        ok "$p ($2): $total steps to $path, ends with Check another home"
      else
        bad "$path ($2): last step has no Check another home link"
      fi
      return 0
    fi
    # Onward: from step 1 to the checks (or the packet when there's nothing
    # to ask), the checks' form to the packet, then File it and After (a live
    # home may have moved onto the five-step path).
    case "$path" in
      "$p") next=$(href "$p/checks"); [ -n "$next" ] || next=$(href "$p/packet") ;;
      "$p/checks"*) next=$(href "$p/packet") ;;
      "$p/file"*) next=$(href "$p/after") ;;
      *) next=$(href "$p/file") ;;
    esac
    if [ -z "$next" ]; then
      bad "$path ($2): step $i of $total links nowhere onward"
      return 1
    fi
    path=$next
  done
  bad "$p ($2): no last step after 5 screens"
}

# expect_redirect PATH STATUS LOCATION
expect_redirect() {
  get "$1"
  if [ "$status" = "$2" ] && [ "$location" = "$3" ]; then
    ok "$1: $status -> $location"
  else
    bad "$1: $status -> \"$location\", want $2 -> $3"
  fi
}

echo "smoke: $base"

if expect /healthz 200 text/plain; then
  [ "$(cat "$tmp/body")" = ok ] || bad "/healthz: body \"$(head -c 40 "$tmp/body")\", want ok"
fi

if expect / 200 text/html; then
  case "$(header Content-Security-Policy)" in
    "default-src 'self';"*) ok "/: same-origin Content-Security-Policy" ;;
    *) bad "/: Content-Security-Policy \"$(header Content-Security-Policy)\"" ;;
  esac
  if [ -n "$(header X-Robots-Tag)" ] && [ "$strict" != 1 ]; then
    bad "/: X-Robots-Tag \"$(header X-Robots-Tag)\" (serve without -dev=false?)"
  fi
  css=$(grep -o '/static/app\.css?v=[0-9a-f]*' "$tmp/body" | head -1 || true)
  if [ -z "$css" ]; then
    bad "/: links no versioned /static/app.css"
  elif expect "$css" 200 text/css; then
    case "$(header Cache-Control)" in
      *immutable*) ok "$css: cached as immutable" ;;
      *) bad "$css: Cache-Control \"$(header Cache-Control)\"" ;;
    esac
  fi
fi

expect /il/cook/townships 200 text/html || true
expect /il/cook/townships/jefferson 200 text/html || true
# A neighborhood page (71280 is in the fixture, and has well over the 50
# self-filed appeals a page needs on the full data too) and the guides.
expect /il/cook/townships/jefferson/71280 200 text/html || true
expect /il/cook/guides 200 text/html || true
expect /il/cook/guides/written-statement 200 text/html || true
# Every posted deadline, and one township's calendar file.
if expect /il/cook/deadlines 200 text/html; then
  has /il/cook/deadlines "<h1[^>]*>Cook County property tax appeal deadlines" && ok "/il/cook/deadlines: heading"
fi
if expect /il/cook/townships/jefferson.ics 200 text/calendar; then
  if [ "$(head -c 15 "$tmp/body")" = "BEGIN:VCALENDAR" ] && grep -q 'UID:20[0-9][0-9]-assessor-' "$tmp/body"; then
    ok "/il/cook/townships/jefferson.ics: a calendar with the Assessor's dates"
  else
    bad "/il/cook/townships/jefferson.ics: not a calendar with Assessor events"
  fi
fi
expect_redirect /il/cook/townships/ 301 /il/cook/townships
# Pre-move URLs (sent emails, shared reports, search engines): one 301 each,
# a dashed PIN and a trailing slash fixed in the same hop, query kept.
expect_redirect /townships/jefferson 301 /il/cook/townships/jefferson
expect_redirect "/check/13-33-103-013-0000/file/?rec=no" 301 "/il/cook/check/$pin/file?rec=no"
expect_redirect /check/$pin/report.pdf 301 /il/cook/check/$pin/report.pdf
expect_redirect /townships/jefferson.ics 301 /il/cook/townships/jefferson.ics
expect_redirect /guides/written-statement 301 /il/cook/guides/written-statement
expect_redirect /deadlines 301 /il/cook/deadlines
expect_redirect /data/board-of-review-townships.csv 301 /il/cook/data/board-of-review-townships.csv
expect_redirect /il/cook 302 /
langs=${SMOKE_LANGS:-}
if [ -z "$langs" ]; then
  get /es
  if [ "$status" = 200 ]; then langs=1; else langs=0; fi
  ok "languages: $([ "$langs" = 1 ] && echo on || echo off), as /es answers $status (set SMOKE_LANGS=1 or 0 to require one)"
fi
if [ "$langs" = 1 ]; then
  # Each home in its language, with the strip: the current language marked,
  # English linked, and the home page's line to the other languages.
  for l in es pl; do
    if expect /$l 200 text/html; then
      has /$l "<html lang=\"$l\"" && has /$l '<span aria-current="true"[^>]*>(Español|Polski)</span>' &&
        has /$l 'href="/" hreflang="en" lang="en" rel="alternate"' && has /$l 'This page is also in English' &&
        ok "/$l: in its language, with the language strip"
    fi
  done
  # A township page: its own canonical and every language's alternate.
  expect_redirect /es/townships/jefferson 301 /es/il/cook/townships/jefferson
  if expect /es/il/cook/townships/jefferson 200 text/html; then
    has /es/il/cook/townships/jefferson '<link rel="canonical" href="[^"]*/es/il/cook/townships/jefferson">' &&
      has /es/il/cook/townships/jefferson '<link rel="alternate" hreflang="pl" href="[^"]*/pl/il/cook/townships/jefferson">' &&
      has /es/il/cook/townships/jefferson '<link rel="alternate" hreflang="x-default" href="[^"]*/il/cook/townships/jefferson">' &&
      ok "/es/il/cook/townships/jefferson: canonical and alternates"
  fi
  # A check in Polish: in Polish, not indexed, its English link keeps the path.
  if expect "/pl/il/cook/check/$pin" 200 text/html; then
    [ "$(header X-Robots-Tag)" = noindex ] || bad "/pl/il/cook/check/$pin: X-Robots-Tag \"$(header X-Robots-Tag)\", want noindex"
    has "/pl/il/cook/check/$pin" '<html lang="pl"' && has "/pl/il/cook/check/$pin" "href=\"/il/cook/check/$pin\" hreflang=\"en\"" &&
      ok "/pl/il/cook/check/$pin: Polish, noindex, English one tap away"
  fi
  # The packet in Spanish: the PDF's link says the PDF is English.
  if expect "/es/il/cook/check/$pin/packet" 200 text/html; then
    has "/es/il/cook/check/$pin/packet" 'report\.pdf[^"]*" [^>]*hreflang="en"[^>]*type="application/pdf"' &&
      has "/es/il/cook/check/$pin/packet" 'PDF, en inglés' && ok "/es/il/cook/check/$pin/packet: the PDF link says English"
  fi
  # A 404 in Spanish: its language links lead to each home, never another 404.
  if expect /es/no-such-page 404 text/html; then
    has /es/no-such-page 'href="/" hreflang="en"' && has /es/no-such-page 'href="/pl" hreflang="pl"' &&
      ok "/es/no-such-page: language links to each home"
  fi
  get /sitemap.xml
  if grep -q "<loc>[^<]*/pl/il/cook/townships/jefferson</loc>" "$tmp/body" && grep -q 'xhtml:link rel="alternate" hreflang="es"' "$tmp/body"; then
    ok "/sitemap.xml: Spanish and Polish pages, with alternates"
  else
    bad "/sitemap.xml: no Polish township page or no alternates"
  fi
  get /robots.txt
  grep -q '^Disallow: /es/search$' "$tmp/body" && grep -q '^Disallow: /pl/search$' "$tmp/body" && ok "/robots.txt: translated search disallowed" ||
    bad "/robots.txt: no Disallow for /es/search or /pl/search"
else
  expect /es 404 text/html || true
  expect /pl/il/cook/townships 404 text/html || true
  get /sitemap.xml
  if grep -Eq '<loc>[^<]*//[^/<]*/(es|pl)(/|<)|xhtml:link' "$tmp/body"; then
    bad "/sitemap.xml: lists a translated page or alternates with the languages off"
  else
    ok "/sitemap.xml: English only"
  fi
fi
# /data and one of its CSVs. Their tables load a few seconds after the server
# starts (up to a couple of minutes on the 1-vCPU droplet), answering 503 until
# then, so curl retries those for up to 2 minutes.
retry="--retry 24 --retry-delay 5"
if expect /il/cook/data 200 text/html; then
  has /il/cook/data '"@type":"Dataset"' && has /il/cook/data "not a prediction for any one home" && ok "/il/cook/data: dataset and caveat"
fi
if expect /il/cook/data/board-of-review-townships.csv 200 text/csv; then
  if grep -q '^# .*not a prediction for any one home' "$tmp/body" && grep -q '^township,tax_year,filed_by,appeals,reduced,reduction_rate_pct$' "$tmp/body"; then
    ok "/il/cook/data/board-of-review-townships.csv: caveat and columns"
  else
    bad "/il/cook/data/board-of-review-townships.csv: no caveat or wrong columns"
  fi
fi
if expect /il/cook/data/board-of-review-class-groups.csv 200 text/csv; then
  if grep -q '^# .*not a prediction for any one home' "$tmp/body" && grep -q '^class_group,tax_year,filed_by,appeals,reduced,reduction_rate_pct$' "$tmp/body"; then
    ok "/il/cook/data/board-of-review-class-groups.csv: caveat and columns"
  else
    bad "/il/cook/data/board-of-review-class-groups.csv: no caveat or wrong columns"
  fi
fi
retry=""
# Background loading has ended once /il/cook/data answers, so a load that failed (or
# a missing table) shows on /healthz now: 503 with the reason.
get /healthz
if [ "$status" = 200 ] && [ "$(cat "$tmp/body")" = ok ]; then
  ok "/healthz after loading: ok"
else
  bad "/healthz after loading: $status $(head -c 300 "$tmp/body" | tr '\n' ';')"
fi
expect_redirect "/search?q=$pin" 303 "/il/cook/check/$pin"

if expect /robots.txt 200 text/plain; then
  grep -q '^Sitemap: ' "$tmp/body" || bad "/robots.txt: no Sitemap line (dev mode disallows everything)"
fi
# The IndexNow key file: exactly the key (assessgap indexnow submits with it).
if expect /71f79f7dcca64ed3958e614f1b2aea00.txt 200 text/plain; then
  [ "$(cat "$tmp/body")" = 71f79f7dcca64ed3958e614f1b2aea00 ] && ok "IndexNow key file: the key only" || bad "IndexNow key file: body isn't exactly the key"
fi
if expect /sitemap.xml 200 application/xml; then
  n=$(grep -o '<loc>' "$tmp/body" | wc -l | tr -d ' ')
  [ "$n" -gt 0 ] && ok "/sitemap.xml: $n URLs" || bad "/sitemap.xml: no <loc> entries"
fi

# The guided check for the golden home, by the links each screen gives.
p=/il/cook/check/$pin
checks= packet= file= after= pdf= details= flowjs=
get "$p"
[ "$status" != 200 ] || figures "$p"
if step "$p" 1 "Where you stand" ""; then
  checks=$(href "$p/checks")
  if grep -Eq "href=\"$p/checks\"[^>]*>(Next: a few quick checks|See what you can still do)" "$tmp/body"; then
    ok "$p: main button to $checks"
  else
    bad "$p: no main button to $p/checks"
  fi
  d=$(href "$p/details")
  case "$d" in
    "$p/details?from=%2Fil%2Fcook%2Fcheck%2F$pin") ok "$p: details link $d" ;;
    *) bad "$p: details link \"$d\", want $p/details?from=%2Fil%2Fcook%2Fcheck%2F$pin" ;;
  esac
  flowjs=$(grep -Eo 'src="/static/flow\.js[^"]*"' "$tmp/body" | head -1 | sed -e 's/^src="//' -e 's/"$//' || true)
  [ -n "$flowjs" ] || bad "$p: no /static/flow.js script"
fi

if [ -n "$checks" ]; then
  get "$checks"
  if step "$checks" 2 "Quick checks" "A few quick checks"; then
    action=$(href "$p/packet")
    if [ "$action" = "$p/packet" ] && has "$checks" 'name="rec" value="no"' && has "$checks" 'name="wrong" value="sqft"'; then
      packet="$action?rec=no&wrong=sqft" # what the browser submits for No, Size
      ok "$checks: form to $action asks rec, wrong=sqft"
    else
      bad "$checks: no GET form to $p/packet with rec and wrong=sqft (action \"$action\")"
    fi
  fi
fi

if [ -n "$packet" ]; then
  get "$packet"
  if step "$packet" 3 "Your evidence" "Your evidence"; then
    has "$packet" "Ask the Assessor to fix the size on record" && ok "$packet: has the record item for the size"
    pdf=$(href "$p/report.pdf")
    file=$(href "$p/file")
    details=$(href "$p/details")
    [ "$pdf" = "$p/report.pdf?rec=no&wrong=sqft" ] || { bad "$packet: PDF link \"$pdf\", want the answers"; pdf=; }
    case "$file" in
      "$p/file?rec=no&wrong=sqft") ok "$packet: next $file" ;;
      *) bad "$packet: next \"$file\", want $p/file with the answers"; file= ;;
    esac
  fi
fi

if [ -n "$file" ]; then
  get "$file"
  if step "$file" 4 "File it" "File at the Board of Review"; then
    after=$(href "$p/after")
    case "$after" in
      "$p/after?rec=no&wrong=sqft") ok "$file: next $after" ;;
      *) bad "$file: next \"$after\", want $p/after with the answers"; after= ;;
    esac
  fi
fi

if [ -n "$after" ]; then
  get "$after"
  if step "$after" 5 "After you file" "After you file"; then
    if grep -q 'href="/"[^>]*>Check another home' "$tmp/body"; then
      ok "$after: last step, Check another home"
    else
      bad "$after: no Check another home link"
    fi
  fi
fi

# The PDF: without answers, then with them (one more sentence, so bigger).
plain_bytes=0
if expect "$p/report.pdf" 200 application/pdf && whole_pdf "$p/report.pdf"; then
  plain_bytes=$pdf_bytes
fi
if [ -n "$pdf" ] && expect "$pdf" 200 application/pdf && whole_pdf "$pdf"; then
  if [ "$pdf_bytes" -gt "$plain_bytes" ]; then
    ok "$pdf: larger than without answers ($pdf_bytes > $plain_bytes bytes)"
  else
    bad "$pdf: $pdf_bytes bytes, not larger than without answers ($plain_bytes)"
  fi
fi

# The full report, opened from the packet: Back to your steps goes to the
# from path. A hostile from falls back to step 1.
if [ -n "$details" ]; then
  from=$(urldecode "${details#*from=}")
  get "$details"
  if [ "$status" = 200 ]; then
    figures "$p/details"
    back=$(grep -Eo '<p data-flow-back[^>]*><a href="[^"]*"[^>]*>.{0,60}Back to your steps' "$tmp/body" | head -1 |
      sed -e 's/.*<a href="//' -e 's/".*//' -e 's/&amp;/\&/g' || true)
    if [ "$back" = "$from" ]; then
      ok "$details: Back to your steps -> $back"
    else
      bad "$details: Back to your steps \"$back\", want $from"
    fi
  else
    bad "$details: status $status, want 200"
  fi
else
  bad "$p: no details link to follow from the packet"
fi
hostile="$p/details?from=%2F%2Fevil.example"
get "$hostile"
if [ "$status" != 200 ]; then
  bad "$hostile: status $status, want 200"
# Anything but the query itself, which a language link keeps (it leads to
# the same page in that language, which checks from= again).
elif sed 's/from=%2F%2Fevil\.example//g' "$tmp/body" | grep -q 'evil\.example'; then
  bad "$hostile: the page links to evil.example"
elif grep -q 'Back to your steps' "$tmp/body"; then
  bad "$hostile: shows Back to your steps"
elif grep -Eq "href=\"$p\"[^>]*>Go to the steps" "$tmp/body"; then
  ok "$hostile: falls back to $p"
else
  bad "$hostile: no Go to the steps link to $p"
fi

# The script that opens the details panel and copies PINs.
if [ -n "$flowjs" ] && get "$flowjs" && [ "$status" = 200 ]; then
  case "$ctype" in
    text/javascript* | application/javascript*) ok "$flowjs: 200 $ctype" ;;
    *) bad "$flowjs: Content-Type \"$ctype\", want JavaScript" ;;
  esac
elif [ -n "$flowjs" ]; then
  bad "$flowjs: status $status, want 200"
fi

# Homes off the evidence path: a condo and a home below the median.
walk "$condo" condo "We can&#39;t check condos yet" || true
walk "$below" "below median" "Your home is assessed [0-9]+% lower" || true

expect /no-such-page 404 text/html || true

# Lake County (docs/design/multi-county.md) is built hidden. With SMOKE_LAKE=1,
# against a server started with -lake on the Lake fixture, its pages must
# work and stay noindex and unlinked; otherwise /il/lake (and the old /lake)
# must be the site's 404. With SMOKE_LAKE_PUBLIC=1 as well (a server started
# with -lake-public), the site-wide search must find Lake's homes.
lakepin=0207401105 # testdata/golden/lake/check/lake-above.txt
# soft PATH ERE WHAT: a Lake golden home's live figures, like Cook's: a
# failure against the frozen fixture (strict), a warning against a live site,
# whose data is rebuilt from current county records.
soft() {
  if grep -Eq -- "$2" "$tmp/body"; then
    ok "$1: $3"
  elif [ "$strict" = 1 ]; then
    bad "$1: no match for /$2/"
  else
    warn "$1: no match for /$2/ (live data differs from the fixture)"
  fi
}
# 10 digits are never a Cook parcel (a Lake owner's PIN would land on a
# stranger's Cook home ending in 0000): Cook's search answers, no redirect.
short=${pin:0:10}
if expect "/search?q=$short" 200 text/html; then
  if grep -q "href=\"/il/cook/check/$pin\"" "$tmp/body"; then
    bad "/search?q=$short: links the Cook home $pin"
  else
    ok "/search?q=$short: no Cook home for 10 digits"
  fi
fi
if [ "${SMOKE_LAKE:-0}" = 1 ]; then
  if expect /il/lake 200 text/html; then
    case "$(header X-Robots-Tag)" in
      *noindex*) ok "/il/lake: noindex" ;;
      *) bad "/il/lake: X-Robots-Tag \"$(header X-Robots-Tag)\", want noindex" ;;
    esac
    # Lake's frame (its brand, menu and footer) and its PIN search.
    if grep -q "Cook County Assessor" "$tmp/body"; then
      bad "/il/lake: shows Cook's frame"
    else
      has /il/lake 'href="/il/lake" class=' && has /il/lake 'href="/il/lake/townships"' &&
        has /il/lake "affiliated with Lake County, its Board of Review" && has /il/lake 'action="/il/lake/search"' &&
        ok "/il/lake: Lake's frame and PIN search"
    fi
  fi
  # PIN routing: a Lake PIN on the search and Cook's check points to Lake; a
  # dashed one on Lake's search goes to its check; a Cook PIN there, to Cook.
  if [ "${SMOKE_LAKE_PUBLIC:-0}" = 1 ]; then
    # Lake public (-lake-public): the site-wide search opens a Lake home,
    # and names each row's county.
    expect_redirect "/search?q=$lakepin" 303 "/il/lake/check/$lakepin"
    expect "/search?q=599" 200 text/html && soft "/search?q=599" "Antioch, Lake County" "a Lake row names its county"
    expect / 200 text/html && has / "Cook and Lake counties" && ok "/: names both counties"
  else
    expect "/search?q=$lakepin" 200 text/html && has "/search?q=$lakepin" "That looks like a Lake County PIN" &&
      has "/search?q=$lakepin" "href=\"/il/lake/check/$lakepin\"" && ok "/search?q=$lakepin: offers the Lake check"
  fi
  expect "/il/cook/check/$lakepin" 404 text/html && has "/il/cook/check/$lakepin" "href=\"/il/lake/check/$lakepin\"" && ok "/il/cook/check/$lakepin: points to Lake"
  expect_redirect "/il/lake/search?q=${lakepin:0:2}-${lakepin:2:2}-${lakepin:4:3}-${lakepin:7:3}" 303 "/il/lake/check/$lakepin"
  expect "/il/lake/search?q=$pin" 200 text/html && has "/il/lake/search?q=$pin" "href=\"/il/cook/check/$pin\"" && ok "/il/lake/search?q=$pin: a Cook PIN goes to Cook"
  expect "/il/lake/check/$pin" 404 text/html && has "/il/lake/check/$pin" "href=\"/il/cook/check/$pin\"" && ok "/il/lake/check/$pin: Lake's 404 points to Cook"
  expect /il/lake/nope 404 text/html && has /il/lake/nope 'href="/il/lake" class=' && ok "/il/lake/nope: Lake's 404"
  expect /il/lake/townships/antioch 200 text/html && has /il/lake/townships/antioch "hasn&#39;t posted Antioch Township" && ok "/il/lake/townships/antioch: dates not posted"
  expect_redirect "/il/lake/search?q=$lakepin" 303 "/il/lake/check/$lakepin"
  # Lake's pre-move URLs, while Lake is on.
  expect_redirect /lake/townships/antioch 301 /il/lake/townships/antioch
  expect_redirect "/lake/check/${lakepin:0:2}-${lakepin:2:2}-${lakepin:4:3}-${lakepin:7:3}/file" 301 "/il/lake/check/$lakepin/file"
  lp=/il/lake/check/$lakepin
  get "$lp"
  if step "$lp" 1 "Where you stand" "Your home is assessed"; then
    soft "$lp" "sold for \\\$350,000 on January 17, 2025" "the recent qualified sale"
    lfile=$(href "$lp/file")
    if [ "$lfile" = "$lp/file" ]; then
      get "$lfile"
      step "$lfile" 2 "How to appeal" "Appeal at the Lake County Board of Review" &&
        has "$lfile" "Smartfile" && soft "$lfile" "02-07-401-" "Smartfile and the homes to enter"
    else
      bad "$lp: no link to $lp/file (got \"$lfile\")"
    fi
  fi
  expect "$lp/report.pdf" 200 application/pdf && whole_pdf "$lp/report.pdf"
  get /sitemap.xml
  if grep -Eq "<loc>[^<]*//[^/<]*(/es|/pl)?/(il/)?lake" "$tmp/body"; then
    bad "/sitemap.xml: lists a Lake page"
  else
    ok "/sitemap.xml: no Lake page"
  fi
else
  expect /il/lake 404 text/html || true
  expect /lake 404 text/html || true
fi

# Email links with a token that isn't ours: a 400 with each link's own
# friendly page (#193), never a change, and no caching or Referer for a token.
for p in /confirm /unsubscribe; do
  case $p in
    /confirm) words="This link doesn" ;;
    *) words="This unsubscribe link doesn" ;;
  esac
  if expect "$p?t=not-a-token" 400 text/html; then
    has "$p" "$words" &&
      [ "$(header Cache-Control)" = no-store ] && [ "$(header Referrer-Policy)" = no-referrer ] &&
      ok "$p?t=not-a-token: friendly page, no-store, no-referrer" ||
      bad "$p?t=not-a-token: headers Cache-Control \"$(header Cache-Control)\", Referrer-Policy \"$(header Referrer-Policy)\""
  fi
done

# Every URL production's sitemap listed before the move: a page that
# moved answers one 301 to a 200; one that didn't, a 200.
if [ "${SMOKE_OLD_URLS:-0}" = 1 ]; then
  n=0 walked=0
  while IFS= read -r old; do
    case "$old" in "" | "#"*) continue ;; esac
    n=$((n + 1))
    get "$old"
    case "$status" in
      200) continue ;;
      301) ;;
      *) bad "$old: status $status, want 301 or 200"; walked=1; continue ;;
    esac
    to=$location
    get "$to"
    [ "$status" = 200 ] || { bad "$old -> $to: status $status, want 200 (one hop)"; walked=1; }
  done <internal/web/testdata/premove-sitemap-prod.txt
  [ "$walked" = 1 ] || ok "pre-move sitemap: all $n URLs answer"
fi

if [ "$failed" -ne 0 ]; then
  echo "smoke: FAILED ($gets GETs)"
  exit 1
fi
echo "smoke: ok ($gets GETs)"
