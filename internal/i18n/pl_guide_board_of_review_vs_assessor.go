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
		"guide.board_of_review_vs_assessor.order.step1": "Najpierw <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) szacuje każdą nieruchomość w gminie. Odwołania do Assessora można składać tylko w określonych okresach. <ext>Kalendarz Assessora</ext>  pokazuje, kiedy dana gmina przyjmuje odwołania.",
		"guide.board_of_review_vs_assessor.order.step2": "Następnie <en>Board of Review</en> (Komisja Odwoławcza) zaczyna przyjmować odwołania z gminy. Każda gmina przyjmuje odwołania przez co najmniej 30 dni, a terminy zmieniają się co roku. Są na <ext>stronie terminów <en>Board of Review</en></ext>  i na naszej stronie <link>terminy odwołań według gmin</link>.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.board_of_review_vs_assessor.order.step3": "Online odwołanie do <en>Board of Review</en> składa się jako typ odwołania „{appeal_type}”. Ewentualne dowody należy przesłać do terminu opublikowanego razem z terminami gminy. Kroki opisuje poradnik <link>samodzielne odwołanie</link>.",
		// {weeks}: a range of weeks ("8–16").
		"guide.board_of_review_vs_assessor.order.step4": "Według <en>Board of Review</en> decyzja zapada {weeks} tygodni po zakończeniu przyjmowania odwołań w gminie. Ta decyzja ustala ostateczną wartość szacunkową na poziomie hrabstwa na dany rok podatkowy.",
		// {rereview}: the paragraph guide.after_you_file.rereview. {days}:
		// PTAB's deadline in days (30).
		"guide.board_of_review_vs_assessor.order.step5": "{rereview} Po <en>Board of Review</en> można wybrać <en>Cook County Circuit Court</en> (sąd okręgowy hrabstwa Cook) lub stanową <en>Property Tax Appeal Board</en> (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB). Odwołanie do PTAB należy złożyć w ciągu {days} dni od pisemnej decyzji <en>Board of Review</en>. Więcej w poradniku <link>po złożeniu odwołania</link>.",

		// The words in “ ” quote the Board's FAQ.
		"guide.board_of_review_vs_assessor.both.p1": "FAQ <en>Board of Review</en> (najczęściej zadawane pytania) nie wymienia odwołania do Assessora jako kroku przed <en>Board of Review</en>. Gdy <en>Assessor</en> zakończy prace w gminie, według FAQ „właściciele nieruchomości mogą odwołać się od wartości szacunkowej ustalonej przez Assessora do <en>Board of Review</en>”. FAQ mówi też, że <en>Board of Review</en> „nie jest związana ostatecznym rozstrzygnięciem Assessora” i że właściciel „nie jest w gorszym położeniu, jeśli <en>Assessor</en> uwzględnił lub odrzucił wniosek o obniżenie wartości szacunkowej”. Na pytanie, czy można złożyć odwołanie do <en>Board of Review</en> po tym, jak <en>Assessor</en> obniżył wartość szacunkową, FAQ odpowiada: „Tak.”",
		"guide.board_of_review_vs_assessor.both.p2": "Jeśli okres składania odwołań do <en>Board of Review</en> w danej gminie się zakończył, według FAQ trzeba czekać do następnego roku szacowania.",
		// A fold's summary; it opens a table comparing the offices.
		"guide.board_of_review_vs_assessor.both.fold": "Dwa urzędy obok siebie",
		// The table's column heads (the first column is the rows' heads).
		"guide.board_of_review_vs_assessor.both.th_assessor": "<en>Assessor</en>",
		"guide.board_of_review_vs_assessor.both.th_board":    "<en>Board of Review</en>",
		// The table's rows: a row head, then the Assessor, then the Board.
		"guide.board_of_review_vs_assessor.both.role":            "Rola",
		"guide.board_of_review_vs_assessor.both.role_assessor":   "Ustala wartość szacunkową",
		"guide.board_of_review_vs_assessor.both.role_board":      "Rozpatruje odwołania od wartości szacunkowej ustalonej przez Assessora; jej decyzja ustala ostateczną wartość szacunkową na poziomie hrabstwa",
		"guide.board_of_review_vs_assessor.both.when":            "Kiedy",
		"guide.board_of_review_vs_assessor.both.when_assessor":   "W wyznaczonych okresach dla każdej gminy",
		"guide.board_of_review_vs_assessor.both.when_board":      "W okresie wyznaczonym dla gminy, po zakończeniu prac Assessora; co najmniej 30 dni",
		"guide.board_of_review_vs_assessor.both.where":           "Gdzie",
		"guide.board_of_review_vs_assessor.both.where_assessor":  "Strona „<en>File an Appeal Online</en>” Assessora",
		"guide.board_of_review_vs_assessor.both.where_board":     "Portal online, osobiście w Room 601, 118 N. Clark St., lub pocztą",
		"guide.board_of_review_vs_assessor.both.fixing":          "Poprawienie zarejestrowanej cechy",
		"guide.board_of_review_vs_assessor.both.fixing_assessor": "„<en>Correct Property Characteristics</en>” (korekta cech nieruchomości), przez cały rok",
		"guide.board_of_review_vs_assessor.both.fixing_board":    "Odwołanie z powodu błędu faktycznego, gdy gmina przyjmuje odwołania",
		"guide.board_of_review_vs_assessor.both.past":            "Poprzednie lata podatkowe",
		"guide.board_of_review_vs_assessor.both.past_assessor":   "<en>Certificate of Error</en> (korekta błędu)",
		"guide.board_of_review_vs_assessor.both.past_board":      "Nie: tylko bieżący rok",
		"guide.board_of_review_vs_assessor.both.hearings":        "Rozprawy (hearing): <en>Board of Review</en> wyznacza rozprawę, jeśli poprosi się o nią przy składaniu odwołania; dla osób składających odwołanie samodzielnie odbywa się ona telefonicznie. Rozprawa nie jest obowiązkowa, a rezygnacja z niej nie ma negatywnych skutków.",

		"guide.board_of_review_vs_assessor.past_years.p1": "<en>Board of Review</en> nie może rozpatrywać poprzednich lat. Według FAQ: „Właściwość <en>Board of Review</en> jest z mocy prawa ograniczona do bieżącego roku”.",
		"guide.board_of_review_vs_assessor.past_years.p2": "Pominiętą ulgę na już wystawionym rachunku zgłasza się do Assessora jako <en>Certificate of Error</en> (korekta błędu). Strona Assessora wymienia lata podatkowe od 2022 do 2025 dla pominiętych ulg. Więcej w poradniku <link>pominięte ulgi</link>.",
		"guide.board_of_review_vs_assessor.past_years.p3": "<en>Certificate of Error</en> może też zmienić wartość szacunkową po wystawieniu rachunku. Jeśli <en>Board of Review</en> już rozpatrywała tę wartość szacunkową, musi ona również zatwierdzić korektę. Według Assessora takie wnioski mogą zostać odrzucone.",

		"guide.board_of_review_vs_assessor.characteristics.p1":  "Dane takie jak powierzchnia mieszkalna w stopach kwadratowych są w dokumentacji Assessora. Jeśli któraś z nich nie zgadza się z domem, istnieją dwie opublikowane drogi.",
		"guide.board_of_review_vs_assessor.characteristics.li1": "Wniosek „<en>Correct Property Characteristics</en>” do Assessora. Według Assessora „można go złożyć przez cały rok i nie jest on odwołaniem”. Link do niego jest na <ext>stronie odwołań online</ext>  Assessora.",
		"guide.board_of_review_vs_assessor.characteristics.li2": "Odwołanie do <en>Board of Review</en> z powodu błędu faktycznego, złożone przed zakończeniem przyjmowania odwołań w gminie. Jako dowód <en>Board of Review</en> wymienia plan pomiarowy działki (plat of survey), poświadczone pismo architekta lub rysunek architekta. Więcej w poradniku <link>dowody</link>.",
		// <link>: the check on this page; <link2>: How it works.
		"guide.board_of_review_vs_assessor.characteristics.p2": "Nasze <link>sprawdzenie</link> porównuje wartość szacunkową (assessed value) budynku na stopę kwadratową z podobnymi domami. Przygotowuje bezpłatny raport z dowodami (w języku angielskim), który zestawia dom z najbardziej podobnymi domami, oszacowanymi zarówno niżej, jak i wyżej. Metoda porównania jest opisana na stronie <link2>Jak to działa</link2>.",
	})
}
