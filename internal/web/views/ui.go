package views

// The site's shared look. Every width, corner, shadow, focus ring, link and
// button style lives here and in ui.templ; pages compose the components and
// add only spacing and text color. TestNoRawStyles (ui_test.go) fails when a
// page writes one of these by hand, so the site can't drift again.
//
// Tokens are in styles/input.css: max-w-page (the header's width, which
// blocks fill) and max-w-measure (running text's line length), rounded-card and
// rounded-control, shadow-popover, and the base :focus-visible ring.

// pageX is the horizontal frame shared by the header, the footer and every
// page: the header's width and side padding, so the body's left edge lines up
// with the logo on every page.
const pageX = "mx-auto w-full max-w-page px-5"

// pageY is the space above and below every page's content (except the home
// page, whose hero runs to the header). The same for every page family.
const pageY = "pt-6 pb-16 sm:pt-10 sm:pb-20"

// cardText measures the paragraphs inside a card: the card fills its frame,
// its sentences keep a readable line.
const cardText = " [&_p]:max-w-measure"

// measureClass limits running text (paragraphs, lists of sentences) to a
// readable line, left-aligned in its block. Only text: a block (card, grid,
// form, table) fills the page frame or its column instead. Pages get it from
// Measure, PageHeader and Prose, never by name (TestMeasureHoldsText).
const measureClass = "max-w-measure"

// ColumnsKind is a Columns layout. Both switch from one stacked column to
// two at lg, with the same gap, on every page.
type ColumnsKind int

const (
	// Halves is two equal columns: a guided-check screen's words beside its
	// chart or form.
	Halves ColumnsKind = iota
	// Sidehead is a section's heading above its body, the body running the
	// full width (its running text still keeps the measure). It used to put
	// the heading in a narrow column beside the body, which left a tall empty
	// strip under every heading on a desktop; the name stays so callers don't
	// churn.
	Sidehead
)

func columnsClass(k ColumnsKind) string {
	if k == Sidehead {
		// Children may carry lg:mt-0 from the side-by-side days; the gap keeps
		// the heading and body apart on a desktop.
		return "lg:flex lg:flex-col lg:gap-3"
	}
	return "lg:grid lg:grid-cols-2 lg:gap-x-12"
}

// Text links. In running text a link is underlined at the text's weight; an
// action link ("How to file →") stands on its own line or row, in medium
// weight, with a 44 px target.
const (
	textLinkClass   = "text-ink underline decoration-1 underline-offset-4 hover:decoration-2"
	actionLinkClass = "inline-flex min-h-11 items-center gap-1 font-medium text-ink underline decoration-1 underline-offset-4 hover:decoration-2"
	// A link on an ink surface takes the surface's text color.
	actionLinkDarkClass = "inline-flex min-h-11 items-center gap-1 font-medium underline decoration-1 underline-offset-4 hover:decoration-2"
	backLinkClass       = "-ml-1 inline-flex min-h-11 items-center gap-1 px-1 font-medium text-ink underline decoration-1 underline-offset-4 hover:decoration-2"
)

// ButtonKind is a button's emphasis.
type ButtonKind int

const (
	// Primary is the one main action of a screen: ink.
	Primary ButtonKind = iota
	// Secondary sits beside a primary (Back) or stands alone where an action
	// isn't the main one: white with a border.
	Secondary
	// OnDark is the action on an ink card: white.
	OnDark
)

// ButtonSize is a button's size: Regular (44 px, for most actions) or Large
// (56 px, the guided check's step actions).
type ButtonSize int

const (
	Regular ButtonSize = iota
	Large
)

func buttonClass(k ButtonKind, s ButtonSize) string {
	c := "inline-flex shrink-0 items-center justify-center gap-2 rounded-control text-center "
	switch s {
	case Large:
		c += "min-h-14 px-6 text-lg font-semibold "
	default:
		c += "min-h-11 px-4 font-medium "
	}
	switch k {
	case Secondary:
		c += "bg-white text-ink ring-1 ring-stone-300 ring-inset hover:bg-stone-100"
	case OnDark:
		c += "bg-white text-ink hover:bg-stone-200"
	default:
		c += "bg-ink text-white hover:bg-ink-soft"
	}
	return c
}

// CardKind is a card's surface.
type CardKind int

const (
	// Plain is a white card with padding: the default container for a block.
	Plain CardKind = iota
	// Flush is a white card without padding, for a list whose rows run to the
	// card's edges (rows draw their focus ring inside).
	Flush
	// Dark is an ink card: one per page at most, for the next action or a
	// signup.
	Dark
	// Muted is a stone card, for a block that's past or secondary (a closed
	// filing window).
	Muted
	// Tile is a small box inside a card or text: tighter padding, the
	// control radius.
	Tile
	// TileMuted is a Tile on stone.
	TileMuted
)

func cardClass(k CardKind) string {
	switch k {
	case Flush:
		return "focus-inset overflow-hidden rounded-card bg-white ring-1 ring-stone-200"
	case Dark:
		return "surface-dark rounded-card bg-ink p-5 text-stone-200 sm:p-6" + cardText
	case Muted:
		return "rounded-card bg-stone-100 p-5 text-slate-800 ring-1 ring-stone-200 sm:p-6" + cardText
	case Tile:
		return "rounded-control bg-white px-4 py-3 ring-1 ring-stone-200"
	case TileMuted:
		return "rounded-control bg-stone-50 px-4 py-3 ring-1 ring-stone-200"
	default:
		return "rounded-card bg-white p-5 ring-1 ring-stone-200 sm:p-6" + cardText
	}
}

// HeadingKind is a heading's visual rank, separate from its level (h1–h3),
// which follows the page's outline.
type HeadingKind int

const (
	// Title is a page's h1.
	Title HeadingKind = iota
	// Display is the home page's headline, and nothing else.
	Display
	// Lead is a result stated at the top of a card (the details page's
	// summary).
	Lead
	// Section heads a part of a page or a long text.
	Section
	// CardHead heads a card or a list of cards.
	CardHead
	// CardHeadDark is CardHead on an ink card.
	CardHeadDark
	// Minor heads a part inside a card.
	Minor
)

func headingClass(k HeadingKind) string {
	switch k {
	case Display:
		return "font-display text-4xl font-bold tracking-tight text-ink text-balance sm:text-5xl"
	case Lead:
		return "font-display text-xl font-bold tracking-tight text-ink text-balance sm:text-3xl"
	case Section:
		return "font-display text-xl font-semibold tracking-tight text-ink text-balance"
	case CardHead:
		return "font-display text-lg font-semibold text-ink text-balance"
	case CardHeadDark:
		return "font-display text-lg font-semibold text-white"
	case Minor:
		return "font-semibold text-slate-900"
	default:
		return "font-display text-2xl font-bold tracking-tight text-ink text-balance sm:text-3xl lg:text-4xl"
	}
}

// BadgeKind is a small label's emphasis.
type BadgeKind int

const (
	// BadgeInk asks for attention ("Please verify", a year without an
	// exemption): ink, as the gap colors are only for the gap.
	BadgeInk BadgeKind = iota
	// BadgeSoft states something that's fine.
	BadgeSoft
	// BadgeOutline states something unknown.
	BadgeOutline
)

func badgeClass(k BadgeKind) string {
	c := "inline-flex items-center whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-semibold "
	switch k {
	case BadgeSoft:
		return c + "bg-stone-200 text-slate-800"
	case BadgeOutline:
		return c + "bg-white text-slate-600 ring-1 ring-stone-300"
	default:
		return c + "bg-ink text-white"
	}
}

// navItemClass is a header link: the current section is underlined.
func navItemClass(current bool) string {
	c := "inline-flex h-10 items-center rounded-control px-3 hover:bg-stone-100 hover:text-ink"
	if current {
		return c + " font-semibold text-ink underline decoration-ink decoration-2 underline-offset-8"
	}
	return c + " text-slate-600"
}

// menuItemClass is a link in the phone menu.
func menuItemClass(current bool) string {
	c := "focus-inset flex min-h-12 items-center justify-between text-base"
	if current {
		return c + " font-semibold text-ink underline decoration-2 underline-offset-4"
	}
	return c + " text-slate-800"
}

// The phone menu: its button, and the panel that opens under the header.
const (
	menuSummaryClass = "flex h-11 cursor-pointer list-none items-center gap-2 rounded-control px-3 text-sm font-medium text-slate-800 ring-1 ring-stone-300 [&::-webkit-details-marker]:hidden"
	menuPanelClass   = "absolute inset-x-0 top-full border-b border-stone-200 bg-white shadow-popover"
)

// The language strip above the header (langStrip): every language by its own
// name, 44 px tall on a phone and 36 px from sm up. The current language is
// plain text marked by weight and a 2 px bar, never by color alone; the
// others are underlined so they read as links (docs/design/i18n.md).
const (
	langStripClass   = "border-b border-stone-200 bg-stone-50"
	langStripNav     = "flex items-center justify-end gap-1 text-sm"
	langStripList    = "flex flex-wrap items-center justify-end"
	langCurrentClass = "inline-flex min-h-11 items-center px-3 font-semibold text-ink shadow-[inset_0_-2px_0_var(--color-ink)] sm:min-h-9"
	// The strip's links fill its height, so the focus ring is drawn inside
	// them: outside, the page's top edge and the header would cover it.
	langLinkClass = "focus-inset inline-flex min-h-11 items-center rounded-control px-3 text-slate-700 underline underline-offset-4 hover:bg-stone-100 hover:text-ink sm:min-h-9"
	// The footer's copy, on ink, as tall as the strip's: the current one in
	// white with a bar, the others as footer links.
	langFooterCurrent = "inline-flex min-h-11 items-center font-semibold text-white shadow-[inset_0_-2px_0_var(--color-white)] sm:min-h-9"
	langFooterLink    = "inline-flex min-h-11 items-center hover:text-white hover:underline sm:min-h-9"
)

// alsoInLinkClass makes a home-page "also in" link a full target: 44 px on
// a phone, 36 px from sm up, like the language strip.
const alsoInLinkClass = "inline-flex min-h-11 items-center sm:min-h-9"

// The footer's translation note on a translated page, and its link to the
// English page: running text on ink, so the link is underlined.
const (
	translationNoteClass = "mt-4 max-w-measure text-sm text-stone-400"
	translationLinkClass = "underline underline-offset-4 hover:text-white"
)

// footerLinkClass is a link in the footer, on ink.
const footerLinkClass = "inline-flex min-h-11 items-center [overflow-wrap:anywhere] hover:text-white hover:underline sm:min-h-8"

// brandLinkClass is the logo's link in the header and footer.
const brandLinkClass = "-ml-1 inline-flex h-11 shrink-0 items-center gap-2 rounded-control px-1"

// brandPlaceLinkClass is the logo's link in a header that names a county
// beside the wordmark: it may shrink, so the name wraps under the wordmark
// on a narrow phone instead of pushing the menu off screen (#185).
const brandPlaceLinkClass = "-ml-1 inline-flex h-11 min-w-0 items-center gap-2 rounded-control px-1"

// listRowClass is a link that fills a row of a Flush card's list.
const listRowClass = "flex px-5 py-3 hover:bg-stone-100"
