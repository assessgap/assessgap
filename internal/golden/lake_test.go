package golden_test

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/golden"
)

// TestGoldenLakeData compares what Lake's adapter builds for each Lake golden
// home (its parcel, assessed values, characteristics today and by extract
// year, qualified sales and Board of Review docket lines)
// with testdata/golden/lake/data, so a change to lakeingest's build that
// moves a figure shows up as a field.
func TestGoldenLakeData(t *testing.T) {
	db := fixture.OpenLake(t)
	for _, c := range golden.LakeCases {
		t.Run(c.Name, func(t *testing.T) {
			pin := c.Args[0]
			var got []string
			for _, q := range []struct{ table, sql string }{
				{"parcel", `SELECT * FROM parcel WHERE pin = ?`},
				{"assessment", `SELECT * FROM assessment WHERE pin = ? ORDER BY year`},
				{"res_char", `SELECT * FROM res_char WHERE pin = ?`},
				{"res_char_year", `SELECT * FROM res_char_year WHERE pin = ? ORDER BY year`},
				{"sale", `SELECT * FROM sale WHERE pin = ? ORDER BY sale_date`},
				{"bor_appeal", `SELECT * FROM bor_appeal WHERE pin = ? ORDER BY tax_year, case_no`},
			} {
				got = append(got, rowFields(t, db, q.table, q.sql, pin)...)
			}
			sort.Strings(got)
			header := "lake.db rows for PIN " + pin + " built from testdata/lake/fixture\n" + regenerate
			golden.CheckFields(t, "lake/data/"+c.Name+".txt", c.Name+" ("+pin+")", header, got)
		})
	}
}

// rowFields flattens a query's rows to "table[i].column = value" lines.
func rowFields(t *testing.T, db *sql.DB, table, q string, args ...any) []string {
	t.Helper()
	rows, err := db.Query(q, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for i := 0; rows.Next(); i++ {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for j := range vals {
			ptrs[j] = &vals[j]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		for j, c := range cols {
			v := "NULL"
			switch x := vals[j].(type) {
			case nil:
			case float64:
				v = strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.6f", x), "0"), ".")
			case []byte:
				v = fmt.Sprintf("%q", x)
			case string:
				v = fmt.Sprintf("%q", x)
			default:
				v = fmt.Sprint(x)
			}
			out = append(out, fmt.Sprintf("%s[%d].%s = %s", table, i, c, v))
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestLakeDocketColumns pins the docket tables' columns: no appellant or
// agent name can be stored, only whether an agent is listed.
func TestLakeDocketColumns(t *testing.T) {
	db := fixture.OpenLake(t)
	for table, want := range map[string]string{
		"raw_lake_docket": "year,township,pin,case_no,agent,appeal_type,av_before,av_change,av_after,land_use",
		"bor_appeal":      "pin,tax_year,case_no,appeal_type,agent,av_before,av_change,av_after,land_use",
	} {
		var got string
		if err := db.QueryRow(`SELECT group_concat(name, ',') FROM pragma_table_info(?)`, table).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s columns %q, want %q", table, got, want)
		}
	}
	var n, agents int
	if err := db.QueryRow(`SELECT COUNT(*), SUM(agent) FROM bor_appeal`).Scan(&n, &agents); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Error("no docket lines in the Lake fixture")
	}
}
