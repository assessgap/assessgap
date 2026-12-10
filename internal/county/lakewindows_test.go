package county

import (
	"testing"
	"time"
)

// TestLakeWindows checks every posted Lake window before it can reach a page
// or an email: a Lake township, both dates entered with LakeDate (midnight
// in Chicago, so the calendar day is the one posted), and the last day to
// file after the publication, within the statute's 30 days (35 ILCS
// 200/16-55). Today the table is empty: 2027's dates aren't posted.
func TestLakeWindows(t *testing.T) {
	for year, ws := range LakeWindows {
		for town, w := range ws {
			if _, ok := LakeTownship(town); !ok {
				t.Errorf("%d: %q isn't a Lake township", year, town)
			}
			for name, d := range map[string]time.Time{"published": w.Published, "deadline": w.Deadline} {
				if d.IsZero() {
					t.Errorf("%d %s: no %s date", year, town, name)
					continue
				}
				if c := d.In(chicago); c.Hour() != 0 || c.Minute() != 0 || !c.Equal(d) {
					t.Errorf("%d %s: %s %v isn't midnight in Chicago: enter it with LakeDate", year, town, name, d)
				}
			}
			if days := w.Deadline.Sub(w.Published).Hours() / 24; days < 1 || days > 31 {
				t.Errorf("%d %s: last day to file %.0f days after publication", year, town, days)
			}
		}
	}
	if d := LakeDate("2027-08-25"); d.Format(time.DateOnly) != "2027-08-25" || d.In(chicago).Hour() != 0 {
		t.Errorf("LakeDate(2027-08-25) = %v", d)
	}
}
