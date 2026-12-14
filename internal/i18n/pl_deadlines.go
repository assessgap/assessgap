package i18n

// /deadlines: every appeal window and evidence deadline the Cook County
// Assessor and the Board of Review have posted. The calendar files (.ics)
// it links stay in English.
func init() {
	add(Pl, Catalog{
		"deadlines.title": "Terminy odwołań do <en>Cook County Assessor</en> i <en>Board of Review</en>",
		// The search description. {year}: the next year, 2027.
		"deadlines.desc":            "Wszystkie terminy odwołań do <en>Cook County Assessor</en> i <en>Board of Review</en> opublikowane do tej pory, według gmin, ze źródłem urzędowym. <en>Assessor</en> nie opublikował jeszcze terminów na rok {year}.",
		"deadlines.crumb.deadlines": "Terminy",
		"deadlines.h1":              "Terminy odwołań w sprawie podatku od nieruchomości w hrabstwie Cook",
		"deadlines.intro":           "Wszystkie okresy składania odwołań i terminy na przesłanie dowodów opublikowane przez <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) i <en>Board of Review</en> (Komisja Odwoławcza). Każda gmina (township) ma własne terminy w każdym z tych urzędów. Najpierw podajemy to, co jest otwarte, potem to, co nadchodzi, od najbliższych.",
		// <link>: the guide on the two offices.
		"deadlines.order":         "Co roku najpierw rozpoczyna się okres składania odwołań do Assessora dla danej gminy, a potem do <en>Board of Review</en>. Nie trzeba odwoływać się do Assessora przed złożeniem odwołania do <en>Board of Review</en>. <link>Czym różnią się te dwa urzędy</link>",
		"deadlines.find_township": "Nie wiadomo, która to gmina? Znajdź ją po adresie",
		"deadlines.calendars":     "Pliki kalendarza według gmin",
		"deadlines.current":       "Otwarte teraz i nadchodzące",
		"deadlines.none":          "Nic nie jest otwarte i nie opublikowano żadnych przyszłych terminów.",
		// {year}: 2027. {city_year}: the City of Chicago's next reassessment year.
		"deadlines.next_year.heading": "Terminy Assessora na rok {year}: jeszcze nieopublikowane",
		"deadlines.next_year.body":    "<en>Assessor</en> nie opublikował jeszcze żadnych terminów na rok {year} (sprawdzono {date}). Co roku otwiera każdą gminę dla odwołań. Osiem gmin miasta Chicago zostanie też ponownie oszacowanych w roku {city_year}.",
		// The offices' own pages, where the dates come from.
		"deadlines.source.assessor": "Kalendarz Assessora",
		"deadlines.source.bor":      "Terminy <en>Board of Review</en>",
		// English says "townships" for one too, as the page always has.
		"deadlines.not_posted.heading#one":  "Terminy <en>Board of Review</en> jeszcze nieopublikowane ({n} gmina)",
		"deadlines.not_posted.heading#few":  "Terminy <en>Board of Review</en> jeszcze nieopublikowane ({n} gminy)",
		"deadlines.not_posted.heading#many": "Terminy <en>Board of Review</en> jeszcze nieopublikowane ({n} gmin)",
		"deadlines.not_posted.body":         "Sprawdzono {date}. Można zarejestrować się wstępnie w <en>Board of Review</en>, zanim gmina zacznie przyjmować odwołania.",
		"deadlines.preregister":             "Zarejestruj się wstępnie w <en>Board of Review</en>",
		"deadlines.calendars_body":          "Każdy plik zawiera opublikowane terminy gminy jako całodniowe wydarzenia do kalendarza. Plik nie aktualizuje się sam, więc po opublikowaniu nowych terminów należy pobrać go ponownie. Pliki są w języku angielskim.",
		// A folded list's summary. {n}: how many.
		"deadlines.past":     "Wcześniejsze okresy i terminy ({n})",
		"deadlines.reopened": "Ponownie otwarte",
		// After the source's link: "Kalendarz Assessora, sprawdzono 6 grudnia 2026".
		"deadlines.checked": "sprawdzono {date}",
		// What a row is. {group}: the Board's group number.
		"deadlines.what.assessor": "Okres składania odwołań do Assessora",
		"deadlines.what.evidence": "Termin na przesłanie dowodów do <en>Board of Review</en>, grupa {group}",
		"deadlines.what.bor":      "Okres składania odwołań do <en>Board of Review</en>, grupa {group}",
		// A row's state, counted in days from today.
		"deadlines.status.opens_in#one":  "Otwarcie za {n} dzień",
		"deadlines.status.opens_in#few":  "Otwarcie za {n} dni",
		"deadlines.status.opens_in#many": "Otwarcie za {n} dni",
		"deadlines.status.past":          "Minął",
		"deadlines.status.due_today":     "Termin dziś",
		"deadlines.status.due_tomorrow":  "Termin jutro",
		"deadlines.status.due_in#one":    "Termin za {n} dzień",
		"deadlines.status.due_in#few":    "Termin za {n} dni",
		"deadlines.status.due_in#many":   "Termin za {n} dni",
		// An open window. {days_left}: window.days_left, counting today:
		// "zostało 21 dni", "ostatni dzień".
		"deadlines.status.open": "Otwarte · {days_left}",
		// A township's calendar file link: its name and, for screen readers,
		// what the link downloads.
		"deadlines.calendar_link": "{name}<sr> (plik kalendarza)</sr>",
	})
}
