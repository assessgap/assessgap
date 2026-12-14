package i18n

// The evidence guide's body (/guides/evidence). Names in " " are the Board's
// own (a page title, its words quoted): keep them in English. <ext> wraps an
// official link (it opens in a new tab); <link> and <link2> wrap links on
// this site. The doubled spaces before some links are as the English page
// has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Pl, Catalog{
		// Section headings.
		"guide.evidence.photo.title":         "Zdjęcie, którego regulamin wymaga w briefie",
		"guide.evidence.similar_homes.title": "Podobne domy przy odwołaniu z powodu braku jednolitości",
		"guide.evidence.by_ground.title":     "Co <en>Board of Review</en> wymienia dla każdej podstawy",
		"guide.evidence.deadline.title":      "Termin na przesłanie dowodów",

		"guide.evidence.photo.p1":  "Zgodnie z Rule 14(A) (zasada 14(A) regulaminu <en>Board of Review</en> (Komisja Odwoławcza)) każda strona składa brief (pisemne stanowisko) jako część dowodów. Brief musi zawierać kolorowe zdjęcie frontu domu:",
		"guide.evidence.photo.li1": "Zrobione w ciągu ostatnich 12 miesięcy.",
		"guide.evidence.photo.li2": "Pokazujące stan domu na dzień 1 stycznia (lien date).",
		"guide.evidence.photo.li3": "Opisane datą wykonania (według FAQ <en>Board of Review</en> na odwrocie odbitki).",
		"guide.evidence.photo.p2":  "Zdjęcie można umieścić w treści briefu lub dołączyć jako załącznik. FAQ określa zdjęcia porównywalnych domów jako „zdecydowanie zalecane”. O pozostałej części briefu mówi poradnik <link>pisemne stanowisko</link>.",

		"guide.evidence.similar_homes.p1": "Przy składaniu odwołania online wskazanie porównywalnych domów nie jest obowiązkowe. Analitycy <en>Board of Review</en> i tak dobierają własne. Jeśli wskazuje się porównywalne domy, strona <en>Board of Review</en> o braku jednolitości sugeruje od 3 do 5 i opisuje, jak je wybrać.",
		// Numbered steps for picking similar homes. "2-03" is a class code.
		"guide.evidence.similar_homes.step1": "Wybrać domy w tym samym rejonie (neighborhood) i z tym samym kodem klasy (dom klasy 2-03 porównuje się z domami klasy 2-03). Strona zaleca domy z tego samego kwartału albo oddalone o jeden lub dwa kwartały.",
		"guide.evidence.similar_homes.step2": "Szukać domów podobnych pod względem wielkości, rodzaju konstrukcji, wieku, materiałów i ogólnego stanu.",
		"guide.evidence.similar_homes.step3": "Dla każdego domu podzielić wartość szacunkową (assessed value) budynku przez powierzchnię budynku w stopach kwadratowych. Wynik to wartość szacunkowa budynku na stopę kwadratową, czyli liczba, którą porównuje <en>Board of Review</en>.",
		"guide.evidence.similar_homes.step4": "Pod zdjęciem każdego domu wpisać jego adres, PIN i wartość szacunkową: kwoty dla gruntu i budynku oraz sumę. To samo zrobić dla własnego domu.",
		// CookViewer is the county's map's name.
		"guide.evidence.similar_homes.p2": "Do wyszukiwania porównywalnych domów FAQ <en>Board of Review</en> wskazuje CookViewer (mapa hrabstwa)  <ext>na cookcountypropertyinfo.com</ext> . W znalezieniu ich mogą też pomóc pracownicy <en>Board of Review</en>.",
		// <link>: the check on this page; <link2>: How it works.
		"guide.evidence.similar_homes.p3": "Nasze <link>sprawdzenie</link> wykonuje takie samo porównanie na stopę kwadratową. Gdy wystarczająco wiele podobnych domów ma niższą wartość szacunkową, oferuje bezpłatny plik PDF (w języku angielskim), który zestawia dom z najbardziej podobnymi domami, oszacowanymi zarówno niżej, jak i wyżej. <link2>Jak to działa</link2>.",

		// "How to Present a Case" is the title of the Board's page.
		"guide.evidence.by_ground.p1": "Strona <en>Board of Review</en> „<en>How to Present a Case</en>” (jak przedstawić sprawę) wymienia pięć typowych podstaw odwołania dla osób składających je samodzielnie. To, która z nich pasuje i czy w ogóle któraś, ocenia sam właściciel.",
		// A fold's summary; it opens a table of the grounds.
		"guide.evidence.by_ground.fold": "Dowody według podstawy, ze strony <en>Board of Review</en>",
		// The table's column heads.
		"guide.evidence.by_ground.th_ground": "Podstawa",
		"guide.evidence.by_ground.th_lists":  "Co wymienia <en>Board of Review</en>",
		// The table's rows: a ground of appeal, then the evidence the Board lists for it.
		"guide.evidence.by_ground.uniformity":       "Brak jednolitości (lack of uniformity)",
		"guide.evidence.by_ground.uniformity_lists": "Podobne domy w tym samym rejonie i tej samej klasie, porównane według wartości szacunkowej budynku na stopę kwadratową",
		"guide.evidence.by_ground.purchase":         "Niedawny zakup",
		"guide.evidence.by_ground.purchase_lists":   "Dokumenty zamknięcia transakcji, przy sprzedaży między niezależnymi stronami w ciągu ostatnich 3 lat",
		"guide.evidence.by_ground.sales":            "Niedawna sprzedaż podobnych domów",
		"guide.evidence.by_ground.sales_lists":      "Sprzedaż podobnych domów w ciągu ostatnich 3 lat",
		"guide.evidence.by_ground.factual":          "Błąd faktyczny",
		"guide.evidence.by_ground.factual_lists":    "Plan pomiarowy działki (plat of survey), poświadczone pismo architekta lub rysunek architekta (na przykład dotyczący powierzchni mieszkalnej w stopach kwadratowych)",
		"guide.evidence.by_ground.special":          "Szczególne okoliczności",
		"guide.evidence.by_ground.special_lists":    "Pożar, powódź, rozbiórka lub inne nieprzewidywalne zdarzenie, przez które dom nie nadawał się do zamieszkania",
		"guide.evidence.by_ground.rule18":           "Niezależnie od podstawy, zgodnie z Rule 18 zakup w ciągu 3 lat od daty stanu na 1 stycznia (lien date) należy ujawnić wraz z dokumentami sprzedaży.",

		"guide.evidence.deadline.p1": "Przy składaniu odwołania online dowody przesyła się po złożeniu odwołania, w  <ext>portalu odwołań <en>Board of Review</en></ext> .",
		// <link>: appeal dates on this site; <ext>: the Board's own dates page.
		"guide.evidence.deadline.p2": "Termin to termin na przesłanie dowodów w danej gminie (township), około 10 dni po zakończeniu przyjmowania odwołań. <en>Board of Review</en> nie przyjmuje dowodów po terminie, a prośba o rozprawę nie przedłuża tego terminu. Termin można znaleźć na stronie <link>terminy odwołań według gmin</link> lub na  <ext>stronie terminów <en>Board of Review</en></ext> .",
		// A fold's summary.
		"guide.evidence.deadline.fold":    "Przed przesłaniem",
		"guide.evidence.deadline.before1": "W prezentacji dla prawników z 2026 r. <en>Board of Review</en> prosi o usunięcie z dokumentów danych osobowych: numerów Social Security lub numerów identyfikacji podatkowej oraz wszystkich cyfr numerów rachunków poza ostatnimi 4.",
		"guide.evidence.deadline.before2": "Podaje też, że wszystko, co przesyłają podatnicy, może zostać udostępnione na podstawie wniosków o informację publiczną (FOIA).",
		"guide.evidence.deadline.next":    "Co dzieje się dalej, opisuje poradnik <link>po złożeniu odwołania</link>.",
	})
}
