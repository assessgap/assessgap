package i18n

// How it works, About, Terms and Privacy.
func init() {
	add(Pl, Catalog{
		// How it works.
		"pages.how.title":         "Jak to działa",
		"pages.how.desc":          "Jak AssessGap krok po kroku porównuje wartość szacunkową domu w hrabstwie Cook z podobnymi domami w okolicy na podstawie publicznych danych hrabstwa.",
		"pages.how.lead":          "W hrabstwie Cook podatek od nieruchomości zależy od wartości szacunkowej (assessed value) domu. Ustala ją <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) za pomocą modelu, który szacuje każdy dom w hrabstwie, a <en>Board of Review</en> (Komisja Odwoławcza) rozpatruje odwołania właścicieli, którzy uważają, że ich wartość szacunkowa jest za wysoka.",
		"pages.how.compare.title": "Co porównujemy",
		// {size}: "±25%"; {age}: pages.how.age; {max_comps}: a count;
		// <link>: to the methodology's rules.
		"pages.how.compare.body": "Jedną z podstaw odwołania, które przyjmuje <en>Board of Review</en>, jest <em>brak jednolitości (lack of uniformity)</em>: podobne domy w okolicy są oszacowane niżej niż Państwa dom. Wyszukujemy domy w tym samym rejonie wyznaczonym przez Assessora, o tej samej klasie nieruchomości (lub tej samej grupie klas), podobnej wielkości (w granicach {size} powierzchni domu) i podobnym wieku (w granicach {age}). Następnie zostawiamy {max_comps} najlepiej dopasowanych. Najbardziej liczy się odległość, potem wielkość, wiek, łazienki, działka, styl i elewacja. <link>Dokładne zasady</link>.",
		// An age range around the home's: "±15 years".
		"pages.how.age#one":        "±{n} rok",
		"pages.how.age#few":        "±{n} lata",
		"pages.how.age#many":       "±{n} lat",
		"pages.how.compare.parts":  "Wartość szacunkowa składa się z dwóch części: budynku i gruntu. Porównujemy budynek, na stopę kwadratową, ponieważ <en>Assessor</en> szacuje grunt osobno, według jednej stawki dla całego rejonu. Porównanie sumy sprawiłoby, że dom na większej działce wyglądałby na oszacowany za wysoko, nawet gdy jego budynek jest oszacowany tak samo jak u sąsiadów. Jeśli budynek jest oszacowany wyraźnie powyżej mediany podobnych domów, to właśnie taki rodzaj dowodów wykorzystuje się w odwołaniu z powodu braku jednolitości.",
		"pages.how.compare.land":   "Grunt sprawdzamy osobno. Jeśli stawka za grunt na stopę kwadratową różni się od stawki podobnych domów, raport to wskazuje, aby można było to wyjaśnić z Assessorem.",
		"pages.how.compare.ptab":   "Dla każdego podobnego domu podajemy dane, które <en>Property Tax Appeal Board</en> (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB) bierze pod uwagę przy porównywaniu domów: odległość, projekt, konstrukcję, powierzchnię mieszkalną, wiek, łazienki, piwnicę, klimatyzację centralną, kominki i garaż, a także różnice względem ocenianego domu.",
		"pages.how.describe.title": "Jak opisujemy porównanie",
		// {min}: the fewest similar homes for the evidence report.
		"pages.how.describe.body": "Nie oceniamy, czy składać odwołanie. Raport pokazuje, jak budynek wypada na tle mediany podobnych domów, ile z nich jest oszacowanych niżej i jak przebiegały odwołania domów zajmujących podobne miejsce wśród podobnych domów (blisko góry, pośrodku, blisko dołu). Bezpłatny raport z dowodami (PDF, w języku angielskim) udostępniamy dla każdego domu, który ma co najmniej {min} podobnych domów. Wymienia najbardziej podobne z nich, zarówno oszacowane niżej, jak i wyżej.",
		"pages.how.tested.title":  "Jak to przetestowaliśmy",
		// The backtest.
		"pages.how.tested.body": "Sposób wybierania i porównywania podobnych domów ustaliliśmy na podstawie {tuning_appeals} odwołań do <en>Board of Review</en> z lat {tuning_years}, a następnie jeden raz sprawdziliśmy wynik na {holdout_appeals} odwołaniach z roku {holdout_year}, których nie użyto przy tym wyborze. Spośród właścicieli, którzy w roku {holdout_year} samodzielnie złożyli odwołanie, a ich budynek był oszacowany co najmniej {in_line} powyżej mediany podobnych domów i wyżej niż co najmniej {strong_share} z nich, obniżenie uzyskało około {above_rate}. Gdy budynek był oszacowany ponad {in_line} poniżej mediany i wyżej niż mniej niż {low_share} z nich, obniżenie uzyskało około {below_rate}. {past}",
		// Two tax years: "2023 and 2024".
		"pages.how.years": "{first} i {second}",
		// Shares of the similar homes, in "higher than at least … of them".
		"pages.how.share.three_quarters": "trzy czwarte",
		"pages.how.share.a_quarter":      "jedna czwarta",
		"pages.how.share.half":           "połowa",
		"pages.how.methodology":          "Metodologia",
		"pages.how.if_not.title":         "Jeśli odwołanie nie przyniesie zmiany",
		"pages.how.if_not.body":          "W każdym roku podatkowym można odwołać się do Assessora, a potem do <en>Board of Review</en>. Jeśli <en>Board of Review</en> nie obniży wartości szacunkowej, można odwołać się do stanowej <en>Property Tax Appeal Board</en>. W następnym roku można też ponownie złożyć odwołanie.",
		"pages.how.dont.title":           "Czego nie robimy",
		"pages.how.dont.value":           "Nie szacujemy, za ile dom mógłby zostać sprzedany.",
		"pages.how.dont.file":            "Niczego nie składamy w imieniu właściciela i nikogo nie reprezentujemy.",
		"pages.how.data.title":           "Skąd pochodzą dane",
		"pages.how.data.body":            "Wszystkie dane pochodzą z publicznego portalu otwartych danych hrabstwa Cook: cechy działek, wartości szacunkowe, transakcje sprzedaży i wyniki odwołań do <en>Board of Review</en>. Aktualizujemy naszą kopię, gdy hrabstwo publikuje nowe dane. Jeśli dane hrabstwa o danym domu są błędne, nasze porównanie też będzie błędne, dlatego prosimy sprawdzić pokazywane dane.",
		"pages.how.faq.title":            "Częste pytania",
		"pages.how.faq.worth.q":          "Czy to narzędzie mówi, ile jest wart mój dom?",
		"pages.how.faq.worth.a":          "Nie. Porównujemy wartości szacunkowe podobnych domów. To porównanie jednolitości, czyli jedna z podstaw odwołania, które przyjmuje <en>Board of Review</en>. Nigdy nie szacujemy, za ile dom mógłby zostać sprzedany.",
		"pages.how.faq.why.q":            "Dlaczego wartość szacunkowa mojego domu mogłaby odbiegać od innych?",
		"pages.how.faq.why.a":            "<en>Assessor</en> szacuje setki tysięcy domów za pomocą modelu. Niektóre domy zostają oszacowane wyżej na stopę kwadratową niż niemal identyczne domy sąsiednie. <en>Board of Review</en> istnieje po to, aby to korygować.",
		"pages.how.faq.official.q":       "Czy to strona Assessora albo <en>Board of Review</en>?",
		"pages.how.faq.official.a":       "Nie. AssessGap jest niezależny. Korzystamy z publicznych otwartych danych hrabstwa, a odwołanie do <en>Board of Review</en> składa się samodzielnie.",
		"pages.how.faq.when.q":           "Kiedy można złożyć odwołanie?",
		// <link>: to the township list.
		"pages.how.faq.when.a": "<en>Board of Review</en> przyjmuje odwołania z każdej gminy (township) przez co najmniej 30 dni, według własnego harmonogramu. Prosimy sprawdzić <link>terminy odwołań według gmin</link> albo zostawić adres e-mail na stronie swojej gminy, a wyślemy jej terminy.",
		"pages.how.check":      "Sprawdź swój dom",
		"pages.how.dates":      "Terminy odwołań według gmin",

		// About.
		"pages.about.title":       "O nas",
		"pages.about.desc":        "Kto prowadzi AssessGap, bezpłatne narzędzie o otwartym kodzie do sprawdzenia przed odwołaniem od wartości szacunkowej w hrabstwie Cook, jak sprawdzić naszą pracę i jak się z nami skontaktować.",
		"pages.about.lead":        "Porównujemy wartość szacunkową (assessed value) domu w hrabstwie Cook z podobnymi domami w okolicy na podstawie publicznych danych hrabstwa i przygotowujemy raport z dowodami (w języku angielskim) do odwołania do <en>Board of Review</en> (Komisja Odwoławcza). Stronę prowadzi AssessGap LLC. Tworzy ją jeden niezależny programista.",
		"pages.about.check.title": "Jak sprawdzić naszą pracę",
		// <link>: the methodology page; <code>: the code on GitHub.
		"pages.about.check.body":    "Na <link>stronie z metodologią</link> opisujemy zasady wybierania podobnych domów i sposób, w jaki sprawdziliśmy je na wcześniejszych odwołaniach. Kod jest <code>otwarty i dostępny na GitHubie</code>.",
		"pages.about.contact.title": "Kontakt",
		// {email}: the support address.
		"pages.about.contact.body": "Prosimy pisać na adres {email}. Jeśli jakaś liczba w raporcie wygląda na błędną, prosimy podać PIN, a sprawdzimy ją w danych hrabstwa.",

		// Terms of use.
		"pages.terms.title": "Warunki korzystania",
		"pages.terms.desc":  "Warunki korzystania z AssessGap: czym strona jest, a czym nie jest, decyzje użytkownika, brak gwarancji, dopuszczalne korzystanie i kontakt.",
		// {date}: when the page last changed.
		"pages.terms.updated":        "Ostatnia aktualizacja: {date}.",
		"pages.terms.lead":           "AssessGap prowadzi AssessGap LLC („my”). Korzystając z AssessGap, akceptują Państwo te warunki.",
		"pages.terms.what.title":     "Czym jest AssessGap",
		"pages.terms.what.body":      "AssessGap to narzędzie informacyjne. Porównuje wartości szacunkowe podobnych domów na podstawie publicznych danych hrabstwa Cook. Nie jest kancelarią prawną, nie udziela porad prawnych, nie reprezentuje nikogo przed żadnym urzędem i nie jest wyceną ani opinią o wartości jakiejkolwiek nieruchomości. AssessGap nie jest powiązany z <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook), <en>Board of Review</en> (Komisja Odwoławcza) ani żadnym urzędem.",
		"pages.terms.yours.title":    "Decyzje użytkownika",
		"pages.terms.yours.body":     "Decyzja o złożeniu odwołania i wszystko, co zostanie złożone, należy do Państwa i jest Państwa odpowiedzialnością. Odwołanie można złożyć samodzielnie i bezpłatnie, bez korzystania z AssessGap. Wyniki zależą od publicznych danych, które mogą zawierać błędy, a wyniki odwołań nigdy nie są pewne.",
		"pages.terms.warranty.title": "Brak gwarancji",
		"pages.terms.warranty.body":  "AssessGap jest udostępniany w stanie, w jakim jest („as is”). W zakresie dozwolonym przez prawo wyłączamy wszelkie gwarancje i nie odpowiadamy za żadne szkody pośrednie ani wynikowe.",
		"pages.terms.use.title":      "Dopuszczalne korzystanie",
		"pages.terms.use.body":       "Nie wolno masowo pobierać danych ze strony, zakłócać jej działania ani używać jej w celach niezgodnych z prawem.",
		"pages.terms.contact.title":  "Kontakt",
		// {email}: the support address.
		"pages.terms.contact.body": "Pytania: {email}.",

		// Privacy.
		"pages.privacy.title": "Prywatność",
		"pages.privacy.desc":  "Co AssessGap zbiera i dlaczego: logi serwera przechowywane przez około 30 dni, e-maile z przypomnieniami, bez zewnętrznej analityki i bez śledzących plików cookie.",
		// {date}: when the page last changed.
		"pages.privacy.updated":       "Ostatnia aktualizacja: {date}.",
		"pages.privacy.collect.title": "Co zbieramy",
		"pages.privacy.collect.logs":  "<strong>Wyszukiwania i odwiedzane strony.</strong> Logi naszego serwera zapisują każde żądanie: adres strony, adres IP, dane wysyłane przez przeglądarkę (np. jej typ i język) oraz stronę, z której nastąpiło przejście. W adresie strony z raportem zastępujemy PIN symbolem zastępczym, ale PIN lub adres domu może się mimo to pojawić w zapisanym adresie, np. wpisany w pole wyszukiwania. Logi służą nam do rozwiązywania problemów, blokowania nadużyć i liczenia ruchu, a usuwamy je po około 30 dniach. Strony zapisu na e-maile, potwierdzenia i wypisania się nie są logowane. Same dane o nieruchomościach to publiczne rejestry hrabstwa.",
		"pages.privacy.collect.email": "<strong>Adres e-mail, jeśli ktoś zapisze się na przypomnienia</strong>, wraz z gminą i rodzajem przypomnienia. Nigdy nie przechowujemy numeru PIN ani adresu domu razem z adresem e-mail.",
		"pages.privacy.collect.sent":  "<strong>E-maile wysłane do nas</strong>, abyśmy mogli na nie odpowiedzieć.",
		"pages.privacy.collect.none":  "Nie używamy narzędzi śledzących do reklam ani zewnętrznej analityki i nie ustawiamy śledzących plików cookie.",
		// The emails we send are in English (for now).
		"pages.privacy.emails.title":  "Wysyłane e-maile",
		"pages.privacy.emails.what":   "E-maile są w języku angielskim. Najpierw jeden e-mail z linkiem do potwierdzenia adresu. Do czasu potwierdzenia nie wysyłamy nic więcej, a jeśli potwierdzenie nie nastąpi w ciągu 30 dni, usuwamy adres. Potem, w przypadku gminy, najwyżej dwa e-maile za każdym razem, gdy <en>Board of Review</en> zaczyna przyjmować z niej odwołania: jeden w dniu otwarcia i jeden na 7 dni przed zamknięciem. W przypadku rodzaju nieruchomości, którego jeszcze nie sprawdzamy, nic nie jest wysyłane automatycznie.",
		"pages.privacy.emails.resend": "Wysyła je dla nas Resend (resend.com), amerykańska usługa e-mailowa. Otrzymuje adres e-mail i treść każdego e-maila: gminę, jej terminy oraz linki do potwierdzenia lub wypisania się. Nigdy nie otrzymuje numeru PIN ani adresu domu. Resend prowadzi własny rejestr wysłanych e-maili, zgodnie z własną polityką prywatności. Nasze e-maile nie zawierają obrazków śledzących, a ich linki prowadzą bezpośrednio do tej strony lub do <en>Board of Review</en>.",
		"pages.privacy.unsub.title":   "Wypisanie się",
		"pages.privacy.unsub.body":    "Każdy e-mail zawiera link do wypisania się. Natychmiast usuwa on adres z naszej listy, dla wszystkich gmin. Przez rok przechowujemy utworzony z niego nieodwracalny kod (nie sam adres), aby nikt nie mógł go ponownie zapisać, także sam właściciel adresu: aby w ciągu tego roku znowu otrzymywać e-maile, należy do nas napisać. Nasze nocne kopie zapasowe są przechowywane przez około miesiąc, więc usunięty adres znika z nich w ciągu około miesiąca.",
		"pages.privacy.use.title":     "Co robimy z tymi danymi",
		"pages.privacy.use.body":      "Adresu e-mail używamy wyłącznie do wysyłania zamówionych e-maili. Nie sprzedajemy go i udostępniamy go tylko firmie Resend, aby mogła je wysłać.",
		"pages.privacy.delete.title":  "Usunięcie danych",
		// {email}: the support address.
		"pages.privacy.delete.body": "Wystarczy napisać na adres {email}, a usuniemy adres e-mail i wszystko, co jest z nim powiązane.",
	})
}
