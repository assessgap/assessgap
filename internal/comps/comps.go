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
		AVStage: e.sc.Stage.EarlierName, Disclaimer: e.sc.Disclaimer,
	}
	if sub.Later {
		r.AVStage = e.sc.Stage.LaterName
	}
	if e.sc.Exemptions {
		if r.Exemptions, err = e.Exemptions(ctx, pin, CertificateOfError); err != nil {
			return nil, fmt.Errorf("exemptions %s: %w", pin, err)
		}
	}
	if r.Unsupported = e.sc.unsupported(sub, year); r.Unsupported != "" {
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
	r.Verdict, r.Reasons = decide(e.sc, r)
	if e.sc.PeerChecks {
		r.Flags = DataFlags(subject, pool, comps, year)
		r.OnFile = onFile(subject, pool, comps, r.Flags)
	} else {
		// Without peers to check against, only the record's own checks.
		r.Flags = characteristicFlags(subject, pool, year)
	}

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
	return r, nil
}

// unsupported explains why a subject can't be compared, or returns "".
func (sc Scheme) unsupported(s subjectRow, year int) string {
	switch {
	case !sc.InScope(s.Class):
		return sc.Unsupported(s.Class)
	case !s.HasChars:
		return "No building characteristics on record for this PIN."
	case s.NumCards > 1:
		return "This property has more than one building on record. We can't check those yet."
	case s.BldgSF <= 0:
		return "No building square footage on record for this PIN. Please verify your home's details with the " + sc.Valuer + "."
	case s.AV <= 0:
		return fmt.Sprintf("No assessed value on record for tax year %d.", year)
	case !s.HasSplit:
		return fmt.Sprintf("The %s's tax year %d record for this PIN doesn't split the assessed value into "+
			"building and land, so the building can't be compared with similar homes.", sc.Valuer, year)
	case s.Nbhd == "":
		return "No " + capitalize(sc.Valuer) + " neighborhood on record for this PIN."
	}
	return ""
}
