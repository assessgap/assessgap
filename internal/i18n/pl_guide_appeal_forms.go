package i18n

// The appeal-forms guide's body (/guides/appeal-forms). Form names, the
// portal's button and field names and the Board's rule numbers are official
// names: keep them in English. <ext> wraps an official link (it opens in a
// new tab); <link> and <link2> wrap links on this site.
func init() {
	add(Pl, Catalog{
		// Section headings.
		"guide.appeal_forms.complaint_form.title": "<en>Complaint Form</en> (formularz odwołania) <en>Board of Review</en>",
		"guide.appeal_forms.online.title":         "Składanie odwołania online",
		"guide.appeal_forms.paper.title":          "Składanie odwołania na papierze",
		"guide.appeal_forms.evidence.title":       "Co dołącza się do formularza",
		"guide.appeal_forms.three_forms.title":    "Odwołania do Assessora, <en>Board of Review</en> i PTAB",

		"guide.appeal_forms.complaint_form.p1":  "Formularz <en>Board of Review</en> (Komisja Odwoławcza) to <en>Complaint Form</en> (formularz odwołania). Wersja na 2026 r. nosi tytuł „2026 Real Estate Assessed Valuation Complaint”. Według <en>Board of Review</en> odwołania należy składać na tym formularzu, a złożenie jest bezpłatne.",
		"guide.appeal_forms.complaint_form.p2":  "Papierowy formularz można wysłać pocztą lub dostarczyć osobiście albo zamiast tego złożyć odwołanie online na portalu <en>Board of Review</en>. Według <en>Board of Review</en> numer skargi (complaint) jest dowodem złożenia odwołania.",
		"guide.appeal_forms.complaint_form.li1": "Dla każdej nieruchomości składa się jedną skargę (Rule 9, zasada 9 regulaminu <en>Board of Review</en>).",
		"guide.appeal_forms.complaint_form.li2": "Skargę podpisuje właściciel lub jego prawnik, a podpis potwierdza, że fakty są prawdziwe (Rule 16).",
		"guide.appeal_forms.complaint_form.li3": "Właściciel może reprezentować się sam, jeśli dom jest zapisany na jego nazwisko. Wszyscy inni potrzebują prawnika przed <en>Board of Review</en> (Rule 1).",
		// A fold's summary; it opens the list of the Board's forms.
		"guide.appeal_forms.complaint_form.fold":       "Wszystko na stronie formularzy <en>Board of Review</en>",
		"guide.appeal_forms.complaint_form.forms_page": "Strona <ext>Forms (formularze)</ext>  <en>Board of Review</en> wymienia:",
		// The forms the Board's forms page lists, by their official names.
		"guide.appeal_forms.complaint_form.form1":     "<en>Complaint Form</en> (formularz odwołania)",
		"guide.appeal_forms.complaint_form.form2":     "<en>Attorney Authorization Form</en> (upoważnienie dla prawnika; sesje 2026 i 2027)",
		"guide.appeal_forms.complaint_form.form3":     "<en>Substitution of Representation Form</en> (zmiana pełnomocnika)",
		"guide.appeal_forms.complaint_form.form4":     "General Affidavit (oświadczenie ogólne)",
		"guide.appeal_forms.complaint_form.form5":     "Vacancy / Occupancy Affidavit (oświadczenie o pustostanie / zamieszkaniu)",
		"guide.appeal_forms.complaint_form.form6":     "<en>Short Form Affidavit</en> (skrócone oświadczenie)",
		"guide.appeal_forms.complaint_form.form7":     "Surviving Spouse Abatement (ulga dla owdowiałego małżonka)",
		"guide.appeal_forms.complaint_form.form8":     "<en>Board of Review Reason Codes</en> (kody uzasadnień)",
		"guide.appeal_forms.complaint_form.no_sample": "Nie ma tam wzoru briefu ani pisma. Co napisać, wyjaśnia poradnik <link>pisemne stanowisko</link>.",

		"guide.appeal_forms.online.p1": "Odwołanie można złożyć w <ext>portalu odwołań <en>Board of Review</en></ext> . Gmina (township) musi w tym czasie przyjmować odwołania. Jej terminy są na stronie <link>terminy odwołań według gmin</link>.",
		// Numbered steps on the Board's portal.
		"guide.appeal_forms.online.step1": "Znaleźć 14-cyfrowy PIN. Jest na rachunku podatkowym.",
		"guide.appeal_forms.online.step2": "Na portalu utworzyć konto, zalogować się lub kontynuować jako gość. Gość otrzymuje decyzję tylko pocztą. Posiadacz konta otrzymuje ją e-mailem i pocztą.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.appeal_forms.online.step3": "Wybrać „<en>Submit an Appeal</en>”, a następnie typ odwołania „{appeal_type}”. Wpisać PIN. Na pytanie, czy jest się prawnikiem <en>Board of Review</en>, odpowiedź według <en>Board of Review</en> to zwykle „No”.",
		"guide.appeal_forms.online.step4": "Wpisać dane kontaktowe, typ wnoszącego odwołanie („<en>Appellant type</en>”), wybór dotyczący rozprawy i rok zakupu. Dodanie porównywalnych domów nie jest obowiązkowe.",
		"guide.appeal_forms.online.step5": "Sprawdzić dane, wpisać inicjały, zaznaczyć pole potwierdzenia i wysłać. Następnie przesłać dowody.",
		// A small heading over a checklist.
		"guide.appeal_forms.online.ready":  "Co przygotować",
		"guide.appeal_forms.online.ready1": "14-cyfrowy PIN oraz ewentualne inne numery PIN do dodania",
		"guide.appeal_forms.online.ready2": "Rok zakupu domu (można wybrać „Older”)",
		"guide.appeal_forms.online.ready3": "Numer telefonu i adres e-mail",
		"guide.appeal_forms.online.ready4": "Typ wnoszącego odwołanie: właściciel, beneficjent, wykonawca testamentu itd.",
		"guide.appeal_forms.online.ready5": "Czy ma się odbyć rozprawa (hearing). Wyboru dokonuje się przy składaniu odwołania. Rozprawy dla osób składających odwołanie samodzielnie odbywają się telefonicznie, a rezygnacja z rozprawy nie ma negatywnych skutków.",

		"guide.appeal_forms.paper.p1": "Można też dostarczyć osobiście lub wysłać pocztą oryginał formularza <ext><en>Complaint Form</en></ext> . <en>Board of Review</en> nie przyjmuje skarg faksem (Rule 5).",
		// A fold's summary.
		"guide.appeal_forms.paper.fold": "Skąd wziąć formularz i dokąd go wysłać",
		"guide.appeal_forms.paper.li1":  "Formularz można pobrać, odebrać w dowolnym biurze <en>Board of Review</en> lub zadzwonić pod numer (312) 603-5542, aby otrzymać go pocztą.",
		"guide.appeal_forms.paper.li2":  "Osobiście: Room 601, 118 N. Clark St., Chicago.",
		"guide.appeal_forms.paper.li3":  "Pocztą: za datę złożenia uznaje się datę stempla USPS (Rule 8).",
		"guide.appeal_forms.paper.li4":  "Odwołania przyjmowane są też na seminariach informacyjnych <en>Board of Review</en>.",
		"guide.appeal_forms.paper.li5":  "Po zakończeniu okresu składania odwołań w danej gminie żadna skarga nie jest przyjmowana (Rule 7).",

		"guide.appeal_forms.evidence.p1":  "Formularz rozpoczyna odwołanie. Dowody przesyła się po jego złożeniu, do terminu na przesłanie dowodów, który <en>Board of Review</en> publikuje razem z terminami gminy, około 10 dni po zakończeniu przyjmowania odwołań. <en>Board of Review</en> nie przyjmuje dowodów po terminie, a rozprawa nie przedłuża tego terminu.",
		"guide.appeal_forms.evidence.li1": "Brief (pisemne stanowisko). Rule 14(A) (zasada 14(A) regulaminu <en>Board of Review</en>) go wymaga, razem z kolorowym zdjęciem frontu domu zrobionym w ciągu ostatnich 12 miesięcy. Więcej w poradniku <link>pisemne stanowisko</link>.",
		"guide.appeal_forms.evidence.li2": "Porównywalne domy nie są obowiązkowe. Analitycy <en>Board of Review</en> dobierają własne.",
		"guide.appeal_forms.evidence.li3": "Jeśli dom kupiono w ciągu 3 lat od daty stanu na 1 stycznia (lien date), Rule 18 wymaga ujawnienia zakupu wraz z dokumentami sprzedaży.",
		// <link>: the check on this page; <link2>: the evidence guide.
		"guide.appeal_forms.evidence.p2": "Nasze <link>sprawdzenie</link> porównuje wartość szacunkową (assessed value) budynku na stopę kwadratową z podobnymi domami i może przygotować bezpłatny raport z dowodami (w języku angielskim): plik PDF, który zestawia dom z najbardziej podobnymi domami, oszacowanymi zarówno niżej, jak i wyżej. Więcej o zbieraniu dowodów: <link2>dowody do odwołania</link2>.",

		"guide.appeal_forms.three_forms.li1": "Najpierw przypada okres składania odwołań do Assessora. <en>Assessor</en> ma własną procedurę, dostępną tylko w okresie wyznaczonym dla danej gminy. Więcej w poradniku <link><en>Board of Review</en> a <en>Assessor</en></link>.",
		"guide.appeal_forms.three_forms.li2": "Następnie, gdy <en>Board of Review</en> zacznie przyjmować odwołania z danej gminy, składa się <en>Complaint Form</en>. Można go złożyć, nawet jeśli <en>Assessor</en> już obniżył wartość szacunkową, a <en>Board of Review</en> nie jest związana decyzją Assessora.",
		// {days}: PTAB's deadline in days (30).
		"guide.appeal_forms.three_forms.li3": "<en>Property Tax Appeal Board</en> (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB) to organ stanowy. Można się do niej odwołać w ciągu {days} dni od pisemnej decyzji <en>Board of Review</en>. Więcej w poradniku <link>po złożeniu odwołania</link>.",
		// A fold's summary; it opens a table of the three filings.
		"guide.appeal_forms.three_forms.fold": "Trzy procedury obok siebie",
		// The table's column heads.
		"guide.appeal_forms.three_forms.th_filing": "Odwołanie",
		"guide.appeal_forms.three_forms.th_when":   "Kiedy",
		"guide.appeal_forms.three_forms.th_how":    "Jak",
		// The table's rows: the filing, when, how.
		"guide.appeal_forms.three_forms.assessor":      "Odwołanie do <en>Cook County Assessor</en>",
		"guide.appeal_forms.three_forms.assessor_when": "W okresie wyznaczonym przez Assessora dla danej gminy",
		"guide.appeal_forms.three_forms.assessor_how":  "Własna procedura Assessora",
		"guide.appeal_forms.three_forms.board":         "<en>Complaint Form</en> <en>Board of Review</en>",
		"guide.appeal_forms.three_forms.board_when":    "Gdy <en>Board of Review</en> przyjmuje odwołania z danej gminy",
		"guide.appeal_forms.three_forms.board_how":     "Online, pocztą lub osobiście",
		"guide.appeal_forms.three_forms.ptab":          "Odwołanie do PTAB",
		// {days}: PTAB's deadline in days (30).
		"guide.appeal_forms.three_forms.ptab_when": "W ciągu {days} dni od pisemnej decyzji <en>Board of Review</en>",
		"guide.appeal_forms.three_forms.ptab_how":  "Pocztą lub przez portal eFiling PTAB, nie faksem ani e-mailem",
		// {weeks}: a range of weeks ("8–16"). <ext>: the Board's decision
		// search; <ext2>: PTAB's filing page.
		"guide.appeal_forms.three_forms.decisions": "Według <en>Board of Review</en> decyzje zapadają {weeks} tygodni po zakończeniu przyjmowania odwołań w gminie. Decyzję można sprawdzić w <ext>Decision Search (wyszukiwarka decyzji)</ext> . Zasady samej PTAB są na jej <ext2>stronie o składaniu odwołań</ext2> .",
	})
}
