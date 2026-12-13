package i18n

// The township's appeal windows as the website words them: the report's
// banner, the township pages' labels, titles and descriptions, /townships'
// first sentence, the Assessor's window and the Board's decision dates.
// {township} is a township's name alone ("Hyde Park"). {year} is a year
// ("2026"). Dates come formatted.
func init() {
	add(Pl, Catalog{
		// The report page's banner, by the township's Board of Review window.
		"window.banner.open":             "Gmina (township) {township} przyjmuje odwołania do <en>Board of Review</en> (Komisja Odwoławcza). Odwołanie można złożyć do {date} ({days_left}).",
		"window.banner.upcoming":         "Gmina (township) {township} rozpoczyna przyjmowanie odwołań do <en>Board of Review</en> (Komisja Odwoławcza) {open} i kończy {close}.",
		"window.banner.closed":           "Okres składania odwołań do <en>Board of Review</en> (Komisja Odwoławcza) w gminie (township) {township} w roku {year} zakończył się {date}. Wystarczy zostawić adres e-mail poniżej, a poinformujemy, kiedy rozpocznie się następny.",
		"window.banner.not_posted":       "<en>Board of Review</en> (Komisja Odwoławcza) nie opublikowała jeszcze terminów dla gminy (township) {township}. Już teraz można zarejestrować się wstępnie w <en>Board of Review</en> albo zostawić adres e-mail poniżej, a poinformujemy, kiedy gmina zacznie przyjmować odwołania.",
		"window.banner.portal_link":      "Przejdź do portalu odwołań <en>Board of Review</en>",
		"window.banner.dates_link":       "Terminy <en>Board of Review</en>",
		"window.banner.preregister_link": "Zarejestruj się wstępnie w <en>Board of Review</en>",

		// Days left in an open window, in parentheses after its last day.
		"window.days_left#one":  "ostatni dzień",
		"window.days_left#few":  "zostały {n} dni",
		"window.days_left#many": "zostało {n} dni",

		// A list of names: {list} is the items so far, {item} the next one.
		"window.list.comma": "{list}, {item}",
		"window.list.and":   "{list} i {item}",

		// The Assessor's stage.
		"window.assessor.reassessed": "{first} i {second}",
		"window.assessor.open":       "Gmina (township) {township} przyjmuje odwołania do <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook), urzędu odrębnego od <en>Board of Review</en>, do {date} ({days_left}).",

		// A township page's title while only the Assessor takes appeals.
		"window.meta.assessor.title1": "Gmina {township} (hrabstwo Cook) – termin odwołań do Assessora: {date}",
		"window.meta.assessor.title2": "Gmina {township} (hr. Cook) – termin odwołań do Assessora: {date}",
		"window.meta.assessor.title3": "Gmina {township} (hr. Cook) – odwołania do Assessora do {date}",
		"window.meta.assessor.title4": "Gmina {township} (hr. Cook) – termin Assessora: {date}",
		"window.meta.assessor.title5": "{township} (hr. Cook) – termin Assessora: {date}",
		"window.meta.assessor.title6": "Gmina {township} – termin odwołań do Assessora: {date}",
		"window.meta.assessor.title7": "Gmina {township} – odwołania do Assessora do {date}",
		// A township page's first sentence and description while only the
		// Assessor takes appeals.
		"window.meta.assessor.lead":             "Gmina (township) {township} w hrabstwie Cook przyjmuje odwołania do <en>Cook County Assessor</en> (urząd szacujący nieruchomości hrabstwa Cook) do {date}.",
		"window.meta.assessor.desc":             "Gmina (township) {township} w hrabstwie Cook przyjmuje odwołania do Assessora do {date}.",
		"window.meta.assessor.board_not_posted": "<en>Board of Review</en> (Komisja Odwoławcza) nie opublikowała jeszcze terminów na rok {year}.",
		"window.meta.assessor.board_upcoming":   "<en>Board of Review</en> (Komisja Odwoławcza) rozpoczyna przyjmowanie odwołań {date}.",
		"window.meta.assessor.board_closed":     "Okres składania odwołań do <en>Board of Review</en> (Komisja Odwoławcza) w roku {year} zakończył się {date}.",
		// Added to a township page's description when it fits.
		"window.meta.desc_more_long":  "Wcześniejsze wyniki odwołań i jak złożyć odwołanie samodzielnie.",
		"window.meta.desc_more_short": "Wcześniejsze wyniki odwołań.",

		// While the Board's window is open.
		"window.meta.open.lead":   "Gmina (township) {township} w hrabstwie Cook przyjmuje odwołania do <en>Board of Review</en> (Komisja Odwoławcza) do {close}. Termin na przesłanie dowodów: {evidence}.",
		"window.meta.open.title1": "Gmina {township} (hrabstwo Cook) – termin odwołań: {date}",
		"window.meta.open.title2": "Gmina {township} (hr. Cook) – termin odwołań: {date}",
		"window.meta.open.title3": "Gmina {township} (hr. Cook) – odwołania do {date}",
		"window.meta.open.title4": "Gmina {township} – termin odwołań: {date}",

		// …before the Board's window opens.
		"window.meta.upcoming.lead":   "Gmina (township) {township} w hrabstwie Cook rozpoczyna przyjmowanie odwołań do <en>Board of Review</en> (Komisja Odwoławcza) {open}. Ostatni dzień na złożenie odwołania: {close}.",
		"window.meta.upcoming.title1": "Gmina {township} (hrabstwo Cook) – odwołania od {open}, termin {close}",
		"window.meta.upcoming.title2": "Gmina {township} (hr. Cook) – odwołania od {open}, termin {close}",
		"window.meta.upcoming.title3": "Gmina {township} (hr. Cook) – odwołania od {open} do {close}",
		"window.meta.upcoming.title4": "Gmina {township} (hr. Cook) – odwołania od {open}",
		"window.meta.upcoming.title5": "Gmina {township} – odwołania od {open}, termin {close}",
		"window.meta.upcoming.title6": "Gmina {township} – odwołania od {open} do {close}",

		// …after the Board's window closed.
		"window.meta.closed.lead":   "Gmina (township) {township}, hrabstwo Cook: okres składania odwołań do <en>Board of Review</en> (Komisja Odwoławcza) w roku {year} zakończył się {date}.",
		"window.meta.closed.title1": "Gmina {township} (hrabstwo Cook) – odwołania zamknięte {date}",
		"window.meta.closed.title2": "Gmina {township} (hr. Cook) – odwołania zamknięte {date}",
		"window.meta.closed.title3": "Gmina {township} (hr. Cook) – odwołania zakończone {date}",
		"window.meta.closed.title4": "Gmina {township} – odwołania zamknięte {date}",

		// …while the Board hasn't posted the township's dates. {checked} is
		// the date we last checked the Board's schedule.
		"window.meta.not_posted.desc":        "<en>Cook County Board of Review</en> (Komisja Odwoławcza hrabstwa Cook) nie opublikowała jeszcze terminów odwołań na rok {year} dla gminy (township) {township} (sprawdzono {checked}).",
		"window.meta.not_posted.preregister": "Już teraz można zarejestrować się wstępnie w <en>Board of Review</en>.",
		"window.meta.not_posted.title1":      "Gmina {township} (hrabstwo Cook) – terminy odwołań jeszcze nieopublikowane",
		"window.meta.not_posted.title2":      "Gmina {township} (hr. Cook) – terminy odwołań jeszcze nieopublikowane",
		"window.meta.not_posted.title3":      "Gmina {township} (hr. Cook) – terminy odwołań nieopublikowane",
		"window.meta.not_posted.title4":      "Gmina {township} – terminy odwołań jeszcze nieopublikowane",

		// /townships' first sentence and description. {date}: today, with
		// the year; {next}: the soonest last day to file.
		"window.townships.all":             "Terminy odwołań do <en>Board of Review</en> (Komisja Odwoławcza) dla wszystkich 38 gmin (township).",
		"window.townships.none_open":       "Na dzień {date} żadna gmina w hrabstwie Cook nie przyjmuje odwołań do <en>Board of Review</en> (Komisja Odwoławcza).",
		"window.townships.next_opens":      "Najbliższa rozpoczyna przyjmowanie odwołań {date}.",
		"window.townships.unposted":        "<en>Board of Review</en> nie opublikowała jeszcze terminów dla {n} z 38 gmin.",
		"window.townships.open_count#one":  "Na dzień {date} odwołania do <en>Cook County Board of Review</en> (Komisja Odwoławcza hrabstwa Cook) przyjmuje 1 gmina. Najbliższy ostatni dzień na złożenie odwołania: {next}.",
		"window.townships.open_count#few":  "Na dzień {date} odwołania do <en>Cook County Board of Review</en> (Komisja Odwoławcza hrabstwa Cook) przyjmują {n} gminy. Najbliższy ostatni dzień na złożenie odwołania: {next}.",
		"window.townships.open_count#many": "Na dzień {date} odwołania do <en>Cook County Board of Review</en> (Komisja Odwoławcza hrabstwa Cook) przyjmuje {n} gmin. Najbliższy ostatni dzień na złożenie odwołania: {next}.",
		// {townships}: the open townships' names, as a list.
		"window.townships.open_list": "Na dzień {date} odwołania do <en>Cook County Board of Review</en> (Komisja Odwoławcza hrabstwa Cook) przyjmują gminy: {townships}. Najbliższy ostatni dzień na złożenie odwołania: {next}.",

		// A township page's label for the Board's window.
		"window.label.open":       "Otwarte teraz",
		"window.label.upcoming":   "Wkrótce otwarcie",
		"window.label.closed":     "Zamknięte w sesji {year}",
		"window.label.not_posted": "Terminy jeszcze nieopublikowane",

		// The guided check's last step, on when the Board decides.
		"window.decision.posted":     "W sesji {year} <en>Board of Review</en> podała {decision} jako datę decyzji dla gminy {township} i {rereview} jako datę zakończenia ponownego rozpatrzenia (re-review).",
		"window.decision.not_posted": "<en>Board of Review</en> nie podała jeszcze daty decyzji dla gminy {township} w sesji {year}. Decyzje zapadają {weeks} tygodni po zamknięciu okresu składania odwołań w gminie.",
	})
}
