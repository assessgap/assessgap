package i18n

// The written statement guide's body (/guides/written-statement). The
// fill-in template's words in [brackets] are blanks the reader replaces:
// translate them, keeping the brackets. Text in " " quotes the Board's rules
// or FAQ. <ext> wraps an official link (it opens in a new tab); <link> wraps
// a link on this site. The doubled spaces after some links are as the
// English page has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Pl, Catalog{
		// Section headings.
		"guide.written_statement.template.title": "Wzór do wypełnienia z faktami",
		"guide.written_statement.asks.title":     "Czego wymaga <en>Board of Review</en>",
		"guide.written_statement.hand_in.title":  "Jak złożyć pisemne stanowisko",

		"guide.written_statement.template.p1": "Wzór przedstawia fakty w kolejności, w jakiej wymienia je Rule 14(A) (zasada 14(A) regulaminu <en>Board of Review</en> (Komisja Odwoławcza)). Wszystko w [nawiasach kwadratowych] należy zastąpić własnymi danymi.",
		// The fill-in template, one line each, in the order Rule 14(A) lists
		// the facts. h_* are its small headings.
		"guide.written_statement.template.statement":       "Stanowisko dla <en>Board of Review</en>, sesja [rok podatkowy]",
		"guide.written_statement.template.pin":             "PIN: [14-cyfrowy PIN]",
		"guide.written_statement.template.property":        "Nieruchomość: [adres], gmina (township) [nazwa gminy]",
		"guide.written_statement.template.complaint":       "Numer skargi: [numer skargi, gdy zostanie nadany]",
		"guide.written_statement.template.h_property":      "Nieruchomość",
		"guide.written_statement.template.characteristics": "[Klasa], [powierzchnia budynku] stóp², rok budowy [rok], liczba sypialni: [liczba], liczba łazienek: [liczba], według dokumentacji Assessora.",
		"guide.written_statement.template.h_history":       "Historia wartości szacunkowej",
		"guide.written_statement.template.history":         "[rok podatkowy]: wartość szacunkowa [grunt], [budynek], [łącznie]",
		"guide.written_statement.template.history_earlier": "[wcześniejszy rok podatkowy]: wartość szacunkowa [grunt], [budynek], [łącznie]",
		"guide.written_statement.template.h_reasons":       "Uzasadnienie",
		"guide.written_statement.template.reasons":         "[Uzasadnienie własnymi słowami]",
		"guide.written_statement.template.h_similar":       "Podobne domy (opcjonalnie)",
		"guide.written_statement.template.similar":         "[Dla każdego podobnego domu: adres, PIN oraz wartość szacunkowa gruntu, budynku i łącznie]",
		"guide.written_statement.template.similar_record":  "[Dla każdego podobnego domu: wydruk karty nieruchomości ze strony Assessora, w załączeniu]",
		"guide.written_statement.template.report":          "[Jeśli załącza się raport z dowodami:] Domy te wymieniono w załączonym raporcie z dowodami z dnia [data].",
		"guide.written_statement.template.h_photo":         "Zdjęcie",
		"guide.written_statement.template.photo":           "Załącznik A: kolorowe zdjęcie frontu nieruchomości, zrobione [data].",
		"guide.written_statement.template.signed":          "Podpis: [imię i nazwisko], [data]",
		// A small heading over the list of sources.
		"guide.written_statement.template.sources":     "Skąd wziąć dane",
		"guide.written_statement.template.sources_pin": "PIN: rachunek podatkowy lub <ext>wyszukiwarka adresów <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook)</ext>",
		// <link>: the check on this page, by its heading "Check my home".
		"guide.written_statement.template.sources_similar": "Podobne domy: <ext>strona <en>Board of Review</en> o braku jednolitości</ext>  prosi o adres, PIN i wartość szacunkową (assessed value) każdego domu, z podziałem na grunt, budynek i łącznie, oraz o te same dane dla własnego domu. Wskazanie podobnych domów nie jest obowiązkowe; analitycy <en>Board of Review</en> dobierają własne. Nasz bezpłatny raport z dowodami (w języku angielskim; <link>Sprawdź swój dom</link>) wymienia domy najbardziej podobne do danego domu, oszacowane zarówno niżej, jak i wyżej, razem z tymi liczbami.",
		"guide.written_statement.template.more":            "Więcej o tym, co załączyć: <link>dowody do odwołania</link>.",

		"guide.written_statement.asks.p1":  "Zgodnie z Rule 14(A) każda strona składa brief (pisemne stanowisko) jako część dowodów. To właśnie pisemne stanowisko.",
		"guide.written_statement.asks.p2":  "Zasada zdecydowanie zaleca, aby brief podatnika zawierał:",
		"guide.written_statement.asks.li1": "podsumowanie cech lub opis nieruchomości",
		"guide.written_statement.asks.li2": "historię wartości szacunkowej, w tym bieżący rok podatkowy",
		"guide.written_statement.asks.li3": "uzasadnienie wnioskowanego obniżenia oraz dowody dotyczące wartości, na których opiera się wniosek",
		// {condo_photo}: the sentence guide.written_statement.condo_photo.
		"guide.written_statement.asks.photo":       "Jedna część jest obowiązkowa: kolorowe zdjęcie frontu domu, zrobione w ciągu ostatnich 12 miesięcy, pokazujące jego stan na dzień 1 stycznia (lien date). Można je umieścić w treści briefu lub dołączyć jako załącznik. FAQ <en>Board of Review</en> (najczęściej zadawane pytania) prosi o wyraźne oznaczenie daty zdjęcia. {condo_photo}",
		"guide.written_statement.asks.signed":      "FAQ zachęca też osoby dodające dowody do złożenia „podpisanego oświadczenia przedstawiającego powody, dla których uważają, że ich nieruchomość została oszacowana za wysoko”.",
		"guide.written_statement.asks.not_covered": "Lista w zasadzie wymienia też argumenty prawne, orzecznictwo i przepisy ustaw. Nie omawiamy ich i nie piszemy stanowiska za nikogo.",
		// A fold's summary; it opens the rule's text.
		"guide.written_statement.asks.fold":       "Co mówi zasada",
		"guide.written_statement.asks.rule_intro": "Rule 14(A) z Official Rules (regulamin <en>Board of Review</en>):",
		// The Board's Rule 14(A), quoted word for word.
		"guide.written_statement.asks.rule_a": "„Wszystkie strony składają brief jako część swoich dowodów. Zdecydowanie zaleca się, aby w briefie podatnik przedstawił podsumowanie cech/opis nieruchomości; historię wartości szacunkowej, w tym bieżący rok podatkowy; uzasadnienie wnioskowanego obniżenia oraz dowody dotyczące wartości, na których opiera się ten wniosek, w tym wszelkie argumenty prawne oraz orzecznictwo i/lub przepisy ustaw, na które się powołuje. Brief musi zawierać kolorowe zdjęcie frontu nieruchomości zrobione w ciągu poprzednich dwunastu miesięcy, które dokładnie pokazuje stan nieruchomości na dzień 1 stycznia (lien date)”.",
		// The rule's note, quoted word for word.
		"guide.written_statement.asks.rule_note": "„Uwaga: kolorowe zdjęcie można umieścić w treści briefu albo dołączyć jako załącznik”.",
		"guide.written_statement.asks.rule_b":    "Rule 14(B), czyli <en>Historical Summary Form</en> (formularz historii nieruchomości), dotyczy nieruchomości przynoszących dochód innych niż domy klasy 2. Ten wyjątek dotyczy tylko formularza, a nie briefu.",
		// <ext>: the Board's rules, by their official title.
		"guide.written_statement.asks.full_text": "Pełny tekst: <ext><en>Board of Review</en> official rules (regulamin <en>Board of Review</en>)</ext>",
		// A condo owner's question about the rule's photo: the same words as
		// bor.CondoPhoto, which the guided check uses. Plain text (no tags).
		"guide.written_statement.condo_photo": "W przypadku mieszkania (condo) regulamin <en>Board of Review</en> nie określa, czy chodzi o front budynku, czy lokalu. Pracownicy <en>Board of Review</en> pomagają w każdej części odwołania: (312) 603-5542.",

		// Numbered steps. {appeal_type}: the portal's appeal type, in English
		// ("Property Over-Assessed").
		"guide.written_statement.hand_in.step1": "Gdy gmina (township) przyjmuje odwołania, złożyć skargę w <ext>portalu odwołań <en>Board of Review</en></ext>  i wybrać „{appeal_type}”. Numer skargi jest dowodem złożenia odwołania. Terminy gminy są na naszej stronie <link>terminy odwołań według gmin</link>.",
		"guide.written_statement.hand_in.step2": "Po złożeniu odwołania przesłać stanowisko razem z pozostałymi dowodami. W prezentacji dla prawników z 2026 r. <en>Board of Review</en> zaleca zaczernienie numerów Social Security i numerów rachunków (pozostawić tylko 4 ostatnie cyfry) i podaje, że wszystkie przesłane dokumenty mogą zostać udostępnione na podstawie wniosków o informację publiczną (FOIA).",
		"guide.written_statement.hand_in.step3": "Przesłać dowody do terminu na przesłanie dowodów, około 10 dni po zakończeniu przyjmowania odwołań w gminie. Termin podaje strona <ext><en>Dates and Deadlines</en> (terminy)</ext>  <en>Board of Review</en>. <en>Board of Review</en> nie przyjmuje dowodów po terminie, a rozprawa nie przedłuża tego terminu.",
		"guide.written_statement.hand_in.next":  "Co dzieje się dalej: <link>po złożeniu odwołania</link>.",
	})
}
