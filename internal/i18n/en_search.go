package i18n

// The address/PIN search: the box, its suggestions, /search, and the answer
// to a 10-digit PIN.
func init() {
	add(En, Catalog{
		"search.label": "Your home address or PIN",
		// The search button: on most pages it opens the home's check; on the
		// townships page it finds the home's township.
		"search.check": "Check",
		"search.find":  "Find",
		// The example in the empty box: an address as Cook County writes it.
		"search.placeholder": "e.g. 1234 W Main St",
		// The line under the box: on the townships page, and everywhere else.
		// A PIN is the parcel number on a tax bill.
		"search.hint.pin":  "A 14-digit PIN from your tax bill works too.",
		"search.hint.home": "Houses and townhomes in Cook County. <strong>Condos and 2–6 flats aren't covered yet.</strong> A 14-digit PIN from your tax bill works too.",

		// The heading of the suggestions: homes to check, or (on the townships
		// page) addresses whose township to show.
		"search.matches.home#one":      "{n} matching home",
		"search.matches.home#other":    "{n} matching homes",
		"search.matches.address#one":   "{n} matching address",
		"search.matches.address#other": "{n} matching addresses",
		// A suggestion's property type, beside its PIN.
		"search.kind.condo":        "Condo",
		"search.kind.multi_family": "Multi-family",
		"search.kind.townhome":     "Townhome",
		"search.kind.home":         "Home",
		"search.kind.other":        "Other",
		// {township} is a township's name ("Hyde Park").
		"search.township_dates": "{township} Township dates",
		"search.township":       "{township} Township",
		"search.no_township":    "We don't have this home's township.",

		// What a search with no match says. {q} is what the reader typed; {n}
		// how many digits it has (fewer than 14).
		"search.miss.short":   "Type at least 3 characters: the start of your address, or the 14-digit PIN from your tax bill.",
		"search.miss.address": "No Cook County address starts with “{q}”. Check the street's spelling, or type just the house number and the start of the street name, like “1234 W Ma”.",
		// What was typed doesn't start with a digit.
		"search.miss.no_number": "No Cook County address starts with “{q}”. Start with the house number, like “1234 W Main”.",
		// Above the closest spellings of an address that matches nothing
		// (a typo, or "St" for "Ave"). The reader picks one; none opens on
		// its own.
		"search.near":              "No Cook County address starts with “{q}”. Is it one of these?",
		"search.miss.pin":          "No home in our data has the PIN “{q}”. Check it against your tax bill.",
		"search.miss.digits#one":   "No Cook County address starts with “{q}”, and it isn't a PIN: a PIN has 14 digits, and this has {n}.",
		"search.miss.digits#other": "No Cook County address starts with “{q}”, and it isn't a PIN: a PIN has 14 digits, and this has {n}.",

		// The /search page: its tab title, description and heading.
		"search.page.title":       "Search",
		"search.page.desc":        "Find your Cook County home.",
		"search.page.h1_home":     "Find your home",
		"search.page.h1_township": "Find your township",

		// A 10-digit PIN: Cook's have 14, Lake County's 10.
		"search.short_pin.title":        "Not a full Cook County PIN",
		"search.short_pin.h1":           "That isn't a full Cook County PIN",
		"search.short_pin.not_full":     "That isn't a full Cook County PIN.",
		"search.short_pin.not_cook":     "We check Cook County homes, whose PINs have 14 digits. Type all 14 from your tax bill.",
		"search.short_pin.lake":         "That looks like a Lake County PIN.",
		"search.short_pin.cook_if_cook": "If your home is in Cook County, type all 14 digits of its PIN from your tax bill.",
		// The link to the Lake home or township: {township} is a Lake
		// township's name, {home} an address and city, or the next line.
		"search.short_pin.lake_township": "{township} Township, Lake County",
		"search.short_pin.lake_home":     "{home}, in Lake County",
		"search.short_pin.lake_pin":      "PIN {pin}",
	})
}
