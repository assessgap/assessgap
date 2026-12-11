package views

import (
	"context"
	"slices"
)

// Lake County, Illinois's pages (internal/web/lake.go): hidden until launch.

// lakeNavKeys are the catalog keys of lakeNavLinks' labels, by section.
var lakeNavKeys = map[string]string{"check": "lake.check_home", "lake-townships": "lake.townships"}

// lakeNav is lakeNavLinks with their labels in the page's language.
func lakeNav(ctx context.Context) []navLink {
	out := slices.Clone(lakeNavLinks)
	for i, l := range out {
		if k, ok := lakeNavKeys[l.Section]; ok {
			out[i].Label = T(ctx, k)
		}
	}
	return out
}

// LakeStand is the Lake check's first screen: where the home stands.
type LakeStand struct {
	FlowHead
	Pre, Gap, Post, Fact, Detail string
	HasChart                     bool
	Chart                        Chart
	// Year says which values are compared; Sale is the recent qualified sale,
	// as a fact, or "".
	Year, Sale            string
	Record                string // the assessed value and size, as the county has them
	Window                FlowStatus
	Township, TownshipURL string
	Next, NextText        string
}

// LakeFile is the Lake check's second screen: the published procedure.
type LakeFile struct {
	FlowHead
	Window FlowStatus
	Intro  string // for a home not above similar homes: what the comparison shows
	Steps  []Todo
	// Homes are the evidence report's most similar homes, lower and higher
	// alike, most similar first (City holds the rate and the comparison).
	Homes  []LakeMatch
	Report Todo // the evidence report; zero when the home has none
}

// LakeMatch is one Lake search result.
type LakeMatch struct {
	URL, Address, City, PIN string
}

// LakeTownship is a Lake township's page.
type LakeTownship struct {
	Name, Slug         string
	Level, LevelURL    string // the level of assessment, stated once, and the county's page that states it
	Window             FlowStatus
	Session            int
	NonReporting       bool
	DatesURL, RulesURL string
}
