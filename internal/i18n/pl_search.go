package i18n

// The address/PIN search: the box, its suggestions, /search, and the answer
// to a 10-digit PIN.
func init() {
	add(Pl, Catalog{
		"search.label": "Adres domu lub PIN",
		// The search button: opens the home's check, or finds its township.
		"search.check": "Sprawdź",
		"search.find":  "Znajdź",
		// The example in the empty box: an address as Cook County writes it.
		"search.placeholder": "np. 1234 W Main St",
		// The line under the box: on the townships page, and everywhere else.
		"search.hint.pin":  "Można też wpisać 14-cyfrowy PIN z rachunku podatkowego.",
		"search.hint.home": "Domy jednorodzinne i szeregowe w hrabstwie Cook. <strong>Mieszkań (condo) i budynków z 2–6 mieszkaniami (2–6 flat) jeszcze nie obsługujemy.</strong> Można też wpisać 14-cyfrowy PIN z rachunku podatkowego.",

		// The heading of the suggestions.
		"search.matches.home#one":     "{n} pasujący dom",
		"search.matches.home#few":     "{n} pasujące domy",
		"search.matches.home#many":    "{n} pasujących domów",
		"search.matches.address#one":  "{n} pasujący adres",
		"search.matches.address#few":  "{n} pasujące adresy",
		"search.matches.address#many": "{n} pasujących adresów",
		// A suggestion's property type, first on its second line, from the
		// Assessor's class (search.ClassKind). flat: "2-11 Apartment building
		// with 2 to 6 units"; mixed_use: "2-12 Mixed-use commercial/residential
		// building", 6 units or fewer; apartments: rental buildings of 7 or more
		// units (major classes 3 and 9); parking and common: a condo PIN the
		// Assessor marks as a parking space or common area.
		"search.kind.condo":      "Mieszkanie (condo)",
		"search.kind.flat":       "Budynek z 2–6 mieszkaniami",
		"search.kind.mixed_use":  "Lokal usługowy z mieszkaniami",
		"search.kind.townhome":   "Dom szeregowy",
		"search.kind.house":      "Dom",
		"search.kind.coop":       "Spółdzielnia",
		"search.kind.land":       "Działka niezabudowana",
		"search.kind.garage":     "Garaż",
		"search.kind.apartments": "Budynek z mieszkaniami na wynajem",
		"search.kind.nonprofit":  "Organizacja non-profit",
		"search.kind.commercial": "Nieruchomość komercyjna",
		"search.kind.industrial": "Nieruchomość przemysłowa",
		"search.kind.exempt":     "Zwolniona z podatku",
		"search.kind.railroad":   "Kolej",
		"search.kind.parking":    "Miejsce parkingowe",
		"search.kind.common":     "Część wspólna",
		"search.kind.other":      "Inna nieruchomość",
		// A suggestion's unit, after its street: {unit} is as the county
		// writes it ("203", "2B", "G-2").
		"search.unit": "Lokal {unit}",
		// Facts on a suggestion's second line, after its type. {sqft} is a
		// number ("1,250"); {year} a year.
		"search.fact.sqft":      "{sqft} stóp²",
		"search.fact.beds#one":  "{n} sypialnia",
		"search.fact.beds#few":  "{n} sypialnie",
		"search.fact.beds#many": "{n} sypialni",
		"search.fact.built":     "Rok budowy {year}",
		// Under the suggestions when they are all in one township.
		// {township} is a township's name ("Hyde Park").
		"search.township_dates": "Terminy odwołań w gminie {township}",
		"search.township":       "Gmina {township}",
		"search.no_township":    "Nie mamy danych o gminie tego domu.",

		// What a search with no match says. {q} is what the reader typed; {n}
		// how many digits it has (fewer than 14).
		"search.miss.short":   "Należy wpisać co najmniej 3 znaki: początek adresu albo 14-cyfrowy PIN z rachunku podatkowego.",
		"search.miss.address": "Żaden adres w hrabstwie Cook nie zaczyna się od „{q}”. Prosimy sprawdzić pisownię ulicy albo wpisać tylko numer domu i początek nazwy ulicy, np. „1234 W Ma”.",
		// What was typed doesn't start with a digit.
		"search.miss.no_number": "Żaden adres w hrabstwie Cook nie zaczyna się od „{q}”. Należy zacząć od numeru domu, np. „1234 W Main”.",
		// Above the closest spellings of an address that matches nothing.
		"search.near":             "Żaden adres w hrabstwie Cook nie zaczyna się od „{q}”. Czy chodzi o jeden z tych adresów?",
		"search.miss.pin":         "W naszych danych nie ma domu z numerem PIN „{q}”. Prosimy porównać go z rachunkiem podatkowym.",
		"search.miss.digits#one":  "Żaden adres w hrabstwie Cook nie zaczyna się od „{q}” i nie jest to PIN: PIN ma 14 cyfr, a tu jest tylko {n} cyfra.",
		"search.miss.digits#few":  "Żaden adres w hrabstwie Cook nie zaczyna się od „{q}” i nie jest to PIN: PIN ma 14 cyfr, a tu są tylko {n} cyfry.",
		"search.miss.digits#many": "Żaden adres w hrabstwie Cook nie zaczyna się od „{q}” i nie jest to PIN: PIN ma 14 cyfr, a tu jest tylko {n} cyfr.",

		// The /search page: its tab title, description and heading.
		"search.page.title":       "Wyszukiwanie",
		"search.page.desc":        "Znajdź swój dom w hrabstwie Cook.",
		"search.page.h1_home":     "Znajdź swój dom",
		"search.page.h1_township": "Znajdź swoją gminę",

		// A 10-digit PIN: Cook's have 14, Lake County's 10.
		"search.short_pin.title":        "To nie jest pełny PIN z hrabstwa Cook",
		"search.short_pin.h1":           "To nie jest pełny PIN z hrabstwa Cook",
		"search.short_pin.not_full":     "To nie jest pełny PIN z hrabstwa Cook.",
		"search.short_pin.not_cook":     "Sprawdzamy domy w hrabstwie Cook, których PIN ma 14 cyfr. Należy wpisać wszystkie 14 cyfr z rachunku podatkowego.",
		"search.short_pin.lake":         "To wygląda na PIN z hrabstwa Lake.",
		"search.short_pin.cook_if_cook": "Jeśli dom znajduje się w hrabstwie Cook, należy wpisać wszystkie 14 cyfr jego numeru PIN z rachunku podatkowego.",
		// The link to the Lake home or township.
		"search.short_pin.lake_township": "Gmina {township}, hrabstwo Lake",
		"search.short_pin.lake_home":     "{home}, hrabstwo Lake",
		"search.short_pin.lake_pin":      "PIN {pin}",
	})
}
