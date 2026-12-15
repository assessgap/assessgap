package comps

// Tables lists the county tables a comparison under sc reads (Report, Pool,
// Exemptions), so that a sync or a validation can check a database has every
// one before it serves: a missing one would fail every report, or (the
// exemption tables) quietly leave a section out. TestTables holds the list to
// the engine's queries in both directions.
func Tables(sc Scheme) []string {
	t := []string{"assessment", "res_char", "parcel"}
	if sc.Sales {
		t = append(t, "sale")
	}
	if sc.NbhdOutcomes {
		t = append(t, "nbhd_bor_stats")
	}
	if sc.Exemptions {
		t = append(t, "exemption", "tax_rate", "tax_year", "data_source")
	}
	return t
}
