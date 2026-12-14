package i18n

// The after-you-file guide's body (/guides/after-you-file). <ext> wraps an
// official link (it opens in a new tab); <link> wraps a link on this site.
// The doubled spaces around some links are as the English page has them.
func init() {
	add(Pl, Catalog{
		// Section headings.
		"guide.after_you_file.timeline.title": "Od złożenia odwołania do rachunku podatkowego",
		"guide.after_you_file.hearing.title":  "Rozprawa nie jest obowiązkowa",
		"guide.after_you_file.status.title":   "Sprawdzanie stanu odwołania",
		"guide.after_you_file.paying.title":   "Płacenie rachunku w czasie oczekiwania",
		"guide.after_you_file.disagree.title": "Gdy decyzja budzi zastrzeżenia",

		// Numbered steps, filing to the tax bill.
		"guide.after_you_file.timeline.step1": "Mija termin składania odwołań w danej gminie (township). Datę można znaleźć na stronie <link>terminy odwołań według gmin</link>.",
		"guide.after_you_file.timeline.step2": "Termin na przesłanie dowodów mija około 10 dni później. Dowody przesyła się w  <ext>portalu odwołań <en>Board of Review</en> (Komisja Odwoławcza)</ext> . <en>Board of Review</en> nie przyjmuje dowodów po terminie. Więcej w <link>poradniku o dowodach</link>.",
		"guide.after_you_file.timeline.step3": "Rozprawa (hearing) telefonicznie, tylko jeśli poproszono o nią przy składaniu odwołania.",
		// {weeks}: a range of weeks ("8–16").
		"guide.after_you_file.timeline.step4": "Decyzja. Według <en>Board of Review</en> zapada ona {weeks} tygodni po terminie składania odwołań w danej gminie. Osoby, które złożyły odwołanie z konta, dostają ją e-mailem i pocztą, a osoby, które złożyły je jako gość, tylko pocztą.",
		"guide.after_you_file.timeline.step5": "Rachunek. Według <en>Board of Review</en> decyzje są uwzględniane w rachunku podatkowym za następny rok.",
		// A fold's summary.
		"guide.after_you_file.timeline.fold":    "Ostatnie daty decyzji",
		"guide.after_you_file.timeline.recent1": "W sesji 2026 grupa 1 zakończyła przyjmowanie odwołań 1 września 2026 r., a datą decyzji był 26 października 2026 r., około 8 tygodni później. Grupa 2 zakończyła przyjmowanie odwołań 29 września 2026 r., a datą decyzji był 2 grudnia 2026 r. Pozostałe grupy nie miały dat decyzji w wykazie <en>Board of Review</en> zaktualizowanym 2 grudnia 2026 r.",
		"guide.after_you_file.timeline.recent2": "W sesji 2025 decyzje wydawano od 3 lutego do 1 czerwca 2026 r.",
		"guide.after_you_file.timeline.recent3": "<en>Board of Review</en> podaje terminy każdej gminy w pliku  <ext>re-review and decision dates PDF (terminy ponownego rozpatrzenia i decyzji)</ext> .",

		"guide.after_you_file.hearing.p1":  "O tym, czy ma się odbyć rozprawa, decyduje się przy składaniu odwołania.",
		"guide.after_you_file.hearing.li1": "Rezygnacja z rozprawy nie ma negatywnych skutków. Analitycy <en>Board of Review</en> rozpatrują odwołanie tak samo, niezależnie od tego, czy złożono prośbę o rozprawę.",
		"guide.after_you_file.hearing.li2": "Rozprawy dla osób składających odwołanie samodzielnie odbywają się telefonicznie. <en>Board of Review</en> wysyła pocztą zawiadomienie z datą i godziną, a Clerk's office (sekretariat) kontaktuje się z wnoszącym odwołanie i przekazuje instrukcje dotyczące połączenia telefonicznego.",
		"guide.after_you_file.hearing.li3": "Rozprawa nie przedłuża terminu na przesłanie dowodów.",
		// {email}: the Board's hearings contact.
		"guide.after_you_file.hearing.p2": "Pytania o rozprawy należy kierować na adres {email}, podany na stronie <en>Board of Review</en> poświęconej rozprawom.",

		"guide.after_you_file.status.p1": "Można skorzystać z  <ext>Decision Search (wyszukiwarka decyzji)</ext>  <en>Board of Review</en>. Wyszukiwać można według numeru skargi, PIN, wnoszącego odwołanie, prawnika lub adresu. Wyszukiwarka pokazuje stan w tym roku i decyzje z ostatnich 5 lat.",
		"guide.after_you_file.status.p2": "Numer skargi (complaint) jest dowodem złożenia odwołania, dlatego należy go zachować.",

		// The question and answer quote the Board's FAQ.
		"guide.after_you_file.paying.p1":  "FAQ <en>Board of Review</en> (najczęściej zadawane pytania) na pytanie „Czy z zapłatą podatków należy poczekać do otrzymania decyzji <en>Board of Review</en>?” odpowiada: „Nie.”",
		"guide.after_you_file.paying.li1": "Pierwsza rata wynosi z mocy prawa 55% łącznego rachunku z poprzedniego roku.",
		"guide.after_you_file.paying.li2": "Według FAQ <en>Board of Review</en> rachunek za drugą ratę jest wystawiany dopiero po otrzymaniu decyzji <en>Board of Review</en>.",

		// "Administrative No Change" is the Board's name for a decision.
		"guide.after_you_file.disagree.p1": "Opisujemy tu dwie drogi, każdą z krótkim terminem: ponowne rozpatrzenie (re-review) w <en>Board of Review</en> oraz stanowa <en>Property Tax Appeal Board</en>. Zgodnie z Rule 27 (zasada 27 regulaminu <en>Board of Review</en>) decyzja „Administrative No Change” zachowuje prawo do odwołania się do <en>Cook County Circuit Court</en> (sąd okręgowy hrabstwa Cook) lub do PTAB.",
		// Small headings.
		"guide.after_you_file.disagree.rereview_head": "Ponowne rozpatrzenie w <en>Board of Review</en>",
		"guide.after_you_file.disagree.ptab_head":     "Stanowa <en>Property Tax Appeal Board</en> (stanowa Komisja Odwoławcza ds. Podatku od Nieruchomości, PTAB)",
		// The quoted words are Board Rule 26's.
		"guide.after_you_file.disagree.grounds": "Zasada wymienia dziesięć podstaw, między innymi błąd matematyczny lub rachunkowy, inne decyzje <en>Board of Review</en> dotyczące podobnych nieruchomości oraz „późniejszą sprzedaż, rozbiórkę, zniszczenie lub zmianę sposobu użytkowania nieruchomości”. <en>Board of Review</en> podaje ostatni dzień na złożenie wniosku o ponowne rozpatrzenie dla każdej gminy w pliku  <ext>re-review and decision dates PDF</ext> . W 2026 r. opublikowane okresy kończyły się 2 dni po dacie decyzji (od 26 do 28 października oraz od 2 do 4 grudnia).",
		// {days}: PTAB's deadline in days (30).
		"guide.after_you_file.disagree.ptab":      "Odwołanie należy złożyć w ciągu {days} dni od pisemnej decyzji <en>Board of Review</en> albo od pisemnego zawiadomienia o ostatecznych mnożnikach <en>Board of Review</en> dla gmin. PTAB odrzuca odwołania złożone po terminie. Odwołanie można wysłać pocztą (liczy się data stempla pocztowego) lub złożyć przez eFiling (portal PTAB do składania odwołań). PTAB nie przyjmuje odwołań faksem ani e-mailem.",
		"guide.after_you_file.disagree.ptab_site": "Instrukcje samej PTAB są na stronie  <ext>ptab.illinois.gov</ext> .",
		// A fold's summary.
		"guide.after_you_file.disagree.fold":  "Więcej o PTAB i innych drogach",
		"guide.after_you_file.disagree.more1": "W hrabstwie Cook, jeśli 30 dni liczy się od dnia, w którym <en>Board of Review</en> przesłała decyzję do Assessora, PTAB prosi o kopię dokumentu z tą datą przekazania. Plik z datami decyzji <en>Board of Review</en> podaje datę przekazania dla każdej gminy.",
		"guide.after_you_file.disagree.more2": "PTAB przyjmuje dowody, których nie przedstawiono <en>Board of Review</en>. Po zaznaczeniu „Equity” w formularzu PTAB należy podać dane o wartości szacunkowej co najmniej trzech nieruchomości w tabeli formularza, w pełni wypełnionej.",
		"guide.after_you_file.disagree.more3": "FAQ <en>Board of Review</en> wymienia też <en>Cook County Circuit Court</en> jako drogę po <en>Board of Review</en>. Nie sprawdziliśmy jej kroków ani terminów, dlatego nie opisujemy ich tutaj.",

		// Board Rule 26's re-review as a homeowner acts on it: the same words
		// as bor.ReReview, which the guided check and the evidence report use.
		// Shown in three guides. Plain text (no tags). {days}: the rule's
		// number of days (3).
		"guide.after_you_file.rereview": "Jeśli decyzja budzi zastrzeżenia, można poprosić <en>Board of Review</en> o ponowne rozpatrzenie (re-review) w ciągu {days} dni od daty wydrukowanej na piśmie z decyzją. " +
			"Rule 26 (zasada 26 regulaminu <en>Board of Review</en>) nie określa, czy chodzi o dni kalendarzowe, czy robocze. " +
			"Prośbę składa się na piśmie (online, faksem lub osobiście), z numerem skargi i PIN, oraz wskazuje jedną z podstaw wymienionych w zasadzie. " +
			"Nowe argumenty nie są dopuszczalne.",
	})
}
