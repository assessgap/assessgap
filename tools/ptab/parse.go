package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Decision is what the parser reads from one PTAB decision. Rates are
// improvement AV per square foot of living (or building) area, as the
// decisions state them; 0 means not found.
type Decision struct {
	Docket        string `json:"docket"` // "22-00001"
	PIN           string `json:"pin"`
	TaxYear       int    `json:"tax_year"`
	Municipality  string `json:"municipality,omitempty"`
	Township      string `json:"township,omitempty"`
	Class         string `json:"class,omitempty"` // "2-78"
	Settlement    bool   `json:"settlement,omitempty"`
	Equity        bool   `json:"equity,omitempty"`        // the appeal's basis includes improvement inequity
	Overvaluation bool   `json:"overvaluation,omitempty"` // includes market value (sales, an appraisal, a purchase)
	Outcome       string `json:"outcome"`                 // "no_change", "reduction", "increase" or ""

	SubjectSF     float64 `json:"subject_sf,omitempty"`
	SubjectAge    int     `json:"subject_age,omitempty"`
	SubjectImpr   float64 `json:"subject_impr,omitempty"` // improvement AV before the decision
	SubjectRate   float64 `json:"subject_rate,omitempty"` // its AV per sq ft
	BoardTotal    float64 `json:"board_total,omitempty"`  // the Board of Review's total, before
	FinalLand     float64 `json:"final_land,omitempty"`   // PTAB's decision
	FinalImpr     float64 `json:"final_impr,omitempty"`
	FinalTotal    float64 `json:"final_total,omitempty"`
	RequestedImpr float64 `json:"requested_impr,omitempty"`

	AppellantComps int        `json:"appellant_comps,omitempty"`
	AppellantRange [2]float64 `json:"appellant_range,omitempty"`
	BoardComps     int        `json:"board_comps,omitempty"`
	BoardRange     [2]float64 `json:"board_range,omitempty"`
	SameNbhd       bool       `json:"same_nbhd,omitempty"` // the decision says the comps share the neighborhood code

	BestAppellant []int      `json:"best_appellant,omitempty"` // comparable numbers PTAB called best
	BestBoard     []int      `json:"best_board,omitempty"`
	BestRange     [2]float64 `json:"best_range,omitempty"`
	Position      string     `json:"position,omitempty"`    // the subject's rate against the best range: "above", "within", "below"
	LessWeight    []string   `json:"less_weight,omitempty"` // why comps got less weight, as keywords
	CompPINs      int        `json:"comp_pins,omitempty"`   // other PINs printed in the decision
}

var (
	wsRe        = regexp.MustCompile(`[\s\x{00A0}]+`)
	digitDashRe = regexp.MustCompile(`(\d|R) - (\d|R)`)
	dollarRe    = regexp.MustCompile(`\$ (\d)`)
	splitNumRe  = regexp.MustCompile(`(\$[\d,]*\d,\d{0,2}) (\d{1,2}\b)`)
	pageHeadRe  = regexp.MustCompile(`(?:PTAB/\S+ )?(?:\d+ of \d+ )?Docket No: \S+ `)
	docketTxtRe = regexp.MustCompile(`DOCKET NO\.: ?(\d\d)-(\d{5})\.\d{3}-R-\d`)
	parcelRe    = regexp.MustCompile(`PARCEL NO\.: ?(\d\d-\d\d-\d{3}-\d{3}-\d{4})`)
	taxYearRe   = regexp.MustCompile(`assessment for the (\d{4}) tax year`)
	outcomeRe   = regexp.MustCompile(`(?i)hereby finds (no change|a reduction|an increase)`)
	finalRe     = regexp.MustCompile(`LAND: ?\$ ?([\d,]+) IMPR\.: ?\$ ?([\d,]+) TOTAL: ?\$ ?([\d,]+)`)
	sfRe        = regexp.MustCompile(`(?:containing|with|has|of|totaling|comprising) (?:approximately |a total of )?([\d,]{3,}) (?:square feet|sq\.? ?ft\.?) of (?:living|building|gross building) area`)
	ageRe       = regexp.MustCompile(`(?:approximately )(\d+)[- ]years?[- ]old|(\d+)[- ]year[- ]old`)
	locRe       = regexp.MustCompile(`located in ([A-Z][A-Za-z .'-]*?), ([A-Z][A-Za-z ]*?) Township, Cook County`)
	locTownRe   = regexp.MustCompile(`located in ([A-Z][A-Za-z ]*?) Township, Cook County`)
	classRe     = regexp.MustCompile(`(?i)(?:classified as|is|is \d+) a class (\d-\d\d) property`)
	subjImprRe  = regexp.MustCompile(`improvement assessment (?:of )?\$([\d,]+),? or \$([\d.]+) per (?:1 )?(?:living |improvement )?(?:square f(?:oo|ee)t|sq\.? ?ft)`)
	subjRateRe  = regexp.MustCompile(`subject(?:'s)? improvement assessment of \$([\d.]+) per (?:1 )?(?:living |improvement )?(?:square f(?:oo|ee)t|sq\.? ?ft)`)
	boardTotRe  = regexp.MustCompile(`disclosing the total assessment for the subject of \$([\d,]+)`)
	requestRe   = regexp.MustCompile(`requested (?:that )?the subject(?:'s|’s) improvement assessment be reduced to \$([\d,]+)`)
	rateRangeRe = regexp.MustCompile(`(?:from|between) \$([\d.]+) (?:to|and) \$([\d.]+),? per (?:1 )?(?:living |improvement )?(?:square f(?:oo|ee)t|sq\.? ?ft)`)
	countRe     = regexp.MustCompile(`(?i)(?:submitted|presented|offered|introduced|proposed|provided)(?: information on| data on| evidence on| evidence of)? (one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|\d+) (?:[a-z0-9 -]{0,40}?)(?:comparables|comparable properties|properties)`)
	bestRe      = regexp.MustCompile(`(?i)(?:finds|find) (?:that )?the best (?:evidence of (?:assessment )?(?:equity|uniformity)|comparables?)[^.]*?(?:to be|includes?|are|is|consists? of|were)\b([^.]*(?:\.\d[^.]*)*)\.`)
	numsRe      = regexp.MustCompile(`#\s?(\d+)`)
	posRe       = regexp.MustCompile(`(?i)(?:falls|fall|is|are|lies|sits) (?:well |slightly |just )?(above|within|below) (?:the range|this range|that range|the (?:two |three |four )?best|both|each|all)|(exceeds) the (?:high end|top|upper end) of|is (bracketed) by`)
	bestRateRe  = regexp.MustCompile(`\$([\d.]+) (?:to|and) \$([\d.]+)(?:,)? per (?:1 )?(?:living |improvement )?(?:square f(?:oo|ee)t|sq\.? ?ft)`)
	posPSFRe    = regexp.MustCompile(`(?i)(above|within|below) the range (?:on|of) (?:a|the) per[ -](?:living |improvement )?square[ -]f(?:oo|ee)t`)
	pinAnyRe    = regexp.MustCompile(`\b\d\d-\d\d-\d{3}-\d{3}-\d{4}\b`)
	sentenceRe  = regexp.MustCompile(`[^.]*(?:less weight|diminished weight|little weight|reduced weight|not given (?:any |much )?weight)[^.]*\.`)
)

var numberWords = map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7,
	"eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15}

// normalize joins the decision into one line with single spaces, without
// the per-page headers and footers, and with straight apostrophes.
func normalize(txt string) string {
	txt = strings.ReplaceAll(txt, "\f", " ")
	txt = strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`).Replace(txt)
	t := wsRe.ReplaceAllString(txt, " ")
	// Tab-set header fields come out as "22 - 00001.001 - R - 1" and
	// "$ 9,85 4"; join the pieces of a docket, PIN or amount.
	t = digitDashRe.ReplaceAllString(digitDashRe.ReplaceAllString(t, "$1-$2"), "$1-$2")
	t = dollarRe.ReplaceAllString(t, "$$$1")
	for i := 0; i < 3; i++ {
		t = splitNumRe.ReplaceAllString(t, "$1$2")
	}
	t = pageHeadRe.ReplaceAllString(t, "")
	return strings.TrimSpace(t)
}

func money(s string) float64 {
	v, _ := strconv.ParseFloat(strings.NewReplacer(",", "", " ", "").Replace(s), 64)
	return v
}

func parseDecision(txt string) Decision {
	t := normalize(txt)
	var d Decision
	if m := docketTxtRe.FindStringSubmatch(t); m != nil {
		d.Docket = m[1] + "-" + m[2]
	}
	if m := parcelRe.FindStringSubmatch(t); m != nil {
		d.PIN = digits(m[1])
	}
	if m := taxYearRe.FindStringSubmatch(t); m != nil {
		d.TaxYear, _ = strconv.Atoi(m[1])
	}
	if m := outcomeRe.FindStringSubmatch(t); m != nil {
		d.Outcome = map[string]string{"no change": "no_change", "a reduction": "reduction", "an increase": "increase"}[strings.ToLower(m[1])]
	}
	if m := finalRe.FindStringSubmatch(t); m != nil {
		d.FinalLand, d.FinalImpr, d.FinalTotal = money(m[1]), money(m[2]), money(m[3])
	}
	low := strings.ToLower(t)
	d.Settlement = strings.Contains(low, "reached an agreement") || strings.Contains(low, "agreement of the parties")
	d.Equity = regexp.MustCompile(`contends? (?:assessment )?(?:inequity|lack of uniformity)|inequity (?:regarding|in) the improvement|assessment inequity`).MatchString(low)
	d.Overvaluation = regexp.MustCompile(`contends? overvaluation|market value|recent sale|appraisal`).MatchString(low)

	if m := sfRe.FindStringSubmatch(t); m != nil {
		d.SubjectSF = money(m[1])
	}
	if m := ageRe.FindStringSubmatch(t); m != nil {
		d.SubjectAge, _ = strconv.Atoi(m[1] + m[2])
	}
	if m := locRe.FindStringSubmatch(t); m != nil {
		d.Municipality, d.Township = m[1], m[2]
	} else if m := locTownRe.FindStringSubmatch(t); m != nil {
		d.Township = m[1]
	}
	if m := classRe.FindStringSubmatch(t); m != nil {
		d.Class = m[1]
	}
	if m := boardTotRe.FindStringSubmatch(t); m != nil {
		d.BoardTotal = money(m[1])
	}
	if m := requestRe.FindStringSubmatch(t); m != nil {
		d.RequestedImpr = money(m[1])
	}
	// The subject's own figures: the first "improvement assessment of $X or
	// $Y per square foot" said of the subject, not of a comparable.
	for _, m := range subjImprRe.FindAllStringSubmatchIndex(t, -1) {
		before := strings.ToLower(t[max(0, m[0]-90):m[0]])
		if strings.Contains(before, "subject") && !strings.Contains(before, "comparable") {
			d.SubjectImpr = money(t[m[2]:m[3]])
			d.SubjectRate, _ = strconv.ParseFloat(t[m[4]:m[5]], 64)
			break
		}
	}
	if d.SubjectRate == 0 {
		if m := subjRateRe.FindStringSubmatch(t); m != nil {
			d.SubjectRate, _ = strconv.ParseFloat(m[1], 64)
		}
	}

	// Sections: the appellant's evidence, the board of review's, the conclusion.
	concl := strings.Index(t, "Conclusion of Law")
	boardAt := strings.Index(low, "the board of review submitted")
	if concl < 0 {
		concl = len(t)
	}
	if boardAt < 0 || boardAt > concl {
		boardAt = concl
	}
	appSec, boardSec, conclSec := t[:boardAt], t[boardAt:concl], t[concl:]
	d.AppellantComps, d.AppellantRange = compsIn(appSec)
	d.BoardComps, d.BoardRange = compsIn(boardSec)
	d.SameNbhd = strings.Contains(low, "same assessment neighborhood code") || strings.Contains(low, "same neighborhood code")

	if m := bestRe.FindStringSubmatchIndex(conclSec); m != nil {
		d.BestAppellant, d.BestBoard = bestLists(conclSec[m[2]:m[3]])
	}
	// The position sentence ("falls above the range established by the best
	// comparables"); the best range is the last range stated before it.
	if p := posRe.FindStringSubmatchIndex(conclSec); p != nil {
		switch {
		case p[2] >= 0:
			d.Position = strings.ToLower(conclSec[p[2]:p[3]])
		case p[4] >= 0:
			d.Position = "above" // "exceeds the high end of this range"
		default:
			d.Position = "within" // "is bracketed by"
		}
		sentenceEnd := strings.Index(conclSec[p[1]:], ". ")
		if sentenceEnd < 0 {
			sentenceEnd = len(conclSec) - p[1]
		}
		if q := posPSFRe.FindStringSubmatch(conclSec[p[0] : p[1]+sentenceEnd]); q != nil {
			d.Position = strings.ToLower(q[1]) // "within the range of the total … but below the range on a per square foot basis"
		}
		if rs := bestRateRe.FindAllStringSubmatch(conclSec[:p[0]], -1); len(rs) > 0 {
			r := rs[len(rs)-1]
			d.BestRange[0], _ = strconv.ParseFloat(r[1], 64)
			d.BestRange[1], _ = strconv.ParseFloat(r[2], 64)
		} else if rs := regexp.MustCompile(`improvement assessments? of \$[\d,]+ or \$([\d.]+) per`).FindAllStringSubmatch(conclSec[:p[0]], -1); len(rs) > 0 &&
			len(d.BestAppellant)+len(d.BestBoard) == 1 {
			v, _ := strconv.ParseFloat(rs[len(rs)-1][1], 64)
			d.BestRange = [2]float64{v, v}
		}
	}
	d.LessWeight = lessWeight(conclSec)
	others := map[string]bool{}
	for _, p := range pinAnyRe.FindAllString(t, -1) {
		if digits(p) != d.PIN {
			others[p] = true
		}
	}
	d.CompPINs = len(others)
	return d
}

// compsIn reads a party's comparable count and AV-per-sq-ft range.
func compsIn(sec string) (int, [2]float64) {
	n := 0
	if m := countRe.FindStringSubmatch(sec); m != nil {
		if v, ok := numberWords[strings.ToLower(m[1])]; ok {
			n = v
		} else {
			n, _ = strconv.Atoi(m[1])
		}
	}
	var r [2]float64
	if m := rateRangeRe.FindStringSubmatch(sec); m != nil {
		r[0], _ = strconv.ParseFloat(m[1], 64)
		r[1], _ = strconv.ParseFloat(m[2], 64)
	}
	return n, r
}

// bestLists splits "appellant's comparables #1 and #3 and board of review
// comparable #2" into the two parties' numbers.
func bestLists(s string) (app, board []int) {
	low := strings.ToLower(s)
	ai := strings.Index(low, "appellant")
	bi := strings.Index(low, "board of review")
	take := func(from, to int) []int {
		if from < 0 {
			return nil
		}
		if to < from {
			to = len(s)
		}
		var out []int
		for _, m := range numsRe.FindAllStringSubmatch(s[from:to], -1) {
			v, _ := strconv.Atoi(m[1])
			out = append(out, v)
		}
		return out
	}
	switch {
	case ai >= 0 && bi >= 0 && ai < bi:
		return take(ai, bi), take(bi, len(s))
	case ai >= 0 && bi >= 0:
		return take(ai, len(s)), take(bi, ai)
	case ai >= 0:
		return take(ai, len(s)), nil
	case bi >= 0:
		return nil, take(bi, len(s))
	}
	return nil, nil
}

// lessWeight tags the reasons the conclusion gives for discounting comps.
func lessWeight(concl string) []string {
	tags := map[string]bool{}
	keys := []struct{ tag, re string }{
		{"size", `size|smaller|larger|square f`},
		{"age", `\bage\b|older|newer|years old`},
		{"basement", `basement|foundation|slab|crawl`},
		{"air", `air[ -]condition|central air`},
		{"garage", `garage`},
		{"location", `location|proximity|distance|miles?\b|far\b|neighborhood|different town`},
		{"class", `class`},
		{"design", `design|story|style|exterior|construction`},
		{"outlier", `outlier`},
		{"baths", `bath`},
		{"sale", `\bsale|sold`},
	}
	for _, s := range sentenceRe.FindAllString(strings.ToLower(concl), -1) {
		for _, k := range keys {
			if regexp.MustCompile(k.re).MatchString(s) {
				tags[k.tag] = true
			}
		}
	}
	var out []string
	for k := range tags {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func decisionsPath(dir string) string { return filepath.Join(dir, "decisions.jsonl") }

// runParse parses every txt/DOCKET.txt into decisions.jsonl.
func runParse(dir string) error {
	names, err := filepath.Glob(filepath.Join(dir, "txt", "*.txt"))
	if err != nil {
		return err
	}
	sort.Strings(names)
	f, err := os.Create(decisionsPath(dir))
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	counts := map[string]int{}
	for _, p := range names {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		d := parseDecision(string(b))
		if d.Docket == "" {
			d.Docket = strings.TrimPrefix(strings.TrimSuffix(filepath.Base(p), ".txt"), "20")
		}
		line, err := json.Marshal(d)
		if err != nil {
			return err
		}
		if _, err := w.Write(append(line, '\n')); err != nil {
			return err
		}
		counts[kindOf(d)]++
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		log.Printf("%-28s %d", k, counts[k])
	}
	log.Printf("parsed %d decisions into %s", len(names), decisionsPath(dir))
	return nil
}

// kindOf groups a decision for counting.
func kindOf(d Decision) string {
	switch {
	case d.Settlement:
		return "settlement"
	case d.Outcome == "":
		return "no outcome (dismissed or other)"
	case d.Equity && !d.Overvaluation:
		return "equity " + d.Outcome
	case d.Equity:
		return "equity+market " + d.Outcome
	case d.Overvaluation:
		return "market " + d.Outcome
	}
	return "other " + d.Outcome
}

func readDecisions(dir string) ([]Decision, error) {
	b, err := os.ReadFile(decisionsPath(dir))
	if err != nil {
		return nil, err
	}
	var out []Decision
	for i, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var d Decision
		if err := json.Unmarshal([]byte(line), &d); err != nil {
			return nil, fmt.Errorf("decisions line %d: %w", i+1, err)
		}
		out = append(out, d)
	}
	return out, nil
}
