// Package comps compares a home's building assessed value per square foot with
// similar homes nearby in its Assessor neighborhood (land is valued separately,
// at a neighborhood rate) and sorts the result into internal tiers. It works
// only with assessed values (AV); it never estimates market value.
package comps

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
)

// Engine builds reports from a database produced by ingest.Build ("assessgap db sync").
type Engine struct {
	db  *sql.DB
	sc  Scheme
	sql queries

	// CachePools keeps each neighborhood's candidate pool in memory after the
	// first lookup. Turn it on for batch runs; leave it off for a long-lived
	// server where the database is refreshed underneath.
	CachePools bool

	mu    sync.Mutex
	pools map[poolKey][]Home
}

type poolKey struct {
	nbhd string
	year int
}

// New returns an Engine reading Cook County data from db.
func New(db *sql.DB) *Engine { return NewFor(db, Cook) }

// NewFor returns an Engine reading one county's data from db, compared by
// that county's scheme. Each county has its own database.
func NewFor(db *sql.DB, sc Scheme) *Engine {
	return &Engine{db: db, sc: sc, sql: sc.queries(), pools: map[poolKey][]Home{}}
}

// Scheme is the county scheme the engine compares by.
func (e *Engine) Scheme() Scheme { return e.sc }

// Report compares pin with similar homes for a tax year. year 0 means the
// latest year in which the PIN has an assessed value.
//
// Out-of-scope parcels get a Report with Unsupported set and a nil error.
// A PIN with no assessment for the year returns ErrNotFound.
func (e *Engine) Report(ctx context.Context, pin string, year int) (*Report, error) {
	if year == 0 {
		y, err := e.latestYear(ctx, pin)
		if err != nil {
			return nil, err
		}
		year = y
	}
	sub, err := e.loadSubject(ctx, pin, year)
	if err != nil {
		return nil, fmt.Errorf("load subject %s/%d: %w", pin, year, err)
	}
	r := &Report{
		PIN: pin, Year: year, Address: sub.Address, City: sub.City,
		Township: sub.Township, Nbhd: sub.Nbhd, Class: sub.Class,
		AVStage: e.sc.Stage.ElseName, Disclaimer: e.sc.Disclaimer,
	}
	if sub.First {
		r.AVStage = e.sc.Stage.UseName
	}
	if e.sc.Exemptions {
		if r.Exemptions, err = e.Exemptions(ctx, pin, CertificateOfError); err != nil {
			return nil, fmt.Errorf("exemptions %s: %w", pin, err)
		}
	}
	if u := e.sc.unsupported(sub, year); u.Text != "" {
		r.Unsupported, r.UnsupportedPhrase = u.Text, u.Phrase
		if e.sc.Sales && e.sc.SalesUnsupported {
			if r.Sales, err = e.loadSales(ctx, pin); err != nil {
				return nil, fmt.Errorf("sales: %w", err)
			}
		}
		return r, nil
	}
	subject := sub.Home
	r.Subject = &subject

	pool, err := e.loadPool(ctx, sub.Nbhd, year)
	if err != nil {
		return nil, fmt.Errorf("load pool %s/%d: %w", sub.Nbhd, year, err)
	}
	comps, search := e.sc.Params.SelectCompsIn(e.sc, subject, pool)
	st := computeStats(subject, comps)
	r.Comps, r.Search, r.Stats = comps, &search, &st
	r.Evidence = evidenceComps(e.sc, subject, comps)
	r.Verdict, r.Reasons, r.ReasonPhrases = decide(e.sc, r)
	r.Flags, r.OnFile = e.sc.Checks(subject, pool, comps, year)

	if e.sc.NbhdOutcomes {
		if r.NbhdAppeals, err = e.loadNbhdStats(ctx, sub.Nbhd); err != nil {
			return nil, fmt.Errorf("nbhd stats: %w", err)
		}
	}
	if e.sc.Sales {
		if r.Sales, err = e.loadSales(ctx, pin); err != nil {
			return nil, fmt.Errorf("sales: %w", err)
		}
	}
	if e.sc.RecentSale {
		r.RecentSale = RecentSaleIn(r.Sales, year)
	}
	return r, nil
}

// RecentSaleIn is the latest recorded sale dated from January 1 of the year
// before through the end of the assessment year: the window the Lake Board's
// rule names, a sale "within twelve (12) months of the January 1" assessment
// date (2026 Rules, p. 6). nil when none is. Stated as a fact; nothing is
// computed from it. sales must be newest first. Exported so the pages can
// judge the same sales against the coming appeal's year.
func RecentSaleIn(sales []Sale, year int) *Sale {
	from, to := fmt.Sprintf("%d-01-01", year-1), fmt.Sprintf("%d-12-31", year)
	for _, s := range sales {
		if s.Date >= from && s.Date <= to {
			found := s
			return &found
		}
	}
	return nil
}

// unsupported explains why a subject can't be compared, or returns "".
func (sc Scheme) unsupported(s subjectRow, year int) Wording {
	valuer := sub("valuer", sc.valuerPhrase())
	switch {
	case !sc.InScope(s.Class):
		return sc.Unsupported(s.Class)
	case s.Hold != "" && sc.HoldReason != nil:
		return sc.HoldReason(s.Hold, s.Township, s.Home, year)
	case !s.HasChars:
		return wording("No building characteristics on record for this PIN.", ph("engine.unsupported.no_chars"))
	case s.NumCards > 1:
		return wording("This property has more than one building on record. We can't check those yet.",
			ph("engine.unsupported.multi_card"))
	case s.BldgSF <= 0:
		return wording("No building square footage on record for this PIN. Please verify your home's details with the "+sc.Valuer+".",
			ph("engine.unsupported.no_sqft", valuer))
	case s.AV <= 0:
		return wording(fmt.Sprintf("No assessed value on record for tax year %d.", year),
			ph("engine.unsupported.no_av", arg("year", KindInt, year)))
	case !s.HasSplit:
		return wording(fmt.Sprintf("The %s's tax year %d record for this PIN doesn't split the assessed value into "+
			"building and land, so the building can't be compared with similar homes.", sc.Valuer, year),
			ph("engine.unsupported.no_split", valuer, arg("year", KindInt, year)))
	case s.Nbhd == "":
		return wording("No "+capitalize(sc.Valuer)+" neighborhood on record for this PIN.",
			ph("engine.unsupported.no_nbhd", arg("valuer", KindCap, sc.valuerPhrase())))
	}
	return Wording{}
}

// valuerPhrase is the scheme's Valuer, an office's name.
func (sc Scheme) valuerPhrase() Phrase {
	switch sc.Valuer {
	case "Assessor":
		return ph("engine.valuer.assessor")
	case "Township Assessor":
		return ph("engine.valuer.township_assessor")
	}
	return alone(KindText, sc.Valuer)
}
