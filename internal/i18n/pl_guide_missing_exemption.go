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
		"guide.missing_exemption.which_office.title": "Sprawę prowadzi <en>Assessor</en>, nie <en>Board of Review</en>",
		"guide.missing_exemption.years.title":        "Lata podatkowe wymienione przez Assessora",
		"guide.missing_exemption.steps.title":        "Jak wystąpić o <en>Certificate of Error</en>",
		"guide.missing_exemption.paying.title":       "Jeśli złożono też odwołanie do <en>Board of Review</en>",

		"guide.missing_exemption.which_office.p1": "Pominiętą ulgę na już wystawionym rachunku zgłasza się do <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) w procedurze <en>Certificate of Error</en> (korekta błędu). Strona Assessora ujmuje to tak: „Prawo stanu Illinois przewiduje procedurę <en>Certificate of Error</en>, aby umożliwić <en>Cook County Assessor</en> wprowadzanie zmian w już wystawionym rachunku podatkowym”.",
		"guide.missing_exemption.which_office.p2": "Odwołanie do <en>Board of Review</en> (Komisja Odwoławcza) to odrębna procedura. Dotyczy wartości szacunkowej (assessed value) w bieżącym roku, a według FAQ <en>Board of Review</en> (najczęściej zadawane pytania) nie może dotyczyć poprzedniego roku: „Właściwość <en>Board of Review</en> jest z mocy prawa ograniczona do bieżącego roku”.",
		"guide.missing_exemption.which_office.p3": "FAQ <en>Board of Review</en> wymienia też ulgi wśród czynników, od których zależy rachunek: „wiele czynników poza poziomem wartości szacunkowej, w tym ulgi, lokalne obciążenia podatkowe &amp; stawki podatku, określa kwotę rachunku podatkowego”.",

		"guide.missing_exemption.years.p1": "Dla pominiętych ulg strona <en>Certificates of Error</en> Assessora wymienia lata podatkowe 2025, 2024, 2023 i 2022 (stan na 30 listopada 2026 r.). Strona może się zmienić, dlatego lata należy sprawdzić na niej.",
		// <link>: the check on this page, by its heading "Check my home".
		"guide.missing_exemption.years.p2": "Nasze sprawdzenie na stronie <link>Sprawdź swój dom</link> pokazuje, czy rachunki podatkowe, które mamy dla danego domu, uwzględniają ulgę dla właściciela-mieszkańca (homeowner exemption).",

		// Numbered steps.
		"guide.missing_exemption.steps.step1": "Znaleźć 14-cyfrowy PIN. Jest na rachunku podatkowym.",
		"guide.missing_exemption.steps.step2": "Otworzyć  <ext>stronę <en>Certificates of Error</en></ext>   Assessora i znaleźć rodzaj dotyczący pominiętej ulgi oraz wymienione lata podatkowe.",
		"guide.missing_exemption.steps.step3": "Złożyć wniosek w sposób opisany na tej stronie. Strona mówi wprost, że „wnioski o <en>Certificate of Error</en> mogą zostać odrzucone”.",

		"guide.missing_exemption.paying.p1": "FAQ <en>Board of Review</en> na pytanie „Czy z zapłatą podatków należy poczekać do otrzymania decyzji <en>Board of Review</en>?” odpowiada: „Nie.” Decyzję <en>Board of Review</en> można sprawdzić w  <ext>Decision Search (wyszukiwarka decyzji) <en>Board of Review</en></ext> .",
		// <link>: the Board vs Assessor guide; <link2>: appeal dates by township.
		"guide.missing_exemption.paying.p2": "Jak oba urzędy dzielą się pracą, wyjaśnia poradnik <link><en>Board of Review</en> a <en>Assessor</en></link>. Tegoroczne terminy odwołań są na stronie <link2>terminy odwołań według gmin</link2>.",

		// A fold's summary.
		"guide.missing_exemption.other.fold": "Drugi rodzaj: <en>Certificate of Error</en> dotyczący wartości szacunkowej",
		"guide.missing_exemption.other.p1":   "Strona Assessora mówi: „Istnieją dwa rodzaje <en>Certificates of Error</en>. Jeden dotyczy pominiętych ulg za poprzednie lata podatkowe. Drugi służy do poprawienia wartości szacunkowej nieruchomości po wystawieniu rachunku podatkowego”.",
		"guide.missing_exemption.other.p2":   "O rodzaju dotyczącym wartości: „Jeśli wartość szacunkowa nieruchomości była wcześniej rozpatrywana przez <en>Board of Review</en>, <en>Board of Review</en> musi również zatwierdzić <en>Certificate of Error</en>”. Strona nie podaje, których lat podatkowych to dotyczy.",
		"guide.missing_exemption.other.p3":   "Wśród formularzy jest „<en>Taxable Property Certificate of Error</en>” (korekta błędu dla nieruchomości opodatkowanej), a strona podaje: „Można złożyć wniosek online, jeśli <en>Certificate of Error</en> składa się razem z odwołaniem za bieżący rok”.",
		"guide.missing_exemption.other.p4":   "Odwołanie do <en>Board of Review</en> od wartości szacunkowej za bieżący rok składa się, gdy gmina (township) przyjmuje odwołania. Więcej w poradniku <link>samodzielne odwołanie</link>.",
	})
}
