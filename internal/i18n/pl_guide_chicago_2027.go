package i18n

// The Chicago 2027 reassessment guide's body
// (/guides/chicago-2027-reassessment). Township names are data and stay in
// English. Words in “ ” quote the Assessor or the Board. <ext> wraps an
// official link (it opens in a new tab); <link> and <link2> wrap links on
// this site. The doubled spaces after some links are as the English page has
// them.
func init() {
	add(Pl, Catalog{
		// Section headings.
		"guide.chicago_2027.townships.title": "8 gmin miasta Chicago",
		"guide.chicago_2027.order.title":     "Kolejność: najpierw <en>Assessor</en>, potem <en>Board of Review</en>",
		"guide.chicago_2027.dates.title":     "Okresy składania odwołań w 2027 r.: jeszcze nieopublikowane",
		"guide.chicago_2027.covers.title":    "Co obecnie obejmuje nasze sprawdzenie",
		"guide.chicago_2027.numbers.title":   "Liczby obliczone na podstawie danych hrabstwa",

		"guide.chicago_2027.townships.p1": "Strona <ext>Cook County property tax system</ext>  <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) podaje, że lata ponownego oszacowania dla miasta Chicago to 2024 i 2027, i wymienia następujące gminy (township):",
		// {township}: a township's name, linked. The Assessor's shorter name
		// for it follows in “ ”.
		"guide.chicago_2027.townships.north": "{township} (u Assessora „North”)",
		"guide.chicago_2027.townships.south": "{township} („South”)",
		"guide.chicago_2027.townships.west":  "{township} („West”)",
		"guide.chicago_2027.townships.p2":    "<en>Assessor</en> ponownie szacuje każdą część hrabstwa raz na trzy lata. Północne przedmieścia oraz południowe i zachodnie przedmieścia przypadają na pozostałe dwa lata.",

		// Numbered steps.
		"guide.chicago_2027.order.step1": "<en>Assessor</en> otwiera kolejne gminy jedna po drugiej. Według kalendarza Assessora w roku ponownego oszacowania właściciele „otrzymają pocztą Reassessment Notice (zawiadomienie o ponownym oszacowaniu)”, gdy ich gmina zacznie przyjmować odwołania, a strona odwołań Assessora podaje, że ostatni dzień na złożenie odwołania „jest wydrukowany na zawiadomieniu”. Dodaje: „Zazwyczaj na złożenie odwołania jest 30 dni od otrzymania zawiadomienia o ponownym oszacowaniu”. Według Assessora złożenie odwołania jest bezpłatne i nie trzeba nikogo wynajmować.",
		"guide.chicago_2027.order.step2": "Gdy <en>Assessor</en> oszacuje każdą nieruchomość w gminie, <en>Board of Review</en> (Komisja Odwoławcza) zaczyna przyjmować z niej własne odwołania, przez co najmniej 30 dni. Według FAQ <en>Board of Review</en> (najczęściej zadawane pytania) <en>Board of Review</en> „nie jest związana ostatecznym rozstrzygnięciem Assessora”, a właściciel „nie jest w gorszym położeniu, jeśli <en>Assessor</en> uwzględnił lub odrzucił wniosek o obniżenie wartości szacunkowej”.",
		// <link>: the on-your-own guide; <link2>: the Board vs Assessor guide.
		"guide.chicago_2027.order.step3": "Decyzja <en>Board of Review</en> ustala ostateczną wartość szacunkową na poziomie hrabstwa na dany rok. Kroki składania odwołania opisuje poradnik <link>samodzielne odwołanie</link>, a różnice między urzędami poradnik <link2><en>Board of Review</en> a <en>Assessor</en></link2>.",

		"guide.chicago_2027.dates.p1": "Żaden z urzędów nie opublikował okresu składania odwołań na 2027 r. dla żadnej gminy: nie ma dat zawiadomień Assessora o ponownym oszacowaniu ani sesji 2027 <en>Board of Review</en>. <ext>Kalendarz</ext>  Assessora obejmuje tylko 2026 r. (stan na 8 grudnia 2026 r.). Nie przewidujemy terminów na podstawie poprzednich lat. Strona każdej gminy miasta Chicago pokaże jej terminy po ich opublikowaniu, a po zostawieniu adresu e-mail poinformujemy, kiedy <en>Board of Review</en> zacznie przyjmować odwołania z tej gminy.",

		"guide.chicago_2027.covers.p1": "Nasze sprawdzenie porównuje wartość szacunkową (assessed value) domu jednorodzinnego lub szeregowego na stopę kwadratową z podobnymi domami w okolicy (klasy 202–210, 234, 278 i 295). Nie obejmuje mieszkań (condo) ani budynków z 2–6 mieszkaniami (2–6 flat). Dla każdego domu sprawdzenie krok po kroku pokazuje, czy jego rachunki podatkowe uwzględniają ulgę dla właściciela-mieszkańca (homeowner exemption).",

		// {year}: the City's last reassessment year (2024).
		"guide.chicago_2027.numbers.p1": "Te liczby obliczyliśmy na podstawie otwartych danych hrabstwa Cook, a nie na podstawie oświadczeń Assessora ani <en>Board of Review</en>. Domy to domy jednorodzinne i szeregowe, które obejmuje nasze sprawdzenie. Odwołania do Assessora to odwołania złożone dla tych domów w {year} r., ostatnim roku ponownego oszacowania w mieście Chicago, przez właścicieli i prawników łącznie.",
		// The table's column heads.
		"guide.chicago_2027.numbers.th_township": "Gmina",
		"guide.chicago_2027.numbers.th_homes":    "Sprawdzane domy",
		// {year}: the City's last reassessment year (2024).
		"guide.chicago_2027.numbers.th_appeals": "Odwołania do Assessora, {year}",
		// The table's total row's label, when all 8 City townships are in it.
		"guide.chicago_2027.numbers.total_all": "Wszystkie 8",
		// The total row's label when only {n} of the 8 are in the data.
		"guide.chicago_2027.numbers.total_these#one":  "Ta {n} gmina",
		"guide.chicago_2027.numbers.total_these#few":  "Te {n} gminy",
		"guide.chicago_2027.numbers.total_these#many": "Tych {n} gmin",
	})
}
