package i18n

// The home page.
func init() {
	add(Pl, Catalog{
		// The page's tab title and search-result description.
		"home.title": "Bezpłatne sprawdzenie przed odwołaniem od wartości szacunkowej – hrabstwo Cook",
		"home.desc":  "Czy wartość szacunkowa domu w hrabstwie Cook jest wyższa niż u sąsiadów? Można porównać wartość szacunkową (assessed value) domu z podobnymi domami w okolicy. Bezpłatnie, na podstawie publicznych danych hrabstwa.",
		// The small line above the headline.
		"home.eyebrow": "Bezpłatnie, bez rejestracji",
		// The headline. <gap> wraps the word that says "higher".
		"home.h1":   "Czy Państwa dom jest oszacowany <gap>wyżej</gap> na stopę kwadratową niż podobne domy w okolicy?",
		"home.lead": "Porównujemy wartość szacunkową (assessed value) budynku na stopę kwadratową z podobnymi domami w tym samym rejonie, korzystając z danych samego hrabstwa. Grunt nie jest brany pod uwagę: <en>Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) szacuje grunt według jednej stawki dla całego rejonu.",

		// The sample chart beside the headline (made-up dots, no real home).
		"home.sample.caption": "Wartość szacunkowa budynku na stopę²",
		"home.sample.label":   "Przykładowy rejon",
		"home.sample.alt":     "Ilustracja: budynek jednego domu jest oszacowany powyżej mediany podobnych domów; odległość między nimi to różnica.",
		"home.sample.median":  "Mediana",
		"home.sample.yours":   "Państwa dom",

		// Three figures, each a big number over a line and a source.
		"home.facts.label":         "Fakty o <en>Board of Review</en>",
		"home.stat.rate":           "właścicieli domów, którzy w latach {years} samodzielnie odwołali się do <en>Board of Review</en> (Komisja Odwoławcza), uzyskało obniżenie wartości szacunkowej (niezależnie od jego wielkości)",
		"home.stat.rate_source":    "Decyzje <en>Board of Review</en> dotyczące domów innych niż mieszkania (condo), z otwartych danych hrabstwa Cook",
		"home.stat.appeals":        "odwołań właścicieli domów w naszych danych, złożonych bez prawnika",
		"home.stat.appeals_source": "<en>Board of Review</en>, {years}",
		// The big number for a count in thousands: {n} is 82 for 82,000.
		"home.stat.thousands":  "{n} tys.",
		"home.stat.free":       "Bezpłatnie",
		"home.stat.free_label": "można złożyć odwołanie do <en>Board of Review</en>. Nie trzeba prawnika.",
		// The caveat after the past-appeal rate.

		"home.township.h2":   "Znajdź swoją gminę",
		"home.township.body": "Kiedy każda z 38 gmin (townships) hrabstwa zaczyna przyjmować odwołania do <en>Board of Review</en> – gdy tylko <en>Board of Review</en> opublikuje terminy.",

		// The three steps. A screen reader says "Step 01:" before each title.
		"home.step":        "Krok {n}:",
		"home.step1.title": "Znajdź swój dom",
		"home.step1.body":  "Wystarczy wyszukać adres lub PIN. Pobieramy wartość szacunkową i dane domu z publicznych danych Assessora.",
		"home.step2.title": "Zobacz porównanie",
		"home.step2.body":  "Znajdujemy podobne domy w tym samym rejonie, o zbliżonej wielkości, wieku i stylu, i porównujemy wartość szacunkową każdego budynku na stopę kwadratową.",
		"home.step3.title": "Złóż odwołanie samodzielnie",
		"home.step3.body":  "Jeśli podobne domy są oszacowane niżej, można samodzielnie i bezpłatnie odwołać się do <en>Board of Review</en>. Nasz raport z dowodami (w języku angielskim) wymienia najbardziej podobne domy, oszacowane niżej i wyżej.",
		"home.faq_link":    "Częste pytania",

		// The question at the end. Cook Viewer is the county's map site: keep the name.
		"home.question.label": "Częste pytanie",
		"home.question.h3":    "Dlaczego nie skorzystać z Cook Viewer albo nie zdać się na wybór porównywalnych domów przez <en>Board of Review</en>?",
		"home.question.body":  "Cook Viewer (mapa hrabstwa) i strona Assessora pokazują jeden dom naraz. Do złożenia odwołania nie trzeba listy innych domów. Analitycy <en>Board of Review</en> sami dobierają domy do każdego odwołania, ale nie widać ich przed decyzją o złożeniu odwołania. My znajdujemy podobne domy i najpierw pokazujemy, jak wypada na ich tle Państwa dom.",
	})
}
