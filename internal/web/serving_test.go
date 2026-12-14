package web

import (
	"bytes"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/assessgap/assessgap/core/fixture"
	"github.com/assessgap/assessgap/core/store"
	"github.com/assessgap/assessgap/internal/appdb"
)

// servingDB builds a serving database from the fixture holding only tables,
// with their indexes, as ops/deploy/sync-data.sh builds it from the full one.
func servingDB(t *testing.T, tables []string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "serve.db")
	db, err := sql.Open("sqlite", "file:"+dst)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // the ATTACH lives on its connection
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	must(`ATTACH DATABASE ? AS src`, "file:"+fixture.Path(t)+"?mode=ro")
	for _, tb := range tables {
		var create string
		if err := db.QueryRow(`SELECT sql FROM src.sqlite_master WHERE type = 'table' AND name = ?`, tb).Scan(&create); err != nil {
			t.Fatalf("fixture table %s: %v", tb, err)
		}
		must(create)
		must(`INSERT INTO main."` + tb + `" SELECT * FROM src."` + tb + `"`)
		idx, err := indexSQL(db, tb)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range idx {
			must(s)
		}
	}
	must(`DETACH DATABASE src`)
	return dst
}

// indexSQL is the CREATE INDEX statements for table tb in the attached src.
func indexSQL(db *sql.DB, tb string) ([]string, error) {
	rows, err := db.Query(`SELECT sql FROM src.sqlite_master WHERE type = 'index' AND sql IS NOT NULL AND tbl_name = ?`, tb)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var idx []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		idx = append(idx, s)
	}
	return idx, rows.Err()
}

// logBuffer collects a server's log for the test to read.
type logBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *logBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// serveDB starts a production-mode server on the database at path, waits for
// its background loading, and returns it with its log.
func serveDB(t *testing.T, path string) (*httptest.Server, *logBuffer) {
	t.Helper()
	cook, err := store.OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cook.Close() })
	app, err := appdb.OpenApp(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	logs := &logBuffer{}
	site, err := New(cook, app, false, slog.New(slog.NewTextHandler(logs, nil)))
	if err != nil {
		t.Fatalf("New: %v\n%s", err, logs)
	}
	<-site.Ready()
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)
	return ts, logs
}

// TestServingDB serves a database holding only ServingTables, the set
// sync-data.sh ships, and visits every kind of page: every sitemap URL, a
// home's guided check, its report and PDF, search, /data's CSVs and a
// township's calendar, and posts the email signup. Any 5xx, any error or warning in the log, or an
// unhealthy /healthz fails it, so a query on a table the list lacks fails
// here before it fails in production (2026-12-08: /data and the Assessor
// outcomes, when bor_appeal and ccao_appeal weren't shipped).
func TestServingDB(t *testing.T) {
	ts, logs := serveDB(t, servingDB(t, ServingTables))
	visited := 0
	visit := func(path string) []byte {
		t.Helper()
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		visited++
		if resp.StatusCode >= 500 {
			t.Errorf("GET %s: %d\n%s", path, resp.StatusCode, b)
		}
		return b
	}
	if b := visit("/healthz"); string(b) != "ok" {
		t.Errorf("/healthz: %q, want ok", b)
	}
	for _, m := range regexp.MustCompile(`<loc>([^<]*)</loc>`).FindAllSubmatch(visit("/sitemap.xml"), -1) {
		visit(strings.TrimPrefix(string(m[1]), ts.URL))
	}
	const pin = "13331030130000" // testdata/golden/web/well-above-mailed.txt
	for _, p := range []string{"", "/checks", "/packet", "/file", "/after", "/details", "/report.pdf"} {
		visit("/il/cook/check/" + pin + p)
	}
	visit("/search?q=2329+N+Lockwood")
	visit("/search?q=232")
	csvs := regexp.MustCompile(`href="(/il/cook/data/[a-z-]+\.csv)"`).FindAllSubmatch(visit("/il/cook/data"), -1)
	if len(csvs) == 0 {
		t.Error("/il/cook/data links no CSV")
	}
	for _, m := range csvs {
		visit(string(m[1]))
	}
	visit("/il/cook/townships/jefferson.ics")
	// The signup form looks up the home's township in the county data.
	resp, err := http.PostForm(ts.URL+"/notify", url.Values{"pin": {pin}, "email": {"someone@example.com"}, "reason": {"township-opens"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 500 {
		t.Errorf("POST /notify: %d", resp.StatusCode)
	}
	if visited < 60 {
		t.Errorf("visited %d pages", visited)
	}
	for _, line := range strings.Split(logs.String(), "\n") {
		// The fixture holds homes from a few townships only.
		fixtureSized := strings.Contains(line, "township not in the parcel data")
		if strings.Contains(line, "level=ERROR") || (strings.Contains(line, "level=WARN") && !fixtureSized) {
			t.Errorf("log: %s", line)
		}
	}
}

// TestServingDBMissingTable drops each serving table in turn: the server
// still starts, logs an error, and /healthz answers 503 naming the table, so
// deploy.sh's and sync-data.sh's health checks and scripts/smoke.sh stop.
func TestServingDBMissingTable(t *testing.T) {
	for _, gone := range ServingTables {
		t.Run(gone, func(t *testing.T) {
			var keep []string
			for _, tb := range ServingTables {
				if tb != gone {
					keep = append(keep, tb)
				}
			}
			ts, logs := serveDB(t, servingDB(t, keep))
			resp, err := http.Get(ts.URL + "/healthz")
			if err != nil {
				t.Fatal(err)
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusServiceUnavailable || !strings.Contains(string(b), "missing tables: "+gone) {
				t.Errorf("/healthz: %d %q, want 503 naming %s", resp.StatusCode, b, gone)
			}
			if !strings.Contains(logs.String(), "level=ERROR") || !strings.Contains(logs.String(), gone) {
				t.Errorf("no error naming %s in the log:\n%s", gone, logs)
			}
		})
	}
}
