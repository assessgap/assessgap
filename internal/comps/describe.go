package comps

import (
	"fmt"
	"math"
	"strings"
)

// Plain words for the Assessor's characteristic values.
//
// The residential characteristics dataset (x54s-btds) publishes these as words,
// not the Assessor's numeric codes: "2 Story", "Frame + Masonry",
// "Formal Rec Room", "2 cars", "Central A/C" (value lists in
// docs/data-inventory.md, Part 1). We reword them for homeowners. A value we
// don't recognize is shown as recorded, except a bare number, which would be
// an undecoded code: that is hidden rather than shown.

// recordedWord is the plain word for one recorded value, and its message key.
type recordedWord struct{ en, key string }

var (
	storiesWords = map[string]recordedWord{
		"1 Story": {"1-story", "engine.word.one_story"}, "1.5 Story": {"1.5-story", "engine.word.one_and_a_half_story"},
		"2 Story": {"2-story", "engine.word.two_story"}, "3 Story +": {"3+ story", "engine.word.three_plus_story"},
		"Split Level": {"split-level", "engine.word.split_level"},
	}
	wallWords = map[string]recordedWord{
		"Frame": {"frame", "engine.word.frame"}, "Masonry": {"masonry", "engine.word.masonry"},
		"Frame + Masonry": {"frame and masonry", "engine.word.frame_and_masonry"}, "Stucco": {"stucco", "engine.word.stucco"},
	}
	basementWords = map[string]recordedWord{
		"Full": {"full basement", "engine.word.full_basement"}, "Partial": {"partial basement", "engine.word.partial_basement"},
		"Slab": {"slab", "engine.word.slab"}, "Crawl": {"crawl space", "engine.word.crawl_space"},
	}
	// basementShort is a basement type before its finish: "full, finished".
	basementShort = map[string]recordedWord{
		"Full": {"full", "engine.word.full"}, "Partial": {"partial", "engine.word.partial"},
	}
	finishWords = map[string]recordedWord{
		"Formal Rec Room": {"finished", "engine.word.finished"}, "Unfinished": {"unfinished", "engine.word.unfinished"},
		"Apartment": {"apartment", "engine.word.apartment"},
	}
	airWords = map[string]recordedWord{"Central A/C": {"yes", "engine.word.yes"}, "No Central A/C": {"no", "engine.word.no"}}
)

func word(m map[string]recordedWord, v string) string { return wordOf(m, v).Text }

// wordOf is word with its phrase: a value we don't recognize is shown as
// recorded, so its phrase is that text.
func wordOf(m map[string]recordedWord, v string) Wording {
	v = strings.TrimSpace(v)
	if w, ok := m[v]; ok {
		return wording(w.en, ph(w.key))
	}
	if v == "" || strings.Trim(v, "0123456789.") == "" {
		return Wording{}
	}
	return wording(strings.ToLower(v), alone(KindText, strings.ToLower(v)))
}

// Stories is the residence type: "2-story", "split-level"; "" if unknown.
func (h Home) Stories() string { return word(storiesWords, h.TypeResd) }

// Construction is the exterior wall: "frame", "masonry"; "" if unknown.
func (h Home) Construction() string { return word(wallWords, h.ExtWall) }

// BasementType is "full basement", "slab", "crawl space"; "" if unknown.
func (h Home) BasementType() string { return word(basementWords, h.Basement) }

// BasementFinish is "finished", "unfinished" or "apartment" for homes with a
// basement; "" otherwise.
func (h Home) BasementFinish() string { return h.basementFinish().Text }

func (h Home) basementFinish() Wording {
	if b := h.Basement; b != "Full" && b != "Partial" {
		return Wording{}
	}
	return wordOf(finishWords, h.BsmtFin)
}

// CentralAir is "yes", "no", or "" if unknown.
func (h Home) CentralAir() string { return word(airWords, h.Air) }

// GarageCars is the garage size in cars (0 = none), or -1 if unknown.
func (h Home) GarageCars() float64 {
	var n float64
	if _, err := fmt.Sscanf(strings.TrimSpace(h.Garage), "%g cars", &n); err != nil {
		return -1
	}
	return n
}

// GarageText is "none", "2-car", "1.5-car", or "" if unknown.
func (h Home) GarageText() string { return h.garage().Text }

func (h Home) garage() Wording {
	switch n := h.GarageCars(); {
	case n < 0:
		return Wording{}
	case n == 0:
		return wording("none", ph("engine.word.none"))
	default:
		return wording(fmt.Sprintf("%g-car", n), ph("engine.word.cars", arg("n", KindFloat, n)))
	}
}

// Features are a home's characteristics as plain words for the evidence grid,
// capitalized; "" means not on record.
type Features struct {
	Stories, Construction, Basement, Air, Fireplaces, Garage string
}

// FeaturePhrases are Features for the website's languages.
type FeaturePhrases struct {
	Stories, Construction, Basement, Air, Fireplaces, Garage Phrase
}

// Features describes h for display.
func (h Home) Features() Features {
	f, _ := h.features()
	return f
}

// FeaturePhrases are h's Features as phrases.
func (h Home) FeaturePhrases() FeaturePhrases {
	_, p := h.features()
	return p
}

func (h Home) features() (Features, FeaturePhrases) {
	bsmt := wordOf(basementWords, h.Basement)
	if fin := h.basementFinish(); bsmt.Text != "" && fin.Text != "" {
		short := wordOf(basementShort, h.Basement)
		bsmt = wording(strings.TrimSuffix(bsmt.Text, " basement")+", "+fin.Text,
			ph("engine.word.basement_finish", sub("type", short.Phrase), sub("finish", fin.Phrase)))
	}
	stories, wall, air, garage := wordOf(storiesWords, h.TypeResd), wordOf(wallWords, h.ExtWall), wordOf(airWords, h.Air), h.garage()
	frpl := Phrase{}
	if h.Fireplaces >= 0 {
		frpl = alone(KindInt, h.Fireplaces)
	}
	f := Features{
		Stories:      capitalize(stories.Text),
		Construction: capitalize(wall.Text),
		Basement:     capitalize(bsmt.Text),
		Air:          capitalize(air.Text),
		Fireplaces:   fireplaceCount(h.Fireplaces),
		Garage:       capitalize(garage.Text),
	}
	p := FeaturePhrases{
		Stories: capPhrase(stories.Phrase), Construction: capPhrase(wall.Phrase), Basement: capPhrase(bsmt.Phrase),
		Air: capPhrase(air.Phrase), Fireplaces: frpl, Garage: capPhrase(garage.Phrase),
	}
	return f, p
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Thresholds for "Differences from your home", following what Property Tax
// Appeal Board decisions weigh when comparing homes, as reasons for less
// weight or as adjustments (see docs/dev/2026-11-25c.md): living area, age,
// location, design, construction, baths, basement, central air, fireplaces
// and garage. Decisions discounted comps about 6–19% smaller or ~20+ years
// apart when closer matches existed, so smaller gaps than ours are shown.
const (
	diffSizePct = 0.05 // living area differs by 5% or more
	diffYears   = 10   // built 10 or more years apart
)

// Differences lists, as facts, how comp c differs from subject s on the
// features the Board weighs: "0.3 mi away · 1 more full bath · built 12 years
// later · 2-car garage vs none". The comp's value comes first, then the
// subject's. Features unknown for either home are left out.
func Differences(s Home, c Comp) string { return differences(Cook, s, c) }

// DifferencesIn is Differences in a county's words for a different class.
func DifferencesIn(sc Scheme, s Home, c Comp) string { return differences(sc, s, c) }

// DifferencesPhrases are Differences for the website's languages: one
// phrase for each difference, which the page joins with " · " as Differences
// does.
func DifferencesPhrases(s Home, c Comp) []Phrase { _, p := differenceList(Cook, s, c); return p }

// DifferencesPhrasesIn is DifferencesPhrases in a county's words.
func DifferencesPhrasesIn(sc Scheme, s Home, c Comp) []Phrase {
	_, p := differenceList(sc, s, c)
	return p
}

// differences is Differences with the county's words for a different class.
func differences(sc Scheme, s Home, c Comp) string {
	out, _ := differenceList(sc, s, c)
	return strings.Join(out, " · ")
}

// differenceList is each difference in English, and its phrase.
func differenceList(sc Scheme, s Home, c Comp) ([]string, []Phrase) {
	var out []string
	var phr []Phrase
	add := func(p Phrase, f string, a ...any) {
		out = append(out, fmt.Sprintf(f, a...))
		phr = append(phr, p)
	}
	vs := func(theirs, yours Wording, suffix, key string) {
		if theirs.Text != "" && yours.Text != "" && theirs.Text != yours.Text {
			add(ph(key, sub("theirs", theirs.Phrase), sub("yours", yours.Phrase)), "%s%s vs %s", theirs.Text, suffix, yours.Text)
		}
	}

	switch {
	case c.Miles < 0:
	case c.Miles < 0.1:
		add(ph("engine.diff.under_tenth_mile"), "under 0.1 mi away")
	default:
		add(ph("engine.diff.miles", arg("miles", KindDec1, c.Miles)), "%.1f mi away", c.Miles)
	}
	if c.Class != s.Class {
		d := sc.ClassDiff(c.Class, s.Class)
		add(d.Phrase, "%s", d.Text)
	}
	vs(wordOf(storiesWords, c.TypeResd), wordOf(storiesWords, s.TypeResd), "", "engine.diff.vs")
	vs(wordOf(wallWords, c.ExtWall), wordOf(wallWords, s.ExtWall), "", "engine.diff.vs")
	if s.BldgSF > 0 {
		if d := c.BldgSF/s.BldgSF - 1; math.Abs(d) >= diffSizePct {
			add(ph(pick(d > 0, "engine.diff.larger", "engine.diff.smaller"), arg("pct", KindPct, math.Abs(d))),
				"%.0f%% %s", math.Abs(100*d), pick(d > 0, "larger", "smaller"))
		}
	}
	if s.YearBuilt > 0 && c.YearBuilt > 0 {
		if d := c.YearBuilt - s.YearBuilt; abs(d) >= diffYears {
			add(ph(pick(d > 0, "engine.diff.built_later#", "engine.diff.built_earlier#"), arg("n", KindInt, abs(d))),
				"built %d years %s", abs(d), pick(d > 0, "later", "earlier"))
		}
	}
	count := func(d int, noun, key string) {
		if d != 0 {
			add(ph(key+pick(d > 0, "more", "fewer")+"#", arg("n", KindInt, abs(d))),
				"%d %s %s", abs(d), pick(d > 0, "more", "fewer"), plural(abs(d), noun))
		}
	}
	count(c.FullBaths-s.FullBaths, "full bath", "engine.diff.full_bath_")
	count(c.HalfBaths-s.HalfBaths, "half bath", "engine.diff.half_bath_")
	vs(wordOf(basementWords, c.Basement), wordOf(basementWords, s.Basement), "", "engine.diff.vs")
	if c.BasementType() == s.BasementType() {
		vs(c.basementFinish(), s.basementFinish(), " basement", "engine.diff.vs_finish")
	}
	switch ca, sa := c.CentralAir(), s.CentralAir(); {
	case ca == "yes" && sa == "no":
		add(ph("engine.diff.air_vs_none"), "central air vs none")
	case ca == "no" && sa == "yes":
		add(ph("engine.diff.no_air_vs_air"), "no central air vs central air")
	}
	if c.Fireplaces >= 0 && s.Fireplaces >= 0 && c.Fireplaces != s.Fireplaces {
		yours := wording("none", ph("engine.word.none"))
		if s.Fireplaces > 0 {
			yours = wording(fmt.Sprint(s.Fireplaces), alone(KindInt, s.Fireplaces))
		}
		theirs := fireplaces(c.Fireplaces)
		add(ph("engine.diff.vs", sub("theirs", theirs.Phrase), sub("yours", yours.Phrase)), "%s vs %s", theirs.Text, yours.Text)
	}
	if cg, sg := c.GarageCars(), s.GarageCars(); cg >= 0 && sg >= 0 && cg != sg {
		theirs := wording(c.GarageText()+" garage", ph("engine.diff.garage", sub("size", c.garage().Phrase)))
		if cg == 0 {
			theirs = wording("no garage", ph("engine.diff.no_garage"))
		}
		yours := s.garage()
		add(ph("engine.diff.vs", sub("theirs", theirs.Phrase), sub("yours", yours.Phrase)), "%s vs %s", theirs.Text, yours.Text)
	}
	if len(out) == 0 {
		return []string{"No differences in the recorded features we compare"}, []Phrase{ph("engine.diff.none")}
	}
	return out, phr
}

// fireplaceCount is the grid's count; "" when not on record.
func fireplaceCount(n int) string {
	if n < 0 {
		return ""
	}
	return fmt.Sprint(n)
}

func fireplaces(n int) Wording {
	if n == 0 {
		return wording("no fireplace", ph("engine.diff.no_fireplace"))
	}
	return wording(fmt.Sprintf("%d %s", n, plural(n, "fireplace")), ph("engine.diff.fireplaces#", arg("n", KindInt, n)))
}

func plural(n int, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

func pick(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}
