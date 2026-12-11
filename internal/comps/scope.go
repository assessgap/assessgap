package comps

// Residential classes the engine supports: single-family, townhome and
// split-level homes. Condos (299) and multi-family (211/212) come later.
//
// Groups are used when a neighborhood has too few same-class comps. They
// follow the Assessor's own split: one-story, two-or-more-story, townhome.
var classGroup = map[string]string{
	"202": "one-story", // < 1,000 sf
	"203": "one-story", // 1,000–1,800 sf
	"204": "one-story", // > 1,800 sf
	"234": "one-story", // split level (closest to one-story in practice)

	"205": "multi-story", // 62+ yrs, ≤ 2,200 sf
	"206": "multi-story", // 62+ yrs, 2,201–4,999 sf
	"207": "multi-story", // ≤ 62 yrs, ≤ 2,000 sf
	"208": "multi-story", // ≤ 62 yrs, 3,801–4,999 sf
	"209": "multi-story", // 5,000+ sf
	"278": "multi-story", // ≤ 62 yrs, 2,001–3,800 sf

	"210": "townhome", // townhome / row house
	"295": "townhome", // individually owned townhome / row house
}

// InScope reports whether a class is supported.
func InScope(class string) bool { _, ok := classGroup[class]; return ok }

// ClassGroup names a supported class's group ("one-story", "multi-story",
// "townhome"), or "" for an unsupported class.
func ClassGroup(class string) string { return classGroup[class] }

// ScopeClasses lists the supported classes (for SQL IN clauses).
func ScopeClasses() []string {
	out := make([]string, 0, len(classGroup))
	for c := range classGroup {
		out = append(out, c)
	}
	return out
}

// UnsupportedCondo is the key of "We can't check condos yet.", in Cook's and
// Lake's words alike.
const UnsupportedCondo = "engine.unsupported.condo"

func unsupportedReason(class string) Wording {
	// In the reader's words, matching the search box's help ("Condos and 2–6
	// flats aren't covered yet"), without class codes (#62).
	switch {
	case class == "299":
		return wording("We can't check condos yet.", ph(UnsupportedCondo))
	case class == "211" || class == "212":
		return wording("We can't check 2–6 flats yet.", ph("engine.unsupported.two_to_six_flat"))
	case class == "":
		return wording("The county has no property type on record for this PIN, so there's nothing to compare it with.",
			ph("engine.unsupported.no_type"))
	case class == "EX":
		return wording("This property is tax-exempt, so there's nothing to compare.", ph("engine.unsupported.exempt"))
	case class[0] != '2':
		return wording("This isn't a home, so we can't compare it with homes. We check single-family homes and townhomes.",
			ph("engine.unsupported.not_home"))
	default:
		return wording("We check single-family homes and townhomes, not this kind of property.", ph("engine.unsupported.other_kind"))
	}
}
