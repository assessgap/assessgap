package i18n

// The engine's sentences (internal/comps), which the details page and the
// guided check show: the report's reasons, the please-verify checks, the
// record next to similar homes, the differences between homes, the tax-bill
// exemptions and why a property can't be compared.
//
// Slots: a {pct} is a whole percent with its sign; {rate}, {median} and other
// money figures come formatted; {n} is a count that picks the plural form.
func init() {
	add(Pl, Catalog{
		// ---- The report's reasons, below the chart on the details page.
		"engine.reason.too_few#one":  "Znaleźliśmy w tym rejonie tylko {n} podobny dom. To za mało do rzetelnego porównania.",
		"engine.reason.too_few#few":  "Znaleźliśmy w tym rejonie tylko {n} podobne domy. To za mało do rzetelnego porównania.",
		"engine.reason.too_few#many": "Znaleźliśmy w tym rejonie tylko {n} podobnych domów. To za mało do rzetelnego porównania.",
		// {rel} is one of engine.rel.*.
		"engine.reason.rate#one":  "Wartość szacunkowa tego budynku wynosi {rate} na stopę². Mediana dla {n} podobnego domu w tym rejonie wynosi {median}, więc wartość tego budynku jest {rel}.",
		"engine.reason.rate#few":  "Wartość szacunkowa tego budynku wynosi {rate} na stopę². Mediana dla {n} podobnych domów w tym rejonie wynosi {median}, więc wartość tego budynku jest {rel}.",
		"engine.reason.rate#many": "Wartość szacunkowa tego budynku wynosi {rate} na stopę². Mediana dla {n} podobnych domów w tym rejonie wynosi {median}, więc wartość tego budynku jest {rel}.",
		"engine.rel.in_line":      "na poziomie mediany",
		"engine.rel.above":        "o {pct} powyżej mediany",
		"engine.rel.below":        "o {pct} poniżej mediany",
		// {search} is engine.search: how the similar homes were picked.
		"engine.reason.widened": "Bliskich dopasowań było za mało, więc rozszerzyliśmy wyszukiwanie ({search}). W efekcie dopasowanie jest luźniejsze.",
		// {land}, {value} and {less} are assessed values in dollars, not market
		// values or tax.
		"engine.reason.median_rate": "Przy stawce mediany, wraz z gruntem ({land}), wartość szacunkowa tego domu wynosiłaby {value}, czyli o {less} mniej niż obecnie.",
		// A past rate and its caveat, always together. {group} is one of
		// engine.group.*; {rate} is a whole number, before the percent sign.
		"engine.reason.past_rate": "W 2025 r. właściciele, którzy samodzielnie złożyli odwołanie dla budynku {group}, uzyskali obniżenie wartości szacunkowej w około {rate}% przypadków. Tak wyglądały wcześniejsze odwołania; nie jest to prognoza dla żadnego konkretnego domu.",
		"engine.group.0":          "oszacowanego o co najmniej 1% powyżej mediany, przy czym niżej oszacowane są co najmniej trzy czwarte podobnych domów",
		"engine.group.1":          "oszacowanego o co najmniej 1% powyżej mediany, przy czym niżej oszacowanych jest mniej niż trzy czwarte podobnych domów",
		"engine.group.2":          "oszacowanego w granicach 1% od mediany",
		"engine.group.3":          "oszacowanego o ponad 1% poniżej mediany, przy czym niżej oszacowana jest nadal co najmniej jedna czwarta podobnych domów",
		"engine.group.4":          "oszacowanego o ponad 1% poniżej mediany, przy czym niżej oszacowanych jest mniej niż jedna czwarta podobnych domów",
		"engine.reason.thin#one":  "Opiera się to tylko na {n} podobnym domu.",
		"engine.reason.thin#few":  "Opiera się to tylko na {n} podobnych domach.",
		"engine.reason.thin#many": "Opiera się to tylko na {n} podobnych domach.",

		// ---- How the similar homes were picked (a lower-case phrase inside
		// the widened reason and the homes table's caption). {sf} is a percent.
		"engine.search":                        "ten sam rejon, {who}, powierzchnia budynku w granicach ±{sf}{age}{within}",
		"engine.search.age#one":                ", rok budowy w granicach ±{n} roku",
		"engine.search.age#few":                ", rok budowy w granicach ±{n} lat",
		"engine.search.age#many":               ", rok budowy w granicach ±{n} lat",
		"engine.search.within_mile":            ", w promieniu {miles} mili",
		"engine.search.within_miles":           ", w promieniu {miles} mili",
		"engine.search.class":                  "klasa {class}",
		"engine.search.one_story_homes":        "domy parterowe",
		"engine.search.multi_story_homes":      "domy wielokondygnacyjne",
		"engine.search.townhome_homes":         "domy szeregowe",
		"engine.search.same_house_type":        "ten sam typ domu",
		"engine.search.lake_multi_story_homes": "domy o więcej niż jednej kondygnacji",

		// ---- Please-verify checks, under their row of "What the Assessor has
		// on file". Figures are from the county's records.
		"engine.flag.land":    "Prosimy sprawdzić wartość szacunkową gruntu. <en>Assessor</en> podaje wartość szacunkową gruntu {land_av} przy działce {land_sf} stóp², czyli {rate} na stopę². Mediana podobnych domów to {median} na stopę², a grunt jest zwykle szacowany według jednej stawki w całym rejonie.",
		"engine.flag.bldg_sf": "Prosimy sprawdzić powierzchnię budynku. <en>Assessor</en> podaje {sf} stóp². Mediana dla {n} domów w tym rejonie z {rooms} pokojami i {beds} sypialniami wynosi {median} stóp². Jeśli zapis jest błędny, jego poprawienie może mieć większe znaczenie niż jakiekolwiek porównanie.",
		"engine.flag.beds":    "Prosimy sprawdzić liczbę pomieszczeń. W rejestrze: sypialnie – {beds}, pokoje łącznie – tylko {rooms}.",
		"engine.flag.fbath":   "Prosimy sprawdzić liczbę łazienek. W rejestrze nie ma żadnej pełnej łazienki.",
		"engine.flag.yrblt":   "Prosimy sprawdzić rok budowy. W rejestrze: {year}.",
		// {baths} is engine.baths.*; {median} may have a decimal ("2,5").
		"engine.flag.baths":          "Prosimy sprawdzić liczbę łazienek. <en>Assessor</en> podaje: {baths}. Mediana liczby łazienek dla {n} domów w tym rejonie z {rooms} pokojami i {beds} sypialniami wynosi {median} (niepełna łazienka liczy się jako pół).",
		"engine.flag.bsmt_fin":       "Prosimy sprawdzić wykończenie piwnicy. <en>Assessor</en> podaje, że piwnica jest wykończona (pomieszczenie rekreacyjne). Podobne domy z piwnicą niewykończoną: {m} z {n}.",
		"engine.flag.air":            "Prosimy sprawdzić klimatyzację centralną. <en>Assessor</en> ma ją w rejestrze. Podobne domy bez klimatyzacji centralnej: {m} z {n}.",
		"engine.baths.full#one":      "{n} pełna łazienka",
		"engine.baths.full#few":      "{n} pełne łazienki",
		"engine.baths.full#many":     "{n} pełnych łazienek",
		"engine.baths.half#one":      "{n} niepełna łazienka",
		"engine.baths.half#few":      "{n} niepełne łazienki",
		"engine.baths.half#many":     "{n} niepełnych łazienek",
		"engine.baths.full_and_half": "{full} i {half}",

		// ---- A home's recorded features, in lower case; the tables capitalize
		// the first letter.
		"engine.word.one_story":            "parterowy",
		"engine.word.one_and_a_half_story": "1,5-kondygnacyjny",
		"engine.word.two_story":            "dwukondygnacyjny",
		"engine.word.three_plus_story":     "3+ kondygnacje",
		"engine.word.split_level":          "dom z półpiętrami",
		"engine.word.frame":                "szkieletowa",
		"engine.word.masonry":              "murowana",
		"engine.word.frame_and_masonry":    "szkieletowa i murowana",
		"engine.word.stucco":               "tynkowana (stiuk)",
		"engine.word.full_basement":        "pełna piwnica",
		"engine.word.partial_basement":     "częściowa piwnica",
		"engine.word.slab":                 "płyta fundamentowa",
		"engine.word.crawl_space":          "przestrzeń podpodłogowa",
		// A basement's type before its finish: "pełna, wykończona".
		"engine.word.full":            "pełna",
		"engine.word.partial":         "częściowa",
		"engine.word.basement_finish": "{type}, {finish}",
		"engine.word.finished":        "wykończona",
		"engine.word.unfinished":      "niewykończona",
		"engine.word.apartment":       "z mieszkaniem",
		// Central air on record.
		"engine.word.yes": "tak",
		"engine.word.no":  "nie",
		// No garage, or no fireplace.
		"engine.word.none": "brak",
		// A garage's size: "2-stanowiskowy", "1,5-stanowiskowy".
		"engine.word.cars": "{n}-stanowiskowy",

		// ---- How a similar home differs from this one: short phrases joined
		// with " · ". In "{theirs} wobec {yours}" the similar home comes first.
		"engine.diff.under_tenth_mile":     "w odległości poniżej 0,1 mili",
		"engine.diff.miles":                "w odległości {miles} mili",
		"engine.diff.vs":                   "{theirs} wobec {yours}",
		"engine.diff.vs_finish":            "piwnica {theirs} wobec {yours}",
		"engine.diff.class":                "klasa {theirs} wobec {yours}",
		"engine.diff.house_type":           "inny typ domu",
		"engine.diff.larger":               "o {pct} większy",
		"engine.diff.smaller":              "o {pct} mniejszy",
		"engine.diff.built_later#one":      "zbudowany {n} rok później",
		"engine.diff.built_later#few":      "zbudowany {n} lata później",
		"engine.diff.built_later#many":     "zbudowany {n} lat później",
		"engine.diff.built_earlier#one":    "zbudowany {n} rok wcześniej",
		"engine.diff.built_earlier#few":    "zbudowany {n} lata wcześniej",
		"engine.diff.built_earlier#many":   "zbudowany {n} lat wcześniej",
		"engine.diff.full_bath_more#one":   "o {n} pełną łazienkę więcej",
		"engine.diff.full_bath_more#few":   "o {n} pełne łazienki więcej",
		"engine.diff.full_bath_more#many":  "o {n} pełnych łazienek więcej",
		"engine.diff.full_bath_fewer#one":  "o {n} pełną łazienkę mniej",
		"engine.diff.full_bath_fewer#few":  "o {n} pełne łazienki mniej",
		"engine.diff.full_bath_fewer#many": "o {n} pełnych łazienek mniej",
		"engine.diff.half_bath_more#one":   "o {n} niepełną łazienkę więcej",
		"engine.diff.half_bath_more#few":   "o {n} niepełne łazienki więcej",
		"engine.diff.half_bath_more#many":  "o {n} niepełnych łazienek więcej",
		"engine.diff.half_bath_fewer#one":  "o {n} niepełną łazienkę mniej",
		"engine.diff.half_bath_fewer#few":  "o {n} niepełne łazienki mniej",
		"engine.diff.half_bath_fewer#many": "o {n} niepełnych łazienek mniej",
		"engine.diff.air_vs_none":          "klimatyzacja centralna wobec jej braku",
		"engine.diff.no_air_vs_air":        "brak klimatyzacji centralnej wobec klimatyzacji",
		"engine.diff.no_fireplace":         "brak kominka",
		"engine.diff.fireplaces#one":       "{n} kominek",
		"engine.diff.fireplaces#few":       "{n} kominki",
		"engine.diff.fireplaces#many":      "{n} kominków",
		// {size} is engine.word.cars.
		"engine.diff.garage":    "garaż {size}",
		"engine.diff.no_garage": "brak garażu",
		"engine.diff.none":      "Brak różnic w porównywanych zarejestrowanych cechach",

		// ---- Why a property can't be compared. "Assessor" and "Township
		// Assessor" are office names ({valuer}).
		"engine.unsupported.condo":             "Nie sprawdzamy jeszcze mieszkań (condo).",
		"engine.unsupported.two_to_six_flat":   "Nie sprawdzamy jeszcze budynków z 2–6 mieszkaniami (2–6 flat).",
		"engine.unsupported.no_type":           "Hrabstwo nie ma w rejestrze typu nieruchomości dla tego PIN, więc nie ma jej z czym porównać.",
		"engine.unsupported.exempt":            "Ta nieruchomość jest zwolniona z podatku, więc nie ma czego porównywać.",
		"engine.unsupported.not_home":          "To nie jest dom, więc nie możemy porównać tej nieruchomości z domami. Sprawdzamy domy jednorodzinne i domy szeregowe.",
		"engine.unsupported.other_kind":        "Sprawdzamy domy jednorodzinne i domy szeregowe, a nie ten rodzaj nieruchomości.",
		"engine.unsupported.townhouse":         "Nie sprawdzamy jeszcze domów szeregowych.",
		"engine.unsupported.lake_multi":        "Nie sprawdzamy jeszcze domów dwulokalowych ani innych budynków z więcej niż jednym mieszkaniem.",
		"engine.unsupported.lake_x":            "Sprawdzamy domy jednorodzinne. Według rejestrów hrabstwa większość domów tego typu to mieszkania (condo), domy szeregowe lub budynki z więcej niż jednym mieszkaniem, więc nie możemy jeszcze porównać tej nieruchomości.",
		"engine.unsupported.lake_not_home":     "To nie jest dom, więc nie możemy porównać tej nieruchomości z domami. Sprawdzamy domy jednorodzinne.",
		"engine.unsupported.lake_no_type":      "Hrabstwo nie ma w rejestrze typu domu dla tego PIN, więc nie ma go z czym porównać.",
		"engine.unsupported.lake_cuba":         "Nie porównujemy jeszcze domów w gminie (township) {township}. Porównujemy domy według ich powierzchni w rejestrach działek GIS hrabstwa Lake, a rejestry powierzchni hrabstwa dla {township} nie są aktualizowane, odkąd asesor gminy przestał przekazywać dane hrabstwu w 2019 roku. Gdy w grudniu 2026 roku porównaliśmy 20 domów w {township} z rejestrami samego asesora gminy, powierzchnia w rejestrach hrabstwa była mniejsza w 4 przypadkach.",
		"engine.unsupported.lake_small_sqft":   "Nie możemy porównać tego domu. Rejestr hrabstwa podaje {sf} stóp² powierzchni mieszkalnej, mniej niż {min} stóp² potrzebnych do porównania domu. Prosimy sprawdzić dane domu w urzędzie {valuer}.",
		"engine.unsupported.lake_rebuilt_none": "Nie możemy porównać tego domu. Hrabstwo nie ma w rejestrze wartości jego budynku za {since} rok, a ma ją za {year} rok. Asesor gminy (township) {township} przestał przekazywać hrabstwu rejestry domów w 2019 roku, więc zarejestrowana powierzchnia może być nieaktualna.",
		"engine.unsupported.lake_rebuilt_low":  "Nie możemy porównać tego domu. Wartość jego budynku w {since} roku wynosiła mniej niż jedną piątą jego wartości z {year} roku. Asesor gminy (township) {township} przestał przekazywać hrabstwu rejestry domów w 2019 roku, więc zarejestrowana powierzchnia może być nieaktualna.",
		"engine.unsupported.no_chars":          "Brak w rejestrze cech budynku dla tego PIN.",
		"engine.unsupported.multi_card":        "Ta nieruchomość ma w rejestrze więcej niż jeden budynek. Takich nieruchomości jeszcze nie sprawdzamy.",
		"engine.unsupported.no_sqft":           "Brak w rejestrze powierzchni budynku dla tego PIN. Prosimy sprawdzić dane domu w urzędzie {valuer}.",
		"engine.unsupported.no_av":             "Brak w rejestrze wartości szacunkowej za rok podatkowy {year}.",
		"engine.unsupported.no_split":          "Zapis urzędu {valuer} dla tego PIN za rok podatkowy {year} nie dzieli wartości szacunkowej na budynek i grunt, więc budynku nie można porównać z podobnymi domami.",
		"engine.unsupported.no_nbhd":           "Brak w rejestrze rejonu wyznaczonego przez urząd {valuer} dla tego PIN.",
		"engine.valuer.assessor":               "<en>Assessor</en>",
		"engine.valuer.township_assessor":      "<en>Township Assessor</en>",

		// ---- The homeowner exemption on one year's tax bill. {eav} is dollars
		// of equalized assessed value; {rate} is a percent with up to three
		// decimals, before the percent sign; {tax} is dollars and cents;
		// {source} is a dataset's name ("PTAXSIM 2025.0.0").
		"engine.exemption.on":      "Ulga dla właściciela-mieszkańca (homeowner exemption) w wysokości {eav} wyrównanej wartości szacunkowej (equalized assessed value, EAV) na rachunku za {year} r.",
		"engine.exemption.off":     "Brak ulgi dla właściciela-mieszkańca na rachunku za {year} r. Jeśli 1 stycznia {year} r. był to Państwa główny dom, można o nią wystąpić w ramach procedury <en>Certificate of Error</en> (korekta błędu) u Assessora.",
		"engine.exemption.tax":     "Przy stawce podatku tej nieruchomości za {year} r. wynoszącej {rate}% standardowa ulga w wysokości {eav} odpowiada kwocie {tax} podatku.",
		"engine.exemption.not_yet": "Rachunków za {year} r. nie ma jeszcze w zbiorze {source}.",
		"engine.exemption.no_bill": "Brak w rejestrze rachunku podatkowego za nieruchomość mieszkalną dla tego PIN za {year} r.",
		// Why only the homeowner exemption is shown.
		"engine.exemptions.note": "Rachunki mogą też obejmować ulgi dla seniorów, osób z niepełnosprawnościami i weteranów. Nie pokazujemy ich dla żadnego domu, ponieważ ujawniałyby wiek domowników, niepełnosprawność lub służbę wojskową. Jeśli na rachunku zabrakło ulgi, do której były spełnione warunki, procedura <en>Certificate of Error</en> obejmuje te same lata podatkowe.",
		// Who each exemption the page never shows per home is for. The names
		// are the Assessor's.
		"engine.exemptions.senior.name":        "Senior exemption (ulga dla seniorów)",
		"engine.exemptions.senior.who":         "właściciele domów, którzy w danym roku podatkowym mieli 65 lat lub więcej i mieszkali w domu jako głównym miejscu zamieszkania.",
		"engine.exemptions.senior_freeze.name": "Senior freeze (zamrożenie wartości dla seniorów)",
		"engine.exemptions.senior_freeze.who":  "seniorzy z dochodem gospodarstwa domowego poniżej limitu Assessora. Może utrzymać podlegającą opodatkowaniu wartość domu na poziomie z wcześniejszego roku; trzeba ją odnawiać co roku.",
		"engine.exemptions.disability.name":    "Persons with disabilities (osoby z niepełnosprawnościami)",
		"engine.exemptions.disability.who":     "właściciele domów z niepełnosprawnością, potwierdzoną dokumentami, np. decyzją o przyznaniu świadczeń z tytułu niepełnosprawności.",
		"engine.exemptions.veterans.name":      "Veterans with disabilities (weterani z niepełnosprawnościami)",
		"engine.exemptions.veterans.who":       "weterani z niepełnosprawnością związaną ze służbą, poświadczoną przez U.S. <en>Department of Veterans Affairs</en> (Departament ds. Weteranów USA).",
		"engine.exemptions.returning.name":     "Returning veterans (weterani powracający ze służby)",
		"engine.exemptions.returning.who":      "weterani powracający z czynnej służby w konflikcie zbrojnym, za rok powrotu.",

		// ---- "What the Assessor has on file": each row's name, and the
		// record and the typical value next to it.
		"engine.onfile.label.bldg_sf":   "Powierzchnia budynku",
		"engine.onfile.label.land_sf":   "Wielkość działki",
		"engine.onfile.label.rooms":     "Pokoje",
		"engine.onfile.label.beds":      "Sypialnie",
		"engine.onfile.label.baths":     "Łazienki",
		"engine.onfile.label.bsmt":      "Piwnica",
		"engine.onfile.label.bsmt_fin":  "Wykończenie piwnicy",
		"engine.onfile.label.garage":    "Garaż",
		"engine.onfile.label.air":       "Klimatyzacja centralna",
		"engine.onfile.label.frpl":      "Kominki",
		"engine.onfile.label.yrblt":     "Rok budowy",
		"engine.onfile.sqft":            "{n} stóp²",
		"engine.onfile.baths_full":      "pełne: {full}",
		"engine.onfile.baths_full_half": "pełne: {full}, niepełne: {half}",
		"engine.onfile.no_basement":     "Brak piwnicy",
		// Which homes the typical value comes from. {layout} is
		// engine.compared.layout; {m} of {n} homes have the typical value.
		"engine.compared.layout#one":          "w rejonie z {rooms} pokojami i {n} sypialnią",
		"engine.compared.layout#few":          "w rejonie z {rooms} pokojami i {n} sypialniami",
		"engine.compared.layout#many":         "w rejonie z {rooms} pokojami i {n} sypialniami",
		"engine.compared.rooms_unknown":       "brak liczby pokoi w rejestrze",
		"engine.compared.no_other_home":       "brak innego domu {layout}",
		"engine.compared.none_similar":        "żaden podobny dom nie ma tego w rejestrze",
		"engine.compared.only_similar#one":    "tylko {n} podobny dom ma to w rejestrze",
		"engine.compared.only_similar#few":    "tylko {n} podobne domy mają to w rejestrze",
		"engine.compared.only_similar#many":   "tylko {n} podobnych domów ma to w rejestrze",
		"engine.compared.only_layout#one":     "tylko {n} dom {layout} ma to w rejestrze",
		"engine.compared.only_layout#few":     "tylko {n} domy {layout} mają to w rejestrze",
		"engine.compared.only_layout#many":    "tylko {n} domów {layout} ma to w rejestrze",
		"engine.compared.median_similar#one":  "mediana {n} podobnego domu",
		"engine.compared.median_similar#few":  "mediana {n} podobnych domów",
		"engine.compared.median_similar#many": "mediana {n} podobnych domów",
		"engine.compared.median_layout#one":   "mediana {n} domu {layout}",
		"engine.compared.median_layout#few":   "mediana {n} domów {layout}",
		"engine.compared.median_layout#many":  "mediana {n} domów {layout}",
		"engine.compared.of_similar#one":      "{m} z {n} podobnego domu",
		"engine.compared.of_similar#few":      "{m} z {n} podobnych domów",
		"engine.compared.of_similar#many":     "{m} z {n} podobnych domów",
		"engine.compared.of_layout#one":       "{m} z {n} domu {layout}",
		"engine.compared.of_layout#few":       "{m} z {n} domów {layout}",
		"engine.compared.of_layout#many":      "{m} z {n} domów {layout}",

		// ---- Every Cook (and Lake) report's last line.
		"engine.disclaimer":      "To porównanie wartości szacunkowych (AV) na podstawie publicznych danych Assessora. Nie jest to wycena i nie określa, za ile jakikolwiek dom mógłby zostać sprzedany.",
		"engine.lake_disclaimer": "To porównanie wartości szacunkowych (AV) na podstawie publicznych danych hrabstwa Lake. Nie jest to wycena i nie określa, za ile jakikolwiek dom mógłby zostać sprzedany.",
	})
}
