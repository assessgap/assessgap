package i18n

// /deadlines: every appeal window and evidence deadline the Cook County
// Assessor and the Board of Review have posted. The calendar files (.ics)
// it links stay in English.
func init() {
	add(Pl, Catalog{
		"deadlines.title": "Terminy odwołań do Cook County Assessor i Board of Review",
		// The search description. {year}: the next year, 2027.
		"deadlines.desc":            "Wszystkie terminy odwołań do Cook County Assessor i Board of Review opublikowane do tej pory, według gmin, ze źródłem urzędowym. Assessor nie opublikował jeszcze terminów na rok {year}.",
		"deadlines.crumb.deadlines": "Terminy",
		"deadlines.h1":              "Terminy odwołań w sprawie podatku od nieruchomości w hrabstwie Cook",
		"deadlines.intro":           "Wszystkie okresy składania odwołań i terminy na przesłanie dowodów opublikowane przez Cook County Assessor (urząd szacujący nieruchomości hrabstwa Cook) i Board of Review (Komisja Odwoławcza). Każda gmina (township) ma własne terminy w każdym z tych urzędów. Najpierw podajemy to, co jest otwarte, potem to, co nadchodzi, od najbliższych.",
		// <link>: the guide on the two offices.
		"deadlines.order":         "Co roku najpierw rozpoczyna się okres składania odwołań do Assessora dla danej gminy, a potem do Board of Review. Nie trzeba odwoływać się do Assessora przed złożeniem odwołania do Board of Review. <link>Czym różnią się te dwa urzędy</link>",
		"deadlines.find_township": "Nie wiadomo, która to gmina? Znajdź ją po adresie",
		"deadlines.calendars":     "Pliki kalendarza według gmin",
		"deadlines.current":       "Otwarte teraz i nadchodzące",
		"deadlines.none":          "Nic nie jest otwarte i nie opublikowano żadnych przyszłych terminów.",
		// {year}: 2027. {city_year}: the City of Chicago's next reassessment year.
		"deadlines.next_year.heading": "Terminy Assessora na rok {year}: jeszcze nieopublikowane",
		"deadlines.next_year.body":    "Assessor nie opublikował jeszcze żadnych terminów na rok {year} (sprawdzono {date}). Co roku otwiera każdą gminę dla odwołań. Osiem gmin miasta Chicago zostanie też ponownie oszacowanych w roku {city_year}.",
		// The offices' own pages, where the dates come from.
		"deadlines.source.assessor": "Kalendarz Assessora",
		"deadlines.source.bor":      "Terminy Board of Review",
		// English says "townships" for one too, as the page always has.
		"deadlines.not_posted.heading#one":  "Terminy Board of Review jeszcze nieopublikowane ({n} gmina)",
		"deadlines.not_posted.heading#few":  "Terminy Board of Review jeszcze nieopublikowane ({n} gminy)",
		"deadlines.not_posted.heading#many": "Terminy Board of Review jeszcze nieopublikowane ({n} gmin)",
		"deadlines.not_posted.body":         "Sprawdzono {date}. Można zarejestrować się wstępnie w Board of Review, zanim gmina zacznie przyjmować odwołania.",
		"deadlines.preregister":             "Zarejestruj się wstępnie w Board of Review",
		"deadlines.calendars_body":          "Każdy plik zawiera opublikowane terminy gminy jako całodniowe wydarzenia do kalendarza. Plik nie aktualizuje się sam, więc po opublikowaniu nowych terminów należy pobrać go ponownie. Pliki są w języku angielskim.",
		// A folded list's summary. {n}: how many.
		"deadlines.past":     "Wcześniejsze okresy i terminy ({n})",
		"deadlines.reopened": "Ponownie otwarte",
		// After the source's link: "Kalendarz Assessora, sprawdzono 6 grudnia 2026".
		"deadlines.checked": "sprawdzono {date}",
		// What a row is. {group}: the Board's group number.
		"deadlines.what.assessor": "Okres składania odwołań do Assessora",
		"deadlines.what.evidence": "Termin na przesłanie dowodów do Board of Review, grupa {group}",
		"deadlines.what.bor":      "Okres składania odwołań do Board of Review, grupa {group}",
		// A row's state, counted in days from today.
		"deadlines.status.opens_in#one":      "Otwarcie za {n} dzień",
		"deadlines.status.opens_in#few":      "Otwarcie za {n} dni",
		"deadlines.status.opens_in#many":     "Otwarcie za {n} dni",
		"deadlines.status.past":              "Minął",
		"deadlines.status.due_today":         "Termin dziś",
		"deadlines.status.due_tomorrow":      "Termin jutro",
		"deadlines.status.due_in#one":        "Termin za {n} dzień",
		"deadlines.status.due_in#few":        "Termin za {n} dni",
		"deadlines.status.due_in#many":       "Termin za {n} dni",
		"deadlines.status.last_day_today":    "Otwarte · ostatni dzień dziś",
		"deadlines.status.last_day_tomorrow": "Otwarte · ostatni dzień jutro",
		"deadlines.status.last_day_in#one":   "Otwarte · ostatni dzień za {n} dzień",
		"deadlines.status.last_day_in#few":   "Otwarte · ostatni dzień za {n} dni",
		"deadlines.status.last_day_in#many":  "Otwarte · ostatni dzień za {n} dni",
	})
}
