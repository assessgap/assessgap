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
// home (its parcel, assessed values, characteristics and qualified sales)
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
				{"sale", `SELECT * FROM sale WHERE pin = ? ORDER BY sale_date`},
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
