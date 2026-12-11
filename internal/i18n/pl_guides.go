package i18n

// The guides (/guides and /guides/<slug>): the index, the frame around each
// guide, and each guide's title, description, short line, answer, questions
// and the names of its official sources, keyed by the guide's slug ("-"
// written "_"). The guide bodies have their own file. Official names
// (Board of Review, Complaint Form, Certificate of Error, PTAB, a source
// page's own title) stay in English with a translation in parentheses.
func init() {
	add(Pl, Catalog{
		// The index page's tab title and meta description.
		"guides.index.title": "Poradniki: odwołania od podatku od nieruchomości w hrabstwie Cook",
		"guides.index.desc":  "Samodzielne odwołanie od wartości szacunkowej w hrabstwie Cook: formularze, pisemne stanowisko, kolejne kroki, dowody, ulgi i co dzieje się po złożeniu odwołania.",
		"guides.index.h1":    "Poradniki: odwołanie od podatku od nieruchomości",
		"guides.index.lead":  "Jak właściciel domu w hrabstwie Cook może odwołać się od wartości szacunkowej (assessed value) bez prawnika, na podstawie opublikowanych zasad Board of Review (Komisja Odwoławcza) i Cook County Assessor (urząd szacujący nieruchomości hrabstwa Cook).",
		// <link> leads to the township list.
		"guides.index.township_dates": "Kiedy gmina (township) zaczyna przyjmować odwołania: <link>terminy odwołań według gmin</link>.",

		// Breadcrumbs.
		"guides.crumb.guides": "Poradniki",

		// On each guide.
		"guides.check_my_home": "Sprawdź swój dom",
		// The section with the latest year's Board results.
		"guides.results.title": "Wyniki odwołań do Board of Review złożonych samodzielnie",
		// {outcome}: a sentence with the latest year's rate; {past_results}: the
		// site's caveat after a past-appeal rate; <link> leads to /data.
		"guides.results.line":       "{outcome} {past_results} <link>Wyniki według roku, klasy, gminy i rejonu</link>.",
		"guides.questions.title":    "Częste pytania",
		"guides.nav.label":          "Poradniki",
		"guides.nav.all":            "Wszystkie poradniki",
		"guides.nav.township_dates": "Terminy odwołań według gmin",
		// The folded list of a guide's sources. {date}: when the facts were checked.
		"guides.sources.title": "Źródła",
		"guides.sources.lead":  "Na podstawie poniższych oficjalnych stron, sprawdzonych {date}. Zasady i terminy zmieniają się co roku, dlatego przed złożeniem odwołania należy sprawdzić stronę Board of Review.",
		// Links to our notes on GitHub (in English).
		"guides.sources.notes": "Nasze notatki o składaniu odwołań, ze wszystkimi źródłami (w języku angielskim)",
		// The box at the end of each guide, around the address search.
		"guides.check.title": "Sprawdź swój dom",
		"guides.check.lead":  "Bezpłatne porównanie wartości szacunkowej budynku z podobnymi domami w okolicy. Odwołanie do Board of Review składa się samodzielnie.",

		// A township's Board of Review window, in one sentence (the guided
		// check shows it). {township}: the township's name; dates are long dates.
		// In guides.window.open: the days left to file, counting today.

		// The site's description for search engines (structured data on the
		// home and About pages).
		"guides.ld.site_desc": "Bezpłatne porównanie wartości szacunkowej domu w hrabstwie Cook z podobnymi domami, z terminami i krokami odwołania do Board of Review.",

		// The Chicago guide's table total: all 8 City townships, or fewer when
		// the data lacks some ({n}).
		"guides.city.total_all":   "Wszystkie 8",
		"guides.city.total_these": "Te {n}",

		// /guides/appeal-on-your-own
		"guides.appeal_on_your_own.title":     "Jak odwołać się od podatku od nieruchomości w hrabstwie Cook bez prawnika",
		"guides.appeal_on_your_own.h1":        "Jak samodzielnie odwołać się od wartości szacunkowej w hrabstwie Cook",
		"guides.appeal_on_your_own.desc":      "Jak samodzielnie odwołać się od wartości szacunkowej w hrabstwie Cook do Board of Review: bezpłatnie, online lub na papierze, gdy gmina przyjmuje odwołania. PIN, brief, zdjęcie, terminy.",
		"guides.appeal_on_your_own.crumb":     "Samodzielne odwołanie",
		"guides.appeal_on_your_own.short":     "Złożenie odwołania do Board of Review krok po kroku, bez prawnika: terminy, PIN, portal, dowody, decyzja.",
		"guides.appeal_on_your_own.answer":    "Odwołanie do Cook County Board of Review (Komisja Odwoławcza) w sprawie domu zapisanego na własne nazwisko można złożyć samodzielnie, a złożenie odwołania jest bezpłatne. Odwołanie składa się online lub na papierze, gdy gmina (township) przyjmuje odwołania. Kolejne kroki to: PIN, formularz online, a następnie brief (pisemne stanowisko) ze zdjęciem domu, przesłany do terminu na przesłanie dowodów. Obniżenie dotyczy wartości szacunkowej (assessed value), a nie stawek podatku, i pojawia się na rachunku podatkowym za następny rok.",
		"guides.appeal_on_your_own.source.1":  "Board of Review: How to File an Appeal Online (jak złożyć odwołanie online, PDF)",
		"guides.appeal_on_your_own.source.2":  "Board of Review: Official Rules (regulamin Board of Review; zasady 1, 5, 8, 9, 10, 13, 14, 16, 26)",
		"guides.appeal_on_your_own.source.3":  "Board of Review: Frequently Asked Questions (najczęściej zadawane pytania)",
		"guides.appeal_on_your_own.source.4":  "Board of Review: How to Present a Case (jak przedstawić sprawę)",
		"guides.appeal_on_your_own.source.5":  "Board of Review: How to Present a Case Based on Lack of Uniformity (jak przedstawić sprawę na podstawie braku jednolitości)",
		"guides.appeal_on_your_own.source.6":  "Board of Review: Dates and Deadlines (terminy)",
		"guides.appeal_on_your_own.source.7":  "Board of Review: Residential Hearings (rozprawy – nieruchomości mieszkalne)",
		"guides.appeal_on_your_own.source.8":  "Board of Review: Decision Search (wyszukiwarka decyzji)",
		"guides.appeal_on_your_own.source.9":  "Assessor: File an Appeal Online (Correct Property Characteristics) (odwołanie online: korekta cech nieruchomości)",
		"guides.appeal_on_your_own.source.10": "Property Tax Appeal Board: Getting Started (pierwsze kroki)",

		// /guides/appeal-forms
		"guides.appeal_forms.title":     "Formularz odwołania od podatku od nieruchomości w hrabstwie Cook: Complaint Form",
		"guides.appeal_forms.h1":        "Formularz odwołania do Cook County Board of Review",
		"guides.appeal_forms.desc":      "Formularzem odwołania do Board of Review jest Complaint Form. Można go złożyć online jako gość lub z kontem albo wysłać pocztą lub dostarczyć osobiście. Nie faksem. Jeden na nieruchomość.",
		"guides.appeal_forms.crumb":     "Formularze odwołania",
		"guides.appeal_forms.short":     "Complaint Form (formularz odwołania) do Board of Review, online lub na papierze, i co do niego dołączyć.",
		"guides.appeal_forms.answer":    "Formularzem odwołania do Board of Review (Komisja Odwoławcza) jest Complaint Form (formularz odwołania). Oryginał papierowego formularza można wysłać pocztą lub dostarczyć osobiście (nie faksem) albo złożyć odwołanie online na portalu Board of Review, z kontem lub jako gość. Na każdą nieruchomość składa się jedno odwołanie, a złożenie go jest bezpłatne.",
		"guides.appeal_forms.source.1":  "Cook County Board of Review: Forms (formularze)",
		"guides.appeal_forms.source.2":  "Board of Review: 2026 Complaint Form (formularz odwołania, PDF)",
		"guides.appeal_forms.source.3":  "Board of Review: How to File an Appeal Online (jak złożyć odwołanie online, PDF)",
		"guides.appeal_forms.source.4":  "Board of Review: Official Rules (regulamin Board of Review)",
		"guides.appeal_forms.source.5":  "Board of Review: Residential Appeals (odwołania – nieruchomości mieszkalne)",
		"guides.appeal_forms.source.6":  "Board of Review: How to Present a Case (jak przedstawić sprawę)",
		"guides.appeal_forms.source.7":  "Board of Review: Frequently Asked Questions (najczęściej zadawane pytania)",
		"guides.appeal_forms.source.8":  "Board of Review: Residential Hearings (rozprawy – nieruchomości mieszkalne)",
		"guides.appeal_forms.source.9":  "Board of Review: 2026 township open/close dates (terminy otwarcia i zamknięcia gmin, PDF)",
		"guides.appeal_forms.source.10": "Illinois Property Tax Appeal Board: Getting started (pierwsze kroki)",
		"guides.appeal_forms.source.11": "Illinois Property Tax Appeal Board: Filing (składanie odwołań)",

		// /guides/written-statement
		"guides.written_statement.title":    "Pismo z odwołaniem od podatku od nieruchomości w hrabstwie Cook i wzór",
		"guides.written_statement.h1":       "Pismo z odwołaniem: pisemne stanowisko, które Board of Review nazywa „brief”",
		"guides.written_statement.desc":     "Board of Review nazywa pisemne stanowisko „brief”. Wymaga go Rule 14(A), wraz z kolorowym zdjęciem frontu domu. Co powinno zawierać i wzór do wypełnienia.",
		"guides.written_statement.crumb":    "Pisemne stanowisko",
		"guides.written_statement.short":    "Co według Rule 14(A) musi zawierać brief, wzór do wypełnienia faktami i jak go przesłać.",
		"guides.written_statement.answer":   "To, co zwykle nazywa się pismem z odwołaniem, Board of Review (Komisja Odwoławcza) nazywa „brief” (pisemne stanowisko). Rule 14(A) (zasada 14(A) regulaminu Board of Review) wymaga go od każdej strony, wraz z kolorowym zdjęciem frontu domu wykonanym w ciągu ostatnich 12 miesięcy. Strona z formularzami Board of Review nie zawiera wzoru; poniżej jest wzór do wypełnienia faktami. Przesyła się go razem z dowodami do terminu na przesłanie dowodów.",
		"guides.written_statement.source.1": "Board of Review official rules (regulamin Board of Review, Rule 14)",
		"guides.written_statement.source.2": "Board of Review forms (formularze)",
		"guides.written_statement.source.3": "Board of Review frequently asked questions (najczęściej zadawane pytania)",
		"guides.written_statement.source.4": "How to Present a Case Based on Lack of Uniformity (jak przedstawić sprawę na podstawie braku jednolitości)",
		"guides.written_statement.source.5": "How to Present a Case (jak przedstawić sprawę)",
		"guides.written_statement.source.6": "How to File an Appeal Online (jak złożyć odwołanie online, PDF Board of Review)",
		"guides.written_statement.source.7": "2026 township open and close dates (terminy otwarcia i zamknięcia gmin, PDF Board of Review)",
		"guides.written_statement.source.8": "2026 Attorney Presentation (prezentacja dla prawników, PDF Board of Review)",

		// /guides/evidence
		"guides.evidence.title":    "Dowody w odwołaniu od podatku od nieruchomości w hrabstwie Cook",
		"guides.evidence.h1":       "Jakie dowody przesłać do Board of Review",
		"guides.evidence.desc":     "Board of Review wymaga briefu i kolorowego zdjęcia frontu domu z ostatnich 12 miesięcy. Podobne domy są opcjonalne. Wszystko należy przesłać do terminu na przesłanie dowodów.",
		"guides.evidence.crumb":    "Dowody i zdjęcia",
		"guides.evidence.short":    "Wymagane zdjęcie, podobne domy, dowody dla każdej podstawy odwołania i termin ich przesłania.",
		"guides.evidence.answer":   "Rule 14(A) (zasada 14(A) regulaminu Board of Review) wymaga, aby dowody obejmowały brief (pisemne stanowisko) z kolorowym zdjęciem frontu domu wykonanym w ciągu ostatnich 12 miesięcy. Przy składaniu odwołania online porównywalne domy są opcjonalne. Analitycy Board of Review (Komisja Odwoławcza) sami wyszukują porównywalne domy, a strona Board of Review o jednolitości sugeruje, aby przy własnym wyborze podać od 3 do 5 domów z tego samego rejonu i klasy. Wszystko należy przesłać do terminu na przesłanie dowodów obowiązującego w danej gminie (township).",
		"guides.evidence.source.1": "Board of Review Official Rules (regulamin Board of Review, Rules 14, 18)",
		"guides.evidence.source.2": "How to Present a Case (jak przedstawić sprawę)",
		"guides.evidence.source.3": "How to Present a Case Based on Lack of Uniformity (jak przedstawić sprawę na podstawie braku jednolitości)",
		"guides.evidence.source.4": "Board of Review FAQ (najczęściej zadawane pytania)",
		"guides.evidence.source.5": "How to File an Appeal Online (jak złożyć odwołanie online, PDF)",
		"guides.evidence.source.6": "2026 township open/close dates (terminy otwarcia i zamknięcia gmin, PDF)",
		"guides.evidence.source.7": "2026 Attorney Presentation (prezentacja dla prawników, PDF)",

		// /guides/board-of-review-vs-assessor. faq.4.a starts with Board Rule 26
		// as the guided check states it (bor.ReReview; a test keeps them
		// equal); {days}: 3.
		"guides.board_of_review_vs_assessor.title":    "Odwołanie do Board of Review a odwołanie do Assessora w hrabstwie Cook",
		"guides.board_of_review_vs_assessor.h1":       "Odwołanie do Board of Review czy do Assessora: czym się różnią i jak złożyć oba",
		"guides.board_of_review_vs_assessor.desc":     "Cook County Assessor i Board of Review przyjmują odrębne odwołania w każdym roku podatkowym. Board of Review nie jest związana ustaleniami Assessora; to ona ustala ostateczną wartość w hrabstwie.",
		"guides.board_of_review_vs_assessor.crumb":    "Board of Review a Assessor",
		"guides.board_of_review_vs_assessor.short":    "Dwa urzędy, dwa odwołania: kolejność, złożenie obu i co następuje po Board of Review.",
		"guides.board_of_review_vs_assessor.answer":   "Cook County Assessor (urząd szacujący nieruchomości hrabstwa Cook) i Board of Review (Komisja Odwoławcza) to odrębne urzędy i każdy przyjmuje własne odwołania w tym samym roku podatkowym. Najpierw Assessor szacuje nieruchomości w gminie (township), potem Board of Review otwiera ją dla odwołań. FAQ Board of Review (najczęściej zadawane pytania) nie wymienia odwołania do Assessora jako wcześniejszego kroku i stwierdza, że wnoszący odwołanie nie jest w gorszej sytuacji niezależnie od tego, czy Assessor przyznał, czy odmówił obniżenia. Decyzja Board of Review ustala ostateczną wartość w hrabstwie za dany rok.",
		"guides.board_of_review_vs_assessor.faq.1.q":  "Czy przed odwołaniem do Board of Review trzeba odwołać się do Assessora?",
		"guides.board_of_review_vs_assessor.faq.1.a":  "FAQ Board of Review nie wymienia takiego kroku. Stwierdza, że właściciele nieruchomości mogą odwołać się do Board of Review od wartości ustalonej przez Assessora, że Board of Review nie jest związana ostatecznym ustaleniem Assessora oraz że wnoszący odwołanie nie jest w gorszej sytuacji, jeśli Assessor przyznał lub odrzucił wniosek o obniżenie wartości szacunkowej.",
		"guides.board_of_review_vs_assessor.faq.2.q":  "Czy można odwołać się do Board of Review, jeśli Assessor już obniżył wartość?",
		"guides.board_of_review_vs_assessor.faq.2.a":  "Tak. FAQ Board of Review odpowiada na to pytanie: „Tak.”",
		"guides.board_of_review_vs_assessor.faq.3.q":  "Czy można odwołać się do Board of Review za wcześniejszy rok?",
		"guides.board_of_review_vs_assessor.faq.3.a":  "Nie. FAQ Board of Review stwierdza, że jej właściwość jest z mocy prawa ograniczona do bieżącego roku. Brakującą ulgę na wcześniejszym rachunku koryguje się przez Certificate of Error (korekta błędu) składany u Assessora.",
		"guides.board_of_review_vs_assessor.faq.4.q":  "Co następuje po decyzji Board of Review?",
		"guides.board_of_review_vs_assessor.faq.4.a":  "W razie niezgody z decyzją można poprosić Board of Review o ponowne rozpatrzenie (re-review) w ciągu {days} dni od daty wydrukowanej na piśmie z decyzją. Rule 26 (zasada 26 regulaminu Board of Review) nie określa, czy chodzi o dni kalendarzowe, czy robocze. Wniosek składa się na piśmie (online, faksem lub osobiście), z numerem skargi i PIN-em, i wskazuje się w nim jedną z podstaw wymienionych w tej zasadzie. Nowe argumenty nie są dopuszczalne. Po Board of Review można wybrać Cook County Circuit Court (sąd okręgowy hrabstwa Cook) albo Property Tax Appeal Board (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB). Odwołanie do PTAB należy złożyć w ciągu 30 dni od pisemnej decyzji Board of Review.",
		"guides.board_of_review_vs_assessor.source.1": "Board of Review: Frequently asked questions (najczęściej zadawane pytania)",
		"guides.board_of_review_vs_assessor.source.2": "Board of Review: Dates and deadlines (terminy)",
		"guides.board_of_review_vs_assessor.source.3": "Board of Review: How to present a case (jak przedstawić sprawę)",
		"guides.board_of_review_vs_assessor.source.4": "Board of Review: How to File an Appeal Online (jak złożyć odwołanie online, PDF)",
		"guides.board_of_review_vs_assessor.source.5": "Board of Review: Official rules (regulamin Board of Review)",
		"guides.board_of_review_vs_assessor.source.6": "Assessor: Assessment calendar and deadlines (kalendarz Assessora)",
		"guides.board_of_review_vs_assessor.source.7": "Assessor: File an appeal online (odwołanie online)",
		"guides.board_of_review_vs_assessor.source.8": "Assessor: Certificates of Error (korekty błędów)",
		"guides.board_of_review_vs_assessor.source.9": "Property Tax Appeal Board: Getting started (pierwsze kroki)",

		// /guides/chicago-2027-reassessment
		"guides.chicago_2027_reassessment.title":    "Ponowne oszacowanie Chicago w 2027: odwołania od podatku od nieruchomości w hrabstwie Cook",
		"guides.chicago_2027_reassessment.h1":       "Chicago zostanie ponownie oszacowane w 2027: co to oznacza dla odwołania",
		"guides.chicago_2027_reassessment.desc":     "Cook County Assessor ponownie oszacuje 8 gmin Chicago w 2027. Właściciele otrzymają zawiadomienie z terminem odwołania do Assessora, potem odwołania przyjmuje Board of Review.",
		"guides.chicago_2027_reassessment.crumb":    "Chicago w 2027",
		"guides.chicago_2027_reassessment.short":    "8 gmin miasta, zawiadomienie Assessora, potem Board of Review, i co obejmuje nasze sprawdzenie.",
		"guides.chicago_2027_reassessment.answer":   "Cook County Assessor (urząd szacujący nieruchomości hrabstwa Cook) ponownie oszacuje 8 gmin (township) miasta Chicago w 2027, tak jak co trzy lata (ostatnio w 2024). Gdy gmina w Chicago zacznie przyjmować odwołania, właściciele otrzymają pocztą Reassessment Notice (zawiadomienie o ponownym oszacowaniu) z ostatnim dniem na złożenie odwołania do Assessora. Po Assessorze Board of Review (Komisja Odwoławcza) otwiera gminę dla własnych odwołań. Żaden z tych urzędów nie opublikował jeszcze okresu składania odwołań na 2027 (stan na 8 grudnia 2026).",
		"guides.chicago_2027_reassessment.faq.1.q":  "Czy Chicago zostanie ponownie oszacowane w 2027?",
		"guides.chicago_2027_reassessment.faq.1.a":  "Tak. Cook County Assessor podaje lata ponownego oszacowania miasta Chicago jako 2024 i 2027, a każdą część hrabstwa szacuje ponownie raz na trzy lata.",
		"guides.chicago_2027_reassessment.faq.2.q":  "Kiedy w Chicago rozpocznie się przyjmowanie odwołań na 2027?",
		"guides.chicago_2027_reassessment.faq.2.a":  "Ani Assessor, ani Board of Review nie opublikowały jeszcze okresu składania odwołań na 2027 dla żadnej gminy (stan na 8 grudnia 2026). W roku ponownego oszacowania Assessor wysyła każdemu właścicielowi zawiadomienie, gdy gmina zaczyna przyjmować odwołania, z wydrukowanym ostatnim dniem na złożenie odwołania.",
		"guides.chicago_2027_reassessment.faq.3.q":  "Czy można odwołać się do Board of Review po odwołaniu do Assessora?",
		"guides.chicago_2027_reassessment.faq.3.a":  "Tak. FAQ Board of Review stwierdza, że nie jest ona związana ostatecznym ustaleniem Assessora oraz że wnoszący odwołanie nie jest w gorszej sytuacji, jeśli Assessor przyznał lub odrzucił wniosek o obniżenie wartości szacunkowej.",
		"guides.chicago_2027_reassessment.source.1": "Assessor: Cook County property tax system (system podatku od nieruchomości; triady i lata ponownego oszacowania)",
		"guides.chicago_2027_reassessment.source.2": "Assessor: Cook County township assessors (gminne urzędy szacunkowe)",
		"guides.chicago_2027_reassessment.source.3": "Assessor: Assessment calendar and deadlines (kalendarz Assessora)",
		"guides.chicago_2027_reassessment.source.4": "Assessor: Appeals (odwołania)",
		"guides.chicago_2027_reassessment.source.5": "Assessor: Residential appeals (odwołania – nieruchomości mieszkalne)",
		"guides.chicago_2027_reassessment.source.6": "Board of Review: Frequently asked questions (najczęściej zadawane pytania)",

		// /guides/after-you-file
		"guides.after_you_file.title":     "Po złożeniu odwołania do Cook County Board of Review",
		"guides.after_you_file.h1":        "Po złożeniu odwołania: rozprawa, decyzja i rachunek podatkowy",
		"guides.after_you_file.desc":      "Decyzje Cook County Board of Review zapadają 8–16 tygodni po zamknięciu gminy. Sprawdzanie statusu, opcjonalna rozprawa telefoniczna, ponowne rozpatrzenie i terminy PTAB.",
		"guides.after_you_file.crumb":     "Po złożeniu odwołania",
		"guides.after_you_file.short":     "Ile trwa wydanie decyzji, sprawdzanie statusu, rozprawa, opłacenie rachunku i co dalej.",
		"guides.after_you_file.answer":    "Board of Review (Komisja Odwoławcza) podaje, że decyzje zapadają 8–16 tygodni po terminie składania odwołań w danej gminie (township). Przy odwołaniu złożonym z konta decyzja przychodzi e-mailem i pocztą, a przy odwołaniu złożonym jako gość tylko pocztą. Status można sprawdzić w Decision Search (wyszukiwarka decyzji) Board of Review, a obniżenie pojawia się na rachunku podatkowym za następny rok.",
		"guides.after_you_file.faq.1.q":   "Czy obniżenie zmniejszy rachunek podatkowy?",
		"guides.after_you_file.faq.1.a":   "Obniżenie dotyczy wartości szacunkowej. FAQ Board of Review stwierdza, że o kwocie rachunku decyduje też wiele innych czynników, w tym ulgi, lokalne obciążenia podatkowe i stawki podatku. Board of Review podaje, że decyzje są uwzględniane na rachunku podatkowym za następny rok.",
		"guides.after_you_file.faq.2.q":   "Gmina przestała już przyjmować odwołania. Czy można odwołać się za wcześniejszy rok?",
		"guides.after_you_file.faq.2.a":   "Nie. FAQ Board of Review stwierdza, że jej właściwość jest z mocy prawa ograniczona do bieżącego roku.",
		"guides.after_you_file.faq.3.q":   "Czy można odwołać się do Board of Review, jeśli Assessor już obniżył wartość?",
		"guides.after_you_file.faq.3.a":   "Tak. FAQ Board of Review stwierdza, że nie jest ona związana ostatecznym ustaleniem Assessora, a wnoszący odwołanie nie jest w gorszej sytuacji niezależnie od tego, czy Assessor przyznał, czy odmówił obniżenia.",
		"guides.after_you_file.faq.4.q":   "Czy Board of Review pobiera opłatę za złożenie odwołania?",
		"guides.after_you_file.faq.4.a":   "Nie. FAQ Board of Review stwierdza, że złożenie odwołania jest bezpłatne, a pracownicy pomogą w każdej części odwołania.",
		"guides.after_you_file.source.1":  "How to File an Appeal Online (jak złożyć odwołanie online, PDF Board of Review)",
		"guides.after_you_file.source.2":  "Residential hearings (rozprawy – nieruchomości mieszkalne, Board of Review)",
		"guides.after_you_file.source.3":  "Frequently asked questions (najczęściej zadawane pytania, Board of Review)",
		"guides.after_you_file.source.4":  "Board of Review official rules (regulamin Board of Review)",
		"guides.after_you_file.source.5":  "How to present a case (jak przedstawić sprawę, Board of Review)",
		"guides.after_you_file.source.6":  "Board of Review decision search (wyszukiwarka decyzji)",
		"guides.after_you_file.source.7":  "2026 re-review and decision dates (terminy ponownego rozpatrzenia i decyzji, PDF Board of Review)",
		"guides.after_you_file.source.8":  "2025 re-review and decision dates (terminy ponownego rozpatrzenia i decyzji, PDF Board of Review)",
		"guides.after_you_file.source.9":  "2026 township open and close dates (terminy otwarcia i zamknięcia gmin, PDF Board of Review)",
		"guides.after_you_file.source.10": "Getting started (pierwsze kroki, Property Tax Appeal Board)",
		"guides.after_you_file.source.11": "Filing an appeal (składanie odwołania, Property Tax Appeal Board)",
		"guides.after_you_file.source.12": "Property Tax Appeal Board (strona Board of Review)",

		// /guides/missing-exemption
		"guides.missing_exemption.title":    "Brakująca ulga dla właściciela-mieszkańca w hrabstwie Cook: Certificate of Error",
		"guides.missing_exemption.h1":       "Brakująca ulga na rachunku podatkowym",
		"guides.missing_exemption.desc":     "Brakującą ulgę na wcześniejszym rachunku podatkowym w hrabstwie Cook koryguje Certificate of Error u Assessora, a nie odwołanie do Board of Review. Wymienione lata podatkowe: od 2025 do 2022.",
		"guides.missing_exemption.crumb":    "Brakująca ulga",
		"guides.missing_exemption.short":    "Brakującą ulgę na wcześniejszym rachunku koryguje Certificate of Error u Assessora, a nie Board of Review.",
		"guides.missing_exemption.answer":   "Jeśli na wystawionym już rachunku podatkowym brakuje ulgi, Cook County Assessor (urząd szacujący nieruchomości hrabstwa Cook) może zmienić rachunek przez Certificate of Error (korekta błędu). Odwołanie do Board of Review (Komisja Odwoławcza) tego nie umożliwia. W przypadku brakujących ulg strona Assessora wymienia lata podatkowe 2025, 2024, 2023 i 2022 (stan na 30 listopada 2026).",
		"guides.missing_exemption.source.1": "Cook County Assessor: Certificates of Error (korekty błędów)",
		"guides.missing_exemption.source.2": "Cook County Board of Review: Frequently asked questions (najczęściej zadawane pytania)",
		"guides.missing_exemption.source.3": "Cook County Board of Review: Decision search (wyszukiwarka decyzji)",
	})
}
