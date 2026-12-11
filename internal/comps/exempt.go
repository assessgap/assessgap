package comps

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/dustin/go-humanize"
)

// CoEWindow is the span of tax years the Assessor's Certificate of Error
// process covers for a homestead exemption that wasn't applied to a bill.
type CoEWindow struct {
	First, Last int
	URL         string
	AsOf        string // when the Assessor's page was last checked
}

// CertificateOfError is the window as the Assessor's page states it. Edit it
// when the page changes (about once a year, after second-installment bills).
//
// Checked 2026-11-28 at the URL below: "If a homeowner was eligible for a
// homestead exemption in tax years 2025, 2024, 2023, and 2022 and the
// exemption was not applied to the paid property tax bill, a refund can be
// obtained through the Certificate of Error process." (The page's application
// buttons still say "2023 through 2021"; the sentence is what we state.)
var CertificateOfError = CoEWindow{
	First: 2022, Last: 2025,
	URL:  "https://www.cookcountyassessoril.gov/certificates-error",
	AsOf: "2026-11-28",
}

// minTaxableEAV is PTAXSIM's rule, from the Treasurer's bills: a bill whose
// EAV after exemptions is under $150 is $0 (R/tax_bill.R).
const minTaxableEAV = 150

// Exemptions is what the tax bills record about a PIN's homeowner exemption,
// one row per tax year in the Certificate of Error window. Only the homeowner
// exemption: the senior, senior freeze, disabled persons and veterans
// exemptions reveal a household's age, disability or service, and are never
// in the database.
type Exemptions struct {
	Source     string          `json:"source"`          // "PTAXSIM 2025.0.0"
	LatestYear int             `json:"latest_tax_year"` // newest tax year the source has bills for
	FirstYear  int             `json:"first_year"`      // the Certificate of Error window
	LastYear   int             `json:"last_year"`
	URL        string          `json:"url"` // the Assessor's Certificate of Error page
	Years      []ExemptionYear `json:"years"`
}

// ExemptionYear is one tax year's bill.
type ExemptionYear struct {
	Year int `json:"year"`
	// OnRecord: the source has a residential bill for this PIN and year. It is
	// false for a year the source doesn't have yet, or a PIN that wasn't a
	// residence (or didn't exist) that year.
	OnRecord     bool    `json:"on_record"`
	Homeowner    bool    `json:"homeowner"`               // a homeowner exemption was on the bill
	HomeownerEAV float64 `json:"homeowner_eav,omitempty"` // its amount, in EAV
	// For a bill without one: the homeowner exemption on most bills that year
	// (TypicalEAV), the tax code's composite rate in percent, and the tax that
	// amount of EAV comes to at that rate. TaxOnTypical is 0 when it can't be
	// computed from the published data, or when the bill's EAV is too small
	// for the whole amount to have come off it.
	TypicalEAV   float64 `json:"typical_eav,omitempty"`
	TaxRate      float64 `json:"tax_rate,omitempty"`
	TaxOnTypical float64 `json:"tax_on_typical,omitempty"`

	// Note states the year's record as a fact; TaxNote states TaxOnTypical
	// ("" when it is 0). Every surface shows these words.
	Note    string `json:"note"`
	TaxNote string `json:"tax_note,omitempty"`
	// Note and TaxNote for the website's languages.
	NotePhrase, TaxNotePhrase Phrase `json:"-"`
}

// ExemptionsURL is the Assessor's page listing every exemption and its requirements.
const ExemptionsURL = "https://www.cookcountyassessoril.gov/exemptions"

// ExemptionsNote says why the report shows only the homeowner exemption.
const ExemptionsNote = "Bills can also carry senior, disability and veterans exemptions. We don't show those for any home, " +
	"because they'd reveal a household's age, disability or military service. If a bill missed one you qualified for, " +
	"the Certificate of Error process covers the same tax years."

// OtherExemption is general guidance on one exemption the report never shows per property.
type OtherExemption struct{ Name, Who string }

// OtherExemptions is who each sensitive exemption is for, in general terms;
// the Assessor's pages (ExemptionsURL) have the requirements.
var OtherExemptions = []OtherExemption{
	{"Senior exemption", "homeowners 65 or older during the tax year, living in the home as their main residence."},
	{"Senior freeze", "seniors with household income under the Assessor's limit. It can hold the home's taxable value at an earlier year's level, and you renew it each year."},
	{"Persons with disabilities", "homeowners with a disability, shown with documents such as a disability benefits award."},
	{"Veterans with disabilities", "veterans with a service-connected disability certified by the U.S. Department of Veterans Affairs."},
	{"Returning veterans", "veterans back from active duty in an armed conflict, for the year they return."},
}

// describe words one year's record.
func (y *ExemptionYear) describe(source string, latest int) {
	year := arg("year", KindInt, y.Year)
	switch {
	case y.OnRecord && y.Homeowner:
		y.Note = fmt.Sprintf("Homeowner exemption of %s in equalized assessed value (EAV) on the %d bill.",
			money(y.HomeownerEAV), y.Year)
		y.NotePhrase = ph("engine.exemption.on", arg("eav", KindMoney, y.HomeownerEAV), year)
	case y.OnRecord:
		y.Note = fmt.Sprintf("No homeowner exemption on the %d bill. If this was your main home on January 1, %d, "+
			"you can apply for it through the Assessor's Certificate of Error process.", y.Year, y.Year)
		y.NotePhrase = ph("engine.exemption.off", year)
		if y.TaxOnTypical > 0 {
			y.TaxNote = fmt.Sprintf("At this property's %d tax rate of %s%%, the usual %s exemption comes to %s of tax.",
				y.Year, ratePct(y.TaxRate), money(y.TypicalEAV), cents(y.TaxOnTypical))
			y.TaxNotePhrase = ph("engine.exemption.tax", year, arg("rate", KindFloat, math.Round(y.TaxRate*1000)/1000),
				arg("eav", KindMoney, y.TypicalEAV), arg("tax", KindCents, y.TaxOnTypical))
		}
	case y.Year > latest:
		y.Note = fmt.Sprintf("%d bills aren't in %s yet.", y.Year, source)
		y.NotePhrase = ph("engine.exemption.not_yet", year, arg("source", KindText, source))
	default:
		y.Note = fmt.Sprintf("No residential tax bill on record for this PIN for %d.", y.Year)
		y.NotePhrase = ph("engine.exemption.no_bill", year)
	}
}

// ratePct is a composite tax rate in percent to at most 3 decimals: "6.619",
// not the county's "6.618606" (#84). The tax figure is still computed from the
// full rate.
func ratePct(r float64) string {
	return strconv.FormatFloat(math.Round(r*1000)/1000, 'f', -1, 64)
}

// cents is dollars to the cent: "$1,120.52".
func cents(x float64) string {
	c := int64(math.Round(x * 100))
	return fmt.Sprintf("$%s.%02d", humanize.Comma(c/100), c%100)
}

// Missing counts the years with a bill on record and no homeowner exemption.
func (x *Exemptions) Missing() int {
	n := 0
	for _, y := range x.Years {
		if y.OnRecord && !y.Homeowner {
			n++
		}
	}
	return n
}

const exemptionSourceSQL = `SELECT version, last_year FROM data_source WHERE name = 'ptaxsim'`

const exemptionSQL = `
SELECT x.year, x.homeowner, COALESCE(x.av, 0), COALESCE(r.rate, 0), COALESCE(y.equalizer, 0),
	COALESCE(y.homeowner_typical, 0)
FROM exemption x
LEFT JOIN tax_rate r ON r.year = x.year AND r.tax_code = x.tax_code
LEFT JOIN tax_year y ON y.year = x.year
WHERE x.pin = ? AND x.year BETWEEN ? AND ?`

// Exemptions returns the homeowner exemption on pin's bills for each tax year
// in w. It returns nil, and no error, when the database has no PTAXSIM data
// (live mode, or a database built before it was added), so a surface shows
// nothing rather than "no exemption".
func (e *Engine) Exemptions(ctx context.Context, pin string, w CoEWindow) (*Exemptions, error) {
	var tables int
	if err := e.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'table' AND name IN ('data_source', 'exemption', 'tax_rate', 'tax_year')`).Scan(&tables); err != nil {
		return nil, err
	}
	if tables < 4 {
		return nil, nil
	}
	x := &Exemptions{FirstYear: w.First, LastYear: w.Last, URL: w.URL}
	var version string
	err := e.db.QueryRowContext(ctx, exemptionSourceSQL).Scan(&version, &x.LatestYear)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("exemption source: %w", err)
	}
	x.Source = "PTAXSIM " + version

	byYear := map[int]ExemptionYear{}
	rows, err := e.db.QueryContext(ctx, exemptionSQL, pin, w.First, w.Last)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var y ExemptionYear
		var av, eq float64
		if err := rows.Scan(&y.Year, &y.HomeownerEAV, &av, &y.TaxRate, &eq, &y.TypicalEAV); err != nil {
			return nil, err
		}
		y.OnRecord, y.Homeowner = true, y.HomeownerEAV > 0
		if y.Homeowner {
			y.TaxRate, y.TypicalEAV = 0, 0
		} else {
			y.TaxOnTypical = taxOn(y.TypicalEAV, y.TaxRate, math.Round(av*eq))
		}
		byYear[y.Year] = y
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for yr := w.First; yr <= w.Last; yr++ {
		y, ok := byYear[yr]
		if !ok {
			y = ExemptionYear{Year: yr}
		}
		y.describe(x.Source, x.LatestYear)
		x.Years = append(x.Years, y)
	}
	return x, nil
}

// taxOn is the tax on exempt EAV at rate (percent), to the cent: the bill is
// taxable EAV × the composite rate, so EAV taken off it lowers the tax by
// exactly this. It is 0 when an input is missing or when the bill's EAV is
// too small for the whole amount to come off.
func taxOn(exempt, rate, eav float64) float64 {
	if exempt <= 0 || rate <= 0 || eav-exempt < minTaxableEAV {
		return 0
	}
	return math.Round(exempt*rate) / 100
}
