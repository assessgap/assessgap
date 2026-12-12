package search

import (
	"context"
	"database/sql"
	"os"
	"reflect"
	"testing"

	"github.com/assessgap/assessgap/internal/fixture"
	_ "modernc.org/sqlite"
)

func TestMain(m *testing.M) { os.Exit(fixture.Main(m)) }

func TestNormalizeQuery(t *testing.T) {
	tests := []struct{ in, want string }{
		{"5555 west belmont avenue", "5555 W BELMONT AVE"},
		{"5555 W. Belmont Ave, Chicago IL", "5555 W BELMONT AVE"},
		{"221 s evergreen ave apt b", "221 S EVERGREEN AVE UNIT B"},
		{"221 s evergreen #b", "221 S EVERGREEN UNIT B"},
		{"5555 w belmont av", "5555 W BELMONT AVE"},
		// A state and ZIP without a comma go, as after one (#179)...
		{"2329 N Lockwood Ave 60639", "2329 N LOCKWOOD AVE"},
		{"2329 N Lockwood Ave IL 60639-1234", "2329 N LOCKWOOD AVE"},
		{"2329 N Lockwood Ave Chicago Illinois", "2329 N LOCKWOOD AVE CHICAGO"},
		// ...but not a unit number, or a house number with nothing after it.
		{"221 s evergreen apt 12345", "221 S EVERGREEN UNIT 12345"},
		{"12345 60639", "12345 60639"},
		// A street named Illinois, or a ZIP-like word, after only a direction
		// stays: dropping it would leave every home at "1932 N".
		{"1932 N Illinois", "1932 N ILLINOIS"},
		{"1932 N Il", "1932 N IL"},
		{"12345 S 60639", "12345 S 60639"},
	}
	for _, tt := range tests {
		if got := NormalizeQuery(tt.in); got != tt.want {
			t.Errorf("NormalizeQuery(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParsePIN(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"13-28-100-027-0000", "13281000270000", true},
		{"13281000270000", "13281000270000", true},
		{"\t13281000270000\n", "13281000270000", true},
		{"13-28-100-027", "13281000270000", true},
		{"5555 W Belmont", "", false},
		{"1328", "", false},
		// Ten digits among other text are an address, not a PIN: reading them
		// as one (12345606280000) would look up someone else's home.
		{"12345 S Halsted St 60628", "", false},
		{"13281000270000X", "", false},
	}
	for _, tt := range tests {
		got, ok := ParsePIN(tt.in)
		if got != tt.want || ok != tt.ok {
			t.Errorf("ParsePIN(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestExact(t *testing.T) {
	house := []Match{
		{PIN: "1", Address: "5555 W BELMONT AVE"},
		{PIN: "2", Address: "5555 W BELMONT AVE UNIT 2"},
	}
	// Two parcels with one address: picking either could show the wrong home.
	twins := []Match{
		{PIN: "1", Address: "2329 N LOCKWOOD AVE"},
		{PIN: "2", Address: "2329 N LOCKWOOD AVE"},
	}
	tests := []struct {
		name   string
		q      string
		ms     []Match
		want   string
		wantOK bool
	}{
		{"house over its unit", "5555 w belmont avenue", house, "1", true},
		{"prefix only", "5555 w belmont", house, "", false},
		{"same address twice", "2329 n lockwood ave", twins, "", false},
	}
	for _, tt := range tests {
		m, ok := Exact(tt.q, tt.ms)
		if ok != tt.wantOK || m.PIN != tt.want {
			t.Errorf("Exact(%q) = %q, %v; want %q, %v", tt.q, m.PIN, ok, tt.want, tt.wantOK)
		}
	}
}

// TestFindHomesFirst: among matches as close to what was typed, homes come
// before other property; a street typed in full still comes before longer
// ones, home or not, and a unit doesn't make a street less exact. Made-up PINs.
func TestFindHomesFirst(t *testing.T) {
	db := parcels(t, `INSERT INTO parcel VALUES
		('99000000010000', '100 MAIN ST', 'TESTON', '593'),
		('99000000020000', '100 MAIN ST', 'TESTON', '203'),
		('99000000030000', '100 MAIN ST 2', 'TESTON', '299'),
		('99000000040000', '100 MAPLE AVE', 'TESTON', '100'),
		('99000000050000', '100 MAPLE AVE', 'TESTON', '211')`)
	for _, tt := range []struct {
		q    string
		want []string
	}{
		{"100 Ma", []string{"02", "03", "05", "01", "04"}},
		{"100 Main St", []string{"02", "03", "01"}},
		{"100 Maple Ave", []string{"05", "04"}},
	} {
		ms, err := Find(context.Background(), db, tt.q)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, m := range ms {
			got = append(got, m.PIN[8:10])
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Find(%q) order = %v, want %v", tt.q, got, tt.want)
		}
	}
}

// TestClassKind: the words follow the Assessor's class definitions (class
// 3 is rental apartments, not commercial; 5-93 is industrial).
func TestClassKind(t *testing.T) {
	for c, want := range map[string]string{
		"299": KindCondo, "211": KindFlat, "212": KindMixedUse, "203": KindHouse, "295": KindTownhome,
		"200": KindLand, "241": KindLand, "100": KindLand, "201": KindGarage, "290": KindOther,
		"314": KindApartments, "390": KindApartments, "918": KindApartments,
		"517": KindCommercial, "593": KindIndustrial, "663B": KindIndustrial, "638A": KindCommercial,
		"797A": KindCommercial, "893A": KindIndustrial, "EX": KindExempt, "": "",
	} {
		if got := ClassKind(c); got != want {
			t.Errorf("ClassKind(%q) = %q, want %q", c, got, want)
		}
	}
}

// TestFindStreetNamedForADirection: the Assessor spells out North, West and
// so on when they are part of the street name, which the fixture has none of.
// Before the fix, "1921 W North Ave" became "1921 W N AVE" and found nothing.
func TestFindStreetNamedForADirection(t *testing.T) {
	db := parcels(t, `INSERT INTO parcel VALUES
		('17062000260000', '1921 W NORTH AVE', 'CHICAGO', '212'),
		('04213011170000', '3704 ARI WEST DR', 'GLENVIEW', '208'),
		('13331030130000', '2329 N LOCKWOOD AVE', 'CHICAGO', '203')`)
	tests := []struct {
		q, want string
		exact   bool // the whole address was typed, so the CLI picks it
	}{
		{"1921 W North Ave", "17062000260000", true},
		{"1921 west north avenue", "17062000260000", true},
		{"1921 North Ave", "17062000260000", false}, // no direction typed: retried with W
		{"3704 Ari West Dr", "04213011170000", true},
		{"2329 North Lockwood", "13331030130000", false}, // the direction still abbreviates
	}
	for _, tt := range tests {
		ms, err := Find(context.Background(), db, tt.q)
		if err != nil {
			t.Fatal(err)
		}
		if len(ms) != 1 || ms[0].PIN != tt.want {
			t.Errorf("Find(%q) = %v, want PIN %s", tt.q, ms, tt.want)
			continue
		}
		if _, ok := Exact(tt.q, ms); ok != tt.exact {
			t.Errorf("Exact(%q) ok = %v, want %v", tt.q, ok, tt.exact)
		}
	}
}

// TestFindWithCity: an address typed with its city and no comma is found,
// but only in that city: dropping the last words must never widen the search
// to another home (#179).
func TestFindWithCity(t *testing.T) {
	db := parcels(t, `INSERT INTO parcel VALUES
		('13331030130000', '2329 N LOCKWOOD AVE', 'CHICAGO', '203'),
		('13331030140000', '2329 N LAWNDALE AVE', 'CHICAGO', '203'),
		('29171000010000', '16000 LOUIS AVE', 'SOUTH HOLLAND', '203'),
		('08101000010000', '100 E MAIN ST', 'ELK GROVE VILLAGE', '203'),
		('08101000020000', '100 E MAIN ST UNIT 2', 'ELK GROVE VILLAGE', '299'),
		('13331150140000', '1932 N LOCKWOOD AVE', 'CHICAGO', '203'),
		('17101000010000', '1932 N ILLINOIS ST', 'CHICAGO', '203')`)
	tests := []struct {
		q    string
		want []string
	}{
		{"2329 N Lockwood Ave Chicago", []string{"13331030130000"}},
		{"2329 N Lockwood Ave Chicago IL 60639", []string{"13331030130000"}},
		{"2329 Lockwood Chicago", []string{"13331030130000"}}, // and the direction retry
		{"16000 Louis Ave South Holland", []string{"29171000010000"}},
		{"100 E Main St Elk Grove Village", []string{"08101000010000", "08101000020000"}},
		// The home is in Chicago, not Evanston.
		{"2329 N Lockwood Ave Evanston", nil},
		// "Chicago" here is no street, so nothing at 2329 N is guessed.
		{"2329 N Chicago", nil},
		// A unit that doesn't exist isn't dropped as if it were a city.
		{"100 E Main St Unit 3", nil},
		// Illinois St typed without "St" is the street, never the state: the
		// one other home at 1932 N must not come back (it would open).
		{"1932 N Illinois", []string{"17101000010000"}},
		{"1932 N Il", []string{"17101000010000"}},
		{"1932 N Lockwood Ave IL", []string{"13331150140000"}},
	}
	for _, tt := range tests {
		ms, err := Find(context.Background(), db, tt.q)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, m := range ms {
			got = append(got, m.PIN)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Find(%q) = %v, want %v", tt.q, got, tt.want)
		}
	}
}

// TestNear: a typo or another street type finds the same house number on the
// closest street spellings, and nothing else; a query without a house number
// guesses nothing (#179).
func TestNear(t *testing.T) {
	db := parcels(t, `INSERT INTO parcel VALUES
		('13331030130000', '2329 N LOCKWOOD AVE', 'CHICAGO', '203'),
		('13331030150000', '2329 N LAKEWOOD AVE', 'CHICAGO', '203'),
		('13331030160000', '2329 N LAWNDALE AVE', 'CHICAGO', '203'),
		('13331030170000', '2331 N LOCKWOOD AVE', 'CHICAGO', '203'),
		('13331030180000', '2329 S LOCKWOOD AVE', 'CHICAGO', '203'),
		('13331030190000', '2329 ELM ST', 'EVANSTON', '203'),
		('13331030200000', '2338 N LOCKWOOD AVE 2', 'CHICAGO', '211')`)
	tests := []struct {
		q    string
		want []string
	}{
		// One letter off from Lockwood, two from Lakewood: closest first.
		{"2329 N Lokwood", []string{"13331030130000", "13331030150000"}},
		{"2329 N Lockwood St", []string{"13331030130000"}},
		{"2329 N Lockwod Ave Chicago", []string{"13331030130000"}},
		// No direction typed: both Lockwoods.
		{"2329 Lockwood St", []string{"13331030130000", "13331030180000"}},
		{"2329 Elk", []string{"13331030190000"}},
		// A unit stored as a bare last word isn't part of the street's name.
		{"2338 N Lokwood", []string{"13331030200000"}},
		// Too far from any street at 2329.
		{"2329 N Lunt", nil},
		{"Lockwood", nil},
		{"2329 N", nil},
		{"13-33-103-013-0000", nil},
	}
	for _, tt := range tests {
		ms, err := Near(context.Background(), db, tt.q)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, m := range ms {
			got = append(got, m.PIN)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Near(%q) = %v, want %v", tt.q, got, tt.want)
		}
	}
}

// parcels is an in-memory database with search's one table, filled by insert
// (SQL; empty for no rows), for cases the fixture doesn't have.
func parcels(t *testing.T, insert string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1) // one in-memory database
	if _, err := db.Exec(`CREATE TABLE parcel (pin TEXT, address TEXT, city TEXT, class TEXT);` + insert); err != nil {
		t.Fatal(err)
	}
	return db
}

// TestFindDirectionRetryCapped: an address typed without a direction is
// retried with N, S, E and W, and the results together are still capped at
// MaxMatches (8), in that order. Here 3 homes match in each direction.
func TestFindDirectionRetryCapped(t *testing.T) {
	db := parcels(t, `INSERT INTO parcel VALUES
		('01', '100 N MAIN ST', '', '203'), ('02', '100 N MAIN ST UNIT 1', '', '203'), ('03', '100 N MAIN ST UNIT 2', '', '203'),
		('04', '100 S MAIN ST', '', '203'), ('05', '100 S MAIN ST UNIT 1', '', '203'), ('06', '100 S MAIN ST UNIT 2', '', '203'),
		('07', '100 E MAIN ST', '', '203'), ('08', '100 E MAIN ST UNIT 1', '', '203'), ('09', '100 E MAIN ST UNIT 2', '', '203'),
		('10', '100 W MAIN ST', '', '203'), ('11', '100 W MAIN ST UNIT 1', '', '203'), ('12', '100 W MAIN ST UNIT 2', '', '203')`)
	ms, err := Find(context.Background(), db, "100 main")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range ms {
		got = append(got, m.PIN)
	}
	if want := []string{"01", "02", "03", "04", "05", "06", "07", "08"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Find(\"100 main\") = %v, want %v", got, want)
	}
}

// TestFindDatabaseError: a failing database is an error, never "no match",
// which would tell a homeowner their address isn't in Cook County.
func TestFindDatabaseError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:") // no parcel table
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{"13-33-103-013-0000", "2329 n lockwood ave", "2329 lockwood"} {
		if ms, err := Find(context.Background(), db, q); err == nil {
			t.Errorf("Find(%q) with no parcel table = %v, nil; want an error", q, ms)
		}
	}
}

// TestFind looks up fixture parcels. A wrong match here shows someone else's home.
func TestFind(t *testing.T) {
	db := fixture.Open(t)
	tests := []struct {
		name  string
		q     string
		want  []string // PINs, in order; nil for none
		count int      // when the exact PINs don't matter, just how many
	}{
		{"PIN with dashes", "13-33-103-013-0000", []string{"13331030130000"}, 0},
		{"address prefix", "2329 n lockwood", []string{"13331030130000"}, 0},
		{"no direction: retried with N, S, E, W", "2329 lockwood", []string{"13331030130000"}, 0},
		{"condo units in one building", "2106 n laramie", []string{"13331120411001", "13331120411002", "13331120411003"}, 0},
		{"too short, though it would match", "21", nil, 0}, // 68 addresses start "210"
		{"capped at MaxMatches", "210", nil, 8},            // 68 fixture addresses start "210"
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ms, err := Find(context.Background(), db, tt.q)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, m := range ms {
				got = append(got, m.PIN)
			}
			if tt.count > 0 {
				if len(got) != tt.count {
					t.Errorf("%d matches, want %d", len(got), tt.count)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Find(%q) = %v, want %v", tt.q, got, tt.want)
			}
		})
	}
}
