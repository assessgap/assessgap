package web

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/assessgap/assessgap/core"
	"github.com/assessgap/assessgap/core/store"
)

// TestVersion: /version names this binary's core and each publicly served
// county's database build (Lake's only once public); a database built before
// builds recorded one says null, and the site still serves.
func TestVersion(t *testing.T) {
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fix := core.Info{Tree: "fixture"}
	cook := &store.BuildInfo{ID: "fixture-cook", County: "il/cook", FirstYear: 2022, LastYear: 2026, BuiltAt: at, Core: fix}
	for _, c := range []struct {
		name string
		url  string
		want map[string]*store.BuildInfo
	}{
		{"cook and public lake", newCountiesSite(t, "", true).URL, map[string]*store.BuildInfo{
			"il/cook": cook,
			"il/lake": {ID: "fixture-lake", County: "il/lake", FirstYear: 2024, LastYear: 2026, BuiltAt: at, Core: fix},
		}},
		{"lake hidden until launch", newCountiesSite(t, "", false).URL, map[string]*store.BuildInfo{"il/cook": cook}},
		{"no build record", func() string { ts, _ := serveDB(t, servingDB(t, ServingTables)); return ts.URL }(),
			map[string]*store.BuildInfo{"il/cook": nil}},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, h, body := get(t, c.url+"/version")
			if status != 200 || h.Get("Content-Type") != "application/json" || h.Get("Cache-Control") != "no-store" {
				t.Fatalf("status %d, Content-Type %q, Cache-Control %q", status, h.Get("Content-Type"), h.Get("Cache-Control"))
			}
			var got version
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatalf("%v\n%s", err, body)
			}
			if got.Core != core.Version() || got.Core.Tree == "" {
				t.Errorf("core %+v, want %+v", got.Core, core.Version())
			}
			if !reflect.DeepEqual(got.Data, c.want) {
				t.Errorf("data:\n%s", body)
			}
			if status, _, body := get(t, c.url+"/healthz"); status != 200 {
				t.Errorf("/healthz %d: %s", status, body)
			}
		})
	}
}
