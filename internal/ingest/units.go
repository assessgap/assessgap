package ingest

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/assessgap/assessgap/internal/address"
)

// condoClass is the Assessor's class for a residential condominium unit, the
// one class whose PIN is a single unit, so the owner's unit is the PIN's.
// (A 2–6 flat's owner lives in one of its units, but its PIN is the whole
// building.)
const condoClass = "299"

// unitsSQL reads each condo's property address with the mailing address of
// the same (latest) address record, building by building.
const unitsSQL = `
SELECT p.pin, COALESCE(p.address, ''), COALESCE(p.city, ''),
       COALESCE(a.mail_address_full, ''), COALESCE(a.mail_address_city_name, ''),
       COALESCE(c.is_parking, 0) OR COALESCE(c.is_common, 0)
FROM parcel p
LEFT JOIN condo_char c ON c.pin = p.pin
LEFT JOIN (
  SELECT pin, mail_address_full, mail_address_city_name,
         ROW_NUMBER() OVER (PARTITION BY pin ORDER BY CAST(year AS REAL) DESC) rn
  FROM raw_addresses
) a ON a.pin = p.pin AND a.rn = 1
WHERE p.class = ?
ORDER BY p.pin`

// unitRow is one condo's addresses. The mailing address is only read here,
// never stored or logged.
type unitRow struct {
	pin, addr, city, mail, mailCity string
	// notHome: the Assessor marks the PIN a parking space or common area,
	// whose owner's mail goes to their unit, not to the space.
	notHome bool
}

// Units are the condo units the build can take from mailing addresses, by
// PIN: a condo whose property address has no unit, and whose owner's mailing
// address is that street and city plus one unit (address.MailUnit). A
// parking space or common area never takes one. Within a building (the PIN's
// first 10 digits), a unit two condos would share, or one another condo's
// property address already has, is dropped for all of them: an owner of
// several units gets one mailing address. It returns an empty map when
// raw_addresses has no mailing columns.
func Units(ctx context.Context, db *sql.DB) (map[string]string, error) {
	out := map[string]string{}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('raw_addresses')
		WHERE name IN ('mail_address_full', 'mail_address_city_name')`).Scan(&n); err != nil {
		return nil, fmt.Errorf("units: %w", err)
	}
	if n < 2 {
		return out, nil
	}
	rows, err := db.QueryContext(ctx, unitsSQL, condoClass)
	if err != nil {
		return nil, fmt.Errorf("units: %w", err)
	}
	defer rows.Close()
	var building []unitRow
	for rows.Next() {
		var r unitRow
		if err := rows.Scan(&r.pin, &r.addr, &r.city, &r.mail, &r.mailCity, &r.notHome); err != nil {
			return nil, fmt.Errorf("units: %w", err)
		}
		if len(building) > 0 && building[0].pin[:10] != r.pin[:10] {
			buildingUnits(building, out)
			building = building[:0]
		}
		if len(r.pin) == 14 {
			building = append(building, r)
		}
	}
	buildingUnits(building, out)
	return out, rows.Err()
}

// buildingUnits adds one building's units from mailing addresses to out.
func buildingUnits(rows []unitRow, out map[string]string) {
	count := map[string]int{} // every unit seen in the building, either source
	found := map[string]string{}
	for _, r := range rows {
		street, own := address.Split(r.addr)
		if own != "" {
			count[own]++
			continue
		}
		if r.notHome {
			continue
		}
		if u := address.MailUnit(street, r.city, r.mail, r.mailCity); u != "" {
			count[u]++
			found[r.pin] = u
		}
	}
	for pin, u := range found {
		if count[u] == 1 {
			out[pin] = u
		}
	}
}

// fillUnits writes Units into parcel.unit.
func fillUnits(ctx context.Context, db *sql.DB) (int, error) {
	units, err := Units(ctx, db)
	if err != nil || len(units) == 0 {
		return 0, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.PrepareContext(ctx, `UPDATE parcel SET unit = ? WHERE pin = ?`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	for pin, u := range units {
		if _, err := stmt.ExecContext(ctx, u, pin); err != nil {
			return 0, fmt.Errorf("units: %w", err)
		}
	}
	return len(units), tx.Commit()
}
