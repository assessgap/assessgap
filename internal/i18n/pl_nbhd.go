package i18n

// Neighborhood pages (/townships/<township>/<code>) and the list of them on
// a township's page. A neighborhood is one of the Cook County Assessor's
// neighborhoods: {code} is its five-digit code, {township} its township's
// name and {place} the places on its parcel records ("Oak Lawn",
// "Chicago (ZIP 60655)"), all of which stay in English.
func init() {
	add(Pl, Catalog{
		"nbhd.crumb": "Rejon {code}",
		"nbhd.h1":    "{place}: odwołania w sprawie podatku od nieruchomości",
		// <link>: jumps to the search box further down the page.
		"nbhd.intro":            "Odwołania do <en>Board of Review</en> (Komisja Odwoławcza) w rejonie (neighborhood) {code} wyznaczonym przez <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook), gmina (township) {township}. <en>Assessor</en> grupuje pobliskie domy w rejony takie jak ten, a nasze sprawdzenie porównuje dom z domami z tego samego rejonu. Nie wiadomo, czy to właściwy rejon? <link>Sprawdź swój dom</link>, a sprawdzenie użyje rejonu, w którym leży ten dom.",
		"nbhd.appeals.heading":  "Właściciele domów, którzy złożyli odwołanie samodzielnie, {years}",
		"nbhd.appeals.appeals":  "Odwołania",
		"nbhd.appeals.reduced":  "Z obniżeniem",
		"nbhd.appeals.sentence": "Odwołania złożone tutaj przez właścicieli domów bez prawnika, zakończone obniżeniem wartości szacunkowej: {reduced} z {appeals}.",
		// {reduced}: a share, "41%".
		"nbhd.appeals.attorney":     "Odwołania złożone przez prawników: {appeals}; {reduced} zakończyło się obniżeniem.",
		"nbhd.when.heading":         "Kiedy można złożyć odwołanie",
		"nbhd.when.township":        "Terminy gminy {township} i jak złożyć odwołanie",
		"nbhd.when.guide_own":       "Jak samodzielnie złożyć odwołanie",
		"nbhd.when.guide_statement": "Pisemne stanowisko",
		"nbhd.check":                "Sprawdź swój dom",
		// The township's Board of Review window. {days_left}: "zostało 14 dni".
		"nbhd.window.open":        "Gmina {township} przyjmuje odwołania do <en>Board of Review</en> do {date} ({days_left}).",
		"nbhd.window.upcoming":    "Gmina {township} rozpoczyna przyjmowanie odwołań do <en>Board of Review</en> {open} i kończy {close}.",
		"nbhd.window.closed":      "Okres składania odwołań do <en>Board of Review</en> w gminie {township} w roku {year} zakończył się {date}. <en>Board of Review</en> otworzy ją ponownie w następnej sesji.",
		"nbhd.window.unscheduled": "<en>Board of Review</en> nie opublikowała jeszcze terminów dla gminy {township}. Można zarejestrować się wstępnie na jej portalu, zanim gmina zacznie przyjmować odwołania.",
		// A folded section's summary.
		"nbhd.fold_summary": "Liczby i położenie domów",
		// Two tables: appeals by who filed, then where the homes are.
		"nbhd.table.filers_caption": "Odwołania do <en>Board of Review</en> według tego, kto je złożył",
		"nbhd.table.filed_by":       "Kto złożył",
		"nbhd.table.appeals":        "Odwołania",
		"nbhd.table.reduced":        "Obniżono",
		"nbhd.table.avg_cut":        "Średnie obniżenie",
		"nbhd.table.row_owners":     "Złożone samodzielnie",
		"nbhd.table.row_attorneys":  "Złożone przez prawnika",
		"nbhd.table.places_caption": "Gdzie leżą domy jednorodzinne i szeregowe w tym rejonie",
		"nbhd.table.place":          "Miejscowość w danych działki",
		"nbhd.table.homes":          "Domy",
		"nbhd.table.share":          "Udział",
		"nbhd.table.zip":            "ZIP {zip}",
		"nbhd.table.no_muni":        "Brak miejscowości w danych",
		"nbhd.notes.appeals":        "Decyzje <en>Board of Review</en> z otwartych danych hrabstwa Cook, lata podatkowe {years}, dla nieruchomości mieszkalnych innych niż mieszkania (condo) w tym rejonie. Odwołanie to jedna nieruchomość w jednym roku podatkowym, więc dom, który odwoływał się dwa razy, liczy się dwa razy. Średnie obniżenie uwzględnia tylko odwołania zakończone obniżeniem, jako odsetek wartości szacunkowej.",
		// {homes}: a count, "1 234".
		"nbhd.notes.places": "Miejscowości pochodzą z danych działek Assessora dla {homes} domów jednorodzinnych i szeregowych w tym rejonie. Miejscowość, w której leży mniej niż jedna dziesiąta z nich, nie jest wymieniona.",
		// The links at the foot of the page, for screen readers.
		"nbhd.more_nav": "Więcej w tej gminie",
		"nbhd.back":     "Rejony w gminie {township}",
		"nbhd.guides":   "Poradniki",

		// A neighborhood's name where it has no better one, built from its
		// parcel records. {zips}: "60625, 60630". {place}: "Oak Lawn".
		"nbhd.place.zip":          "ZIP {zips}",
		"nbhd.place.zip_area":     "okolice ZIP {zip}",
		"nbhd.place.code":         "Rejon {code}",
		"nbhd.place.with_zip":     "{place} (ZIP {zips})",
		"nbhd.place.chicago_area": "Chicago, okolice ZIP {zip}",
		"nbhd.place.area":         "okolice {place}",
		// The last two of a list of places: "Oak Lawn, Hometown i Chicago Ridge".
		"nbhd.place.and": "{list} i {last}",
		// Search titles, longest first; the shortest that fits is used.
		"nbhd.title.long":  "{place}: odwołania w sprawie podatku od nieruchomości, rejon {code}",
		"nbhd.title.short": "{place}: odwołania podatkowe, rejon {code}",
		"nbhd.title.code":  "Rejon {code}: odwołania w sprawie podatku od nieruchomości",
		// Search descriptions. {appeals}: a count; {years}: "2023–2025".
		"nbhd.desc.long":  "{place}, gmina {township}, hrabstwo Cook, rejon {code}: liczba odwołań do <en>Board of Review</en> złożonych samodzielnie w latach {years}: {appeals}, oraz odsetek zakończonych obniżeniem.",
		"nbhd.desc.short": "{place}, gmina {township}, hrabstwo Cook, rejon {code}: liczba odwołań do <en>Board of Review</en> złożonych samodzielnie w latach {years}: {appeals}.",

		// The list on a township's page. {n}: at least 50.
		"nbhd.list.intro":    "Wyniki odwołań w każdym rejonie wyznaczonym przez Assessora, w którym właściciele samodzielnie złożyli co najmniej {n} odwołań, według miejscowości w danych działek.",
		"nbhd.list.row#one":  "Rejon {code} · {appeals} odwołanie",
		"nbhd.list.row#few":  "Rejon {code} · {appeals} odwołania",
		"nbhd.list.row#many": "Rejon {code} · {appeals} odwołań",
		"nbhd.list.summary":  "Rejony w gminie {name} ({n})",
	})
}
