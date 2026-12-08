package comps

import (
	"slices"
	"sort"
)

// Thresholds are the engine's fixed cut points. The /methodology page shows
// them from here, so the page can't drift from the rules a report runs.
type Thresholds struct {
	InLine        float64 // within ±this of the median reads "in line"; from +this the guided check may go on to the filing steps
	StrongShare   float64 // share of similar homes assessed lower for the top group
	LowShare      float64 // below the median, the share that splits the two lower groups
	MinComparable int     // fewer similar homes: too few to compare
	MinEvidence   int     // lower-assessed homes the upper tiers need
	MaxEvidence   int     // lower-assessed homes a report lists
	LandTolerance float64 // land rate this far from the similar homes' median asks to verify
	MinPeers      int     // peers a please-verify check against peers needs (building size, baths, basement finish, central air)
	SFHigh        float64 // building size above this × the layout median asks to verify
	SFLow         float64 // or below this ×
	BathsAbove    float64 // baths this far above the layout median ask to verify
	MostShare     float64 // "most similar homes" for the basement-finish and central-air checks
}

// CurrentThresholds returns the cut points every report uses.
func CurrentThresholds() Thresholds {
	return Thresholds{
		InLine: possibleGap, StrongShare: strongShare, LowShare: lowShare,
		MinComparable: minComparable, MinEvidence: minEvidence, MaxEvidence: maxEvidence,
		LandTolerance: landTolerance, MinPeers: minPeers, SFHigh: sfHighFactor, SFLow: sfLowFactor,
		BathsAbove: bathsAbove, MostShare: mostShare,
	}
}

// GroupClasses is one of the groups a widened search stays inside.
type GroupClasses struct {
	Name    string
	Classes []string // sorted
}

// ClassGroups lists the supported class groups, ordered by their lowest class.
func ClassGroups() []GroupClasses {
	by := map[string][]string{}
	for c, g := range classGroup {
		by[g] = append(by[g], c)
	}
	out := make([]GroupClasses, 0, len(by))
	for g, cs := range by {
		slices.Sort(cs)
		out = append(out, GroupClasses{g, cs})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Classes[0] < out[j].Classes[0] })
	return out
}
