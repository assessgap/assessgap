# AssessGap brand: the measuring A

Status: **implemented, orange.** The owner picked orange on 2026-11-28; the blue assets were removed. This folder records what was explored, what was picked, the exact specs, the assets and the mocks. The site's tokens live in `internal/web/styles/input.css`, the mark and wordmark in `internal/web/views/nav.templ` (`brandMark`, `wordmark`), and the preview image is drawn by `tools/ogimage`.

The working canvas, with every artboard, is at https://claude.ai/artifact/3iLHC9jENjzFWHmMWUpZCb (private to the owner). Everything needed to implement is copied here.

## How we got here

The current mark is an emerald rounded square with "AG" set in the system font (`internal/web/static/favicon.svg`, `internal/web/views/nav.templ:9`). It says nothing about the product.

Four directions were explored ([concepts-overview.png](mocks/concepts-overview.png)), deliberately avoiding the category clichés (gavels, houses with down arrows, dollar signs) and anything civic-looking such as the Chicago star, because the site is independent of the county:

| | Idea | Result |
|---|---|---|
| A · Outlier | A bar chart with one bar sticking out in orange, lowercase "assess**gap**" | Liked the emphasis on "gap" |
| B · Plat | A 3×3 block of parcels with one lot pushed out | Dropped |
| C · Measure | An "A" whose crossbar is a dimension line (a measurement) | **Picked as the mark** |
| D · Roofline | A roof split by a gap | Dropped |

Full-site mocks were made for A and C, then the two were **blended**: C's measuring-A mark, plus A's habit of highlighting the gap.

## The system

![Logo system](mocks/blend-logo-system.png)

**The mark.** A stroked "A" (graphite legs) whose crossbar is a dimension line with end ticks, drawn in the gap color. It reads as "A" and as "measured distance".

- 64×64 viewBox. Legs: `M10 56 L32 8 L54 56`, stroke 7, round join. Crossbar: `M26 40 H38 M26 35 V45 M38 35 V45`, stroke 3, round caps.
- At 16 px the ticks disappear: the crossbar becomes `M24 40 H40` at stroke 6 and the legs go to stroke 8 (see `assets/*/favicon.svg`).
- On dark: white legs, light gap color on the crossbar.

**The wordmark.** "Assess" + "Gap", Space Grotesk 600, letter-spacing −0.03em. "Gap" takes the gap color. At large sizes (hero, footer, OG image) "Gap" also gets a **measuring bracket**: a 3 px line under the word with 13 px end ticks. In the header (≈20 px) skip the bracket.

**One rule for color: the gap color means "the gap" and nothing else.** It goes on:
- "Gap" in the wordmark and the mark's crossbar
- the emphasized headline word ("higher" on the home page, "18% higher" on the report), with the bracket under it on the home hero
- the bracket and label on the report's dot chart
- the "The gap" tile in the numbers row (tinted background)
- the gap column in the comparison table (+25%, +22%, …)
- step 03's progress ticks on the home page

Everything else is graphite: buttons, links, the township panel, the filing-window banner, the footer. Don't use the gap color for buttons or links, or it stops meaning anything.

**Type.** Space Grotesk (600/700) for the wordmark, headlines and big numbers; Inter for body text, as now.

**Texture.** A faint blueprint grid behind the home hero (1 px lines, 32 px cells, ~4% graphite).

## Colors

| Token | Blue option | Orange option | Use |
|---|---|---|---|
| `ink` | `#121417` | `#121417` | Text, legs of the A, buttons, dark panels |
| `gap` (mark) | `#2F5BFF` | `#F2611D` | Crossbar of the mark |
| `gap` (large) | `#2F5BFF` | `#E2561A` | Wordmark "Gap", headline emphasis, brackets, chart (≥ 24 px or graphics) |
| `gap-text` | `#2F5BFF` | `#C2410C` | Small text in the gap color: chart label, table column, tile label (meets 4.5:1 on white) |
| `gap-on-dark` | `#7B9BFF` | `#FF7A3D` | Crossbar and "Gap" on `ink` |
| `gap-tint` | `#EEF2FF` | `#FFF1EA` | Gap tile background (orange tile label uses `#9A3412`) |

### Blue or orange (the open decision)

![Blue vs. orange](mocks/gap-color-compare.png)

- **Blue** is calm and factual ("here's the measurement") and needs one shade everywhere. But blue is also the web's default link/button color, so the gap reads less like a finding.
- **Orange** is warmer and lands harder next to graphite, and it stands out among civic and fintech brands, most of which are blue. It needs the two shades above (bright for large, dark for small text). Risk: it can read as alarm.

**Decision: orange** (owner, 2026-11-28). The blue column is kept above for the record.

## Mocks

Sample numbers only ("1234 N Example Ave", made-up values). The home page stats show `[XX%]`, `[NNNk]` and `[YEARS]` because the real ones come from `Site.WinRate()`, `AppealsShort()` and `Years()`.

| Page | Blue | Orange |
|---|---|---|
| Home | [blend-blue-home.png](mocks/blend-blue-home.png) | [blend-orange-home.png](mocks/blend-orange-home.png) |
| Report | [blend-blue-report.png](mocks/blend-blue-report.png) | [blend-orange-report.png](mocks/blend-orange-report.png) |

The mocks reuse the real copy and structure from `home.templ` and `report.templ`; they restyle, they don't rewrite. Where a mock and the templates disagree on **copy or data**, the templates win.

## Implementation checklist

1. **Assets.** Replace `internal/web/static/favicon.svg` with `assets/<color>/favicon.svg`. Regenerate `internal/web/static/og.png` (1200×630) as the wordmark with the bracket on white or `ink`.
2. **Header and footer.** Replace the "AG" span in `internal/web/views/nav.templ` with the inline mark (`assets/<color>/mark.svg`, ~28 px, `aria-hidden`) and the "Assess**Gap**" wordmark. Footer uses `mark-on-dark.svg`.
3. **Tokens.** Add `ink`, `gap`, `gap-text`, `gap-on-dark` and `gap-tint` as theme colors in `internal/web/styles/input.css` and swap the `emerald-*` uses in the views (`nav`, `layout`, `home`, `pages`, `notify`, `townships`, `report`) to `ink` (actions, focus rings) or `gap` (gap moments only). Then run `scripts/tailwind.sh` and `go generate ./internal/web/...`, and commit the generated `app.css` and `*_templ.go`.
4. **Fonts: self-host Space Grotesk.** The mocks load it from Google Fonts for convenience; the site must not (privacy rule: the CSP is `'self'` only, with no third-party fonts). Add the woff2 files (SIL OFL) under `internal/web/static/fonts/` with an `@font-face` in `input.css`, 600 and 700 weights only, `font-display: swap`. Inter is named in the font stack but not loaded today; keep it that way.
5. **Home** (`home.templ`): hero headline with the bracketed "higher", the grid texture, and the hero mini chart (median vs. "Your home" with the gap bracket) which is illustrative: keep it labeled "Sample neighborhood" as in the mock, with no figures that could read as a real home's. Graphite township panel. Step 03 ticks in the gap color.
6. **Report** (`report.templ`): keep the existing badge text and logic (`badge()` in `internal/web/report.go`). The mocks show the count ("24 of 30 similar homes…"), **not** a verdict label. Restyle the dot chart (graphite dots, the subject as a ringed ink dot, gap bracket from median to subject with "+N% · $X per sq ft"), the numbers row with a tinted gap tile, and the gap column in the comps table. The rose and emerald chart colors become `ink`/gray plus `gap`.
7. **Check.** `scripts/check.sh`, then run the site and compare home, report, townships and a "too few similar homes" report against the mocks at desktop and phone width. Chart placement isn't covered by goldens (see AGENTS.md), so check it by eye. Goldens should not change; if they do, something other than styling moved.

### Guardrails from AGENTS.md that apply here

- **No verdict labels.** An early mock had a "Strong case" badge; it was removed. `internal/golden/compliance_test.go` bans it.
- **Privacy.** No third-party fonts, scripts or images. Everything is served from `/static`.
- **Accessibility.** Small text in the gap color uses `gap-text`; the brackets are decorative (`aria-hidden`), and the meaning is always in the text too.

## As implemented (differences from the mocks)

- **The gap color appears only when a home is assessed above similar homes by more than "in line".** A home below the median, in line with it, or with too few similar homes gets no orange headline word and no bracket on its chart. The mocks only show the above case; orange on "30% below" would mark the wrong thing.
- **The report's numbers row** keeps the current three cards (assessed value, value at the median rate, difference); the "Difference" card is the tinted gap tile. The mock's four-tile row and the gap column in the comparison table would add new figures, so they're left for a separate change.
- **The filing-window banner** is ink while a township is open or upcoming, and light gray once it has closed.
- **Fonts:** Space Grotesk 600/700, Latin subset, self-hosted (`internal/web/static/fonts/`, about 26 KB together, cached for a year). Every use goes through the `font-display` utility, so switching to a system font is a one-line change to `--font-display` in `input.css`.
- **The favicon URL carries a content hash** (`/static/favicon.svg?v=…`), because everything under `/static` is cached for a year.
