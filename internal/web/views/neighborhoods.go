package views

import (
	"context"
	"github.com/assessgap/assessgap/internal/county"

	"github.com/assessgap/assessgap/internal/i18n"
)

// NbhdData is a neighborhood page (/townships/<township>/<code>): one
// Assessor neighborhood's Board of Review appeals and where its homes are.
type NbhdData struct {
	Code, Place            string
	Title, Desc            string // for search results: nbhdMeta in package web
	Township, TownshipSlug string
	Window                 TownshipWindow
	Homes                  string // houses and townhomes on record
	ProSe, Attorney        *TownshipAppeals
	ProSeReduced           int
	Munis, Zips            []PlaceRow
	NoMuni                 PlaceRow // homes with no municipality on record, when there are enough to list
}

// MinNbhdProSe is the fewest appeals by homeowners filing on their own, over
// the stats' three tax years, for a neighborhood to get a page (and a sitemap
// entry). At 50, the share that got a reduction is within about 14 points
// either way (a 95% interval at worst, a share near half), where the report
// already calls fewer than 20 "rough". On the 2026-12-05 serving database
// 635 of 850 neighborhoods qualify, holding 97% of the self-filed appeals.
const MinNbhdProSe = 50

// PlaceRow is one municipality or ZIP code and its share of the homes.
type PlaceRow struct{ Name, Homes, Share string }

// NbhdLink is one neighborhood page in its township's list: Appeals is N,
// the self-filed appeals, written out.
type NbhdLink struct {
	Code, Place, Path, Appeals string
	N                          int
}

// NbhdCrumbs are a neighborhood page's breadcrumbs.
func NbhdCrumbs(ctx context.Context, n NbhdData) []Crumb {
	return append(TownshipCrumbs(n.Township, n.TownshipSlug), Crumb{T(ctx, "nbhd.crumb", i18n.A("code", n.Code)), county.Cook.Path("/townships/") + n.TownshipSlug + "/" + n.Code})
}
