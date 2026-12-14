package i18n

// The guided check (/check/{pin} and its steps): the result, the chart, the
// quick checks, the evidence, filing at the Board of Review, after filing,
// and the step bar. {township} is a township's name alone ("Hyde Park").
// Dates come formatted, with the year. The Board of Review portal's own
// choices and field names ("Submit an Appeal", "Property Over-Assessed",
// "Owner") stay as the portal shows them.
func init() {
	add(Pl, Catalog{
		// The step bar and the screens' names (also each page's title).
		"flow.screen.stand":           "Wynik porównania",
		"flow.screen.checks":          "Szybkie sprawdzenie",
		"flow.screen.packet":          "Dowody",
		"flow.screen.packet_other":    "Co można zrobić",
		"flow.screen.file":            "Złożenie odwołania",
		"flow.screen.after":           "Po złożeniu odwołania",
		"flow.optional":               "W razie decyzji o odwołaniu",
		"flow.progress":               "Krok {step} z {total}",
		"flow.progress_label":         "Postęp",
		"flow.step_of":                "Krok {step} z {total}:",
		"flow.back":                   "Wstecz",
		"flow.another":                "Sprawdź inny dom",
		"flow.name_pin":               "PIN {pin}",
		"flow.details.back":           "Wróć do kroków",
		"flow.details.title":          "Wszystkie szczegóły",
		"flow.details.link":           "Zobacz wszystkie szczegóły",
		"flow.stand.back":             "Sprawdź inny dom",
		"flow.stand.next":             "Dalej: szybkie sprawdzenie",
		"flow.stand.next_unsupported": "Zobacz, co jeszcze można zrobić",
		"flow.stand.condo_detail":     "Możemy jednak pokazać, czy rachunki podatkowe tej nieruchomości uwzględniają ulgę dla właściciela-mieszkańca (homeowner exemption).",
		// After engine.unsupported.exempt, for a property the county lists as
		// tax-exempt. A fact about this site's steps, not about exemptions.
		"flow.stand.exempt_detail": "Opisane tu kroki dotyczą odwołania od wartości szacunkowej nieruchomości opodatkowanej, więc dla tej nieruchomości ich nie ma.",

		// Step 1's headline. <gap>…</gap> is drawn in the gap color. {pct}: "45%".
		"flow.headline.too_few": "W okolicy jest za mało podobnych domów, aby przeprowadzić porównanie.",
		"flow.headline.in_line": "Państwa dom jest oszacowany na stopę kwadratową mniej więcej tak samo jak podobne domy w okolicy.",
		"flow.headline.higher":  "Państwa dom jest oszacowany <gap>o {pct} wyżej</gap> na stopę kwadratową niż podobne domy w okolicy.",
		"flow.headline.lower":   "Państwa dom jest oszacowany o {pct} niżej na stopę kwadratową niż podobne domy w okolicy.",
		// Under the headline: {below} of {n} similar homes.
		"flow.badge.lower#one":  "Podobne domy oszacowane niżej na stopę²: {below} z {n}",
		"flow.badge.lower#few":  "Podobne domy oszacowane niżej na stopę²: {below} z {n}",
		"flow.badge.lower#many": "Podobne domy oszacowane niżej na stopę²: {below} z {n}",
		// The same when none is: {n} is always several homes (genitive plural
		// after "z" fits every count from 2 up).
		"flow.badge.lower_none": "Żaden z {n} podobnych domów nie jest oszacowany niżej na stopę²",
		// The past-appeal rate. {group} is one of flow.rate.group.*; {pct}: "37%".
		"flow.rate":              "Spośród właścicieli, którzy w 2025 roku samodzielnie złożyli odwołanie, a ich dom był, tak jak ten, {group}, obniżenie uzyskało około {pct}.",
		"flow.rate.group.top":    "blisko góry wśród podobnych domów",
		"flow.rate.group.above":  "powyżej środka wśród podobnych domów",
		"flow.rate.group.middle": "pośrodku wśród podobnych domów",
		"flow.rate.group.below":  "poniżej środka wśród podobnych domów",
		"flow.rate.group.bottom": "blisko dołu wśród podobnych domów",

		// The chart. {rate}: "$12.34/sq ft" (flow.chart.per_sf).
		"flow.chart.caption":        "Wartość szacunkowa budynku na stopę²",
		"flow.chart.legend.home":    "Państwa dom",
		"flow.chart.legend.similar": "Podobne domy w okolicy",
		"flow.chart.legend.gap":     "Różnica",
		"flow.chart.your_home":      "Państwa dom: {rate}",
		"flow.chart.median":         "Mediana: {rate}",
		// The gap's label above the chart: {sign} is + or −, {rate} a dollar amount.
		"flow.chart.gap": "{sign}{pct} · {rate} na stopę²",
		// A dot's tooltip.
		"flow.chart.dot_address": "{address}, PIN {pin}: {rate}",
		"flow.chart.dot_pin":     "PIN {pin}: {rate}",
		// The chart for screen readers: {home} and {median} are the labels above.
		"flow.chart.aria":     "{home}; {median}",
		"flow.chart.aria_gap": "{home}; {median}; różnica: {gap}",

		// The township's Board of Review window on step 1 and the filing screens.
		"flow.window.open":              "Gmina (township) {township} przyjmuje odwołania do <en>Board of Review</en> (Komisja Odwoławcza) do {date} ({days_left}).",
		"flow.window.upcoming":          "Gmina (township) {township} rozpoczyna przyjmowanie odwołań do <en>Board of Review</en> (Komisja Odwoławcza) {open} i kończy {close}.",
		"flow.window.closed":            "Okres składania odwołań do <en>Board of Review</en> (Komisja Odwoławcza) w gminie (township) {township} w roku {year} zakończył się {date}.",
		"flow.window.not_posted":        "<en>Board of Review</en> (Komisja Odwoławcza) nie opublikowała jeszcze terminów dla gminy (township) {township}.",
		"flow.status.label":             "Terminy odwołań w gminie",
		"flow.status.email_opens":       "Otrzymaj e-mail w dniu otwarcia",
		"flow.status.email_opens_again": "Otrzymaj e-mail przy kolejnym otwarciu",

		// Quick checks.
		"flow.checks.title": "Szybkie sprawdzenie",
		"flow.checks.lead":  "Błędne dane lub brakująca ulga mogą podwyższyć rachunek podatkowy.",
		// {sqft}: a number; {year}: a year or flow.checks.year_unknown; {rooms}:
		// the bedrooms and bathrooms, as a list.
		"flow.checks.record":          "Według naszych danych: powierzchnia {sqft} stóp², rok budowy {year}, {rooms}.",
		"flow.checks.year_unknown":    "nieznany",
		"flow.checks.bedrooms#one":    "{n} sypialnia",
		"flow.checks.bedrooms#few":    "{n} sypialnie",
		"flow.checks.bedrooms#many":   "{n} sypialni",
		"flow.checks.no_full_bath":    "brak pełnej łazienki",
		"flow.checks.full_baths#one":  "{n} pełna łazienka",
		"flow.checks.full_baths#few":  "{n} pełne łazienki",
		"flow.checks.full_baths#many": "{n} pełnych łazienek",
		"flow.checks.half_baths#one":  "{n} toaleta (half bath)",
		"flow.checks.half_baths#few":  "{n} toalety (half bath)",
		"flow.checks.half_baths#many": "{n} toalet (half bath)",
		// {record} is flow.checks.record.
		"flow.checks.record_q": "{record} Czy to się zgadza?",
		"flow.checks.yes":      "Tak",
		"flow.checks.no":       "Nie",
		"flow.checks.which":    "Które dane się nie zgadzają? Można pominąć to pytanie.",
		// The checkboxes for which details look wrong.
		"flow.checks.detail.sqft":  "Powierzchnia",
		"flow.checks.detail.year":  "Rok budowy",
		"flow.checks.detail.beds":  "Sypialnie",
		"flow.checks.detail.baths": "Łazienki",
		// Each detail's value on record, in parentheses after its checkbox.
		"flow.checks.value.sqft":         "{sqft} stóp²",
		"flow.checks.value.year_unknown": "nieznany",
		"flow.checks.value.baths_full":   "pełne: {full}",
		"flow.checks.value.baths":        "pełne: {full}, toalety: {half}",
		// A detail that stands out; {detail} is one of flow.checks.flagged.*.
		"flow.checks.flagged":              "Zapisana w dokumentacji wartość ({detail}) odbiega od podobnych domów, więc warto ją sprawdzić jeszcze raz.",
		"flow.checks.flagged.size":         "powierzchnia",
		"flow.checks.flagged.beds":         "liczba sypialni",
		"flow.checks.flagged.baths":        "liczba łazienek",
		"flow.checks.flagged_no_full_bath": "W dokumentacji nie ma pełnej łazienki, co odbiega od podobnych domów, więc warto to sprawdzić jeszcze raz.",
		// {years}: tax years, as a list ("2023 and 2024").
		"flow.checks.exempt_lead#one":  "Rachunek podatkowy za rok {years} nie uwzględnia ulgi dla właściciela-mieszkańca (homeowner exemption).",
		"flow.checks.exempt_lead#few":  "Rachunki podatkowe za lata {years} nie uwzględniają ulgi dla właściciela-mieszkańca (homeowner exemption).",
		"flow.checks.exempt_lead#many": "Rachunki podatkowe za lata {years} nie uwzględniają ulgi dla właściciela-mieszkańca (homeowner exemption).",
		"flow.checks.exempt_q.one":     "Czy 1 stycznia tego roku był to Państwa główny dom (stałe miejsce zamieszkania)?",
		"flow.checks.exempt_q.two":     "Czy 1 stycznia któregoś z tych dwóch lat był to Państwa główny dom (stałe miejsce zamieszkania)?",
		"flow.checks.exempt_q.many":    "Czy 1 stycznia któregoś z tych lat był to Państwa główny dom (stałe miejsce zamieszkania)?",
		"flow.checks.exempt_ok":        "Każdy rachunek podatkowy, jaki mamy za lata {first}–{last}, uwzględnia ulgę dla właściciela-mieszkańca (homeowner exemption).",
		"flow.checks.others":           "Ulg dla seniorów, osób z niepełnosprawnościami i weteranów tu nie sprawdzamy. <link><en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) podaje ich listę</link>.",
		"flow.checks.continue":         "Dalej",

		// What the answers call for. {what}: flow.fix.record.details or the
		// details named (flow.fix.detail.*), as a list.
		"flow.fix.record.title":     "Prośba do Assessora o poprawienie zapisu: {what}",
		"flow.fix.record.details":   "dane domu",
		"flow.fix.record.text_many": "Według Państwa odpowiedzi zapisane dane ({what}) nie zgadzają się ze stanem domu.",
		"flow.fix.record.text_one":  "Według Państwa odpowiedzi zapisane dane ({what}) nie zgadzają się ze stanem domu.",
		"flow.fix.detail.sqft":      "powierzchnia",
		"flow.fix.detail.year":      "rok budowy",
		"flow.fix.detail.beds":      "sypialnie",
		"flow.fix.detail.baths":     "łazienki",
		// The correction routes, as the Assessor's and the Board's pages word them.
		"flow.route.assessor.text": "Wśród wniosków online u Assessora jest „<en>Correct Property Characteristics</en>” (korekta cech nieruchomości) dla właścicieli domów. Można go złożyć o każdej porze roku i nie jest to odwołanie.",
		"flow.route.assessor.link": "Wnioski online u Assessora",
		"flow.route.board.text":    "Gdy gmina przyjmuje odwołania, <en>Board of Review</en> przyjmuje odwołania z powodu „nieprawidłowego opisu nieruchomości, np. powierzchni mieszkalnej w stopach kwadratowych”. Jako dowód sugeruje plan pomiarowy działki (plat of survey), pismo od uprawnionego architekta lub rysunek architekta.",
		"flow.fix.exempt.title":    "Wniosek o brakującą ulgę",
		"flow.fix.exempt.text_one": "<en>Certificate of Error</en> (korekta błędu) u Assessora obejmuje brakującą ulgę dla właściciela-mieszkańca na rachunku podatkowym za rok {year}. Wniosek może zostać odrzucony.",
		// {years}: tax years, as a list.
		"flow.fix.exempt.text_many": "<en>Certificate of Error</en> (korekta błędu) u Assessora obejmuje brakującą ulgę dla właściciela-mieszkańca na rachunku za każdy rok, w którym 1 stycznia był to Państwa główny dom. Rachunki podatkowe za lata {years} jej nie uwzględniają. Wniosek może zostać odrzucony.",
		"flow.fix.exempt.link":      "Strona Assessora o <en>Certificate of Error</en>",

		// Your evidence / What you can do.
		"flow.packet.size_note":             "W kroku 1 dom porównano na podstawie zapisanej powierzchni: {sqft} stóp². Porównanie dotyczy wartości na stopę kwadratową, więc mniejsza powierzchnia przesunęłaby dom wyżej, a większa niżej. Mogłyby też zmienić się podobne domy.",
		"flow.packet.intro":                 "<en>Board of Review</en> (Komisja Odwoławcza) wymaga zdjęcia i krótkiego pisemnego stanowiska. Raport z dowodami (w języku angielskim) jest gotowy, aby go do nich dołączyć.",
		"flow.packet.intro_purchase":        "<en>Board of Review</en> (Komisja Odwoławcza) wymaga zdjęcia i krótkiego pisemnego stanowiska, a jej Rule 18 wymaga dokumentów sprzedaży. Raport z dowodami (w języku angielskim) jest gotowy, aby go do nich dołączyć.",
		"flow.packet.upload_open":           "Można złożyć odwołanie teraz, a dokumenty przesłać później, do {date}.",
		"flow.packet.upload_upcoming":       "Odwołanie można złożyć, gdy gmina zacznie je przyjmować ({open}), a dokumenty przesłać do {evidence}.",
		"flow.packet.upload_later":          "Można najpierw złożyć odwołanie, a dokumenty przesłać później.",
		"flow.packet.photo.title":           "Zdjęcie frontu domu",
		"flow.packet.photo.text":            "Kolorowe, zrobione w ciągu ostatnich 12 miesięcy, z datą wykonania wpisaną pod spodem. Umieszcza się je w pisemnym stanowisku.",
		"flow.packet.statement.title":       "Krótkie pisemne stanowisko",
		"flow.packet.statement.text":        "<en>Board of Review</en> nazywa je brief (pisemne stanowisko) i go wymaga, razem ze zdjęciem. Nie ma na to formularza ani wymaganej długości.",
		"flow.packet.statement.link":        "Co w nim umieścić, ze wzorem",
		"flow.packet.purchase.title":        "Dokumenty sprzedaży",
		"flow.packet.purchase.text":         "Według rejestrów hrabstwa dom sprzedano {date}. Zgodnie z Rule 18 <en>Board of Review</en> podatnik „ujawnia cenę zakupu nieruchomości” oraz „datę zakupu, jeśli nastąpił w ciągu trzech lat od daty stanu (lien date)”, a także „składa w <en>Board of Review</en> wszystkie właściwe i istotne dokumenty sprzedaży”. Datą stanu jest {lien}.",
		"flow.packet.purchase.link":         "Regulamin <en>Board of Review</en>",
		"flow.packet.next":                  "Dalej: jak złożyć odwołanie",
		"flow.packet.also":                  "Niezależnie od odwołania",
		"flow.packet.nothing":               "To sprawdzenie nie wykazało niczego do poprawienia.",
		"flow.packet.decide":                "W razie decyzji o odwołaniu",
		"flow.packet.file_link":             "Jak złożyć odwołanie",
		"flow.packet.file_link_email":       "Jak złożyć odwołanie i powiadomienia e-mail",
		"flow.packet.file_text":             "Do złożenia odwołania nie trzeba listy innych domów. Analitycy <en>Board of Review</en> sami dobierają domy do każdego odwołania.",
		"flow.packet.file_text_unsupported": "Do <en>Board of Review</en> (Komisja Odwoławcza) można się odwołać w sprawie domu, którego jest się właścicielem. Nie trzeba listy innych domów: analitycy <en>Board of Review</en> sami dobierają domy do każdego odwołania.",

		// The evidence report. {closest}: flow.closest; {lower}: flow.closest_lower.*.
		"flow.report.title":       "Raport z dowodami",
		"flow.report.text":        "PDF (w języku angielskim) zestawiający Państwa dom z {closest} ({lower}), wraz z krokami składania odwołania do <en>Board of Review</en>.",
		"flow.report.answers":     "Uwzględnia udzielone nam odpowiedzi.",
		"flow.report.link":        "Pobierz raport (PDF w języku angielskim)",
		"flow.closest#one":        "najbardziej podobnym domem",
		"flow.closest#few":        "{n} najbardziej podobnymi domami",
		"flow.closest#many":       "{n} najbardziej podobnymi domami",
		"flow.closest_lower.none": "żaden z nich nie jest oszacowany niżej na stopę² niż Państwa dom",
		"flow.closest_lower.all":  "wszystkie ({n}) oszacowane niżej na stopę² niż Państwa dom",
		"flow.closest_lower.some": "{n} z {total} oszacowanych niżej na stopę² niż Państwa dom",

		// File it.
		"flow.file.title":              "Złożenie odwołania do <en>Board of Review</en>",
		"flow.file.portal":             "Portal odwołań <en>Board of Review</en>",
		"flow.file.portal_open":        "Otwórz portal <en>Board of Review</en>",
		"flow.file.portal_preregister": "Zarejestruj się wstępnie na portalu <en>Board of Review</en>",
		"flow.file.next":               "Co się dzieje po złożeniu odwołania",
		"flow.file.window_unknown":     "Terminy dla gminy można sprawdzić na stronie <en>Board of Review</en>.",
		"flow.file.lead_open":          "Na portalu <en>Board of Review</en>",
		"flow.file.lead_opens":         "Po otwarciu, na portalu <en>Board of Review</en>",
		"flow.file.lead_opens_again":   "Po ponownym otwarciu, na portalu <en>Board of Review</en>",
		// {evidence} is flow.file.evidence_by or flow.file.evidence_deadline.
		"flow.file.evidence_by":       "do {date}",
		"flow.file.evidence_deadline": "w terminie na przesłanie dowodów wyznaczonym dla gminy",
		"flow.file.due_open":          "Dowody należy przesłać {evidence}. Można złożyć odwołanie teraz, a pisemne stanowisko i zdjęcie przesłać później.",
		"flow.file.due":               "Dowody należy przesłać {evidence}.",
		"flow.file.due_closed":        "Jeśli odwołanie zostało złożone przed zamknięciem, dowody należy przesłać {evidence}.",
		"flow.file.wait_closed":       "<en>Board of Review</en> otwiera każdą gminę raz w sesji i nie ustala terminów z wyprzedzeniem.",
		"flow.file.wait_not_posted":   "<en>Board of Review</en> przyjmuje odwołania z każdej gminy przez co najmniej 30 dni, gdy <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) oszacuje już wszystkie nieruchomości w tej gminie. Wtedy składa się odwołanie. Wstępna rejestracja nie jest obowiązkowa: można ją zrobić już teraz na portalu <en>Board of Review</en>, podając gminę, imię i nazwisko, adres i PIN.",
		// {assessor} is window.assessor.open.
		"flow.file.assessor":       "{assessor} <en>Assessor</en> przyjmuje odwołania na własnej stronie. Opisane tu kroki dotyczą <en>Board of Review</en>.",
		"flow.file.assessor_link":  "Odwołania online do Assessora",
		"flow.file.copy":           "Kopiuj",
		"flow.file.copied":         "Skopiowano",
		"flow.file.downloaded":     "Pobrano",
		"flow.file.download_again": "Pobierz ponownie",
		"flow.file.show_pins#one":  "Pokaż {n} PIN",
		"flow.file.show_pins#few":  "Pokaż {n} numery PIN",
		"flow.file.show_pins#many": "Pokaż {n} numerów PIN",
		"flow.file.comparables":    "Analitycy <en>Board of Review</en> sami dobierają domy do każdego odwołania.",
		// Followed by the PINs to copy.
		"flow.file.comparables_report": "Analitycy <en>Board of Review</en> i tak sami dobierają domy. Jeśli chcą Państwo wpisać porównywalne domy, oto domy z raportu z dowodami ({lower}):",
		// The Board's portal, step by step. Each step is the words, then the
		// value to choose or type in bold (the portal's own English), then a note.
		"flow.file.step.choose":            "Wybrać",
		"flow.file.step.choose_value":      "Submit an Appeal",
		"flow.file.step.choose_after":      "Następnie zalogować się, założyć konto albo kontynuować jako gość. Goście otrzymują decyzję tylko pocztą.",
		"flow.file.step.type":              "Rodzaj odwołania („<en>Type of appeal</en>”):",
		"flow.file.step.type_value":        "Property Over-Assessed",
		"flow.file.step.type_after":        "Tak <en>Board of Review</en> nazywa odwołanie od wartości szacunkowej.",
		"flow.file.step.pin":               "PIN:",
		"flow.file.step.attorney":          "„<en>Are you a Board of Review attorney?</en>” (czy jest się prawnikiem występującym przed <en>Board of Review</en>):",
		"flow.file.step.attorney_value":    "No",
		"flow.file.step.appellant":         "„<en>Appellant type</en>” (rodzaj wnoszącego odwołanie):",
		"flow.file.step.appellant_value":   "Owner",
		"flow.file.step.appellant_after":   "Portal pyta też o rok zakupu domu i o to, czy ma się odbyć rozprawa (hearing). Rozprawa nie jest obowiązkowa i odbywa się telefonicznie, a według <en>Board of Review</en> rezygnacja z niej nie działa na niekorzyść wnoszącego odwołanie.",
		"flow.file.step.comparables":       "„Comparable properties” (porównywalne nieruchomości):",
		"flow.file.step.comparables_value": "Optional",
		"flow.file.step.submit":            "Sprawdzić dane, wpisać inicjały, zaznaczyć pole potwierdzenia i wysłać.",
		"flow.file.step.submit_after":      "Zapisać numer skargi (complaint number).",
		// The upload step.
		"flow.file.upload_full":         "Przesłać dowody {evidence}: krótkie pisemne stanowisko (<en>Board of Review</en> nazywa je brief) z kolorowym zdjęciem frontu domu z ostatnich 12 miesięcy. <en>Board of Review</en> nie przyjmuje dowodów po terminie.",
		"flow.file.upload_full_report":  "Przesłać dowody {evidence}: krótkie pisemne stanowisko (<en>Board of Review</en> nazywa je brief) z kolorowym zdjęciem frontu domu z ostatnich 12 miesięcy oraz, jeśli chce się go wykorzystać, raport z dowodami. <en>Board of Review</en> nie przyjmuje dowodów po terminie.",
		"flow.file.upload_short":        "Przesłać pisemne stanowisko ze zdjęciem {evidence}. <en>Board of Review</en> nie przyjmuje dowodów po terminie.",
		"flow.file.upload_short_report": "Przesłać pisemne stanowisko ze zdjęciem {evidence} oraz, jeśli chce się go wykorzystać, raport z dowodami. <en>Board of Review</en> nie przyjmuje dowodów po terminie.",
		"flow.file.step.upload_link":    "Co umieścić w pisemnym stanowisku, ze wzorem",
		"flow.file.step.upload_posts":   "<en>Board of Review</en> publikuje termin na przesłanie dowodów dla każdej gminy razem z terminami składania odwołań.",
		"flow.file.step.upload_email":   "Nasz e-mail z terminami gminy również go podaje.",
		"flow.file.step.dates_link":     "Terminy <en>Board of Review</en> według gmin",
		// For a condo (bor.CondoPhoto; a test keeps them equal).
		"flow.bor.condo_photo": "W przypadku mieszkania (condo) regulamin <en>Board of Review</en> nie określa, czy chodzi o front budynku, czy lokalu. Pracownicy <en>Board of Review</en> pomagają w każdej części odwołania: (312) 603-5542.",

		// After you file. {weeks}: "8–16".
		"flow.after.upload.title":   "Przesłanie dowodów",
		"flow.after.upload.text":    "Jeśli pisemne stanowisko i zdjęcie nie zostały jeszcze przesłane, należy to zrobić do {date}. <en>Board of Review</en> nie przyjmuje dowodów po terminie.",
		"flow.after.exempt.title":   "Brakująca ulga",
		"flow.after.exempt.text":    "Niezależnie od odwołania brakującą ulgę dla właściciela-mieszkańca załatwia się wnioskiem <en>Certificate of Error</en> (korekta błędu) u Assessora.",
		"flow.after.decides":        "<en>Board of Review</en> (Komisja Odwoławcza) wydaje decyzję {weeks} tygodni po zamknięciu gminy.",
		"flow.after.decides_on":     "<en>Board of Review</en> (Komisja Odwoławcza) wydaje decyzję {weeks} tygodni po zamknięciu gminy {township}, które następuje {date}.",
		"flow.after.decision.title": "Decyzja",
		"flow.after.decision.mail":  "<en>Board of Review</en> wysyła decyzję pocztą, a jeśli odwołanie złożono z konta, także e-mailem.",
		"flow.after.decision.link":  "Sprawdź status",
		"flow.after.bill.title":     "Rachunek podatkowy",
		"flow.after.rereview.title": "Ponowne rozpatrzenie lub komisja stanowa",
		"flow.after.rereview.ptab":  "Można też odwołać się do stanowej <en>Property Tax Appeal Board</en> (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB) w ciągu {days} dni od pisemnej decyzji <en>Board of Review</en>.",
		"flow.after.rereview.link":  "Terminy ponownego rozpatrzenia według gmin opublikowane przez <en>Board of Review</en> (PDF)",
		// bor.TaxBill and bor.ReReview ({days}: bor.ReReviewDays); a test keeps them equal.
		"flow.bor.tax_bill": "Jeśli <en>Board of Review</en> obniży wartość szacunkową, zmiana pojawi się na rachunku podatkowym za następny rok.",
		"flow.bor.rereview": "W razie niezgody z decyzją można poprosić <en>Board of Review</en> o ponowne rozpatrzenie (re-review) w ciągu {days} dni od daty wydrukowanej na piśmie z decyzją. Rule 26 (zasada 26 regulaminu <en>Board of Review</en>) nie określa, czy chodzi o dni kalendarzowe, czy robocze. Wniosek składa się na piśmie (online, faksem lub osobiście), podając numer skargi i PIN oraz jedną z podstaw wymienionych w tej zasadzie. Nowe argumenty nie są dopuszczalne.",
	})
}
