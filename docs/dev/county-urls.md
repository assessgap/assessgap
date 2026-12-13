# Every county gets the same URLs; one search box

Design for the 2026-12-12 night run. The owner's direction: "we don't actually want this to be lake specific in the URL while cook is the 'default' we need every county to behave the same", and "If you come to our site you shouldn't have to first enter your county. You just want to give us your address."

Three PRs, stacked:

1. This doc.
2. **The move:** a county registry, every county page under `/il/<county>/…`, one-hop 301s from every old URL, canonicals, hreflang, sitemap, emails, logs and scripts on the new URLs.
3. **One search box:** `/search` and the home page's box search every enabled county that is public. Lake joins only with `-lake-public` (default off).

With `-lake-public` off, a visitor sees what they see today, at the new URLs.

## URL shape

`/<state>/<county>/<page>`, with the language outermost: `/es/il/cook/townships/worth`. The state is in the URL now so Harris County is `/tx/harris/…` later without a second move.

### County pages

| Today | New |
|---|---|
| `/check/<14 digits>` and `/checks`, `/packet`, `/file`, `/after`, `/details`, `/report.pdf` | `/il/cook/check/<14 digits>/…` |
| `/townships`, `/townships/<slug>`, `/townships/<slug>.ics`, `/townships/<slug>/<nbhd>` | `/il/cook/townships/…` |
| `/deadlines` | `/il/cook/deadlines` |
| `/data`, `/data/<file>.csv` | `/il/cook/data`, `/il/cook/data/<file>.csv` |
| `/guides`, `/guides/<slug>` | `/il/cook/guides/…` |
| `/lake` | `/il/lake` |
| `/lake/search`, `/lake/townships…`, `/lake/check/<10 digits>/…` | `/il/lake/search`, `/il/lake/townships…`, `/il/lake/check/<10 digits>/…` |

Page by page, why these are county pages:
- **Townships, neighborhoods, deadlines:** Cook's 38 townships, the Cook Assessor's and Board of Review's calendars. Lake has its own townships page already.
- **Guides:** every guide is about Cook's offices (the Board of Review's Complaint Form and rules, the Cook Assessor, the Chicago reassessment, Cook's Certificate of Error). None is Illinois-wide. An Illinois-wide guide later (PTAB, say) can live at `/il/guides/<slug>`.
- **`/data`:** Cook's Board of Review results only.
- **`/il/cook`:** Cook has no landing page of its own; the site's home is Cook's front door. `/il/cook` answers 302 (temporary, so a Cook landing page can take it later) to `/`. Lake's `/il/lake` stays its landing page.

### Site-wide pages, unprefixed

`/`, `/search`, `/how-it-works`, `/methodology`, `/about`, `/terms`, `/privacy`, `/notify`, `/confirm`, `/unsubscribe`, plus `/static/…`, `/robots.txt`, `/sitemap.xml`, the IndexNow key and `/healthz`.
- **How it works, methodology:** they describe the method, which is the same for every county. Their figures are Cook's backtest and say so. If a county later needs its own figures, its page is `/il/<county>/methodology`.
- **Search:** one box for every county (below).

### What doesn't change

- Page titles, H1s, descriptions and body text. A Cook page's title already says "Cook County"; nothing moves out of a title into the URL.
- The Spanish and Polish prefixes, and which files are the same in every language (`…/report.pdf`, `…/<slug>.ics`, `…/data/<file>.csv` keep no language prefix, but do get the county prefix).
- A 10-digit PIN under Cook (`/il/cook/check/<10 digits>`) is still "not a full Cook County PIN", with a link to the Lake home when Lake is on and has it (multi-county design, the shared search box).
- `noindex` on every check page, any county; Lake stays `noindex` and out of the sitemap until its public launch (a separate step in the Lake checklist, not `-lake-public`).

### State codes and language codes

`il` and `tx` aren't language codes we serve, and a language prefix is only taken off when that language is enabled. A future state whose code is also an enabled language (Delaware `de`, Pennsylvania `pa`, California `ca`) would make `/de/…` ambiguous; `i18n.Split` would then need to leave the prefix alone when the next segment is one of that state's counties. Not built now; noted for whoever adds such a state.

## Redirects

Every old URL answers **one** 301 to its new home, query kept: the moved prefix, a trailing slash and a dashed PIN are all fixed in the same hop (`canonical`, which already did the last two). So `/check/13-33-103-013-0000/file/?rec=no` goes straight to `/il/cook/check/13331030130000/file?rec=no`.

- Behind an enabled language prefix the same: `/es/townships/worth` → `/es/il/cook/townships/worth`. With languages off, `/es/…` is a 404 today and stays one.
- `/lake/…` redirects only while Lake is on. With Lake off it is the site's 404, as today, so nothing reveals Lake.
- Only GET and HEAD. The forms that post (`/notify`, `/confirm`, `/unsubscribe`) didn't move.
- Old links in sent emails (township pages), shared report links and PDFs keep working through the 301. The evidence report PDF prints no site URL.
- A test walks every URL in the pre-move sitemap (fixture database, with and without languages) plus a list of other old shapes (check steps, PDF, `.ics`, CSV, dashed PINs, trailing slashes, Lake, queries) and asserts one 301 to a 200. Another crawls every page and fails on any link to an old URL, so no page sends a visitor through a redirect.

301 is permanent: browsers cache it. Rolling back the code after the move would leave cached 301s pointing at URLs the old code 404s. The rollback plan is to roll forward instead (the PR says how).

## Canonicals, hreflang, sitemap, IndexNow

- Canonical and `og:url` are the new URL; hreflang alternates are built from it (`/il/cook/…`, `/es/il/cook/…`, x-default the English one).
- The sitemap lists only new URLs. Lake isn't in it.
- After the deploy the owner submits both lists to IndexNow: the new sitemap (so the engines crawl the new URLs) and the old URLs (so they see the 301s sooner). The exact commands are in the top PR.

## Code: a county registry, county-neutral routes

Following `docs/expansion-principles.md` (core plus per-county adapters, rule of three): no framework beyond what Cook and Lake need.

- `county.Profile` gains `State` ("il") and its `Prefix` becomes `/il/cook`, `/il/lake`; `Profile.Path(p)` builds a page's URL. Every link, redirect, canonical, email and test builds county URLs through it, never a literal.
- `web` keeps a registry of the counties it serves: each entry is the profile, its database and engine, and its flags: **enabled** (Cook always; Lake when `-lake` gives it a database) and **public** (Cook always; Lake only with `-lake-public` as well). The routes come from each county's adapter (`cookRoutes`, `lakeRoutes`), registered under its prefix; Cook isn't special in the router.
- Everything that matched paths by shape matches any county: the `noindex` on check pages, no htmx on check pages (the answers in the query), the request log's PIN masking (and Caddy's), the 404 frame, `ops/stats.py`.
- `i18n.Path` stays the one place that knows the language prefix; it learns that the county's `data/*.csv` files are language-neutral.

## One search box

`/search` (the home page's box, the header's box and their dropdown) searches every county that is enabled **and** public:
- **Cook only (today, and with `-lake-public` off):** exactly today's results and behaviour.
- **Cook and Lake (`-lake-public` on):** an address is looked up in both databases. A 14-digit PIN is Cook's; a 10-digit PIN is Lake's (and never a Cook parcel). Each row says its county after its city ("Barrington, Lake County"); Barrington and Palatine straddle the line, so the same street address can be a row in each county. One match in all counties together still goes straight to its check. Homes first across both lists, as #231 orders one county's.
- The rows keep #230/#231: arrow keys, `aria-activedescendant`, the row layout with unit and facts. The county is part of each option's accessible name, since it is the only thing telling two rows apart.
- Lake's landing page keeps its own box (`/il/lake/search`, Lake only) while Lake is hidden.
- The site-wide frame names "Cook County" only where the page is about Cook. With Lake public, the home page's title, description and footer disclaimer name both counties; with it off they read as today. New strings get Spanish and Polish entries.

`-lake-public` (`ASSESSGAP_LAKE_PUBLIC=1`) without `-lake` does nothing and logs a warning.

## Checks

- `scripts/check.sh` clean on every layer.
- `scripts/smoke.sh` on the new URLs, plus a handful of old URLs that must 301 to them; passing with Lake off and `SMOKE_LAKE=1`, languages off and `-langs es,pl`.
- With `-lake-public` off, 30 pages fetched from `main` at the old URLs and from the branch at the new ones are byte-identical once the URL change itself is undone.
- Goldens: only the email goldens contain site URLs; they change only in those URLs.
