package main

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// The Appeal Status Inquiry's advanced search is a GET form. Its results list,
// per docket and PIN, the appellant's last name, the attorney, the county,
// the township and the close date. We keep the docket, the PIN, whether an
// attorney is named, the township and the close date; never the name.
const asiURL = "https://ptab.illinois.gov/asi/AdvancedSearch.asp"

const asiPage = 500 // rows per results page (the form's DNR parameter)

// listing is one row of the search results.
type listing struct {
	Docket    string // "2024-00001"
	PIN       string // 14 digits
	Attorney  bool
	Township  string
	CloseDate string // as shown, M/D/YYYY
	TaxYear   int
}

func asiQuery(county string, year, offset int) string {
	v := url.Values{}
	for _, k := range []string{"LName", "FName", "AttyLName", "FirmName", "Township"} {
		v.Set(k, "")
	}
	v.Set("County", county)
	v.Set("TaxYR", strconv.Itoa(year))
	v.Set("Dockets", "C")
	v.Set("PIN", "Y")
	v.Set("DNR", strconv.Itoa(asiPage))
	v.Set("offset", strconv.Itoa(offset))
	return asiURL + "?" + v.Encode()
}

var (
	asiTotalRe = regexp.MustCompile(`(\d+) to (\d+) of (\d+) Records`)
	asiRowRe   = regexp.MustCompile(`(?s)<tr>\s*(<td[^>]*>.*?)</tr>`)
	asiCellRe  = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	tagRe      = regexp.MustCompile(`<[^>]*>`)
	docketRe   = regexp.MustCompile(`^(\d{4})-(\d{5})$`)
)

// parseASI reads one results page: its rows and the total record count.
func parseASI(page string, year int) ([]listing, int, error) {
	m := asiTotalRe.FindStringSubmatch(page)
	if m == nil {
		if strings.Contains(page, "No Records") || strings.Contains(page, "no records") {
			return nil, 0, nil
		}
		return nil, 0, fmt.Errorf("no record count on the page")
	}
	total, _ := strconv.Atoi(m[3])
	var out []listing
	for _, row := range asiRowRe.FindAllStringSubmatch(page, -1) {
		cells := asiCellRe.FindAllStringSubmatch(row[1], -1)
		if len(cells) != 7 {
			continue
		}
		text := make([]string, len(cells))
		for i, c := range cells {
			text[i] = strings.TrimSpace(html.UnescapeString(tagRe.ReplaceAllString(c[1], "")))
		}
		if !docketRe.MatchString(text[0]) {
			continue
		}
		// Cells: docket, PIN, last name (dropped), attorney, county, township, close date.
		out = append(out, listing{
			Docket: text[0], PIN: digits(text[1]), Attorney: text[3] != "",
			Township: text[5], CloseDate: text[6], TaxYear: year,
		})
	}
	return out, total, nil
}

// digits keeps only the digits of s.
func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
