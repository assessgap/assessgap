# Contributing

Thanks for helping. A few ground rules keep this useful and safe for homeowners:

- **No market-value language.** We compare assessed values only. Don't add text that states what a property is worth or calls anything an appraisal (Illinois licenses appraisers).
- **Facts, not legal advice.** Describe data and published procedures. Don't tell users what to argue or whether to appeal.
- **Cite official sources** for anything about Board of Review or Assessor procedures, and note the date you checked.
- **Numbers must be right.** Every figure a homeowner sees comes from county data through tested code, and any change to one is reviewed as a diff.
- Keep it simple: standard library first, small packages, table-driven tests. [AGENTS.md](AGENTS.md) has the conventions (it's written for AI coding agents, but applies to everyone), and [docs/architecture.md](docs/architecture.md) the package map, the dependency rules and how to add common things.

Bigger changes: open an issue first so we can agree on the approach.

**License of contributions.** By opening a pull request, you agree that your contribution is licensed under the project's license, the [AGPL-3.0](LICENSE). There's no separate agreement to sign.

## The flow

1. **Branch** from `main`.
2. **Change, and test where it matters.** Read [docs/testing.md](docs/testing.md) first: tests are for costly regressions (the comparison math, dates, parsing, security behaviour, the build), every test must fail without its change, and report-level behaviour belongs in the goldens. Iterate with `go test ./core/<package>` or `go test ./internal/<package>`.
3. **Run `scripts/check.sh`** before pushing. It runs gofmt, `go vet`, golangci-lint, the tests (including the goldens, on a committed fixture of real county data, so nothing skips), a check that generated templ and CSS output is up to date, and the build. It prints only failures. CI runs the same script.
4. **If a golden fails**, your change moved something a homeowner sees. If that's intended, run `go test ./internal/golden ./internal/web -run Golden -update` and read `git diff testdata/golden`. If it isn't, you found a bug.
5. **Open a pull request using the template.** "Numbers impact" (either "None, goldens unchanged" or each changed golden and why it's right) and "Risk and rollback" are required; a check fails the PR until they're filled in. A bot adds a table of test vs production lines changed.
6. **Review.** Reviewers read the `testdata/golden/` diff as the record of what changed for homeowners, and every number in it needs an explanation in the description.

## Components

Every page is built from the shared components in `internal/web/views/ui.templ`, with their class sets in `ui.go` and the tokens (widths, radii, the popover shadow, the focus ring) in `internal/web/styles/input.css`. Pages add only spacing, layout and text color. `TestNoRawStyles` (`views/ui_test.go`) fails when a template outside `ui.templ`/`ui.go` writes its own width (`max-w-*`), corner radius, shadow, ring, outline or focus style or link underline, or a bare `<button>`, `<details>`, `<summary>` or `<h1>`. If a page needs a look the components don't have, add or extend a component; `allowedRaw` in the test is for real exceptions only (the charts' legends and the phone menu), each with a reason.

### Widths: blocks fill the frame, text is measured

There are two widths, and nothing else (`TestWidthTokens`):

- **The page frame** (`max-w-page`, the header's width). Blocks fill it, so their left and right edges line up with the logo and the header's last nav item on every page at every desktop width: cards, card grids, the search box and its results, tables, charts, section headings and rules, the guided check's step content, the A–Z township grid and the township status lists. Never wrap a page, or a block, in a narrower width.
- **The measure** (`max-w-measure`, 34 em: about 74 characters at any text size). Only running text keeps it: body paragraphs and lists of sentences, left-aligned in their block. Where text sits in a full-width block, the block is full width and the text inside it is measured. `Card` (`Plain`, `Dark`, `Muted`) measures its paragraphs, `PageHeader` its intro, `Prose` its paragraphs and lists, `FieldHint` a field's help line, and `Measure` anything else (a list of sentences, text in a `Flush` row). Titles (h1) run the frame's width, balanced, and start at the same x and height on every page (`PageHeader`).
- **Columns.** On a desktop a page that would otherwise be one long column of short items uses `Columns`, the one grid: `Halves` (two equal columns: a guided-check screen) or `Sidehead` (a section's heading in a third, its body in two thirds, which is about the measure: long-text pages, the township pages' sections). Both switch at `lg` with the same gap, everywhere, and so do a page's rows of cards (the home page's facts and steps). A `Sidehead`'s heading stays in view beside a long body. Don't write a page's own `grid-cols-*` for its layout; a grid of small items inside a block (the A–Z list, a card's facts) is fine.

`TestMeasureHoldsText` fails when a `Measure` holds a block (a card, the search, a table, a form, a heading) or a whole page, or when a template uses the measure's class by name.

| Component | Use it for |
|---|---|
| `Page` | Every page's frame below the header: the header's width (`max-w-page`), so content lines up with the logo and the last nav item, and the same space above and below. Blocks inside fill it. The home page's full-bleed sections use `pageX` for the same width. |
| `Measure` | Running text inside a full-width block: the measure (`max-w-measure`), left-aligned. Text only, never a block or a page. |
| `Columns` | The one desktop grid, from `lg` up: `Halves` or `Sidehead` (see above). |
| `PageHeader`, `Breadcrumbs` | The top of a page: breadcrumbs, then the title. Breadcrumbs are on pages inside a section (the townships and the details page) only; the guided check has its step bar instead. From `sm` up the crumb row is kept even when empty, so every title starts at the same height. |
| `Heading` | Every heading: an outline level (1–3) and a visual rank: `Title` (a page's h1), `Display` (the home headline only), `Lead` (the details page's result), `Section`, `CardHead`/`CardHeadDark` (a card or a list of cards) and `Minor` (inside a card). |
| `TextLink` | A link inside a sentence: underlined, at the text's weight. |
| `ActionLink` | A link on its own ("How to file →"): medium weight, 44 px target, an optional `→` or `↗` drawn after the text. `ActionLinkInherit` takes the card's text color. |
| `BackLink`, `BackButton` | "‹" and a label naming where it goes. One glyph for back everywhere. |
| `Button`, `LinkButton` | Actions: `Primary` (ink, the one main action), `Secondary` (white with a border) and `OnDark` (on an ink card); `Regular` (44 px) or `Large` (56 px, the guided check's step actions). One corner radius for all of them. |
| `Card` | A block on its own surface: `Plain` (white, padded), `Flush` (white, for lists whose rows run to the edge; rows get an inset focus ring), `Dark` (ink: at most one per page, for the next action or a signup), `Muted` (stone, for something past), `Tile`/`TileMuted` (a small box inside a card or text). |
| `NotifyCard` | The email signup, the same everywhere (in `pages.templ`). |
| `Fold` | Every `<details>`, with one marker (a chevron that turns when open): `FoldTile` inside a card, `FoldRow` for a list of questions, `FoldInline` in a line of text, `FoldCard` for a whole card. |
| `Badge` | A short label beside a value ("Please verify"). Ink for attention, never the gap colors. |
| `Choice`, `CheckOption`, `Input`, `SearchField`, `FieldHint` | Form controls, and the help line under one. |
| `StepNav`, `StepBody`, `StepActions`, `StepMain`, `StepSubmit` | The guided check: the progress bar, content a fixed distance under it (two equal columns on a desktop are `Columns` `Halves`), and one action row (Back at the left, the main action at least 20 rem wide at the right) in the same place on every step. |
| `Sheet`, `Popover`, `Notice`, `Prose`, `ProseSection`, `OnThisPage`, `CodeBlock`, `ListDot`, `StepNumber`, `SkipLink` | The details panel, the search suggestions, a signup's result, long-text pages and their parts. |

The focus ring is one base `:focus-visible` rule (ink, 2 px, outside the element). A list inside a clipped card draws it inside (`focus-inset`, which `Flush` cards and `FoldCard` set), and an ink surface draws it in white (`surface-dark`, which `Dark` cards and the footer set). Don't add `focus:` or `focus-visible:` classes to pages.

## Visual proof

Any pull request that changes what users see (pages, the evidence report PDF, CLI output) includes before and after screenshots, desktop and mobile, under "Visual proof":

1. Serve `main` and your branch, each from its own worktree, on `127.0.0.1` against the same county database (the fixture is enough for most pages), and run `scripts/screenshots.sh` against each:
   ```sh
   SUFFIX=-before scripts/screenshots.sh http://127.0.0.1:8091 shots / /il/cook/townships
   SUFFIX=-after  scripts/screenshots.sh http://127.0.0.1:8092 shots / /il/cook/townships
   ```
   It writes a 1280-wide desktop and a 390-wide mobile capture of each whole page; see the script for one-screen captures, scrolling to an element, and `-redact`. For the PDF, `scripts/pdf-pages.sh report.pdf shots/report-after` renders every page. Paste CLI output as text.
2. Look at every image before posting: nothing cut off, overlapping or unstyled, and the numbers match the goldens.
3. Push the images to the `pr-assets` branch (an orphan branch holding only images) under `pr-<number>/`, and link them in the PR body as `https://raw.githubusercontent.com/assessgap/assessgap/pr-assets/pr-<number>/<file>.png`.
4. **Never commit screenshots to a code branch.** Show only homes already public in `testdata/golden` or the docs; redact any other address or PIN.

The test fixture (`testdata/fixture/`) is frozen public county data; see [testdata/README.md](testdata/README.md) for what's in it and how to rebuild it. A rebuild updates the goldens in the same pull request.
