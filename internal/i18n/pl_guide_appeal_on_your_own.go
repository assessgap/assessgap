package i18n

// The appealing-on-your-own guide's body (/guides/appeal-on-your-own). The
// portal's button and field names in “ ” are official names: keep them in
// English. <ext> wraps an official link (it opens in a new tab); <link> and
// <link2> wrap links on this site. The doubled spaces around some links are
// as the English page has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Pl, Catalog{
		// Section headings.
		"guide.appeal_on_your_own.steps.title":      "Kroki od terminów gminy do decyzji",
		"guide.appeal_on_your_own.who.title":        "Kto może złożyć odwołanie bez prawnika",
		"guide.appeal_on_your_own.other_ways.title": "Odwołanie na papierze i pomoc <en>Board of Review</en>",

		// Numbered steps; a step may have more than one paragraph.
		"guide.appeal_on_your_own.steps.step1":     "Sprawdzić okres składania odwołań w danej gminie (township). <en>Board of Review</en> (Komisja Odwoławcza) przyjmuje odwołania z każdej gminy przez co najmniej 30 dni, po zakończeniu prac Assessora w tej gminie. Terminy nie są ustalane z góry. Nasza strona <link>terminy odwołań według gmin</link> podaje to, co opublikowała <en>Board of Review</en>.",
		"guide.appeal_on_your_own.steps.step1_pre": "Gmina jeszcze nie przyjmuje odwołań? Można zarejestrować się wstępnie w <ext>portalu odwołań <en>Board of Review</en></ext>  albo zadzwonić pod numer (312) 603-5542 i podać gminę, imię i nazwisko, adres oraz PIN. Po zakończeniu okresu w danej gminie trzeba czekać na następny rok szacowania.",
		"guide.appeal_on_your_own.steps.step2":     "Znaleźć 14-cyfrowy PIN. Jest na rachunku podatkowym. Można go też znaleźć po adresie w <ext>wyszukiwarce adresów <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook)</ext>.",
		// “Correct Property Characteristics” is the Assessor's name for the filing.
		"guide.appeal_on_your_own.steps.step3": "Sprawdzić, co <en>Assessor</en> ma w dokumentacji dla tego domu, na przykład powierzchnię mieszkalną. <link>Poradnik o dowodach</link> pokazuje, gdzie szukać. Aby zmienić zarejestrowaną cechę, można przez cały rok złożyć do Assessora wniosek <ext><en>Correct Property Characteristics</en></ext>  (korekta cech nieruchomości), który nie jest odwołaniem.",
		"guide.appeal_on_your_own.steps.step4": "Gdy gmina przyjmuje odwołania, złożyć odwołanie w <ext>portalu <en>Board of Review</en></ext>. Instrukcja <en>Board of Review</en> wymienia następujące ekrany:",
		// The portal's screens, as the Board's how-to lists them.
		"guide.appeal_on_your_own.steps.screen1": "Kliknąć „<en>Submit an Appeal</en>”, a następnie utworzyć konto, zalogować się lub kontynuować jako gość.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.appeal_on_your_own.steps.screen2":    "Wybrać „{appeal_type}” jako typ odwołania i wpisać PIN.",
		"guide.appeal_on_your_own.steps.screen3":    "Odpowiedzieć, czy jest się prawnikiem <en>Board of Review</en> (według instrukcji zwykle „No”).",
		"guide.appeal_on_your_own.steps.screen4":    "Wpisać ewentualne dodatkowe numery PIN, telefon, e-mail i typ wnoszącego odwołanie (właściciel, beneficjent, wykonawca testamentu i inne).",
		"guide.appeal_on_your_own.steps.screen5":    "Zaznaczyć, czy ma się odbyć formalna rozprawa (hearing), i podać rok zakupu domu (lub „Older”).",
		"guide.appeal_on_your_own.steps.screen6":    "Porównywalne domy nie są obowiązkowe. Analitycy <en>Board of Review</en> dobierają własne.",
		"guide.appeal_on_your_own.steps.screen7":    "Sprawdzić dane, wpisać inicjały, zaznaczyć pole potwierdzenia i wysłać.",
		"guide.appeal_on_your_own.steps.step4_keep": "Należy zachować numer skargi (complaint). Według <en>Board of Review</en> jest on dowodem złożenia odwołania. Rozprawy dla osób składających odwołanie samodzielnie odbywają się telefonicznie, a rezygnacja z rozprawy nie ma negatywnych skutków.",
		"guide.appeal_on_your_own.steps.step5":      "Przesłać dowody do terminu na przesłanie dowodów w danej gminie, około 10 dni po zakończeniu przyjmowania odwołań. <en>Board of Review</en> nie przyjmuje dowodów po terminie, a rozprawa nie przedłuża tego terminu.",
		// <link>: the written statement guide; <link2>: the check on this page.
		"guide.appeal_on_your_own.steps.step5_brief": "Zgodnie z Rule 14 (zasada 14 regulaminu <en>Board of Review</en>) każda strona składa brief (pisemne stanowisko), który musi zawierać kolorowe zdjęcie frontu domu zrobione w ciągu ostatnich 12 miesięcy. Poradnik <link>pisemne stanowisko</link> wyjaśnia, co w nim umieścić. Przy wskazywaniu podobnych domów nasz bezpłatny raport z dowodami (plik PDF w języku angielskim) wymienia domy najbardziej podobne do tego domu, oszacowane zarówno niżej, jak i wyżej. Wystarczy zacząć od <link2>Sprawdź swój dom</link2>.",
		// {weeks}: a range of weeks ("8–16"). {tax_bill}: the sentence
		// guide.appeal_on_your_own.tax_bill.
		"guide.appeal_on_your_own.steps.step6": "Poczekać na decyzję. Według <en>Board of Review</en> zapada ona {weeks} tygodni po terminie składania odwołań w danej gminie i przychodzi e-mailem i pocztą, jeśli odwołanie złożono po zalogowaniu, a tylko pocztą, jeśli złożono je jako gość. Decyzję można też sprawdzić w <ext>wyszukiwarce decyzji <en>Board of Review</en></ext>. {tax_bill} Więcej w poradniku <link>po złożeniu odwołania</link>.",
		// {rereview}: the paragraph guide.after_you_file.rereview. {days}:
		// PTAB's deadline in days (30).
		"guide.appeal_on_your_own.steps.step7": "{rereview} Można też odwołać się do stanowej <en>Property Tax Appeal Board</en> (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB) w ciągu {days} dni od pisemnej decyzji <en>Board of Review</en>. Więcej w poradniku <link>po złożeniu odwołania</link>.",
		// When a Board decision reaches the bill: the same words as
		// bor.TaxBill, which the guided check uses. Plain text (no tags).
		"guide.appeal_on_your_own.tax_bill": "Jeśli <en>Board of Review</en> obniży wartość szacunkową, zmiana pojawi się w rachunku podatkowym za następny rok.",

		"guide.appeal_on_your_own.who.p1": "Właściciel może złożyć odwołanie dla domu zapisanego na jego nazwisko. Każda inna osoba składająca odwołanie w imieniu właściciela musi być prawnikiem.",
		// A fold's summary.
		"guide.appeal_on_your_own.who.fold": "Rule 1 <en>Board of Review</en> i przypadki szczególne",
		// The words in “ ” quote Board Rule 1.
		"guide.appeal_on_your_own.who.rule1": "Rule 1: „Podatnicy będący osobami fizycznymi mogą samodzielnie (pro se) reprezentować nieruchomości zapisane na ich nazwisko albo ustanowić prawnika, który będzie ich reprezentował przed <en>Board of Review</en>”. Oraz: „Osoba niebędąca prawnikiem nie może reprezentować podatnika przed <en>Board of Review</en>”.",
		"guide.appeal_on_your_own.who.li1":   "Konsultant nie może reprezentować właściciela domu przed <en>Board of Review</en>.",
		"guide.appeal_on_your_own.who.li2":   "Odwołanie dla domu należącego do spółki (corporation lub LLC) musi złożyć prawnik.",
		"guide.appeal_on_your_own.who.li3":   "Skargę podpisuje podatnik lub jego prawnik (Rule 16).",
		"guide.appeal_on_your_own.who.li4":   "Członek rodziny składający odwołanie w imieniu właściciela: żadna strona <en>Board of Review</en> nie mówi, że jest to dozwolone, a Rule 1 przemawia przeciwko temu.",
		"guide.appeal_on_your_own.who.li5":   "Jeśli właściciel złoży odwołanie, a prawnik również złożył odwołanie dla tego samego PIN, skarga właściciela zastępuje skargę prawnika (Rule 10).",

		"guide.appeal_on_your_own.other_ways.p1": "Oficjalny formularz <en>Complaint Form</en> (formularz odwołania) można też złożyć osobiście w Room 601, 118 N. Clark St., lub pocztą, a wtedy datą złożenia jest data stempla pocztowego. Formularze wysłane faksem nie są przyjmowane, a dla każdej nieruchomości składa się osobną skargę. Szczegóły są w <link>poradniku o formularzach</link>.",
		"guide.appeal_on_your_own.other_ways.p2": "Według FAQ <en>Board of Review</en> (najczęściej zadawane pytania) złożenie odwołania jest bezpłatne, a pracownicy pomogą w każdej części odwołania. Odwołanie do <en>Board of Review</en> można złożyć, nawet jeśli wcześniej złożono odwołanie do Assessora: <link>czym różnią się te dwie procedury</link>.",
	})
}
