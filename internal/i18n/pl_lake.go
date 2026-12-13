package i18n

// Lake County, Illinois's pages (internal/web/lake.go, views/lake*.templ):
// its frame, /lake, its search, its townships, the two check screens and its
// error pages. "Lake County Board of Review", "Smartfile", "Township
// Assessor's Office", "Lake County Comparable Property Grid" and "Property
// Tax Appeal Board" are official names: keep them in English (with a
// translation in parentheses the first time on a page). Township names are
// data and stay English.
func init() {
	add(Pl, Catalog{
		// The county's name: beside the brand in the header and footer, a
		// breadcrumb, the footer's heading.
		"lake.county": "Hrabstwo Lake",
		// The header's and footer's link to the search on /lake.
		"lake.check_home": "Sprawdź dom",
		// A link and heading: the list of Lake's townships.
		"lake.townships": "Gminy",
		// A home with no address: its 10-digit PIN ("PIN 02-07-401-105").
		"lake.pin": "PIN {pin}",

		// The footer.
		// A link to the county's page of each township's filing dates (the
		// county posts them, Rules II.F).
		"lake.footer.dates": "Terminy składania odwołań w gminach",
		// A link to the Board of Review's rules (a PDF); {year} is their year.
		"lake.footer.rules": "Regulamin <en>Board of Review</en> na {year}",
		// {year} is the year of the Board's rules the steps follow.
		"lake.footer.sources":    "Wartości szacunkowe, dane budynków i transakcje sprzedaży pochodzą z publicznych danych hrabstwa Lake: warstwy działek GIS i Data Extract. Kroki składania odwołania są zgodne z regulaminem <en>Lake County Board of Review</en> (Komisja Odwoławcza hrabstwa Lake) na {year}.",
		"lake.footer.disclaimer": "AssessGap to bezpłatne, niezależne narzędzie firmy AssessGap LLC. Nie jesteśmy powiązani z hrabstwem Lake, jego <en>Board of Review</en>, <en>Chief County Assessment Office</en> (główny urząd szacunkowy hrabstwa), żadnym gminnym urzędem szacunkowym ani żadnym urzędem. Nie jesteśmy kancelarią prawną, nie udzielamy porad prawnych, a nic na tej stronie nie jest wyceną.",

		// /lake: the tab title, the search engines' description, the page.
		"lake.home.title":   "Sprawdzenie wartości szacunkowej pod kątem odwołania w hrabstwie Lake",
		"lake.home.desc":    "Porównanie wartości szacunkowej domu w hrabstwie Lake w stanie Illinois z podobnymi domami w okolicy.",
		"lake.home.heading": "Hrabstwo Lake, Illinois",
		"lake.home.lead":    "Porównanie wartości szacunkowej (assessed value) budynku na stopę kwadratową z podobnymi domami w tym samym rejonie, na podstawie publicznych danych hrabstwa.",
		// For screen readers: the search's section.
		"lake.home.check_label": "Sprawdź dom w hrabstwie Lake",
		// 35 ILCS 200/16-55 is the Illinois law that sets the deadline; keep it.
		"lake.home.appeals": "Odwołania rozpatruje <en>Lake County Board of Review</en> (Komisja Odwoławcza hrabstwa Lake). Każda gmina (township) ma własne terminy: odwołania należy złożyć w ciągu 30 dni od opublikowania wartości szacunkowych w gminie (35 ILCS 200/16-55).",
		// After lake.home.appeals, and on /il/lake/townships: whether the
		// county has posted any township's dates for {year}, the coming session.
		"lake.home.dates_none": "Hrabstwo nie opublikowało jeszcze terminów na {year} dla żadnej gminy. Na stronie każdej gminy można zapisać się na powiadomienie e-mail o ich publikacji.",
		"lake.home.dates_some": "Strona każdej gminy podaje jej terminy na {year} albo umożliwia zapisanie się na powiadomienie e-mail, gdy hrabstwo je opublikuje.",

		// The search form.
		"lake.search.label":  "Adres w hrabstwie Lake lub 10-cyfrowy PIN",
		"lake.search.button": "Sprawdź",
		"lake.search.hint":   "Domy jednorodzinne. Można też wpisać 10-cyfrowy PIN z rachunku podatkowego, z myślnikami lub bez.",
		// The search's results page.
		"lake.search.title": "Wyszukiwanie w hrabstwie Lake",
		// A Cook County PIN typed in Lake's search; the link opens it in Cook's check.
		"lake.search.cook": "To jest 14-cyfrowy PIN z hrabstwa Cook. <link>Sprawdź go w hrabstwie Cook</link>",
		// {q} is what the reader typed.
		"lake.search.none": "Żaden dom w hrabstwie Lake nie pasuje do „{q}”. Można spróbować numeru i nazwy ulicy albo 10-cyfrowego PIN-u z rachunku podatkowego.",

		// The check's two screens: their names in the step bar and the tab title.
		"lake.check.stand": "Wynik porównania",
		"lake.check.file":  "Jak złożyć odwołanie",
		// The main button on the first screen, for a home above similar homes.
		"lake.check.next": "Dalej: jak złożyć odwołanie w hrabstwie Lake",
		// The same button for any other home, and on the PDF's no-report page.
		"lake.check.see_how": "Zobacz, jak działają odwołania w hrabstwie Lake",
		// Back to the search; also the second screen's last button.
		"lake.check.another": "Sprawdź inny dom",
		// A link to the home's township page: "Ela Township".
		"lake.check.township": "Gmina {township}",
		// The first screen's link to the home's township page (its filing
		// window, the email signup, the rules): "Ela Township's appeal page".
		"lake.check.township_page": "Strona odwołań gminy {township}",
		// The home's values as the county has them: dollar amounts and square feet.
		"lake.check.record": "Wartość szacunkowa: {av} (budynek {building}, grunt {land}). {sqft} stóp² powierzchni mieszkalnej nad ziemią.",
		// Which values the page compares. {year} is the roll year.
		"lake.check.year_published": "Są to wartości szacunkowe za {year} r. opublikowane przez gminny urząd szacunkowy, przed jakąkolwiek zmianą przez <en>Lake County Board of Review</en> (Komisja Odwoławcza hrabstwa Lake).",
		"lake.check.year_board":     "Są to wartości szacunkowe za {year} po rozpatrzeniu przez <en>Board of Review</en>.",
		// Added when those values' appeals are past: {year} is theirs, {next} the coming one.
		"lake.check.year_next": "Termin odwołań od wartości za {year} minął w {year}. Następne odwołanie będzie dotyczyć wartości szacunkowych za {next}, gdy każda gmina je opublikuje, i wtedy te liczby się zmienią.",
		// For screen readers: the card with the home's recent sale.
		"lake.check.sale_label": "Niedawna sprzedaż tego domu",
		// The recent sale, as a fact: {price}, {date}; {year} is the year of the
		// appeal the page points to.
		"lake.check.sale": "Ten dom został sprzedany za {price} dnia {date}; dane hrabstwa oznaczają tę sprzedaż jako kwalifikowaną. <en>Board of Review</en> uznaje sprzedaż między niezależnymi stronami w ciągu 12 miesięcy od 1 stycznia {year} za możliwy dowód w sprawie wartości nieruchomości.",
		// The same for a sale on record that falls before the window of the
		// appeal the page points to ({year}).
		"lake.check.sale_outside": "Ten dom został sprzedany za {price} dnia {date}; dane hrabstwa oznaczają tę sprzedaż jako kwalifikowaną. Ta sprzedaż miała miejsce ponad 12 miesięcy przed 1 stycznia {year}, czyli datą, którą regulamin <en>Board of Review</en> przyjmuje dla odwołania za {year}.",

		// The township's filing window. {township} is its name, {year} the
		// session's year, dates are written out.
		// The county, not the Board, posts the dates (Rules II.F).
		"lake.window.unposted": "Hrabstwo nie opublikowało terminów na {year} dla gminy {township}.",
		"lake.window.notify":   "Powiadom mnie e-mailem o terminach",
		"lake.window.upcoming": "Wartości szacunkowe w gminie {township} mają zostać opublikowane {published}; ostatni dzień na złożenie odwołania to {deadline}.",
		"lake.window.open":     "Gmina {township} przyjmuje odwołania do <en>Board of Review</en> do {deadline}.",
		"lake.window.closed":   "Okres składania odwołań w gminie {township} w roku {year} zakończył się {deadline}.",

		// The second screen: how to appeal.
		"lake.file.heading": "Odwołanie do <en>Lake County Board of Review</en> (Komisja Odwoławcza hrabstwa Lake)",
		"lake.file.homes":   "Domy najbardziej podobne do tego domu",
		// Each similar home's rate ({rate}, dollars per sq ft) against the reader's home.
		"lake.file.home_higher": "{rate}, oszacowany wyżej na stopę²",
		"lake.file.home_lower":  "{rate}, oszacowany niżej na stopę²",
		"lake.file.home_same":   "{rate}, oszacowany tak samo na stopę²",
		"lake.file.intro":       "Ten dom nie jest oszacowany wyżej na stopę kwadratową niż większość podobnych domów, więc to porównanie nie wykazuje, że jest oszacowany wyżej od nich.",
		"lake.file.report":      "Raport z dowodami",
		// {closest} is "3 most similar homes"; {lower} is "2 of 3 assessed lower per sq ft than yours".
		"lake.file.report_text": "Plik PDF (w języku angielskim) zestawiający ten dom z {closest} ({lower}), z opisanymi tu krokami.",
		"lake.file.download":    "Pobierz raport (PDF w języku angielskim)",

		// The Board's published steps (from its 2026 rules). {township} is
		// "Ela Township".
		"lake.steps.grid":                   "Wybór porównywalnych domów",
		"lake.steps.grid_text":              "W <en>Smartfile</en> (portal do składania odwołań hrabstwa Lake) wypełnia się <en>Lake County Comparable Property Grid</en> (tabela porównywalnych nieruchomości): <en>Board of Review</en> wymaga co najmniej 3 porównywalnych domów, a tabela mieści 5. Wpisuje się PIN każdego domu, a tabela uzupełnia jego dane z rejestrów hrabstwa.",
		"lake.steps.grid_text_nonreporting": "<en>Board of Review</en> wymaga co najmniej 3 porównywalnych domów. Większość gmin korzysta z <en>Lake County Comparable Property Grid</en> (tabela porównywalnych nieruchomości) w <en>Smartfile</en>, która uzupełnia dane każdego domu z rejestrów hrabstwa. {township}: według regulaminu <en>Board of Review</en> odwołania składane w <en>Smartfile</en> opierają się na przygotowaniu tabeli porównywalnych nieruchomości dostępnej na stronie internetowej gminnego urzędu szacunkowego. Regulamin nie podaje adresu tej strony. W składaniu odwołań online pomagają <en>Chief County Assessment Office</en> (główny urząd szacunkowy hrabstwa) i <en>Township Assessor's Office</en> (gminny urząd szacunkowy).",
		"lake.steps.grid_ours":              "Od nas pochodzi wybór domów: poniżej są domy z tego samego rejonu najbardziej podobne do tego domu, te same co w raporcie z dowodami, niezależnie od tego, czy są oszacowane niżej, czy wyżej. Decyzja, które z nich wpisać, należy do Państwa.",
		"lake.steps.talk":                   "Rozmowa z gminnym urzędem szacunkowym",
		"lake.steps.talk_text":              "Regulamin <en>Board of Review</en> zaleca rozmowę z <en>Township Assessor's Office</en> (gminny urząd szacunkowy) przed złożeniem odwołania. Nie przesuwa to terminu.",
		"lake.steps.file":                   "Złożenie odwołania w <en>Smartfile</en> w terminie gminy",
		"lake.steps.file_text":              "Odwołania składa się online na portalu <en>Smartfile</en> <en>Board of Review</en>, jedna sprawa na nieruchomość: nieruchomość z kilkoma numerami PIN to jedna sprawa. {township}: termin upływa 30 dni po opublikowaniu wartości szacunkowych w tej gminie. <en>Board of Review</en> wymaga przedstawienia dowodów przy składaniu odwołania.",
		// The link to the Board's online filing portal (its name).
		"lake.steps.smartfile": "<en>Smartfile</en>",
		"lake.steps.after":     "Po złożeniu odwołania",
		// {days} is the number of days to appeal to the state board (30).
		"lake.steps.after_text": "Można poprosić o decyzję wyłącznie na podstawie dowodów albo o rozprawę (hearing) telefoniczną, wideo lub osobistą. <en>Board of Review</en> może utrzymać, obniżyć lub podwyższyć wartość szacunkową. Rozstrzyga na rozprawie, a pisemną decyzję wysyła po zakończeniu rozpraw w gminie. W razie niezgody z decyzją można odwołać się do <en>Property Tax Appeal Board</en> (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB) w ciągu {days} dni od tej pisemnej decyzji.",
		"lake.steps.rules":      "Regulamin <en>Board of Review</en> na 2026 (PDF)",
		// On a township's page; {township} is "Ela".
		"lake.nonreporting":          "Według regulaminu <en>Board of Review</en> {township} należy do sześciu gmin, w których odwołania opierają się na tabeli porównywalnych nieruchomości ze strony internetowej gminnego urzędu szacunkowego.",
		"lake.township.not_compared": "Nie porównujemy jeszcze domów w {township}: rejestry hrabstwa dotyczące powierzchni domów są tam dla części domów nieaktualne. Terminy i kroki składania odwołania nadal obowiązują.",

		// /il/lake/townships and each township's page. {name} is the township's name.
		"lake.townships.title": "Gminy hrabstwa Lake",
		"lake.township.title":  "Gmina {name}, hrabstwo Lake",
		// {year} is the filing session's year.
		"lake.township.window": "Okres składania odwołań do <en>Board of Review</en>, {year}",
		"lake.township.dates":  "Hrabstwo publikuje wartości szacunkowe każdej gminy w innym terminie, a odwołania należy złożyć w ciągu 30 dni od tej daty. Terminy wszystkich gmin są na <link>stronie terminów składania odwołań</link> hrabstwa.",
		// 35 ILCS 200/9-145 is the Illinois law; keep it.
		"lake.township.level": "Hrabstwo Lake szacuje domy na jedną trzecią ich fair cash value (godziwej wartości pieniężnej) (35 ILCS 200/9-145).",
		// {level} is the sentence above; the link is the Board's page that states it.
		"lake.township.level_page": "{level} <link>Strona odwołań <en>Board of Review</en></link> podaje to samo.",
		// The link is the Board's rules (a PDF).
		"lake.township.rules":  "Odwołania podlegają <link>regulaminowi <en>Board of Review</en> na rok 2026</link>.",
		"lake.township.notify": "Powiadom mnie e-mailem o terminach",

		// Lake's 404, error, email-signup result and no-report pages.
		"lake.notfound.title":   "Nie znaleziono",
		"lake.notfound.heading": "Nie znaleźliśmy tej strony ani PIN-u",
		"lake.notfound.text":    "Można wyszukać dom w hrabstwie Lake po adresie lub PIN-ie albo wybrać gminę.",
		"lake.error.title":      "Coś poszło nie tak",
		"lake.error.heading":    "Coś poszło nie tak po naszej stronie",
		// {email} is the support address, as a link.
		"lake.error.text":   "Prosimy spróbować ponownie za minutę. Jeśli problem się powtarza, prosimy napisać na <link>{email}</link>.",
		"lake.notify.title": "Powiadomienia e-mail",
		"lake.links.home":   "Strona główna hrabstwa Lake",
		// {name} is the home's address.
		"lake.noreport.title": "Raport z dowodami · {name}",
		"lake.noreport.text":  "Raport z dowodami porównuje dom z podobnymi domami w okolicy, więc dla tego domu go nie ma. Miejsce i sposób złożenia odwołania do <en>Board of Review</en> są takie same dla każdego domu.",
	})
}
