package ingest

import (
	"reflect"
	"testing"
)

// TestBuildingUnits: the guards on units taken from mailing addresses, one
// building at a time. Made-up PINs and addresses.
func TestBuildingUnits(t *testing.T) {
	row := func(n, addr, mail string, notHome bool) unitRow {
		return unitRow{pin: "990000000100" + n, addr: addr, city: "TESTON", mail: mail, mailCity: "TESTON", notHome: notHome}
	}
	for _, tt := range []struct {
		name string
		rows []unitRow
		want map[string]string
	}{
		{"taken", []unitRow{
			row("01", "100 MAIN ST", "100 MAIN ST APT 2B", false),
			row("02", "100 MAIN ST", "PO BOX 7", false),
		}, map[string]string{"99000000010001": "2B"}},
		{"two condos, one mailed unit: neither", []unitRow{
			row("01", "100 MAIN ST", "100 MAIN ST 3", false),
			row("02", "100 MAIN ST", "100 MAIN ST 3", false),
		}, map[string]string{}},
		{"another condo's own unit: dropped", []unitRow{
			row("01", "100 MAIN ST 3", "", false),
			row("02", "100 MAIN ST", "100 MAIN ST 3", false),
		}, map[string]string{}},
		{"a parking space never takes the owner's unit", []unitRow{
			row("01", "100 MAIN ST", "100 MAIN ST 3", false),
			row("02", "100 MAIN ST", "100 MAIN ST 3", true),
		}, map[string]string{"99000000010001": "3"}},
		{"the house number: dropped", []unitRow{
			row("01", "100 MAIN ST", "100 MAIN ST 100", false),
		}, map[string]string{}},
		{"a shape no other unit has: dropped", []unitRow{
			row("01", "100 MAIN ST 1001", "", false),
			row("02", "100 MAIN ST 1002", "", false),
			row("03", "100 MAIN ST 1003", "", false),
			row("04", "100 MAIN ST", "100 MAIN ST 80", false),
			row("05", "100 MAIN ST", "100 MAIN ST 1004", false),
		}, map[string]string{"99000000010005": "1004"}},
		{"two odd mailing units don't vouch for each other", []unitRow{
			row("01", "100 MAIN ST 10A", "", false),
			row("02", "100 MAIN ST 10B", "", false),
			row("03", "100 MAIN ST 11A", "", false),
			row("04", "100 MAIN ST", "100 MAIN ST 20", false),
			row("05", "100 MAIN ST", "100 MAIN ST 30", false),
			row("06", "100 MAIN ST", "100 MAIN ST 12B", false),
		}, map[string]string{"99000000010006": "12B"}},
	} {
		got := map[string]string{}
		buildingUnits(tt.rows, got)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
