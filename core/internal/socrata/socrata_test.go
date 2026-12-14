package socrata

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// rowsAPI serves a dataset of n rows (pin = 1..n) by $offset and $limit, the
// way Socrata pages, and records the offsets asked for.
type rowsAPI struct {
	n       int
	offsets []int
}

func (a *rowsAPI) RoundTrip(r *http.Request) (*http.Response, error) {
	q := r.URL.Query()
	offset, _ := strconv.Atoi(q.Get("$offset"))
	limit, _ := strconv.Atoi(q.Get("$limit"))
	a.offsets = append(a.offsets, offset)
	var b strings.Builder
	b.WriteString("pin\n")
	for i := offset + 1; i <= min(offset+limit, a.n); i++ {
		fmt.Fprintf(&b, "%d\n", i)
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader([]byte(b.String()))), Header: http.Header{}, Request: r}, nil
}

// TestFetchPages: Fetch must keep asking for pages until one comes back
// short, or a dataset is silently cut to its first page. With 2 rows a page,
// a dataset of exactly 2 or 4 rows needs one more, empty, request.
func TestFetchPages(t *testing.T) {
	tests := []struct {
		rows    int
		offsets []int
		pages   int
	}{
		{0, []int{0}, 1}, // the header-only first page is kept, for an empty table
		{2, []int{0, 2}, 1},
		{3, []int{0, 2}, 2},
		{4, []int{0, 2, 4}, 2},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d rows", tt.rows), func(t *testing.T) {
			api := &rowsAPI{n: tt.rows}
			dir := t.TempDir()
			pages, err := pagingClient(api).Fetch(context.Background(), Dataset{Name: "x", ID: "abcd-1234"}, dir)
			if err != nil {
				t.Fatal(err)
			}
			if pages != tt.pages || !reflect.DeepEqual(api.offsets, tt.offsets) {
				t.Errorf("Fetch = %d pages, asked for offsets %v; want %d pages, offsets %v", pages, api.offsets, tt.pages, tt.offsets)
			}
			if got, want := pins(t, dir), seq(tt.rows); got != want {
				t.Errorf("pages hold pins %q, want %q", got, want)
			}
		})
	}

	// A page already on disk is kept, not fetched again: downloads resume.
	t.Run("resume", func(t *testing.T) {
		api := &rowsAPI{n: 3}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "page-00000.csv"), []byte("pin\n1\n2\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		pages, err := pagingClient(api).Fetch(context.Background(), Dataset{Name: "x", ID: "abcd-1234"}, dir)
		if err != nil {
			t.Fatal(err)
		}
		if pages != 2 || !reflect.DeepEqual(api.offsets, []int{2}) {
			t.Errorf("Fetch = %d pages, asked for offsets %v; want 2 pages, offsets [2]", pages, api.offsets)
		}
		if got := pins(t, dir); got != "1 2 3" {
			t.Errorf("pages hold pins %q, want \"1 2 3\"", got)
		}
	})
}

func pagingClient(rt http.RoundTripper) *Client {
	return &Client{Domain: "county.test", PageSize: 2, HTTP: &http.Client{Transport: rt}, Log: func(string, ...any) {}}
}

// pins is every data row of dir's pages, in page order, space-separated.
func pins(t *testing.T, dir string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "page-*.csv"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		out = append(out, lines[1:]...)
	}
	return strings.Join(out, " ")
}

// seq is "1 2 … n".
func seq(n int) string {
	var s []string
	for i := 1; i <= n; i++ {
		s = append(s, strconv.Itoa(i))
	}
	return strings.Join(s, " ")
}
