package comps

import (
	"slices"
	"sort"
)

// Thresholds are the engine's fixed cut points. The /methodology page shows
// them from here, so the page can't drift from the rules a report runs.
type Thresholds struct {
	InLine        float64 // within ±this of the median reads "in line"; from +this the evidence report may be offered
	StrongShare   float64 // share of similar homes assessed lower for the top group
	LowShare      float64 // below the median, the share that splits the two lower groups
	MinComparable int     // fewer similar homes: too few to compare
	MinEvidence   int     // lower-assessed homes the evidence report needs
	MaxEvidence   int     // lower-assessed homes a report lists
	LandTolerance float64 // land rate this far from the similar homes' median asks to verify
	SFPeers       int     // same-layout homes the building-size check needs
	SFHigh        float64 // building size above this × the layout median asks to verify
	SFLow         float64 // or below this ×
}

// CurrentThresholds returns the cut points every report uses.
func CurrentThresholds() Thresholds {
	return Thresholds{
		InLine: possibleGap, StrongShare: strongShare, LowShare: lowShare,
		MinComparable: minComparable, MinEvidence: minEvidence, MaxEvidence: maxEvidence,
		LandTolerance: landTolerance, SFPeers: minPeers, SFHigh: sfHighFactor, SFLow: sfLowFactor,
	}
}

// ClassGroup is one of the groups a widened search stays inside.
type ClassGroup struct {
	Name    string
	Classes []string // sorted
}

// ClassGroups lists the supported class groups, ordered by their lowest class.
func ClassGroups() []ClassGroup {
	by := map[string][]string{}
	for c, g := range classGroup {
		by[g] = append(by[g], c)
	}
	out := make([]ClassGroup, 0, len(by))
	for g, cs := range by {
		slices.Sort(cs)
		out = append(out, ClassGroup{g, cs})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Classes[0] < out[j].Classes[0] })
	return out
}
