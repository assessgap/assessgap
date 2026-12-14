package arcgis

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// layer serves n features with fields PIN and V, pageSize per page, and
// records each request's outFields.
func layer(t *testing.T, n, pageSize int, fields *[]string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("returnCountOnly") == "true" {
			fmt.Fprintf(w, `{"count":%d}`, n)
			return
		}
		*fields = append(*fields, q.Get("outFields"))
		off, _ := strconv.Atoi(q.Get("resultOffset"))
		var feats []string
		for i := off; i < n && i < off+pageSize; i++ {
			feats = append(feats, fmt.Sprintf(`{"attributes":{"PIN":"%010d","V":%d.5,"Name":"X"}}`, i, i))
		}
		fmt.Fprintf(w, `{"features":[%s],"exceededTransferLimit":%v}`, strings.Join(feats, ","), off+pageSize < n)
	}))
}

func TestFetchPagesAndFields(t *testing.T) {
	var asked []string
	srv := layer(t, 5, 2, &asked)
	defer srv.Close()
	c := &Client{Layer: srv.URL, HTTP: srv.Client(), PageSize: 2, MaxRequests: 10}
	dir := t.TempDir()
	n, err := c.Fetch(context.Background(), "1=1", []string{"PIN", "V"}, "PIN", dir)
	if err != nil || n != 5 {
		t.Fatalf("Fetch = %d, %v", n, err)
	}
	if c.Requests() != 4 { // the count and three pages
		t.Errorf("%d requests, want 4", c.Requests())
	}
	for _, f := range asked {
		if f != "PIN,V" {
			t.Errorf("asked for outFields %q, want only PIN,V", f)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "page-0002.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != "PIN,V\n0000000004,4.5\n" {
		t.Errorf("last page %q", got)
	}
}

// A fetch that would need more requests than the cap leaves never starts.
func TestFetchRefusesOverCap(t *testing.T) {
	var asked []string
	srv := layer(t, 5, 2, &asked)
	defer srv.Close()
	c := &Client{Layer: srv.URL, HTTP: srv.Client(), PageSize: 2, MaxRequests: 3}
	if _, err := c.Fetch(context.Background(), "1=1", []string{"PIN"}, "PIN", t.TempDir()); !errors.Is(err, ErrCap) {
		t.Errorf("err = %v, want ErrCap", err)
	}
	if len(asked) != 0 {
		t.Errorf("fetched %d pages over the cap", len(asked))
	}
}

// A field the layer doesn't return fails the page instead of loading empty.
func TestFetchMissingField(t *testing.T) {
	var asked []string
	srv := layer(t, 1, 2, &asked)
	defer srv.Close()
	c := &Client{Layer: srv.URL, HTTP: srv.Client(), PageSize: 2}
	if _, err := c.Fetch(context.Background(), "1=1", []string{"PIN", "Renamed"}, "PIN", t.TempDir()); err == nil ||
		!strings.Contains(err.Error(), `no field "Renamed"`) {
		t.Errorf("err = %v", err)
	}
}
