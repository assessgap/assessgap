package i18n

// /data: the Board of Review's appeal results by year and class, and the CSV
// downloads (which stay in English). {years} is a span of tax years,
// "2023–2025".
func init() {
	add(Pl, Catalog{
		"data.crumb.data": "Dane",
		// The page's heading and the dataset's name.
		"data.title":       "Wyniki odwołań do <en>Cook County Board of Review</en>",
		"data.title_years": "Wyniki odwołań do <en>Cook County Board of Review</en>, lata podatkowe {years}",
		// The search title.
		"data.tab_title": "Wyniki odwołań do <en>Cook County Board of Review</en>, {years}",
		// The search description.
		"data.desc":       "Wyniki odwołań do <en>Cook County Board of Review</en> (Komisja Odwoławcza hrabstwa Cook) według roku, klasy, gminy i rejonu, złożonych samodzielnie i przez prawnika, z plikami CSV.",
		"data.desc_years": "Wyniki odwołań do <en>Cook County Board of Review</en> (Komisja Odwoławcza hrabstwa Cook) za lata podatkowe {years} według roku i klasy, złożonych samodzielnie i przez prawnika, z plikami CSV według gmin i rejonów.",
		// The caveat that follows every past appeal rate. It must not read as
		// a prediction.
		// The selection caveat after it.
		"data.caveat": "Właściciele sami decydują, czy złożyć odwołanie, a prawnicy wybierają, których spraw się podejmą, więc te odsetki opisują złożone odwołania. Nie porównują właścicieli z prawnikami i nie mówią, jaki wynik dałoby odwołanie dla konkretnego domu.",
		// {rate}: a share, "62%"; {appeals}: a count.
		"data.lead":          "Według otwartych danych hrabstwa Cook o decyzjach <en>Board of Review</en> (Komisja Odwoławcza) za lata podatkowe {years} obniżeniem wartości szacunkowej zakończyło się {rate} z {appeals} odwołań złożonych samodzielnie przez właścicieli dla domów innych niż mieszkania (condo).",
		"data.unavailable":   "Tabele odwołań są w tej chwili niedostępne. Prosimy spróbować ponownie za minutę.",
		"data.by_year":       "Według roku podatkowego, {years}",
		"data.by_class":      "Według klasy",
		"data.by_class_help": "Klasy nieruchomości Assessora, w grupach. Nasze sprawdzenie obejmuje pierwszą grupę.",
		"data.tax_year":      "Rok podatkowy {year}",
		// The tables: a caption, column headings, and the class groups' row names.
		"data.table_caption": "Każda komórka: odsetek złożonych odwołań, które zakończyły się obniżeniem.",
		"data.col_tax_year":  "Rok podatkowy",
		"data.col_class":     "Klasa",
		"data.col_self":      "Złożone samodzielnie",
		"data.col_attorney":  "Złożone przez prawnika",
		"data.group.checked": "Domy jednorodzinne i szeregowe (klasy 202–210, 234, 278, 295)",
		"data.group.flats":   "Budynki z 2–6 mieszkaniami (klasy 211, 212)",
		"data.group.other":   "Inne klasy mieszkalne, bez mieszkań (condo)",
		// A cell: "62% z 130". <rate> is in bold.
		"data.cell":    "<rate>{reduced}</rate> z {appeals}",
		"data.too_few": "za mało, by podać odsetek",
		// The downloads.
		"data.files":               "Pobierz dane",
		"data.file_townships#one":  "Według gmin, {years} (CSV, {n} gmina)",
		"data.file_townships#few":  "Według gmin, {years} (CSV, {n} gminy)",
		"data.file_townships#many": "Według gmin, {years} (CSV, {n} gmin)",
		"data.file_nbhds#one":      "Według rejonów wyznaczonych przez Assessora, {years} (CSV, {n} rejon)",
		"data.file_nbhds#few":      "Według rejonów wyznaczonych przez Assessora, {years} (CSV, {n} rejony)",
		"data.file_nbhds#many":     "Według rejonów wyznaczonych przez Assessora, {years} (CSV, {n} rejonów)",
		"data.file_groups":         "Według grupy klas, {years} (CSV)",
		"data.file_classes":        "Według klasy, {years} (CSV)",
		"data.files_help":          "Jeden wiersz na grupę, rok podatkowy i składającego, z liczbą odwołań, liczbą odwołań, w których <en>Board of Review</en> obniżyła wartość szacunkową, oraz odsetkiem. W wierszu z mniej niż 50 odwołaniami liczba obniżeń i odsetek są puste. Tabelę według klasy powyżej odtwarza plik według grupy klas: z powodu tych pustych pól wiersze pliku według klasy nie sumują się do niej. Każdy plik zaczyna się od wierszy rozpoczynających się znakiem #, które podają źródło i to zastrzeżenie. Pliki są w języku angielskim.",
		"data.method":              "Skąd pochodzą liczby",
		// "Decrease" is the Board's own word in the data. <link>: the county's dataset, in a new tab.
		"data.method_body": "Każda decyzja <en>Board of Review</en> dotycząca nieruchomości mieszkalnej innej niż mieszkanie typu condo (klasy 299 i 399), lata podatkowe {years}, z <link>otwartych danych hrabstwa Cook</link>, dla nieruchomości ujętych w danych działek Assessora, które podają gminę i rejon. Obniżenie to decyzja <en>Board of Review</en> o treści „Decrease”, w dowolnej wysokości. „Złożone samodzielnie” oznacza, że <en>Board of Review</en> zapisała odwołanie jako złożone przez podatnika; pozostałe, w tym kilka bez zapisanego składającego, liczą się jako złożone przez prawnika. Grupa z mniej niż 50 odwołaniami ma podaną liczbę, ale bez odsetka. To te same odwołania, na których opiera się liczba na stronie głównej oraz strony każdej gminy i rejonu.",
		"data.cite":        "Jak cytować",
		// {title}: data.title_years.
		"data.cite_body": "AssessGap, „{title}”, https://assessgap.com/il/cook/data, na podstawie otwartych danych hrabstwa Cook (odwołania do <en>Board of Review</en>). Prosimy podać datę pobrania.",
		"data.outcome":   "W roku podatkowym {year} obniżenie uzyskało {rate} z {appeals} odwołań do <en>Board of Review</en>, które właściciele z hrabstwa Cook złożyli samodzielnie w sprawie domów innych niż mieszkania (condo).",
	})
}
