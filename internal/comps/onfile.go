package comps

import (
	"fmt"
	"math"
	"sort"
	"strconv"

	"github.com/dustin/go-humanize"
)

// Characteristic is one thing the Assessor has on file for the subject, next
// to what is typical for its peers: the median, or the most common value and
// how many peers have it. It states the record and the peers' records only;
// it never says which is right.
type Characteristic struct {
	// Field names the row: bldg_sf, land_sf, rooms, beds, baths, bsmt,
	// bsmt_fin, garage, air, frpl, yrblt.
	Field string `json:"field"`
	// Recorded is the subject's value as the surfaces show it ("1,850 sq ft",
	// "2 full, 1 half", "Full basement"); "" means not on record.
	Recorded string `json:"recorded"`
	// Typical is the peers' median or most common value, in the same form;
	// "" when fewer than minComparable peers have the value on record.
	Typical string `json:"typical,omitempty"`
	// Basis is "median" or "most common".
	Basis string `json:"basis"`
	// PeerGroup is "same_layout" (homes in the neighborhood and class group
	// with the same rooms and bedrooms) or "similar" (the report's similar
	// homes).
	PeerGroup string `json:"peer_group"`
	// Peers counts the peers with this characteristic on record; Matching,
	// for "most common", how many of them have the typical value.
	Peers    int `json:"peers"`
	Matching int `json:"matching,omitempty"`
	// Verify holds the please-verify messages about this row, from the
	// report's Flags.
	Verify []string `json:"please_verify,omitempty"`
}

// Peer groups and bases, as they appear in the JSON.
const (
	SameLayout = "same_layout"
	Similar    = "similar"
	Median     = "median"
	MostCommon = "most common"
)

var characteristicLabels = map[string]string{
	"bldg_sf": "Building size", "land_sf": "Land size", "rooms": "Rooms", "beds": "Bedrooms",
	"baths": "Baths", "bsmt": "Basement", "bsmt_fin": "Basement finish", "garage": "Garage",
	"air": "Central air", "frpl": "Fireplaces", "yrblt": "Year built",
}

// Label names the row for homeowners ("Building size").
func (c Characteristic) Label() string { return characteristicLabels[c.Field] }

// Compared says which homes the typical value comes from, for every surface:
// "20 of 30 similar homes", "median of 106 homes with 5 rooms and 2
// bedrooms". s is the subject the row describes. "" for a basement finish
// when the home has no basement.
func (c Characteristic) Compared(s Home) string {
	who := plural(c.Peers, "similar home")
	layout := fmt.Sprintf("in the neighborhood with %d rooms and %d %s", s.Rooms, s.Beds, plural(s.Beds, "bedroom"))
	if c.PeerGroup == SameLayout {
		who = plural(c.Peers, "home") + " " + layout
	}
	switch {
	case c.Recorded == noBasement:
		return ""
	case c.Peers == 0 && c.PeerGroup == SameLayout && s.Rooms <= 0:
		return "rooms not on record"
	case c.Peers == 0 && c.PeerGroup == SameLayout:
		return "no other home " + layout
	case c.Peers == 0:
		return "no similar home has it on record"
	case c.Typical == "":
		return fmt.Sprintf("only %d %s %s it on record", c.Peers, who, pick(c.Peers == 1, "has", "have"))
	case c.Basis == Median:
		return fmt.Sprintf("median of %d %s", c.Peers, who)
	default:
		return fmt.Sprintf("%d of %d %s", c.Matching, c.Peers, who)
	}
}

// flagRow places each please-verify flag on a row of the table. A flag whose
// field isn't listed here sits on the row of the same name.
var flagRow = map[string]string{"land": "land_sf", "fbath": "baths"}

// layoutPeers are the homes in the subject's pool and class group with the
// same rooms and bedrooms: the peers for size and baths, which follow the
// layout. None when the subject's rooms aren't on record.
func layoutPeers(s Home, pool []Home) []Home {
	if s.Rooms <= 0 {
		return nil
	}
	var out []Home
	for _, h := range pool {
		if h.PIN != s.PIN && h.NumCards == 1 && h.BldgSF > 0 &&
			classGroup[h.Class] == classGroup[s.Class] && h.Rooms == s.Rooms && h.Beds == s.Beds {
			out = append(out, h)
		}
	}
	return out
}

// onFile lists the subject's recorded characteristics with the typical value
// among its peers, and places the report's flags on their rows.
func onFile(s Home, pool []Home, comps []Comp, flags []Flag) []Characteristic {
	layout := layoutPeers(s, pool)
	similar := make([]Home, len(comps))
	for i, c := range comps {
		similar[i] = c.Home
	}
	sqft := func(x float64) string { return humanize.Comma(int64(math.Round(x))) + " sq ft" }
	count := func(n int) string { return fmt.Sprint(n) }

	rows := []Characteristic{
		medianRow("bldg_sf", SameLayout, s, layout, func(h Home) (float64, bool) { return h.BldgSF, h.BldgSF > 0 }, sqft),
		medianRow("land_sf", Similar, s, similar, func(h Home) (float64, bool) { return h.LandSF, h.LandSF > 0 }, sqft),
		commonRow("rooms", Similar, s, similar, func(h Home) (string, float64) { return positive(h.Rooms, count) }),
		commonRow("beds", Similar, s, similar, func(h Home) (string, float64) { return positive(h.Beds, count) }),
		commonRow("baths", SameLayout, s, layout, func(h Home) (string, float64) { return bathsText(h), h.Baths() }),
		commonRow("bsmt", Similar, s, similar, func(h Home) (string, float64) {
			return capitalize(h.BasementType()), float64(basementRank[h.Basement])
		}),
		finishRow(s, similar),
		commonRow("garage", Similar, s, similar, func(h Home) (string, float64) { return capitalize(h.GarageText()), h.GarageCars() }),
		commonRow("air", Similar, s, similar, func(h Home) (string, float64) { return capitalize(h.CentralAir()), 0 }),
		commonRow("frpl", Similar, s, similar, func(h Home) (string, float64) {
			return fireplaceCount(h.Fireplaces), float64(h.Fireplaces)
		}),
		medianRow("yrblt", Similar, s, similar, func(h Home) (float64, bool) { return float64(h.YearBuilt), h.YearBuilt > 0 },
			func(x float64) string { return fmt.Sprint(int(math.Round(x))) }),
	}
	for _, f := range flags {
		row := f.Field
		if r, ok := flagRow[row]; ok {
			row = r
		}
		for i := range rows {
			if rows[i].Field == row {
				rows[i].Verify = append(rows[i].Verify, f.Message)
			}
		}
	}
	return rows
}

func positive(n int, text func(int) string) (string, float64) {
	if n <= 0 {
		return "", 0
	}
	return text(n), float64(n)
}

// bathsText is "2 full, 1 half", or "2 full" without half baths.
func bathsText(h Home) string {
	if h.HalfBaths <= 0 {
		return fmt.Sprintf("%d full", h.FullBaths)
	}
	return fmt.Sprintf("%d full, %d half", h.FullBaths, h.HalfBaths)
}

// bathsWords is "3 full baths and 1 half bath", or "2 full baths".
func bathsWords(h Home) string {
	out := fmt.Sprintf("%d full %s", h.FullBaths, plural(h.FullBaths, "bath"))
	if h.HalfBaths > 0 {
		out += fmt.Sprintf(" and %d half %s", h.HalfBaths, plural(h.HalfBaths, "bath"))
	}
	return out
}

// basementRank orders basement types from least to most, for ties.
var basementRank = map[string]int{"Slab": 0, "Crawl": 1, "Partial": 2, "Full": 3}

// medianRow is a row whose typical value is the peers' median. An even count
// takes the midpoint, which the text then rounds.
func medianRow(field, group string, s Home, peers []Home, val func(Home) (float64, bool), text func(float64) string) Characteristic {
	c := Characteristic{Field: field, Basis: Median, PeerGroup: group}
	if v, ok := val(s); ok {
		c.Recorded = text(v)
	}
	var xs []float64
	for _, h := range peers {
		if v, ok := val(h); ok {
			xs = append(xs, v)
		}
	}
	c.Peers = len(xs)
	if len(xs) >= minComparable {
		c.Typical = text(median(xs))
	}
	return c
}

// commonRow is a row whose typical value is the peers' most common one.
// val returns the text ("" = not on record) and an order: among equally
// common values, the lowest in that order is shown, then the first
// alphabetically.
func commonRow(field, group string, s Home, peers []Home, val func(Home) (string, float64)) Characteristic {
	c := Characteristic{Field: field, Basis: MostCommon, PeerGroup: group}
	c.Recorded, _ = val(s)
	c.Typical, c.Matching, c.Peers = mostCommon(peers, val)
	if c.Peers < minComparable {
		c.Typical, c.Matching = "", 0
	}
	return c
}

func mostCommon(peers []Home, val func(Home) (string, float64)) (best string, matching, total int) {
	n := map[string]int{}
	ord := map[string]float64{}
	for _, h := range peers {
		if v, o := val(h); v != "" {
			n[v]++
			ord[v] = o
			total++
		}
	}
	keys := make([]string, 0, len(n))
	for k := range n {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if n[a] != n[b] {
			return n[a] > n[b]
		}
		if ord[a] != ord[b] {
			return ord[a] < ord[b]
		}
		return a < b
	})
	if len(keys) == 0 {
		return "", 0, total
	}
	return keys[0], n[keys[0]], total
}

const noBasement = "No basement"

// finishRow is the basement finish, for a home with a full or partial
// basement; its peers are the similar homes that have one.
func finishRow(s Home, similar []Home) Characteristic {
	if s.Basement == "Slab" || s.Basement == "Crawl" {
		return Characteristic{Field: "bsmt_fin", Recorded: noBasement, Basis: MostCommon, PeerGroup: Similar}
	}
	return commonRow("bsmt_fin", Similar, s, similar, func(h Home) (string, float64) { return capitalize(h.BasementFinish()), 0 })
}

// The please-verify checks against peers that the 2026-11-30 backtest kept
// (docs/dev/2026-11-30-onfile.md): each went with more Board reductions for
// self-filed appeals on tax years 2023–24 and on 2025, which the choice never
// saw, beyond what the comparison already shows. A record showing less than
// the peers had no such signal, so only "more" is checked.
const (
	// bathsAbove: the subject's baths (a half bath counting half) at least
	// this far above the layout peers' median.
	bathsAbove = 1.5
	// mostShare: "most similar homes" means at least this share of those with
	// the value on record.
	mostShare = 0.75
)

// peerFlags asks the owner to verify a characteristic recorded as more than
// most of its peers have. It states the counts only.
func peerFlags(s Home, pool []Home, comps []Comp) []Flag {
	var flags []Flag
	if layout := layoutPeers(s, pool); len(layout) >= minPeers {
		b := make([]float64, len(layout))
		for i, h := range layout {
			b[i] = h.Baths()
		}
		if med := median(b); s.Baths()-med >= bathsAbove {
			flags = append(flags, Flag{Field: "baths", Message: fmt.Sprintf(
				"Please verify the bathroom count. The Assessor records %s; the median for %d homes in your neighborhood "+
					"with %d rooms and %d bedrooms is %s baths, counting a half bath as half.",
				bathsWords(s), len(layout), s.Rooms, s.Beds, strconv.FormatFloat(med, 'f', -1, 64))})
		}
	}

	// Finish: among similar homes with a full or partial basement and a
	// finish on record.
	if s.BsmtFin == "Formal Rec Room" && (s.Basement == "Full" || s.Basement == "Partial") {
		var n, unfinished int
		for _, c := range comps {
			if c.Basement != "Full" && c.Basement != "Partial" {
				continue
			}
			switch c.BsmtFin {
			case "Unfinished":
				unfinished++
				n++
			case "Formal Rec Room":
				n++
			}
		}
		if n >= minPeers && float64(unfinished) >= mostShare*float64(n) {
			flags = append(flags, Flag{Field: "bsmt_fin", Message: fmt.Sprintf(
				"Please verify the basement finish. The Assessor records a finished basement (a recreation room); "+
					"%d of the %d similar homes with a basement have an unfinished one on record.", unfinished, n)})
		}
	}

	if s.CentralAir() == "yes" {
		var n, none int
		for _, c := range comps {
			switch c.CentralAir() {
			case "no":
				none++
				n++
			case "yes":
				n++
			}
		}
		if n >= minPeers && float64(none) >= mostShare*float64(n) {
			flags = append(flags, Flag{Field: "air", Message: fmt.Sprintf(
				"Please verify central air. The Assessor records central air conditioning; "+
					"%d of the %d similar homes have none on record.", none, n)})
		}
	}
	return flags
}
