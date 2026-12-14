package i18n

func init() {
	add(Pl, Catalog{
		// Lower case after a city: "Barrington, hrabstwo Lake".
		"search.in_county":   "{city}, {county}",
		"search.county.cook": "hrabstwo Cook",
		"search.county.lake": "hrabstwo Lake",

		"home.title_counties":                "Bezpłatne sprawdzenie przed odwołaniem od wartości szacunkowej – hrabstwa Cook i Lake",
		"home.desc_counties":                 "Czy wartość szacunkowa domu w hrabstwie Cook lub Lake jest wyższa niż u sąsiadów? Można porównać wartość szacunkową (assessed value) domu z podobnymi domami w okolicy. Bezpłatnie, na podstawie publicznych danych hrabstwa.",
		"home.township.body_counties":        "Kiedy każda z 38 gmin (townships) hrabstwa Cook zaczyna przyjmować odwołania do <en>Board of Review</en> – gdy tylko <en>Board of Review</en> opublikuje terminy.",
		"search.hint.home_counties":          "Domy jednorodzinne w hrabstwach Cook i Lake oraz domy szeregowe w hrabstwie Cook. <strong>Mieszkań (condo) i budynków z 2–6 mieszkaniami (2–6 flat) jeszcze nie obsługujemy.</strong> Można też wpisać PIN z rachunku podatkowego.",
		"search.page.desc_counties":          "Znajdź swój dom w hrabstwie Cook lub Lake.",
		"search.miss.short_counties":         "Należy wpisać co najmniej 3 znaki: początek adresu albo PIN z rachunku podatkowego.",
		"search.miss.address_counties":       "Żaden adres w hrabstwach Cook i Lake nie zaczyna się od „{q}”. Prosimy sprawdzić pisownię ulicy albo wpisać tylko numer domu i początek nazwy ulicy, np. „1234 W Ma”.",
		"search.miss.no_number_counties":     "Żaden adres w hrabstwach Cook i Lake nie zaczyna się od „{q}”. Należy zacząć od numeru domu, np. „1234 W Main”.",
		"search.near_counties":               "Żaden adres w hrabstwach Cook i Lake nie zaczyna się od „{q}”. Czy chodzi o jeden z tych adresów?",
		"search.miss.digits_counties#one":    "Żaden adres w hrabstwach Cook i Lake nie zaczyna się od „{q}” i nie jest to PIN: PIN ma 14 cyfr w hrabstwie Cook i 10 w hrabstwie Lake, a tu jest {n} cyfra.",
		"search.miss.digits_counties#few":    "Żaden adres w hrabstwach Cook i Lake nie zaczyna się od „{q}” i nie jest to PIN: PIN ma 14 cyfr w hrabstwie Cook i 10 w hrabstwie Lake, a tu są {n} cyfry.",
		"search.miss.digits_counties#many":   "Żaden adres w hrabstwach Cook i Lake nie zaczyna się od „{q}” i nie jest to PIN: PIN ma 14 cyfr w hrabstwie Cook i 10 w hrabstwie Lake, a tu jest {n} cyfr.",
		"search.short_pin.not_cook_counties": "Żaden dom w hrabstwie Lake nie ma tego numeru PIN, a PIN w hrabstwie Cook ma 14 cyfr. Prosimy porównać go z rachunkiem podatkowym.",
		"frame.footer.disclaimer_counties":   "AssessGap to bezpłatne, niezależne narzędzie firmy AssessGap LLC. Nie jesteśmy powiązani z <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook), hrabstwem Lake, <en>Board of Review</en> (Komisja Odwoławcza) żadnego z tych hrabstw ani żadnym urzędem. Nie jesteśmy kancelarią prawną, nie udzielamy porad prawnych, a nic na tej stronie nie jest wyceną.",
		"frame.share.title_counties":         "AssessGap: bezpłatne sprawdzenie przed odwołaniem od wartości szacunkowej w hrabstwach Cook i Lake",
		"frame.share.desc_counties":          "Bezpłatne narzędzie o otwartym kodzie, które porównuje wartość szacunkową (assessed value) domu w hrabstwie Cook lub Lake z podobnymi domami w okolicy na podstawie publicznych danych hrabstwa.",
	})
}
