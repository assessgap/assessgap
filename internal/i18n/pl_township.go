package i18n

// The townships list (/townships) and each township's page
// (/townships/<slug>). {name} is always a township's name ("Worth",
// "Lake View"), which stays in English; a date is already written in the
// page's language.
func init() {
	add(Pl, Catalog{
		// /townships
		"township.index.title": "Terminy odwołań w sprawie podatku od nieruchomości w hrabstwie Cook według gmin",
		"township.index.h1":    "Terminy odwołań do <en>Board of Review</en> według gmin",
		"township.index.intro": "<en>Cook County Board of Review</en> (Komisja Odwoławcza hrabstwa Cook) w każdej sesji otwiera każdą z 38 gmin (township) hrabstwa dla odwołań na co najmniej 30 dni. Po wybraniu gminy widać jej terminy, niedawne wyniki odwołań i sposób samodzielnego złożenia odwołania.",
		// {year}: the Board's session year, 2026. <link>: the Board's own page, which opens in a new tab.
		"township.index.source":    "Na podstawie harmonogramu <en>Board of Review</en> na rok {year}, sprawdzono {date}. <link>Terminy <en>Board of Review</en></link>",
		"township.index.az":        "Wszystkie 38 gmin, A–Z",
		"township.index.find":      "Znajdź swoją gminę",
		"township.index.find_help": "Nie wiadomo, w której gminie jest dom? Po wyszukaniu adresu otworzy się strona jego gminy.",
		// The links to each status group, for screen readers.
		"township.index.status_nav":  "Gminy według stanu przyjmowania odwołań",
		"township.index.preregister": "Można zarejestrować się wstępnie w <en>Board of Review</en>, zanim gmina zacznie przyjmować odwołania.",
		// The status groups' headings.
		"township.group.open":        "Otwarte teraz",
		"township.group.upcoming":    "Wkrótce otwarcie",
		"township.group.unscheduled": "Terminy jeszcze nieopublikowane",
		"township.group.closed":      "Zamknięte w sesji {year}",
		// A township's line in the list. {days_left}: "zostało 14 dni".
		"township.row.open":        "Zamknięcie {date} ({days_left})",
		"township.row.upcoming":    "Otwarcie {open}, zamknięcie {close}",
		"township.row.closed":      "Zamknięte {date}",
		"township.row.unscheduled": "<en>Board of Review</en> nie opublikowała jeszcze terminów",

		// A township's page.
		"township.page.h1":    "Odwołania w sprawie podatku od nieruchomości: gmina {name}",
		"township.page.intro": "Terminy <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) i <en>Board of Review</en> (Komisja Odwoławcza) dla gminy (township) {name}, niedawne wyniki odwołań i jak samodzielnie złożyć odwołanie do <en>Board of Review</en>.",
		// <link>: back to /townships.
		"township.page.not_this":   "To nie {name}? <link>Terminy odwołań według gmin →</link>",
		"township.page.check_home": "Sprawdź dom w gminie {name}",
		// The links to the townships before and after this one, for screen readers.
		"township.page.other_nav": "Inne gminy",
		"township.page.all_dates": "Terminy odwołań według gmin",

		// The email signup's heading and first line.
		"township.notify.title_closed": "E-mail, gdy gmina {name} ponownie zacznie przyjmować odwołania",
		"township.notify.title_open":   "Terminy gminy {name} e-mailem",
		"township.notify.title":        "E-mail, gdy gmina {name} zacznie przyjmować odwołania",
		"township.notify.intro_open":   "Gmina {name} przyjmuje odwołania do {date}. E-maile są w języku angielskim.",
		"township.notify.intro":        "Napiszemy, gdy <en>Board of Review</en> otworzy gminę {name} dla odwołań. E-maile są w języku angielskim.",

		// The Board of Review's filing window. {year}: the session, 2026.
		"township.window.heading":         "Okres składania odwołań do <en>Board of Review</en> (Komisja Odwoławcza), sesja {year}",
		"township.window.opens":           "Otwarcie",
		"township.window.closes":          "Zamknięcie",
		"township.window.evidence":        "Termin na przesłanie dowodów",
		"township.window.schedule_source": "Na podstawie opublikowanego harmonogramu <en>Board of Review</en> (grupa {group}), sprawdzono {date}.",
		"township.window.no_dates":        "<en>Board of Review</en> otwiera gminę, gdy <en>Assessor</en> zakończy jej oszacowanie, i nie ustala terminów z wyprzedzeniem.",
		"township.window.decision":        "Data decyzji",
		"township.window.rereview":        "Zakończenie ponownego rozpatrzenia (re-review)",
		"township.window.not_posted":      "Jeszcze nieopublikowane",
		// {rev}: the date the Board revised its file.
		"township.window.results_source": "Na podstawie opublikowanych przez <en>Board of Review</en> terminów ponownego rozpatrzenia i decyzji (zmienionych {rev}), sprawdzono {date}.",
		"township.window.results_link":   "Terminy <en>Board of Review</en> (PDF)",
		// {year}: the next year, 2027.
		"township.window.next":        "Następnie dla gminy {name}: okres odwołań do <en>Cook County Assessor</en> na rok {year}, potem sesja <en>Board of Review</en> {year}. Żaden z urzędów nie opublikował jeszcze terminów na rok {year}.",
		"township.window.file_portal": "Złóż odwołanie na portalu <en>Board of Review</en>",
		"township.window.preregister": "Zarejestruj się wstępnie w <en>Board of Review</en>",
		"township.window.board_dates": "Terminy <en>Board of Review</en>",

		// The Cook County Assessor's window.
		"township.assessor.heading":          "Okres składania odwołań do <en>Cook County Assessor</en>",
		"township.assessor.heading_year":     "Okres składania odwołań do <en>Cook County Assessor</en>, {year}",
		"township.assessor.opens":            "Otwarcie",
		"township.assessor.opened":           "Otwarto",
		"township.assessor.label_open":       "Otwarte do {date}",
		"township.assessor.label_upcoming":   "Otwarcie {date}",
		"township.assessor.label_closed":     "Zamknięte {date}",
		"township.assessor.label_not_posted": "Terminy jeszcze nieopublikowane",
		"township.assessor.last_day":         "Ostatni dzień na złożenie odwołania",
		// The three areas the Assessor reassesses in turn, as {triad} below.
		"township.triad.city":       "w mieście Chicago",
		"township.triad.north":      "na północnych przedmieściach",
		"township.triad.south_west": "na południowych i zachodnich przedmieściach",
		// {years}: "2024 i 2027".
		"township.assessor.triad":           "Gmina {name} leży {triad}. Lata jej ponownego oszacowania to {years}.",
		"township.assessor.triad_cycle":     "<en>Assessor</en> ponownie szacuje każdy obszar co trzy lata, więc następne ponowne oszacowanie przypada na rok {year}.",
		"township.assessor.triad_notice":    "Gdy gmina {name} zacznie przyjmować odwołania w roku {year}, właściciele otrzymają pocztą Reassessment Notice (zawiadomienie o ponownym oszacowaniu), na którym wydrukowany jest ostatni dzień na złożenie odwołania.",
		"township.assessor.next_not_posted": "<en>Assessor</en> nie opublikował jeszcze kolejnych terminów dla gminy {name}. Raz w roku otwiera każdą gminę dla odwołań.",
		"township.assessor.missed":          "Według Assessora, jeśli w roku ponownego oszacowania termin zostanie przekroczony, odwołanie można złożyć w następnym roku, gdy gmina zacznie przyjmować odwołania.",
		"township.assessor.order":           "Co roku najpierw przypada okres odwołań do Assessora, a potem do <en>Board of Review</en>. Nie trzeba odwoływać się do Assessora przed złożeniem odwołania do <en>Board of Review</en>: według <en>Board of Review</en> nie jest się w gorszej sytuacji niezależnie od tego, czy <en>Assessor</en> obniżył wartość szacunkową, czy odmówił obniżenia. Po decyzji <en>Board of Review</en> można złożyć odwołanie do stanowej <en>Property Tax Appeal Board</en> (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB) albo do <en>Cook County Circuit Court</en> (sąd okręgowy hrabstwa Cook).",
		"township.assessor.source":          "Na podstawie kalendarza Assessora, sprawdzono {date}.",
		"township.assessor.file_online":     "Odwołania online do Assessora",
		"township.assessor.calendar":        "Kalendarz Assessora",
		"township.assessor.differ":          "Czym różnią się te dwa urzędy",
		// The calendar file's link (the file itself stays in English).
		"township.assessor.ics_ahead":     "Terminy gminy {name} do kalendarza (.ics, w języku angielskim)",
		"township.assessor.ics_past":      "Wcześniejsze terminy gminy {name} (.ics, w języku angielskim)",
		"township.assessor.all_deadlines": "Terminy wszystkich gmin",
		"township.assessor.ics_all_past":  "Wszystkie terminy w pliku gminy {name} już minęły. Po opublikowaniu nowych terminów należy pobrać plik ponownie.",

		// The county's data on the township.
		"township.facts.heading": "Gmina {name} w danych hrabstwa",
		// {homes}: a count, "12 345".
		"township.facts.homes":    "<strong>{homes}</strong> – liczba domów jednorodzinnych i szeregowych (klasy 202–210, 234, 278 i 295). Większość z nich możemy sprawdzić. Kilku, np. działek z więcej niż jednym budynkiem, jeszcze nie.",
		"township.facts.outcomes": "Niedawne wyniki odwołań do <en>Board of Review</en>",
		// The outcomes tables' column headings.
		"township.facts.col_filed_by": "Kto złożył",
		"township.facts.col_appeals":  "Odwołania",
		"township.facts.col_reduced":  "Z obniżeniem",
		"township.facts.col_avg_cut":  "Średnie obniżenie",
		"township.facts.row_pro_se":   "Złożone samodzielnie",
		"township.facts.row_attorney": "Złożone przez prawnika",
		// {years}: "2023–2025". {past_results}: the sentence data.past_results.
		"township.facts.source":     "Decyzje <en>Board of Review</en> z otwartych danych hrabstwa Cook, lata podatkowe {years}, dla domów innych niż mieszkania (condo). Średnie obniżenie uwzględnia tylko odwołania zakończone obniżeniem, jako odsetek wartości szacunkowej. {past_results}",
		"township.facts.no_records": "Nie mamy niedawnych danych o odwołaniach do <en>Board of Review</en> dla gminy {name}.",

		// The Assessor's outcomes by year, folded.
		"township.outcomes.summary":      "Wyniki odwołań do Assessora według roku",
		"township.outcomes.col_year":     "Rok",
		"township.outcomes.reassessment": "ponowne oszacowanie",
		// For screen readers, in place of a dash.
		"township.outcomes.few_cuts":       "Mniej niż 10 obniżeń",
		"township.outcomes.note_undecided": "Nie wszystkie decyzje już zapadły",
		"township.outcomes.note_few":       "Mniej niż {n} odwołań",
		// {past_results}: the sentence data.past_results.
		"township.outcomes.source": "Decyzje Assessora z otwartych danych hrabstwa Cook, dla klas domów wymienionych powyżej, właściciele i prawnicy łącznie. {past_results} Obniżenie oznacza, że wartość ustalona przez Assessora po odwołaniu była niższa niż przed nim. Średnia uwzględnia tylko takie odwołania, jako odsetek wartości sprzed odwołania, i wymaga co najmniej 10 z nich (kreska oznacza mniej). Rok z mniej niż 10 rozstrzygniętymi odwołaniami nie ma podanych liczb. Każdy urząd zaczyna od innej wartości, więc ta tabela i tabela <en>Board of Review</en> nie porównują tych dwóch urzędów.",

		// How to file at the Board, in five steps. „Submit an Appeal” and
		// „Property Over-Assessed” are the portal's own words.
		"township.file.heading":  "Jak samodzielnie złożyć odwołanie do <en>Board of Review</en>",
		"township.file.own_name": "Odwołanie dotyczące domu można złożyć we własnym imieniu. Złożenie odwołania w imieniu innej osoby wymaga prawnika (Rule 1, zasada 1 regulaminu <en>Board of Review</en>).",
		"township.file.step1":    "Znaleźć 14-cyfrowy PIN. Jest na rachunku podatkowym, pokazuje go też wyszukiwarka powyżej.",
		// Step 2, by the township's state.
		"township.file.step2_open":     "Dopóki <en>Board of Review</en> przyjmuje odwołania z gminy {name}, należy wejść na portal odwołań <en>Board of Review</en>, wybrać „<en>Submit an Appeal</en>” (złóż odwołanie), a potem typ odwołania „<en>Property Over-Assessed</en>”. Odwołanie można złożyć z kontem lub jako gość; gość otrzymuje decyzję wyłącznie pocztą.",
		"township.file.step2_closed":   "Gdy <en>Board of Review</en> ponownie otworzy gminę {name}, należy wejść na portal odwołań <en>Board of Review</en>, wybrać „<en>Submit an Appeal</en>” (złóż odwołanie), a potem typ odwołania „<en>Property Over-Assessed</en>”. Odwołanie można złożyć z kontem lub jako gość; gość otrzymuje decyzję wyłącznie pocztą.",
		"township.file.step2_upcoming": "Gdy <en>Board of Review</en> otworzy gminę {name} {date}, należy wejść na portal odwołań <en>Board of Review</en>, wybrać „<en>Submit an Appeal</en>” (złóż odwołanie), a potem typ odwołania „<en>Property Over-Assessed</en>”. Odwołanie można złożyć z kontem lub jako gość; gość otrzymuje decyzję wyłącznie pocztą.",
		"township.file.step2":          "Gdy <en>Board of Review</en> otworzy gminę {name}, należy wejść na portal odwołań <en>Board of Review</en>, wybrać „<en>Submit an Appeal</en>” (złóż odwołanie), a potem typ odwołania „<en>Property Over-Assessed</en>”. Odwołanie można złożyć z kontem lub jako gość; gość otrzymuje decyzję wyłącznie pocztą.",
		"township.file.step3_dated":    "Po złożeniu odwołania należy przesłać dowody w terminie na przesłanie dowodów, czyli do {date}. <en>Board of Review</en> nie przyjmuje dowodów po terminie. Jej Rule 14 wymaga briefu (pisemnego stanowiska) z kolorowym zdjęciem frontu domu wykonanym w ciągu ostatnich 12 miesięcy. Wymienienie porównywalnych domów nie jest obowiązkowe: analitycy <en>Board of Review</en> sami je wyszukują.",
		// Closed, with its evidence deadline still ahead.
		"township.file.step3_closed": "Jeśli odwołanie zostało złożone przed zamknięciem, dowody należy przesłać w terminie na przesłanie dowodów, czyli do {date}. Przy odwołaniu złożonym w kolejnej sesji obowiązuje termin, który <en>Board of Review</en> opublikuje razem z terminami tej sesji. <en>Board of Review</en> nie przyjmuje dowodów po terminie. Jej Rule 14 wymaga briefu (pisemnego stanowiska) z kolorowym zdjęciem frontu domu wykonanym w ciągu ostatnich 12 miesięcy. Wymienienie porównywalnych domów nie jest obowiązkowe: analitycy <en>Board of Review</en> sami je wyszukują.",
		"township.file.step3":        "Po złożeniu odwołania należy przesłać dowody w terminie na przesłanie dowodów, który <en>Board of Review</en> publikuje razem z terminami gminy. <en>Board of Review</en> nie przyjmuje dowodów po terminie. Jej Rule 14 wymaga briefu (pisemnego stanowiska) z kolorowym zdjęciem frontu domu wykonanym w ciągu ostatnich 12 miesięcy. Wymienienie porównywalnych domów nie jest obowiązkowe: analitycy <en>Board of Review</en> sami je wyszukują.",
		// {weeks}: "8–16".
		"township.file.step4": "Przy składaniu odwołania można poprosić o rozprawę (hearing). Rozprawy dla osób składających odwołanie samodzielnie odbywają się telefonicznie, a rezygnacja z rozprawy nie wiąże się z żadną karą. Według <en>Board of Review</en> decyzje zapadają {weeks} tygodni po zamknięciu okresu składania odwołań w gminie.",
		// {days}: 3 (Board Rule 26). {ptab_days}: 30.
		"township.file.step5":      "Jeśli decyzja budzi zastrzeżenia, można poprosić <en>Board of Review</en> o ponowne rozpatrzenie (re-review) w ciągu {days} dni od daty wydrukowanej na piśmie z decyzją. Rule 26 nie określa, czy chodzi o dni kalendarzowe, czy robocze. Wniosek składa się na piśmie (online, faksem lub osobiście), z numerem skargi (complaint number) i numerem PIN, i należy wskazać jedną z podstaw wymienionych w tej zasadzie. Nowe argumenty nie są dopuszczalne. Można też odwołać się do stanowej <en>Property Tax Appeal Board</en> (PTAB) w ciągu {ptab_days} dni od pisemnej decyzji <en>Board of Review</en>.",
		"township.file.link_forms": "Formularz i co do niego dołączyć",
		"township.file.link_brief": "Pisemne stanowisko",
		"township.file.link_how":   "Jak to działa",
		"township.file.link_notes": "Nasze notatki o składaniu odwołań, ze źródłami",
	})
}
