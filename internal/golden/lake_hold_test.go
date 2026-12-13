package golden_test

import (
	"context"
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/fixture"
)

// TestLakeHeldNotComparables: the homes comps.Lake holds (the synthetic Cuba,
// rebuilt and 100 sq ft homes in Ela's 1504250) are no comparable for anyone,
// on the served roll and the backtest's 2025 pre-Board roll (where each has a
// value, so only the hold keeps it out), so none can move a median; the
// neighborhood's real homes are.
func TestLakeHeldNotComparables(t *testing.T) {
	ctx := context.Background()
	for _, sc := range []struct {
		name string
		sc   comps.Scheme
		year int
	}{{"served", comps.Lake, 2026}, {"backtest", comps.LakePreBoard(), 2025}} {
		t.Run(sc.name, func(t *testing.T) {
			pool, err := comps.NewFor(fixture.OpenLake(t), sc.sc).Pool(ctx, "1504250", sc.year)
			if err != nil {
				t.Fatal(err)
			}
			// A home with a building rate can be a comparable; one without
			// never is.
			in := map[string]bool{}
			for _, h := range pool {
				in[h.PIN] = h.BldgAVPerSF > 0
			}
			for _, pin := range []string{"9900000001", "9900000002", "9900000003"} {
				if in[pin] {
					t.Errorf("held home %s is a candidate comparable", pin)
				}
			}
			if !in["1404104011"] || !in["1404104006"] {
				t.Errorf("real homes missing from the pool (%d homes)", len(pool))
			}
		})
	}
}
