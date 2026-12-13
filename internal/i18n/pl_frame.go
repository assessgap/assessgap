package i18n

// The frame: the header, the phone menu, the footer, the shared components'
// own words, the link previews, the 404s and the error pages.
func init() {
	add(Pl, Catalog{
		// The language strip's landmark and the footer's label over the same list.
		"frame.languages":  "Język",
		"frame.also_in":    "Ta strona jest dostępna także po polsku",
		"frame.translated": "Tę stronę przetłumaczono z angielskiego przy użyciu sztucznej inteligencji (AI), a tłumaczenie sprawdził drugi, niezależny system AI. Punktem odniesienia jest strona po angielsku: <link>przeczytaj tę stronę po angielsku</link>.",

		// The header's links (the desktop bar and the phone menu).
		"frame.nav.main":      "Menu główne",
		"frame.nav.check":     "Sprawdź swój dom",
		"frame.nav.townships": "Terminy odwołań według gmin",
		// The same link on a narrow screen: one short word.
		"frame.nav.townships_short": "Gminy",
		"frame.nav.how":             "Jak to działa",
		// Lake County's header links.
		"frame.nav.lake_check":     "Sprawdź dom",
		"frame.nav.lake_townships": "Gminy",
		// The phone menu's button.
		"frame.menu": "Menu",

		// The footer's two link lists, headed "Site" and "About".
		"frame.footer.site":        "Strona",
		"frame.footer.deadlines":   "Wszystkie terminy odwołań",
		"frame.footer.guides":      "Poradniki o odwołaniach",
		"frame.footer.methodology": "Metodologia",
		"frame.footer.data":        "Dane o wynikach odwołań",
		"frame.footer.about_head":  "O nas",
		"frame.footer.about":       "O nas",
		"frame.footer.terms":       "Warunki korzystania",
		"frame.footer.privacy":     "Prywatność",
		// The link to the source code on GitHub.
		"frame.footer.source": "Bezpłatny i otwarty kod źródłowy",
		// "AssessGap LLC" is the company's legal name: keep it.
		"frame.footer.disclaimer": "AssessGap to bezpłatne, niezależne narzędzie firmy AssessGap LLC. Nie jesteśmy powiązani z <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook), <en>Board of Review</en> (Komisja Odwoławcza) ani żadnym urzędem. Nie jesteśmy kancelarią prawną, nie udzielamy porad prawnych, a nic na tej stronie nie jest wyceną.",
		// Read by screen readers after every link to another site.
		"frame.new_tab":    "(otwiera się w nowej karcie)",
		"frame.in_english": "w języku angielskim",
		// The breadcrumbs' landmark, and the two crumbs many pages share.
		"frame.breadcrumb":      "Ścieżka nawigacji",
		"frame.crumb.home":      "Strona główna",
		"frame.crumb.townships": "Gminy",
		// A long page's list of its sections.
		"frame.on_this_page": "Na tej stronie",
		// The first link on every page, for keyboard users.
		"frame.skip": "Przejdź do treści",
		// A Back link in the guided check.
		// The guided check's step bar.
		// The side column beside a long page (its landmark's name).
		"frame.side.more": "Więcej",

		// A link preview for a page that has none of its own.
		"frame.share.title":      "AssessGap: bezpłatne sprawdzenie przed odwołaniem od wartości szacunkowej w hrabstwie Cook",
		"frame.share.desc":       "Bezpłatne narzędzie o otwartym kodzie, które porównuje wartość szacunkową (assessed value) domu w hrabstwie Cook z podobnymi domami w okolicy na podstawie publicznych danych hrabstwa.",
		"frame.share.image_alt":  "AssessGap: bezpłatne narzędzie o otwartym kodzie do sprawdzenia przed odwołaniem od wartości szacunkowej w hrabstwie Cook",
		"frame.share.lake_title": "AssessGap: bezpłatne sprawdzenie przed odwołaniem od wartości szacunkowej w hrabstwie Lake",
		"frame.share.lake_desc":  "Bezpłatne narzędzie o otwartym kodzie, które porównuje wartość szacunkową (assessed value) domu w hrabstwie Lake (Illinois) z podobnymi domami w okolicy na podstawie publicznych danych hrabstwa.",

		// The email signup form's errors.

		// The 404 page: its tab title, heading and line.
		"notfound.title": "Nie znaleziono",
		"notfound.h1":    "Nie znaleźliśmy tej strony ani tego numeru PIN",
		"notfound.lead":  "Można wyszukać dom według adresu lub numeru PIN albo przejść do jednej ze stron poniżej.",
		// The links under a 404 or the error page.
		"notfound.links.home": "Strona główna",
		// The 404 for a township name that doesn't exist.
		"notfound.township.title": "Nie znaleziono gminy",
		"notfound.township.crumb": "Nie znaleziono",
		"notfound.township.h1":    "Nie znaleźliśmy tej gminy",
		"notfound.township.lead":  "Hrabstwo Cook ma 38 gmin (townships). Można wybrać gminę poniżej albo zobaczyć <link>terminy odwołań według gmin</link>.",

		// The error page (500). {email} is the support address.
		"error.title": "Coś poszło nie tak",
		"error.h1":    "Wystąpił błąd po naszej stronie",
		"error.lead":  "Prosimy spróbować ponownie za minutę. Jeśli błąd się powtarza, prosimy napisać na adres <link>{email}</link>.",
		// The page shown instead of the evidence report PDF for a home that
		// has none. {home} is its address.
		"error.no_report.title": "Raport z dowodami · {home}",
		"error.no_report.body":  "Raport z dowodami (w języku angielskim) porównuje dom z podobnymi domami w okolicy, więc dla tego domu go nie ma. Mimo to można złożyć odwołanie: analitycy <en>Board of Review</en> (Komisja Odwoławcza) sami dobierają podobne domy do każdego odwołania.",
		"error.no_report.back":  "Zobacz, co można zrobić w sprawie tego domu",
		// The link back for a tax-exempt property, which has no steps.
		"error.no_report.back_exempt": "Wróć do tej nieruchomości",
		"frame.past_results":          "Wcześniejsze wyniki osób, które zdecydowały się złożyć odwołanie; nie jest to prognoza dla żadnego konkretnego domu.",
	})
}
