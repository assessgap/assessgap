package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/web"
)

// TestIndexNow submits a sitemap's changed URLs to a stand-in endpoint: the
// maintainer's key and key location, only URLs on the host whose lastmod is
// on or after -since, each once; a stray host stops the run before anything
// is sent.
func TestIndexNow(t *testing.T) {
	var got indexNowBody
	posts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts++
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &got); err != nil || r.Header.Get("Content-Type") != "application/json; charset=utf-8" {
			t.Errorf("request %s (%s): %v", b, r.Header.Get("Content-Type"), err)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	sm := filepath.Join(t.TempDir(), "sitemap.xml")
	if err := os.WriteFile(sm, []byte(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>https://assessgap.com/</loc></url>
  <url><loc>https://assessgap.com/il/cook/townships/lake</loc><lastmod>2026-12-08</lastmod></url>
  <url><loc>https://assessgap.com/il/cook/deadlines</loc><lastmod>2026-12-02</lastmod></url>
</urlset>`), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (int, string) {
		var out, errb bytes.Buffer
		code := Run(context.Background(), &Env{Stdout: &out, Stderr: &errb, Getenv: func(string) string { return "" }}, append([]string{"indexnow", "-endpoint", srv.URL}, args...))
		return code, out.String() + errb.String()
	}

	if code, out := run("-sitemap", sm, "-since", "2026-12-05", "https://assessgap.com/il/cook/data", "https://assessgap.com/il/cook/townships/lake"); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	want := indexNowBody{Host: "assessgap.com", Key: "71f79f7dcca64ed3958e614f1b2aea00",
		KeyLocation: "https://assessgap.com/71f79f7dcca64ed3958e614f1b2aea00.txt",
		URLList:     []string{"https://assessgap.com/il/cook/data", "https://assessgap.com/il/cook/townships/lake"}}
	if posts != 1 || got.Host != want.Host || got.Key != want.Key || got.KeyLocation != want.KeyLocation || !slices.Equal(got.URLList, want.URLList) {
		t.Errorf("%d posts, last %+v; want 1, %+v", posts, got, want)
	}
	if web.IndexNowKey != want.Key {
		t.Errorf("key %q; want the maintainer's %q", web.IndexNowKey, want.Key)
	}

	if code, out := run("https://assessgap.com/", "https://example.com/x"); code != 2 || !strings.Contains(out, "example.com") || posts != 1 {
		t.Errorf("stray host: exit %d, %d posts, %q; want 2, nothing sent", code, posts, out)
	}
	if code, out := run("-n", "https://assessgap.com/"); code != 0 || posts != 1 || !strings.Contains(out, `"urlList"`) {
		t.Errorf("-n: exit %d, %d posts, %q; want the request printed, nothing sent", code, posts, out)
	}
}
