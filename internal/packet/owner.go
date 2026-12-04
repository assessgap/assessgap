package packet

import (
	"fmt"
	"strings"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/format"
)

// Owner is what the homeowner told the website's guided check, as yes/no
// answers about public facts. Each answer adds a sentence that says who
// reported it; none changes a figure, and none argues anything.
type Owner struct {
	// RecordWrong: the homeowner says the recorded description doesn't match
	// the home. Mismatched names which details (RecordDetails' keys); empty
	// means they didn't say.
	RecordWrong bool
	Mismatched  []string
	// LivedHere: the homeowner says this was their main home on January 1 of
	// a tax year whose bill shows no homeowner exemption.
	LivedHere bool
}

// RecordDetail is one recorded detail the homeowner is asked to confirm.
type RecordDetail struct {
	Key, Name string
	Value     func(comps.Home) string
}

// RecordDetails are the details the guided check shows, in its order. Keys
// are what the website carries in its links.
var RecordDetails = []RecordDetail{
	{"sqft", "building square footage", func(h comps.Home) string { return format.Num(h.BldgSF) + " sq ft" }},
	{"year", "year built", func(h comps.Home) string { return yearOr(h.YearBuilt) }},
	{"beds", "number of bedrooms", func(h comps.Home) string { return fmt.Sprint(h.Beds) }},
	{"baths", "number of bathrooms", func(h comps.Home) string { return format.Baths(h.Baths()) }},
}

// recordNote is page 1's sentence for a homeowner who says the record is
// wrong: the details they named, as recorded.
func (o Owner) recordNote(h comps.Home) string {
	if !o.RecordWrong {
		return ""
	}
	var named []string
	for _, d := range RecordDetails {
		for _, k := range o.Mismatched {
			if k == d.Key {
				named = append(named, fmt.Sprintf("%s (%s)", d.Name, d.Value(h)))
				break
			}
		}
	}
	if len(named) == 0 {
		return "The homeowner reports that the Assessor's recorded description of this home (page 2, first row) " +
			"does not match the home."
	}
	verb := "does"
	if len(named) > 1 {
		verb = "do"
	}
	return fmt.Sprintf("The homeowner reports that the Assessor's recorded %s %s not match the home.", list(named), verb)
}

// exemptionStep is page 3's extra item for a homeowner who says they lived
// here in a year whose bill shows no homeowner exemption. It is a separate
// filing with the Assessor, not part of the appeal.
func (o Owner) exemptionStep(x *comps.Exemptions) string {
	if !o.LivedHere || x == nil || x.Missing() == 0 {
		return ""
	}
	var years []string
	for _, y := range x.Years {
		if y.OnRecord && !y.Homeowner {
			years = append(years, fmt.Sprint(y.Year))
		}
	}
	bills := "tax bill shows"
	if len(years) > 1 {
		bills = "tax bills show"
	}
	return fmt.Sprintf("Separately from this appeal: the homeowner reports this was their main home on January 1 of %s, "+
		"and the %s %s no homeowner exemption. The Assessor's Certificate of Error process covers a missing exemption "+
		"for these years: %s", orList(years), list(years), bills, x.URL)
}

// list joins items as "a", "a and b" or "a, b and c".
func list(items []string) string {
	switch n := len(items); n {
	case 0:
		return ""
	case 1:
		return items[0]
	default:
		return strings.Join(items[:n-1], ", ") + " and " + items[n-1]
	}
}

// orList joins years as "2024", "2024 or 2025" or "2023, 2024 or 2025".
func orList(items []string) string {
	if n := len(items); n > 1 {
		return strings.Join(items[:n-1], ", ") + " or " + items[n-1]
	}
	return list(items)
}
