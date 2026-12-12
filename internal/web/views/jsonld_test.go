package views

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// TestJSONLD: every guide's Article carries a dateModified equal to its
// visible "checked" date (so a stale schema date can't claim freshness), and
// the home and About pages' data name the publisher and the site.
func TestJSONLD(t *testing.T) {
	ctx := WithShare(context.Background(), Share{Origin: "https://assessgap.com"})
	parse := func(s string) map[string]any {
		t.Helper()
		s = strings.TrimSuffix(strings.TrimPrefix(s, `<script type="application/ld+json">`), `</script>`)
		var v map[string]any
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			t.Fatalf("%v: %s", err, s)
		}
		return v
	}
	months := map[string]string{"November": "11", "December": "12"}
	for _, g := range Guides {
		a := parse(articleJSON(ctx, g))
		f := strings.Fields(strings.ReplaceAll(g.Checked, ",", ""))
		if len(f) != 3 || months[f[0]] == "" {
			t.Fatalf("%s: checked %q isn't a date this test reads", g.Slug, g.Checked)
		}
		want := f[2] + "-" + months[f[0]] + "-" + strings.Repeat("0", 2-len(f[1])) + f[1]
		if a["@type"] != "Article" || a["dateModified"] != want || a["url"] != "https://assessgap.com/il/cook/guides/"+g.Slug || a["headline"] != g.H1 {
			t.Errorf("%s: %v; want dateModified %s", g.Slug, a, want)
		}
	}
	graph, _ := parse(siteJSON(ctx))["@graph"].([]any)
	var types []string
	for _, n := range graph {
		types = append(types, n.(map[string]any)["@type"].(string))
	}
	if strings.Join(types, ",") != "Organization,WebSite" {
		t.Errorf("site graph types = %v; want Organization, WebSite", types)
	}
}
