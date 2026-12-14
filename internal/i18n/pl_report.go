package i18n

// The details page (/check/{pin}/details): the headline and figures, the
// chart, the record, the tax-bill exemptions, past appeals, the similar
// homes and the footnote. The engine's own sentences are in pl_engine.go.
//
// Figures come formatted: {rate} and {median} are dollars per square foot,
// {value}, {now} and {less} are assessed values in dollars (never market
// value or tax), {pct} a whole percent.
func init() {
	add(Pl, Catalog{
		// The browser tab and the search snippet. {name} is the address, or
		// report.pin when there's none.
		"report.title":         "Wszystkie szczegóły · {name}",
		"report.description":   "{name}: jak wartość szacunkowa wypada na tle podobnych domów.",
		"report.back":          "Wróć do kroków",
		"report.crumb.details": "Wszystkie szczegóły",
		"report.pin":           "PIN {pin}",
		// Under the address. The <nowrap> words stay on one line.
		"report.place":    "{location} · <nowrap>PIN {pin}</nowrap> · Rok podatkowy {year}",
		"report.township": "gmina {township}",

		// ---- The headline: a fact, never a verdict. The three pieces read as
		// one sentence.
		// The short fact above the details: {lower} of {n} homes.
		"report.badge.too_few":    "Zbyt mało podobnych domów",
		"report.badge_sentence":   "{badge}.",
		"report.result.rate#one":  "Państwa budynek: {rate}. Mediana (wartość środkowa) dla {n} podobnego domu w okolicy: {median}.",
		"report.result.rate#few":  "Państwa budynek: {rate}. Mediana (wartość środkowa) dla {n} podobnych domów w okolicy: {median}.",
		"report.result.rate#many": "Państwa budynek: {rate}. Mediana (wartość środkowa) dla {n} podobnych domów w okolicy: {median}.",
		// The assessed value at the similar homes' median rate. Not a market
		// value and not a tax bill.
		"report.result.reduction": "Przy stawce mediany tych domów wartość szacunkowa tego domu wynosiłaby {value}, a nie {now}: <strong>o {less} mniej</strong>. Podatek od nieruchomości oblicza się na podstawie wartości szacunkowej, ale to nie jest Państwa rachunek podatkowy.",
		// A rate with its unit.
		"report.per_sq_ft_short": "{rate}/stopę²",

		// ---- The one past-appeal rate quoted, then its caveat.
		"report.appeals.heading": "Wcześniejsze odwołania",

		// ---- Back to the guided check.
		"report.next.heading":     "Co dalej",
		"report.next.with_report": "Terminy dla gminy i kroki składania odwołania, ekran po ekranie, z raportem z dowodami (PDF, w języku angielskim), jeśli zdecydują się Państwo złożyć odwołanie.",
		"report.next.steps":       "Terminy dla gminy i kroki składania odwołania, ekran po ekranie.",
		"report.next.button":      `Przejdź do kroków <span aria-hidden="true">→</span>`,

		// ---- The chart.
		"report.compare.heading": "Jak ten dom wypada na tle podobnych",
		"report.compare.lead":    "Wartość szacunkowa budynku na stopę kwadratową, z publicznych danych hrabstwa. Grunt nie jest wliczony. <link>Jak to działa →</link>",
		// The chart's description for screen readers.
		"report.chart.closest":    "{homes} (lista poniżej)",
		"report.chart.others":     "Inne podobne domy",
		"report.chart.similar":    "Podobne domy",
		"report.chart.gap_legend": "Różnica",
		// The evidence report's homes; it can start a heading.
		"report.most_similar#one":  "najbardziej podobny dom",
		"report.most_similar#few":  "{n} najbardziej podobne domy",
		"report.most_similar#many": "{n} najbardziej podobnych domów",

		// ---- The evidence report's homes, under the chart.
		"report.closest.heading":        "{homes} w raporcie z dowodami",
		"report.closest.lead":           "Od najbardziej podobnego ({lower}) i czym każdy różni się od tego domu.",
		"report.closest.no_differences": "brak różnic w porównywanych cechach",
		"report.per_sq_ft":              "na stopę²",
		"report.miles.under":            "<0,1 mili",
		"report.miles":                  "{mi} mili",

		// ---- Every similar home, in a table that scrolls sideways.
		"report.grid.all_homes#one":  "Podobny dom ({n}) ze wszystkimi szczegółami",
		"report.grid.all_homes#few":  "Podobne domy ({n}) ze wszystkimi szczegółami",
		"report.grid.all_homes#many": "Podobne domy ({n}) ze wszystkimi szczegółami",
		"report.grid.matched":        "Kryteria dopasowania: {search}. Ten dom jest w pierwszym wierszu.",
		"report.grid.shaded#one":     "Zacieniony wiersz to dom z raportu z dowodami, wymieniony powyżej.",
		"report.grid.shaded#few":     "{n} zacienione wiersze to domy z raportu z dowodami, wymienione powyżej.",
		"report.grid.shaded#many":    "{n} zacienionych wierszy to domy z raportu z dowodami, wymienione powyżej.",
		"report.grid.scroll":         "Tabelę można przewinąć w bok.",
		"report.grid.your_home":      "Ten dom",
		// For screen readers, after a home's address.
		"report.grid.in_report": "(w raporcie z dowodami)",
		// Column headings. AV is assessed value.
		"report.grid.col.address":      "Adres",
		"report.grid.col.per_sf":       "Budynek na stopę²",
		"report.grid.col.away":         "Odległość",
		"report.grid.col.sq_ft":        "Stopy²",
		"report.grid.col.built":        "Rok budowy",
		"report.grid.col.class":        "Klasa",
		"report.grid.col.stories":      "Kondygnacje",
		"report.grid.col.construction": "Konstrukcja",
		"report.grid.col.beds":         "Sypialnie",
		"report.grid.col.baths":        "Łazienki",
		"report.grid.col.basement":     "Piwnica",
		"report.grid.col.air":          "Klimatyzacja centralna",
		"report.grid.col.fireplaces":   "Kominki",
		"report.grid.col.garage":       "Garaż",
		"report.grid.col.land_sq_ft":   "Działka (stopy²)",
		"report.grid.col.bldg_av":      "Wart. szac. budynku",
		"report.grid.col.land_av":      "Wart. szac. gruntu",
		"report.grid.col.total_av":     "Wart. szac. łącznie",

		// ---- "What the Assessor has on file".
		"report.onfile.heading":        "Co <en>Assessor</en> ma w dokumentacji",
		"report.onfile.lead":           "<en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) szacuje dom na podstawie tych danych, dlatego prosimy porównać je ze stanem faktycznym. Różnice względem podobnych domów są normalne. Błędne dane już nie, a o ich poprawienie można poprosić.",
		"report.onfile.stand_out#one":  "{n} cecha odbiega od podobnych domów. Prosimy ją sprawdzić.",
		"report.onfile.stand_out#few":  "{n} cechy odbiegają od podobnych domów. Prosimy je sprawdzić.",
		"report.onfile.stand_out#many": "{n} cech odbiega od podobnych domów. Prosimy je sprawdzić.",
		// For screen readers: the table's title.
		"report.onfile.caption":       "Co <en>Assessor</en> ma w dokumentacji, obok podobnych domów",
		"report.onfile.col.detail":    "Cecha",
		"report.onfile.col.on_file":   "W dokumentacji",
		"report.onfile.col.typical":   "Typowo dla podobnych domów",
		"report.onfile.col.based_on":  "Na podstawie",
		"report.onfile.verify":        "Do sprawdzenia",
		"report.onfile.not_on_record": "Brak w rejestrze",
		// On a phone, under a row.
		"report.onfile.typical":  "Typowo: <figure>{typical}</figure> · {compared}",
		"report.correct.heading": "Jak poprawić dane w rejestrze",
		// {date} is when we last checked each office's page.
		"report.correct.lead": "Tak, jak każdy urząd opisuje to na swojej stronie internetowej (sprawdzono {date}).",
		// The published ways to correct a record.
		"report.correction.assessor.name": "Poprosić Assessora o poprawienie danych",
		"report.correction.assessor.text": "Wnioski online Assessora obejmują dla właścicieli domów „<en>Correct Property Characteristics</en>” (korekta cech nieruchomości). Taki wniosek można złożyć o każdej porze roku i nie jest to odwołanie.",
		"report.correction.assessor.link": "Wnioski online Assessora",
		"report.correction.board.name":    "Odwołać się do <en>Board of Review</en> (Komisja Odwoławcza)",
		"report.correction.board.text":    "W okresie przyjmowania odwołań w gminie <en>Board of Review</en> przyjmuje odwołania z powodu „błędnego opisu nieruchomości, np. powierzchni mieszkalnej w stopach kwadratowych”. Jako dowód sugeruje plan pomiarowy działki (plat of survey), pismo od uprawnionego architekta lub rysunek architekta.",
		"report.correction.board.link":    "Podstawy odwołania do <en>Board of Review</en>",
		"report.correction.coe.name":      "Poprawić rachunek, który już wystawiono",
		"report.correction.coe.text":      "<en>Certificate of Error</en> (korekta błędu) wydany przez Assessora może skorygować wartość szacunkową po wystawieniu rachunku podatkowego. Jeśli <en>Board of Review</en> rozpatrywała już ten rok, ona także musi go zatwierdzić. Wnioski mogą zostać odrzucone.",
		"report.correction.coe.link":      "Strona Assessora o <en>Certificate of Error</en>",

		// ---- "Exemptions on your tax bills". {years} is a span: "2022–2025".
		"report.exemptions.heading": "Ulgi na rachunkach podatkowych",
		"report.exemptions.lead":    "Czy każdy rachunek podatkowy z lat {years} uwzględniał ulgę dla właściciela-mieszkańca (homeowner exemption).",
		"report.exemptions.coe":     "O pominiętą ulgę z tych lat nadal można wystąpić w ramach procedury <en>Certificate of Error</en> u Assessora.",
		// Each year's badge.
		"report.exemptions.on":      "Ulga na rachunku",
		"report.exemptions.off":     "Brak ulgi na rachunku",
		"report.exemptions.no_bill": "Brak rachunku w rejestrze",
		"report.exemptions.not_yet": "Jeszcze nie ma w danych",
		// A year without the exemption, when the homeowner said it wasn't
		// their main home on January 1 of that year.
		"report.exemptions.answered":      "Brak ulgi dla właściciela-mieszkańca na rachunku za {year} r.",
		"report.exemptions.not_main":      "Według Państwa odpowiedzi 1 stycznia {year} r. nie było to Państwa główne miejsce zamieszkania.",
		"report.exemptions.not_main_line": "Według Państwa odpowiedzi 1 stycznia żadnego z lat bez ulgi nie było to Państwa główne miejsce zamieszkania.",
		"report.exemptions.no_bill_why":   "Rok bez rachunku w rejestrze może być rokiem sprzed powstania tego numeru PIN, np. po podziale działki lub przekształceniu budynku w mieszkania (condo), gdy rachunki wystawiano na PIN, z którego ten powstał. Może też chodzić o rok, w którym nieruchomość nie była opodatkowana jako dom, np. pusta działka przed budową domu.",
		"report.exemptions.coe_link":      "Strona Assessora o <en>Certificate of Error</en>",
		// {source} is a dataset's name ("PTAXSIM 2025.0.0").
		"report.exemptions.source":       "Źródło: {source}, dane Assessora z rachunków podatkowych, do roku podatkowego {year}. Oficjalnym dokumentem jest rachunek podatkowy.",
		"report.exemptions.others":       "Ulgi dla seniorów, osób z niepełnosprawnościami i weteranów",
		"report.exemptions.other":        "<strong>{name}:</strong> {who}",
		"report.exemptions.requirements": "Wymagania dla każdej ulgi (<en>Assessor</en>)",

		// ---- Recorded sales.
		"report.sales.heading": "Zarejestrowane sprzedaże tej nieruchomości",
		"report.sales.lead":    "Z rejestrów hrabstwa.",
		"report.sales.row":     "{date}: {price}",

		// ---- The footnote, after engine.disclaimer: which values were used.
		"report.stage.certified": "Wykorzystano zatwierdzone (certified) wartości Assessora za rok {year}, czyli te, które rozpatruje <en>Board of Review</en>.",
		"report.stage.mailed":    "Wykorzystano wartości za rok {year} wysłane przez Assessora pocztą. Zatwierdzone wartości dla tej gminy nie zostały jeszcze opublikowane i mogą się zmienić po odwołaniach do Assessora. Aktualizujemy dane, gdy hrabstwo je publikuje.",
		"report.problem":         "Coś tu wygląda na błędne? <link>Prosimy napisać do nas</link>, co widać, a sprawdzimy to w danych hrabstwa.",
		// The subject line of the email the link above starts.
		"report.problem.subject": "Problem z raportem dla PIN {pin}",

		// A property the engine can't compare, when its reason doesn't name
		// the type.
		"report.unsupported.heading": "Nie możemy jeszcze sprawdzić tej nieruchomości",
	})
}
