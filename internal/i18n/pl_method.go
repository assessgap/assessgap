package i18n

// The /methodology page: how similar homes are picked and how the method did
// on past Board of Review appeals. Every {slot} that holds a figure gets it
// already formatted for the language (a count, a percent, a decimal such as
// the AUC "0.819"); {year} is a tax year such as 2025, {years} two tax
// years, written by method.years_and or as "2023–24".
func init() {
	add(Pl, Catalog{
		// The page's tab title, heading and meta description.
		"method.title": "Metodologia",
		"method.h1":    "Jak wybieramy podobne domy i jak metoda sprawdziła się na wcześniejszych odwołaniach",
		"method.desc":  "Jak AssessGap wybiera podobne domy i jak metoda wypadła w porównaniu z wcześniejszymi decyzjami <en>Board of Review</en> (Komisja Odwoławcza).",
		// {appeals}: how many appeals the test year had, "123,456".
		"method.lead": "Jak wybieramy podobne domy w raporcie i jak metoda sprawdziła się na {appeals} wcześniejszych odwołaniach do <en>Board of Review</en> (Komisja Odwoławcza). Porównujemy wyłącznie wartości szacunkowe (assessed value). Nigdy nie szacujemy, za ile dom mógłby zostać sprzedany.",

		// The "On this page" links to the page's sections.
		"method.toc.compare":   "Co porównujemy",
		"method.toc.similar":   "Wybór podobnych domów",
		"method.toc.accuracy":  "Jak wypadła metoda",
		"method.toc.checks":    "Dane do sprawdzenia",
		"method.toc.limits":    "Ograniczenia",
		"method.toc.reproduce": "Samodzielna weryfikacja",

		"method.compare.title":         "Co porównujemy",
		"method.compare.two_parts":     "Wartość szacunkowa (assessed value) składa się z dwóch części: budynku i gruntu. Porównujemy budynek: jego wartość szacunkową podzieloną przez powierzchnię w stopach kwadratowych, dla Państwa domu i dla każdego podobnego domu.",
		"method.compare.why_not_total": "Dlaczego nie wartość łączna? <en>Assessor</en> szacuje grunt osobno, zwykle według jednej stawki na stopę kwadratową gruntu dla całego rejonu. Podzielenie wartości łącznej przez powierzchnię budynku sprawiłoby, że dom na większej działce wyglądałby na oszacowany za wysoko, nawet jeśli jego budynek jest oszacowany według tej samej stawki co budynki sąsiadów. Decyzje <en>Property Tax Appeal Board</en> (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB) również porównują część budynkową na stopę kwadratową.",
		// {tolerance}: a percent, "1%".
		"method.compare.land": "Grunt sprawdzamy osobno. Jeśli stawka wartości szacunkowej gruntu na stopę kwadratową różni się o więcej niż {tolerance} od mediany podobnych domów, raport prosi o sprawdzenie tych danych.",

		"method.similar.title": "Jak wybieramy podobne domy",
		"method.similar.start": "Zaczynamy od wszystkich domów w tym samym rejonie wyznaczonym przez Assessora, za ten sam rok podatkowy, które da się porównać: domów jednorodzinnych i szeregowych z jednym budynkiem na działce, z zarejestrowaną powierzchnią budynku i z wartością szacunkową podzieloną na budynek i grunt. Następnie szukamy etapami, zaczynając od najwęższego zakresu:",
		// The list of search steps, for screen readers.
		"method.similar.steps_label": "Etapy wyszukiwania, od najwęższego",
		// Between two search steps. {n}: the fewest similar homes a step must find.
		"method.similar.widen": "Mniej niż {n} domów? Poszerzamy:",
		// A search step's heading; {n} is 1, 2, 3…
		"method.similar.step": "Etap {n}",
		// {class}: method.step.same_class or same_group; {size}: "±25%"; {age}: method.step.age.
		"method.similar.step_rule":     "{class}, powierzchnia budynku w granicach {size}, rok budowy w granicach {age}",
		"method.similar.never_relaxed": "Dwóch zasad nigdy nie łagodzimy: ten sam rejon i ta sama grupa klas. Gdy wyszukiwanie się poszerza, raport to zaznacza, bo dopasowanie jest luźniejsze. Grupy klas odpowiadają podziałowi stosowanemu przez Assessora:",
		// {name}: method.class_group.*; {classes}: the county's class codes, "202, 203, 204, 234".
		"method.similar.class_group": "<strong>{name}</strong>: klasy {classes}",
		// {max}: how many similar homes are kept; {miles}: points per mile, "4"; {size}: method.points ("1 point").
		"method.similar.score":        "Każdy dom znaleziony na danym etapie otrzymuje punkty za to, jak bardzo różni się od Państwa domu (mniej punktów oznacza większe podobieństwo), i zatrzymujemy {max} najbardziej podobnych. Najwięcej waży odległość: {miles} pkt na milę. Różnica w powierzchni budynku: {size} za każde 100%. Gdy dwa domy mają tyle samo punktów, pierwszeństwo ma bliższy.",
		"method.similar.exact_score":  "Dokładna punktacja",
		"method.similar.points_added": "Punkty dodawane za każdą różnicę względem Państwa domu:",
		// <code> is a file name in the code; <link> opens the full rules on GitHub (keep the file name).
		"method.similar.left_out": "Dom, dla którego liczba podobnych domów jest mniejsza niż {min}, nie jest w ogóle porównywany: raport informuje, że jest ich za mało. Działki z więcej niż jednym budynkiem, bez zarejestrowanej powierzchni budynku lub bez podziału wartości na budynek i grunt są pomijane, zarówno jako dom sprawdzany, jak i jako dom podobny. Kod znajduje się w pliku <code>internal/comps/select.go</code>; pełne zasady są w <link>docs/methodology.md</link>.",
		// {in_line}: a percent, "1%"; {min} and {min_evidence}: counts of homes.
		"method.similar.report_states": "Raport podaje następnie medianę stawki budynkowej tych domów, różnicę między stawką Państwa domu a tą medianą oraz liczbę domów, których budynek jest oszacowany niżej na stopę kwadratową. Każdy dom, dla którego liczba podobnych domów wynosi co najmniej {min}, otrzymuje bezpłatny raport z dowodami, z listą najbardziej podobnych domów, oszacowanych niżej i wyżej. Gdy stawka jest co najmniej o {in_line} wyższa od mediany, a liczba podobnych domów oszacowanych niżej wynosi co najmniej {min_evidence}, sprawdzenie krok po kroku przechodzi do etapów składania odwołania; w przeciwnym razie etapy te są dostępne pod jednym linkiem.",

		"method.accuracy.title": "Jak metoda sprawdziła się na wcześniejszych odwołaniach",
		"method.accuracy.ran":   "Zastosowaliśmy metodę do wcześniejszych odwołań do <en>Board of Review</en> dotyczących obsługiwanych domów, wychodząc od wartości, od których zaczynała <en>Board of Review</en>, i porównaliśmy wyniki z jej decyzjami: obniżeniem wartości szacunkowej o dowolną kwotę albo brakiem zmiany.",
		// {tuning_years}: method.years_and; {year}: the test year.
		"method.accuracy.chose": "Zasady (powyższe wagi, liczbę zatrzymywanych domów, sposób porównania) dobraliśmy wyłącznie na podstawie {tuning_appeals} odwołań z lat {tuning_years}. Potem przetestowaliśmy je jeden raz na {holdout_appeals} odwołaniach z roku {year}, których nie użyto przy doborze. Każda liczba dla roku {year} poniżej pochodzi z tego testu.",
		// {per100}: a whole number out of 100; {auc}: a decimal, "0.819".
		"method.accuracy.take_two":   "Weźmy dwa odwołania z roku {year} złożone przez właścicieli domów: jedno, w którym <en>Board of Review</en> obniżyła wartość, i jedno, w którym tego nie zrobiła. Metoda oceniła wyżej to z obniżeniem {per100} razy na 100. Losowy wybór daje 50. (Statystycy nazywają to AUC: {auc}.) Opisuje to odwołania jako całość, a nie wynik dla konkretnego domu.",
		"method.accuracy.auc_detail": "AUC w szczegółach",
		// AUC figures are decimals ("0.819"); {low} to {high} is a 95% interval.
		"method.accuracy.auc_holdout": "Złożone samodzielnie, {year} (liczba odwołań z co najmniej {min} podobnymi domami: {n}): {rank} (przedział 95%: od {low} do {high}, przy ponownym losowaniu rejonów). Złożone przez prawnika (liczba odwołań: {att_n}): {att_rank} (od {att_low} do {att_high}).",
		"method.accuracy.auc_records": "Każdy dom jest oceniany na podstawie danych budynku z roku {year}. Do grudnia 2026 r. ocenialiśmy każdy rok na podstawie dzisiejszych danych i podawaliśmy {pro_se} (złożone samodzielnie) oraz {attorney} (złożone przez prawnika).",
		// Gains are signed decimals, "+0.028".
		"method.accuracy.auc_previous":   "W porównaniu z metodą stosowaną przed listopadem 2026, na dzisiejszych danych: {latest} wobec {previous} dla odwołań złożonych samodzielnie, czyli poprawa o {gain} (przedział 95%: od {gain_low} do {gain_high}); dla prawników {att_latest} wobec {att_previous} ({att_gain}, przedział od {att_gain_low} do {att_gain_high}).",
		"method.accuracy.auc_tuning":     "W latach kalibracji, odwołania złożone samodzielnie (liczba odwołań: {n}, każdy rok na własnych danych): {rank}.",
		"method.accuracy.five_groups":    "Każdy raport podaje odsetek obniżeń dla jednej z pięciu grup, w zależności od tego, jak daleko stawka budynkowa jest od mediany i ile podobnych domów jest oszacowanych niżej. Dla właścicieli domów, którzy złożyli odwołanie samodzielnie w roku {year}:",
		"method.accuracy.groups_caption": "Odwołania do <en>Board of Review</en> złożone samodzielnie, rok podatkowy {year}, według grup z raportu.",
		// Column headings of the groups table.
		"method.accuracy.col_rate":    "Stawka budynku a podobne domy",
		"method.accuracy.col_appeals": "Odwołania",
		"method.accuracy.col_reduced": "Uzyskało obniżenie",
		// {past_results}: the site's one caveat after a past-appeal rate (a sentence).
		"method.accuracy.homes_above":   "{past_results} Domy oszacowane wyżej niż większość najbliższych podobnych domów znacznie częściej uzyskiwały obniżenie, w każdym badanym roku i w obu grupach składających odwołania.",
		"method.accuracy.attorneys":     "Odwołania złożone przez prawników rzadziej kończyły się obniżeniem w każdej grupie, w tej samej kolejności:",
		"method.accuracy.filer_caption": "Odsetek obniżeń według tego, kto złożył odwołanie, z latami kalibracji dla porównania.",
		// Column headings of the second table; {years} is a tax year or "2023–24".
		"method.accuracy.col_group":      "Grupa",
		"method.accuracy.col_self_filed": "Właściciel {years}",
		"method.accuracy.col_attorney":   "Prawnik {year}",
		// Under an attorney rate: how many appeals it's out of.
		"method.accuracy.of_n": "z {n}",
		// {share}: a percent; {n} of {of}: counts.
		"method.accuracy.offered": "Sprawdzenie krok po kroku przeszłoby do etapów składania odwołania w {share} odwołań złożonych samodzielnie w roku {year} ({n} z {of}).",

		"method.checks.title": "Dane „do sprawdzenia”",
		// {tuning_rate} and {holdout_rate}: percents.
		"method.checks.lead": "Niektóre raporty proszą o sprawdzenie danych, które <en>Assessor</en> ma w dokumentacji. Każdą kontrolę zmierzyliśmy na odwołaniach złożonych samodzielnie: odsetek oznaczonych odwołań, w których <en>Board of Review</en> obniżyła wartość, podzielony przez ten sam odsetek dla pozostałych. To jest lift (wskaźnik przewagi). Lift równy 1 oznacza brak różnicy, a poniżej 1 oznacza, że oznaczone odwołania rzadziej kończyły się obniżeniem. Dla porównania: w latach {tuning_years} <en>Board of Review</en> obniżyła wartość w {tuning_rate} wszystkich odwołań złożonych samodzielnie, a w roku {year} – w {holdout_rate}.",
		// <lift> shows a lift figure in bold; lifts are decimals ("1.23"), rates percents.
		"method.checks.lift":     "Lift <lift>{tuning_lift}</lift> w latach {tuning_years} (oznaczonych: {tuning_flagged}; obniżenie: {tuning_rate}, wobec {tuning_other} pozostałych) oraz <lift>{holdout_lift}</lift> w roku {year} (oznaczonych: {holdout_flagged}; {holdout_rate} wobec {holdout_other}).",
		"method.checks.too_rare": "Za mało przypadków do pomiaru: oznaczonych odwołań w latach {tuning_years} było {tuning_flagged}, a w roku {year} – {holdout_flagged} (aby podać lift, potrzeba co najmniej {min} w każdym okresie).",
		"method.checks.added":    "Ostatnie trzy kontrole (łazienki, wykończenie piwnicy, centralna klimatyzacja) dodaliśmy, ponieważ oznaczone odwołania częściej kończyły się obniżeniem w obu okresach, według zasad spisanych przed otwarciem wyników za rok {year}. Dwie starsze kontrole nie wiążą się z częstszymi obniżeniami: dla powierzchni budynku lift wychodzi blisko 1, a dla stawki gruntu poniżej 1 (te domy często stoją na nietypowych działkach). Mimo to je pokazujemy. Dane do sprawdzenia dotyczą tego, czy zapis hrabstwa o domu jest poprawny, a nie wyniku odwołania.",

		"method.limits.title":     "Ograniczenia",
		"method.limits.records":   "Test dla każdego roku korzysta z danych budynków z tego roku (powierzchnia, liczba pomieszczeń itd.). Hrabstwo może jednak później poprawić dane za dany rok, więc korekta wprowadzona po odwołaniu może się w nich pojawić. Opisane wyżej dane do sprawdzenia zmierzono na dzisiejszych danych.",
		"method.limits.certified": "Test korzystał z zatwierdzonych wartości, od których zaczynała <en>Board of Review</en>. Raporty w większości korzystają z wartości wysłanych przez Assessora za bieżący rok, które mogą się zmienić, zanim trafią do <en>Board of Review</en>.",
		"method.limits.sample":    "Osoby, które składają odwołanie, zwykle mają ku temu powód, więc domy, na których opierają się te odsetki, nie są losową próbą domów.",
		"method.limits.why":       "<en>Board of Review</en> nie zapisuje, dlaczego obniżyła wartość. Obniżenie może wynikać z czegoś innego niż brak jednolitości (pustostan, niedawna sprzedaż, błąd w danych), a tych przyczyn nie da się rozdzielić.",

		"method.reproduce.title": "Samodzielna weryfikacja",
		// <link> opens the code on GitHub.
		"method.reproduce.open_source": "AssessGap jest <link>bezpłatny i ma otwarty kod źródłowy</link>. Każda liczba na tej stronie jest odczytywana z poniższych plików z wynikami w repozytorium, a test kończy się błędem, jeśli strona i pliki się nie zgadzają:",
		"method.reproduce.rerun":       "Aby powtórzyć test na danych historycznych, należy pobrać wszystkie publiczne dane hrabstwa (około 45 minut i 9 GB), a następnie uruchomić go dla każdego okresu:",
		"method.reproduce.tune":        "Tabele danych do sprawdzenia pochodzą z narzędzia do kalibracji, uruchomionego na tych samych pobranych danych:",
		// Each tag opens a log on GitHub (in English).
		"method.reproduce.logs": "Hrabstwo stale aktualizuje swoje dane, więc nowo pobrane dane mogą się nieco różnić od wyników w repozytorium. Jak dobrano zasady, wszystkie wypróbowane zasady i te, które się nie sprawdziły, opisują <tune>dziennik kalibracji</tune>, <retest>ponowny test na danych z każdego roku</retest> i <onfile>dziennik danych do sprawdzenia</onfile>.",

		// The links at the page's end.
		"method.check_my_home": "Sprawdź swój dom",
		"method.how_it_works":  "Jak to działa",

		// The search steps.
		"method.step.same_class": "Ta sama klasa",
		"method.step.same_group": "Ta sama grupa klas",
		// "built within ±15 years".
		"method.step.age#one":  "±{n} rok",
		"method.step.age#few":  "±{n} lata",
		"method.step.age#many": "±{n} lat",
		// A distance in the score: "1 mile".
		"method.miles#one":  "{n} mila",
		"method.miles#few":  "{n} mile",
		"method.miles#many": "{n} mil",
		// Points of the similarity score.
		"method.points#one":  "{n} punkt",
		"method.points#few":  "{n} punkty",
		"method.points#many": "{n} punktów",
		// A multiple: "1.5 times" the median.
		"method.times": "{n} raza",
		// Two tax years: "2023 and 2024".
		"method.years_and": "{a} i {b}",

		// The class groups (the county's split of home classes).
		"method.class_group.one_story":   "parterowe",
		"method.class_group.multi_story": "wielokondygnacyjne",
		"method.class_group.townhome":    "szeregowe",

		// The similarity score, term by term: what differs, then its points.
		// {w} is a number of points; {cap} is method.miles.
		"method.score.distance":        "Odległość między domami",
		"method.score.distance_points": "{w} na milę, liczone najwyżej dla odległości {cap} (dom bez zarejestrowanej lokalizacji liczy się jako {cap})",
		"method.score.size":            "Powierzchnia budynku",
		"method.score.size_points":     "{w} za każde 100% różnicy",
		"method.score.age":             "Wiek",
		"method.score.age_points":      "{w} za każde {scale} lat różnicy",
		"method.score.baths":           "Łazienki",
		"method.score.baths_points":    "{w} za każdą łazienkę różnicy (łazienka bez wanny/prysznica liczy się jako pół)",
		"method.score.lot":             "Wielkość działki",
		"method.score.lot_points":      "{w} za każde 100% różnicy, najwyżej {w}",
		"method.score.stories":         "Liczba kondygnacji (typ domu)",
		"method.score.stories_points":  "{w}, jeśli się różni",
		"method.score.wall":            "Ściany zewnętrzne",
		"method.score.wall_points":     "{w}, jeśli się różnią",
		"method.score.class":           "Klasa nieruchomości w tej samej grupie",
		"method.score.class_points":    "{w}, jeśli się różni",

		// Shares of similar homes, as words, used in {share} and {most} below.
		"method.share.three_quarters": "trzy czwarte",
		"method.share.a_quarter":      "jedna czwarta",
		"method.share.half":           "połowa",

		// The five groups a report quotes: how far the building rate is from
		// the median ({pct}: a percent), then how many similar homes are lower.
		"method.group.above":       "Co najmniej {pct} powyżej mediany",
		"method.group.within":      "W granicach {pct} od mediany",
		"method.group.below":       "Ponad {pct} poniżej mediany",
		"method.group.share_least": "wyżej niż co najmniej {share} z nich",
		"method.group.share_fewer": "wyżej niż mniej niż {share} z nich",

		// The please-verify checks: a name, then the rule (the page adds a
		// period). {peers}: a count of homes; {most}: method.share.*.
		"method.flag.bldg_sf.name":  "Powierzchnia budynku",
		"method.flag.bldg_sf.rule":  "Powierzchnia budynku ponad {times} większa od mediany co najmniej {peers} domów w rejonie z tą samą liczbą pomieszczeń i sypialni albo mniejsza od tej mediany podzielonej przez {factor}",
		"method.flag.land.name":     "Stawka gruntu",
		"method.flag.land.rule":     "Wartość szacunkowa gruntu na stopę kwadratową działki różni się o więcej niż {tolerance} od mediany podobnych domów",
		"method.flag.beds.name":     "Sypialnie i pomieszczenia",
		"method.flag.beds.rule":     "Więcej sypialni niż pomieszczeń łącznie",
		"method.flag.fbath.name":    "Pełne łazienki",
		"method.flag.fbath.rule":    "Brak zarejestrowanej pełnej łazienki",
		"method.flag.yrblt.name":    "Rok budowy",
		"method.flag.yrblt.rule":    "Brak lub wartość nieprawdopodobna",
		"method.flag.baths.name":    "Łazienki",
		"method.flag.baths.rule":    "Co najmniej o {n} łazienki więcej (łazienka bez wanny/prysznica liczy się jako pół) niż mediana co najmniej {peers} domów w rejonie z tą samą liczbą pomieszczeń i sypialni",
		"method.flag.bsmt_fin.name": "Wykończenie piwnicy",
		"method.flag.bsmt_fin.rule": "Zarejestrowana wykończona piwnica, a wśród podobnych domów z piwnicą co najmniej {most} z co najmniej {peers} to domy z piwnicą niewykończoną",
		"method.flag.air.name":      "Centralna klimatyzacja",
		"method.flag.air.rule":      "Zarejestrowana centralna klimatyzacja, a wśród podobnych domów co najmniej {most} z co najmniej {peers} to domy bez niej",
		// What each committed results file holds (beside its file name).
		"method.source.holdout_backtest": "Rok podatkowy {year}: odsetek obniżeń według grup, AUC, jak często sprawdzenie krok po kroku przechodzi do etapów składania odwołania",
		"method.source.tuning_backtest":  "Lata podatkowe {years} (lata kalibracji): te same tabele",
		"method.source.holdout_auc":      "Rok podatkowy {year}: AUC na danych budynków z tego roku i na dzisiejszych danych, z przedziałami",
		"method.source.previous_auc":     "Rok podatkowy {year}: obecna metoda w porównaniu z poprzednią, na dzisiejszych danych",
		"method.source.flags_tuning":     "Dane do sprawdzenia, lata podatkowe {years}",
		"method.source.flags_holdout":    "Dane do sprawdzenia, rok podatkowy {year}",
	})
}
