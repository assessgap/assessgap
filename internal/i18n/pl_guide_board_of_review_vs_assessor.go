package i18n

// The Board of Review vs Assessor guide's body
// (/guides/board-of-review-vs-assessor). Names in “ ” are the offices' own
// names for filings and buttons, or their words quoted: keep them in English.
// <ext> wraps an official link (it opens in a new tab); <link> and <link2>
// wrap links on this site. The doubled spaces after some links are as the
// English page has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Pl, Catalog{
		// Section headings.
		"guide.board_of_review_vs_assessor.order.title":           "Kolejność w jednym roku podatkowym",
		"guide.board_of_review_vs_assessor.both.title":            "Odwołanie do obu urzędów",
		"guide.board_of_review_vs_assessor.past_years.title":      "Poprzednie lata i pominięte ulgi",
		"guide.board_of_review_vs_assessor.characteristics.title": "Gdy zarejestrowane dane nie zgadzają się z domem",

		"guide.board_of_review_vs_assessor.order.p1": "Każda gmina (township) przechodzi kolejno przez dwa urzędy. Odwołanie można złożyć do jednego z nich lub do obu.",
		// Numbered steps of one tax year.
		"guide.board_of_review_vs_assessor.order.step1": "Najpierw Cook County Assessor (urząd szacujący nieruchomości hrabstwa Cook) szacuje każdą nieruchomość w gminie. Odwołania do Assessora można składać tylko w określonych okresach. <ext>Kalendarz Assessora</ext>  pokazuje, kiedy dana gmina przyjmuje odwołania.",
		"guide.board_of_review_vs_assessor.order.step2": "Następnie Board of Review (Komisja Odwoławcza) zaczyna przyjmować odwołania z gminy. Każda gmina przyjmuje odwołania przez co najmniej 30 dni, a terminy zmieniają się co roku. Są na <ext>stronie terminów Board of Review</ext>  i na naszej stronie <link>terminy odwołań według gmin</link>.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.board_of_review_vs_assessor.order.step3": "Online odwołanie do Board of Review składa się jako typ odwołania „{appeal_type}”. Ewentualne dowody należy przesłać do terminu opublikowanego razem z terminami gminy. Kroki opisuje poradnik <link>samodzielne odwołanie</link>.",
		// {weeks}: a range of weeks ("8–16").
		"guide.board_of_review_vs_assessor.order.step4": "Według Board of Review decyzja zapada {weeks} tygodni po zakończeniu przyjmowania odwołań w gminie. Ta decyzja ustala ostateczną wartość szacunkową na poziomie hrabstwa na dany rok podatkowy.",
		// {rereview}: the paragraph guide.after_you_file.rereview. {days}:
		// PTAB's deadline in days (30).
		"guide.board_of_review_vs_assessor.order.step5": "{rereview} Po Board of Review można wybrać Cook County Circuit Court (sąd okręgowy hrabstwa Cook) lub stanową Property Tax Appeal Board (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB). Odwołanie do PTAB należy złożyć w ciągu {days} dni od pisemnej decyzji Board of Review. Więcej w poradniku <link>po złożeniu odwołania</link>.",

		// The words in “ ” quote the Board's FAQ.
		"guide.board_of_review_vs_assessor.both.p1": "FAQ Board of Review (najczęściej zadawane pytania) nie wymienia odwołania do Assessora jako kroku przed Board of Review. Gdy Assessor zakończy prace w gminie, według FAQ „właściciele nieruchomości mogą odwołać się od wartości szacunkowej ustalonej przez Assessora do Board of Review”. FAQ mówi też, że Board of Review „nie jest związana ostatecznym rozstrzygnięciem Assessora” i że właściciel „nie jest w gorszym położeniu, jeśli Assessor uwzględnił lub odrzucił wniosek o obniżenie wartości szacunkowej”. Na pytanie, czy można złożyć odwołanie do Board of Review po tym, jak Assessor obniżył wartość szacunkową, FAQ odpowiada: „Tak.”",
		"guide.board_of_review_vs_assessor.both.p2": "Jeśli okres składania odwołań do Board of Review w danej gminie się zakończył, według FAQ trzeba czekać do następnego roku szacowania.",
		// A fold's summary; it opens a table comparing the offices.
		"guide.board_of_review_vs_assessor.both.fold": "Dwa urzędy obok siebie",
		// The table's column heads (the first column is the rows' heads).
		"guide.board_of_review_vs_assessor.both.th_assessor": "Assessor",
		"guide.board_of_review_vs_assessor.both.th_board":    "Board of Review",
		// The table's rows: a row head, then the Assessor, then the Board.
		"guide.board_of_review_vs_assessor.both.role":            "Rola",
		"guide.board_of_review_vs_assessor.both.role_assessor":   "Ustala wartość szacunkową",
		"guide.board_of_review_vs_assessor.both.role_board":      "Rozpatruje odwołania od wartości szacunkowej ustalonej przez Assessora; jej decyzja ustala ostateczną wartość szacunkową na poziomie hrabstwa",
		"guide.board_of_review_vs_assessor.both.when":            "Kiedy",
		"guide.board_of_review_vs_assessor.both.when_assessor":   "W wyznaczonych okresach dla każdej gminy",
		"guide.board_of_review_vs_assessor.both.when_board":      "W okresie wyznaczonym dla gminy, po zakończeniu prac Assessora; co najmniej 30 dni",
		"guide.board_of_review_vs_assessor.both.where":           "Gdzie",
		"guide.board_of_review_vs_assessor.both.where_assessor":  "Strona „File an Appeal Online” Assessora",
		"guide.board_of_review_vs_assessor.both.where_board":     "Portal online, osobiście w Room 601, 118 N. Clark St., lub pocztą",
		"guide.board_of_review_vs_assessor.both.fixing":          "Poprawienie zarejestrowanej cechy",
		"guide.board_of_review_vs_assessor.both.fixing_assessor": "„Correct Property Characteristics” (korekta cech nieruchomości), przez cały rok",
		"guide.board_of_review_vs_assessor.both.fixing_board":    "Odwołanie z powodu błędu faktycznego, gdy gmina przyjmuje odwołania",
		"guide.board_of_review_vs_assessor.both.past":            "Poprzednie lata podatkowe",
		"guide.board_of_review_vs_assessor.both.past_assessor":   "Certificate of Error (korekta błędu)",
		"guide.board_of_review_vs_assessor.both.past_board":      "Nie: tylko bieżący rok",
		"guide.board_of_review_vs_assessor.both.hearings":        "Rozprawy (hearing): Board of Review wyznacza rozprawę, jeśli poprosi się o nią przy składaniu odwołania; dla osób składających odwołanie samodzielnie odbywa się ona telefonicznie. Rozprawa nie jest obowiązkowa, a rezygnacja z niej nie ma negatywnych skutków.",

		"guide.board_of_review_vs_assessor.past_years.p1": "Board of Review nie może rozpatrywać poprzednich lat. Według FAQ: „Właściwość Board of Review jest z mocy prawa ograniczona do bieżącego roku”.",
		"guide.board_of_review_vs_assessor.past_years.p2": "Pominiętą ulgę na już wystawionym rachunku zgłasza się do Assessora jako Certificate of Error (korekta błędu). Strona Assessora wymienia lata podatkowe od 2022 do 2025 dla pominiętych ulg. Więcej w poradniku <link>pominięte ulgi</link>.",
		"guide.board_of_review_vs_assessor.past_years.p3": "Certificate of Error może też zmienić wartość szacunkową po wystawieniu rachunku. Jeśli Board of Review już rozpatrywała tę wartość szacunkową, musi ona również zatwierdzić korektę. Według Assessora takie wnioski mogą zostać odrzucone.",

		"guide.board_of_review_vs_assessor.characteristics.p1":  "Dane takie jak powierzchnia mieszkalna w stopach kwadratowych są w dokumentacji Assessora. Jeśli któraś z nich nie zgadza się z domem, istnieją dwie opublikowane drogi.",
		"guide.board_of_review_vs_assessor.characteristics.li1": "Wniosek „Correct Property Characteristics” do Assessora. Według Assessora „można go złożyć przez cały rok i nie jest on odwołaniem”. Link do niego jest na <ext>stronie odwołań online</ext>  Assessora.",
		"guide.board_of_review_vs_assessor.characteristics.li2": "Odwołanie do Board of Review z powodu błędu faktycznego, złożone przed zakończeniem przyjmowania odwołań w gminie. Jako dowód Board of Review wymienia plan pomiarowy działki (plat of survey), poświadczone pismo architekta lub rysunek architekta. Więcej w poradniku <link>dowody</link>.",
		// <link>: the check on this page; <link2>: How it works.
		"guide.board_of_review_vs_assessor.characteristics.p2": "Nasze <link>sprawdzenie</link> porównuje wartość szacunkową (assessed value) budynku na stopę kwadratową z podobnymi domami. Przygotowuje bezpłatny raport z dowodami (w języku angielskim), który zestawia dom z najbardziej podobnymi domami, oszacowanymi zarówno niżej, jak i wyżej. Metoda porównania jest opisana na stronie <link2>Jak to działa</link2>.",
	})
}
