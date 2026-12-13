package views

import (
	"context"
	"encoding/json"
	"github.com/assessgap/assessgap/internal/county"

	"github.com/assessgap/assessgap/internal/i18n"
)

// DataPage is /data: Board of Review appeal results by year and class, with
// township and neighborhood CSVs. Ready is false while the tables load at
// startup, or if they couldn't be loaded.
type DataPage struct {
	Ready                    bool
	Years, First, Last       string // "2023–2025", "2023", "2025"
	Lead                     string // the county's two rates, in one sentence
	ByYear                   []DataRow
	ByClass                  []DataYear // latest year first
	TownshipCount, NbhdCount int
	// The CSVs' file names under /data/.
	Classes, Groups, Townships, Nbhds string
}

// DataYear is one tax year's rows by class group.
type DataYear struct {
	Year string
	Rows []DataRow
}

// DataRow is one group's appeals, self-filed and attorney-filed.
type DataRow struct {
	Label          string
	Self, Attorney DataCell
}

// DataCell is a group's appeal count and reduction rate; Reduced is "" under
// the floor of 50 appeals.
type DataCell struct {
	Appeals, Reduced string
}

// datasetJSON is schema.org Dataset JSON-LD for /data: the same title,
// description and files as the page. json.Marshal escapes <, > and &, so the
// result is safe inside <script>.
func datasetJSON(ctx context.Context, p DataPage) string {
	o := shareFrom(ctx).Origin
	type download struct {
		Type   string `json:"@type"`
		Format string `json:"encodingFormat"`
		URL    string `json:"contentUrl"`
		Name   string `json:"name"`
	}
	type org struct {
		Type string `json:"@type"`
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	type place struct {
		Type string `json:"@type"`
		Name string `json:"name"`
	}
	b, err := json.Marshal(struct {
		Context     string     `json:"@context"`
		Type        string     `json:"@type"`
		Name        string     `json:"name"`
		Description string     `json:"description"`
		URL         string     `json:"url"`
		Creator     org        `json:"creator"`
		Temporal    string     `json:"temporalCoverage"`
		Spatial     place      `json:"spatialCoverage"`
		BasedOn     string     `json:"isBasedOn"`
		Free        bool       `json:"isAccessibleForFree"`
		Keywords    []string   `json:"keywords"`
		Files       []download `json:"distribution"`
	}{
		"https://schema.org", "Dataset", DataTitle(ctx, p), p.Lead + " " + T(ctx, "frame.past_results") + " " + T(ctx, "data.caveat"), o + HrefString(ctx, county.Cook.Path("/data")),
		org{"Organization", "AssessGap LLC", o + "/"}, p.First + "/" + p.Last, place{"Place", "Cook County, Illinois"},
		BoardDatasetURL, true,
		[]string{"Cook County", "Board of Review", "property tax appeals", "assessment appeals"},
		[]download{
			{"DataDownload", "text/csv", o + county.Cook.Path("/data/") + p.Groups, "By class group"},
			{"DataDownload", "text/csv", o + county.Cook.Path("/data/") + p.Classes, "By class"},
			{"DataDownload", "text/csv", o + county.Cook.Path("/data/") + p.Townships, "By township"},
			{"DataDownload", "text/csv", o + county.Cook.Path("/data/") + p.Nbhds, "By neighborhood"},
		},
	})
	if err != nil {
		return ""
	}
	return `<script type="application/ld+json">` + string(b) + `</script>`
}

// DataTitle is /data's heading and dataset name.
func DataTitle(ctx context.Context, p DataPage) string {
	if p.Years == "" {
		return T(ctx, "data.title")
	}
	return T(ctx, "data.title_years", i18n.A("years", p.Years))
}

// BoardDatasetURL is the county's Board of Review appeals dataset, the
// source of every figure on /data.
const BoardDatasetURL = "https://datacatalog.cookcountyil.gov/d/7pny-nedm"

// DataCaveat is the selection-effects caveat, after PastResults on /data and
// in every CSV's header (which stays English); the page says it as the
// catalog's data.caveat.
const DataCaveat = "Owners choose whether to appeal, and attorneys choose which cases to take, so these rates describe the appeals that were filed. " +
	"They don't compare owners with attorneys, or say what an appeal from any one home would get."
