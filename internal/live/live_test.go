package live

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/ingest"
	"github.com/assessgap/assessgap/internal/store"
)

func TestMain(m *testing.M) { os.Exit(fixture.Main(m)) }

// TestDatasetWhere checks the block filter is joined inside the dataset's own
// year filter: without the parentheses, the OR list would escape the year limit.
func TestDatasetWhere(t *testing.T) {
	d, err := dataset("bor_appeals", blockWhere([]string{"1328100", "1328101"}))
	if err != nil {
		t.Fatal(err)
	}
	want := "(tax_year >= '2021') AND (starts_with(pin, '1328100') OR starts_with(pin, '1328101'))"
	if d.Where != want {
		t.Errorf("Where = %q\nwant    %q", d.Where, want)
	}
	if _, err := dataset("nope", ""); err == nil {
		t.Error("unknown dataset: no error")
	}
}

// TestSubjectYearNeighborhood guards the one county-supplied value that is
// pasted into the next query: it must be exactly 5 digits.
func TestSubjectYearNeighborhood(t *testing.T) {
	tests := []struct {
		name, nbhd string
		ok         bool
	}{
		{"5 digits", "71280", true},
		{"4 digits", "7128", false},
		{"quote", "71280' OR '1'='1", false},
		{"letters", "7128A", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := store.Open(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := db.Exec(`CREATE TABLE raw_assessed_values (pin, year, nbhd, mailed_tot, certified_tot);
				INSERT INTO raw_assessed_values VALUES ('13331030130000', '2026', ?, '30000', NULL)`, tt.nbhd); err != nil {
				t.Fatal(err)
			}
			y, nbhd, err := subjectYear(context.Background(), db, "13331030130000", 0)
			if tt.ok != (err == nil) {
				t.Fatalf("err = %v, want ok=%v", err, tt.ok)
			}
			if tt.ok && (y != 2026 || nbhd != tt.nbhd) {
				t.Errorf("got %d, %q; want 2026, %q", y, nbhd, tt.nbhd)
			}
		})
	}
}

// TestChunks guards the PIN-block batching: a lost remainder would silently
// drop homes from the comparison pool, and an empty chunk would become an
// empty filter that downloads a whole dataset.
func TestChunks(t *testing.T) {
	tests := []struct {
		name string
		xs   []string
		want [][]string
	}{
		{"none", nil, nil},
		{"remainder", []string{"a", "b", "c", "d", "e", "f", "g"}, [][]string{{"a", "b", "c"}, {"d", "e", "f"}, {"g"}}},
	}
	for _, tt := range tests {
		if got := chunks(tt.xs, 3); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: chunks = %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestColumnsCoverBuild checks that every column build.sql reads from a raw
// table is in the live column list for that dataset, so a live build sees
// the same inputs as a full one.
func TestColumnsCoverBuild(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, d := range ingest.Datasets {
		if err := emptyRaw(db, d.Name); err != nil {
			t.Fatal(err)
		}
	}
	if err := ingest.Build(context.Background(), db, t.Logf); err != nil {
		t.Fatalf("build.sql on empty live tables: %v", err)
	}
}

// TestLiveMatchesDatabase runs live mode against a fake county API that
// answers its queries from the fixture's raw tables, and requires the live
// report to equal the report from the fixture database, field for field.
// It exercises every round of Fetch (year and neighborhood, PIN blocks,
// merging parts, empty datasets) without the network.
func TestLiveMatchesDatabase(t *testing.T) {
	db := fixture.Open(t)
	api := &fakeAPI{db: db}
	f := &Fetcher{Domain: "county.test", HTTP: &http.Client{Transport: api}}
	e := comps.New(db)
	pins := []string{
		"13331030130000", // Jefferson, mailed
		"24294030030000", // Worth, certified, recorded sales
		"16171280200000", // Oak Park, few comps after widening
		"13331120411001", // condo (unsupported)
	}
	for _, pin := range pins {
		t.Run(pin, func(t *testing.T) {
			res, err := f.Fetch(context.Background(), pin, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Close()
			got, err := comps.New(res.DB).Report(context.Background(), pin, 0)
			if err != nil {
				t.Fatal(err)
			}
			want, err := e.Report(context.Background(), pin, 0)
			if err != nil {
				t.Fatal(err)
			}
			// Live mode never has the exemptions: PTAXSIM is a 10 GB file,
			// not part of the county API.
			if got.Exemptions != nil {
				t.Errorf("live report has exemptions: %+v", got.Exemptions)
			}
			want.Exemptions = nil
			if !reflect.DeepEqual(got, want) {
				t.Errorf("live report differs from the database's:\nlive %+v\ndb   %+v", got, want)
			}
			if res.Stats.Calls < 4 {
				t.Errorf("%d API calls; want every round to run", res.Stats.Calls)
			}
		})
	}
	if _, err := f.Fetch(context.Background(), "99999999999999", 0); err == nil {
		t.Error("unknown PIN: no error")
	}

	// A neighborhood with more PIN blocks than one query holds is fetched in
	// chunks, whose parts must all be merged. The fixture's neighborhoods
	// have 29 to 49 blocks, under maxBlocksPerQuery, so this runs Fetch's
	// rounds with the real blocks split by maxBlocksPerQuery made-up ones
	// (which match nothing): both chunks then hold real rows.
	t.Run("blocks in chunks", func(t *testing.T) {
		ctx := context.Background()
		pin := "13331030130000"
		db, err := memDB()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		client, _ := f.client(t.Logf)
		q := &queries{client: client, db: db, dir: t.TempDir(), log: t.Logf}
		y, nbhd, err := q.subjectRound(ctx, pin, 0)
		if err != nil {
			t.Fatal(err)
		}
		blocks, err := q.neighborhoodRound(ctx, pin, y, nbhd)
		if err != nil {
			t.Fatal(err)
		}
		half := len(blocks) / 2
		padded := append([]string(nil), blocks[:half]...)
		for i := range maxBlocksPerQuery {
			padded = append(padded, fmt.Sprintf("00%05d", i))
		}
		padded = append(padded, blocks[half:]...)
		if n := len(chunks(padded, maxBlocksPerQuery)); n != 2 {
			t.Fatalf("%d chunks, want 2", n)
		}
		if err := q.blockRound(ctx, pin, padded); err != nil {
			t.Fatal(err)
		}
		if err := ingest.Build(ctx, db, t.Logf); err != nil {
			t.Fatal(err)
		}
		got, err := comps.New(db).Report(ctx, pin, 0)
		if err != nil {
			t.Fatal(err)
		}
		// Compared with an ordinary live fetch, which the loop above
		// compares with the database.
		one, err := f.Fetch(ctx, pin, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer one.Close()
		want, err := comps.New(one.DB).Report(ctx, pin, 0)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("live report from 2 chunks of blocks differs from 1 chunk:\n2 chunks %+v\n1 chunk  %+v", got, want)
		}
	})
}

// TestGroupKeepsError: a failed request in a round must end Fetch with that
// error, and stop the round's other requests. Ignoring it would build the
// report from part of a neighborhood.
func TestGroupKeepsError(t *testing.T) {
	errFirst := errors.New("HTTP 500")
	g, ctx := newGroup(context.Background())
	failed := make(chan struct{})
	g.Go(func() error { defer close(failed); return errFirst })
	g.Go(func() error {
		<-failed
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(10 * time.Second):
			return errors.New("not canceled 10s after another request failed")
		}
	})
	g.Go(func() error { return nil })
	if err := g.Wait(); !errors.Is(err, errFirst) {
		t.Errorf("Wait() = %v, want %v", err, errFirst)
	}
}

// fakeAPI serves Socrata CSV queries from raw_<dataset> tables. It
// understands the SoQL live mode sends: =, >=, AND, OR, parentheses and
// starts_with(pin, '...').
type fakeAPI struct{ db *sql.DB }

var startsWith = regexp.MustCompile(`starts_with\(pin, '([0-9]+)'\)`)

func (a *fakeAPI) RoundTrip(r *http.Request) (*http.Response, error) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/resource/"), ".csv")
	name := ""
	for _, d := range ingest.Datasets {
		if d.ID == id {
			name = d.Name
		}
	}
	if name == "" {
		return nil, fmt.Errorf("fake API: unknown dataset %q", id)
	}
	q := r.URL.Query()
	cols := strings.Split(q.Get("$select"), ", ")
	where := startsWith.ReplaceAllString(q.Get("$where"), "pin LIKE '$1%'")
	if where == "" {
		where = "1"
	}
	limit, _ := strconv.Atoi(q.Get("$limit"))
	offset, _ := strconv.Atoi(q.Get("$offset"))
	rows, err := a.db.Query(fmt.Sprintf(`SELECT "%s" FROM raw_%s WHERE %s ORDER BY rowid LIMIT %d OFFSET %d`,
		strings.Join(cols, `", "`), name, where, limit, offset))
	if err != nil {
		return nil, fmt.Errorf("fake API: %w", err)
	}
	defer rows.Close()
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(cols); err != nil {
		return nil, err
	}
	vals := make([]sql.NullString, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	rec := make([]string, len(cols))
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		for i, v := range vals {
			rec[i] = v.String
		}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	w.Flush()
	return &http.Response{StatusCode: 200, Body: io.NopCloser(&buf), Header: http.Header{}, Request: r}, nil
}
