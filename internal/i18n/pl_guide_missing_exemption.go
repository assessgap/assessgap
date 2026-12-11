package i18n

// The missing-exemption guide's body (/guides/missing-exemption). Text in
// " " quotes the Assessor's or the Board's pages: translate the sentence
// around it, and keep the office and form names ("Certificate of Error",
// "Taxable Property Certificate of Error") in English. <ext> wraps an
// official link (it opens in a new tab); <link> and <link2> wrap links on
// this site. The extra spaces around some links are as the English page has
// them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Pl, Catalog{
		// Section headings.
		"guide.missing_exemption.which_office.title": "Sprawę prowadzi Assessor, nie Board of Review",
		"guide.missing_exemption.years.title":        "Lata podatkowe wymienione przez Assessora",
		"guide.missing_exemption.steps.title":        "Jak wystąpić o Certificate of Error",
		"guide.missing_exemption.paying.title":       "Jeśli złożono też odwołanie do Board of Review",

		"guide.missing_exemption.which_office.p1": "Pominiętą ulgę na już wystawionym rachunku zgłasza się do Cook County Assessor (urząd szacujący nieruchomości hrabstwa Cook) w procedurze Certificate of Error (korekta błędu). Strona Assessora ujmuje to tak: „Prawo stanu Illinois przewiduje procedurę Certificate of Error, aby umożliwić Cook County Assessor wprowadzanie zmian w już wystawionym rachunku podatkowym”.",
		"guide.missing_exemption.which_office.p2": "Odwołanie do Board of Review (Komisja Odwoławcza) to odrębna procedura. Dotyczy wartości szacunkowej (assessed value) w bieżącym roku, a według FAQ Board of Review (najczęściej zadawane pytania) nie może dotyczyć poprzedniego roku: „Właściwość Board of Review jest z mocy prawa ograniczona do bieżącego roku”.",
		"guide.missing_exemption.which_office.p3": "FAQ Board of Review wymienia też ulgi wśród czynników, od których zależy rachunek: „wiele czynników poza poziomem wartości szacunkowej, w tym ulgi, lokalne obciążenia podatkowe &amp; stawki podatku, określa kwotę rachunku podatkowego”.",

		"guide.missing_exemption.years.p1": "Dla pominiętych ulg strona Certificates of Error Assessora wymienia lata podatkowe 2025, 2024, 2023 i 2022 (stan na 30 listopada 2026 r.). Strona może się zmienić, dlatego lata należy sprawdzić na niej.",
		// <link>: the check on this page, by its heading "Check my home".
		"guide.missing_exemption.years.p2": "Nasze sprawdzenie na stronie <link>Sprawdź swój dom</link> pokazuje, czy rachunki podatkowe, które mamy dla danego domu, uwzględniają ulgę dla właściciela-mieszkańca (homeowner exemption).",

		// Numbered steps.
		"guide.missing_exemption.steps.step1": "Znaleźć 14-cyfrowy PIN. Jest na rachunku podatkowym.",
		"guide.missing_exemption.steps.step2": "Otworzyć  <ext>stronę Certificates of Error</ext>   Assessora i znaleźć rodzaj dotyczący pominiętej ulgi oraz wymienione lata podatkowe.",
		"guide.missing_exemption.steps.step3": "Złożyć wniosek w sposób opisany na tej stronie. Strona mówi wprost, że „wnioski o Certificate of Error mogą zostać odrzucone”.",

		"guide.missing_exemption.paying.p1": "FAQ Board of Review na pytanie „Czy z zapłatą podatków należy poczekać do otrzymania decyzji Board of Review?” odpowiada: „Nie.” Decyzję Board of Review można sprawdzić w  <ext>Decision Search (wyszukiwarka decyzji) Board of Review</ext> .",
		// <link>: the Board vs Assessor guide; <link2>: appeal dates by township.
		"guide.missing_exemption.paying.p2": "Jak oba urzędy dzielą się pracą, wyjaśnia poradnik <link>Board of Review a Assessor</link>. Tegoroczne terminy odwołań są na stronie <link2>terminy odwołań według gmin</link2>.",

		// A fold's summary.
		"guide.missing_exemption.other.fold": "Drugi rodzaj: Certificate of Error dotyczący wartości szacunkowej",
		"guide.missing_exemption.other.p1":   "Strona Assessora mówi: „Istnieją dwa rodzaje Certificates of Error. Jeden dotyczy pominiętych ulg za poprzednie lata podatkowe. Drugi służy do poprawienia wartości szacunkowej nieruchomości po wystawieniu rachunku podatkowego”.",
		"guide.missing_exemption.other.p2":   "O rodzaju dotyczącym wartości: „Jeśli wartość szacunkowa nieruchomości była wcześniej rozpatrywana przez Board of Review, Board of Review musi również zatwierdzić Certificate of Error”. Strona nie podaje, których lat podatkowych to dotyczy.",
		"guide.missing_exemption.other.p3":   "Wśród formularzy jest „Taxable Property Certificate of Error” (korekta błędu dla nieruchomości opodatkowanej), a strona podaje: „Można złożyć wniosek online, jeśli Certificate of Error składa się razem z odwołaniem za bieżący rok”.",
		"guide.missing_exemption.other.p4":   "Odwołanie do Board of Review od wartości szacunkowej za bieżący rok składa się, gdy gmina (township) przyjmuje odwołania. Więcej w poradniku <link>samodzielne odwołanie</link>.",
	})
}
