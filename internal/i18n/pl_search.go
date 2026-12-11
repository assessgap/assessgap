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
		// A suggestion's property type, beside its PIN.
		"search.kind.condo":        "Mieszkanie (condo)",
		"search.kind.multi_family": "Dom wielorodzinny",
		"search.kind.townhome":     "Dom szeregowy",
		"search.kind.home":         "Dom",
		"search.kind.other":        "Inne",
		// {township} is a township's name ("Hyde Park").
		"search.township_dates": "Terminy gminy {township}",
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
