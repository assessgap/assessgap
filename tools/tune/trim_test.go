package main

import (
	"reflect"
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
)

// TestTukeyTrim: quartiles 10 and 12 (interquartile range 2) keep rates
// from 7 to 15, so 2 and 30 go and the order of the rest stays.
func TestTukeyTrim(t *testing.T) {
	var cs []comps.Comp
	for _, v := range []float64{30, 11, 10, 2, 12, 10, 12, 11} {
		cs = append(cs, comps.Comp{Home: comps.Home{BldgAVPerSF: v}})
	}
	var got []float64
	for _, c := range TukeyTrim(cs) {
		got = append(got, c.BldgAVPerSF)
	}
	if want := []float64{11, 10, 12, 10, 12, 11}; !reflect.DeepEqual(got, want) {
		t.Errorf("TukeyTrim kept %v, want %v", got, want)
	}
}
