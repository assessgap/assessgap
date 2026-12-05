package views

import "strings"

// Methodology is the /methodology page's data: the selection rules from
// comps and the backtest figures from internal/web/methodology.json, all
// formatted. The template types no figure of its own.
type Methodology struct {
	Steps       []MethodStep
	MinComps    int // fewer similar homes than this widens the search
	MaxComps    int // the most similar this many are kept
	ClassGroups []MethodClassGroup
	Score       []MethodTerm // the similarity score, term by term
	MilesWeight string       // "4": points per mile, the largest weight
	MilesCap    string       // "1 mile"
	SizeWeight  string       // "1 point": per 100% difference in building size

	InLine        string // "1%"
	StrongShare   string // "three quarters"
	LowShare      string // "a quarter"
	MinComparable int
	MinEvidence   int
	MaxEvidence   int
	LandTolerance string // "1%"
	MinPeers      int
	SFHigh        string // "1.5 times"

	TuningYears     string // "2023 and 2024"
	TuningYearsAbbr string // "2023–24"
	TuningYearsCSV  string // "2023,2024", as the backtest command takes them
	HoldoutYear     int
	TuningAppeals   string // "368,881"
	HoldoutAppeals  string
	ProSe           MethodAUC
	Attorney        MethodAUC
	Groups          []MethodGroup
	OfferedShare    string // "38.7%"
	OfferedN        string
	OfferedOf       string
	FlagBase        [2]string // self-filed reduction rate, tuning and holdout
	Flags           []MethodFlag
	FlagMinN        int // flagged appeals needed in each period to state a lift

	Sources []MethodSource
	Repo    string
}

// lower starts s with a lowercase letter, for a label used mid-sentence.
func lower(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// MethodStep is one search step: which homes it admits.
type MethodStep struct {
	N       int    // 1-based
	Class   string // "Same class" or "Same class group"
	Size    string // "±25%"
	Age     string // "±15 years"
	Widened bool
}

// MethodClassGroup is a class group and its classes ("202, 203, 204, 234").
type MethodClassGroup struct{ Name, Classes string }

// MethodTerm is one term of the similarity score.
type MethodTerm struct{ What, Points string }

// MethodAUC is one filer type's measured separation.
type MethodAUC struct {
	N          string // appeals scored
	Rank       string // "0.819", the holdout year on its own records
	RankLow    string // its 95% interval
	RankHigh   string
	Per100     string // "82": the same, as times out of 100
	Latest     string // the same appeals on today's records, as published before 2026-12-02
	Previous   string // the method used before 2026-11-26, on today's records
	Gain       string // "+0.028": Latest − Previous
	GainLow    string
	GainHigh   string
	TuningN    string
	TuningRank string
}

// MethodGroup is one of the five groups the reports quote.
type MethodGroup struct {
	Gap, Share  string // "At least 1% above the median", "higher than at least three quarters of them"
	ProSeN      string
	ProSeShare  string // of self-filed appeals with 3+ similar homes
	ProSeWin    string // "92.2%"
	About       string // "92%": as a report quotes it
	AttorneyN   string
	AttorneyWin string
	TuningWin   string
}

// MethodFlag is one please-verify check, measured on self-filed appeals.
type MethodFlag struct {
	Name     string
	Rule     string
	Measured bool // enough flagged appeals in both periods to state a lift
	Tuning   MethodFlagResult
	Holdout  MethodFlagResult
}

// MethodFlagResult is one period's figures for a check.
type MethodFlagResult struct{ Flagged, FlaggedRate, OtherRate, Lift string }

// MethodSource is a committed results file and what it holds.
type MethodSource struct{ Path, What string }

// stepTile draws a widened search step on stone, the first on white.
func stepTile(widened bool) CardKind {
	if widened {
		return TileMuted
	}
	return Tile
}
