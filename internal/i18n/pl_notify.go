package i18n

// The email signup form and its answers (notify.*), and the pages a
// confirm or unsubscribe link opens (mail.*). The emails themselves are in
// English; these pages describe those English emails.
func init() {
	add(Pl, Catalog{
		// The signup form. A form for one list labels its field with what
		// that list sends.
		"notify.ask.township": "Chcę otrzymać e-mailem terminy odwołań w mojej gminie",
		"notify.ask.lake":     "Chcę otrzymać e-mail, gdy terminy tej gminy zostaną opublikowane",
		"notify.ask.other":    "Chcę otrzymać e-mail, gdy ten rodzaj nieruchomości będzie obsługiwany",
		// File it while the township is open and its "7 days left" email is
		// still to come. {township}: a township's name.
		"notify.ask.township_remind":    "Chcę otrzymać e-mailem przypomnienie przed zamknięciem gminy {township}",
		"notify.choice.township_remind": "Przypomnienie przed zamknięciem gminy {township}",
		// A form offering two lists: a heading, then one checkbox each.
		"notify.choose":          "Chcę otrzymać e-mail:",
		"notify.choice.township": "Terminy odwołań w mojej gminie",
		"notify.choice.condo":    "Gdy będzie można sprawdzać mieszkania (condo)",
		"notify.choice.other":    "Gdy będzie można sprawdzać ten rodzaj nieruchomości",
		// The email field's label, for screen readers.
		"notify.email": "Adres e-mail",
		// The form's button.
		"notify.submit": "Powiadom mnie",
		// The line under the form, built from these sentences in order. The
		// first one says the emails are in English.
		"notify.sends.first":           "E-maile są w języku angielskim. Najpierw przyjdzie link do potwierdzenia.",
		"notify.sends.lake":            "Potem jeden e-mail w roku, gdy hrabstwo opublikuje terminy tej gminy. Nic więcej nie wysyłamy.",
		"notify.sends.township":        "Potem najwyżej dwa e-maile za każdym razem, gdy gmina przyjmuje odwołania: jeden z terminami i jeden na 7 dni przed zamknięciem.",
		"notify.sends.township_of_two": "Terminy odwołań: najwyżej dwa e-maile za każdym razem, gdy gmina przyjmuje odwołania, jeden z terminami i jeden na 7 dni przed zamknięciem.",
		"notify.sends.other":           "Nie ma na to terminu i nic nie jest wysyłane automatycznie. Jeśli dodamy tę funkcję, napiszemy jeden raz.",
		"notify.sends.condo_of_two":    "Mieszkania (condo): nie ma na to terminu i nic nie jest wysyłane automatycznie. Jeśli je dodamy, napiszemy jeden raz.",
		"notify.sends.other_of_two":    "Ten rodzaj nieruchomości: nie ma na to terminu i nic nie jest wysyłane automatycznie. Jeśli go dodamy, napiszemy jeden raz.",
		"notify.sends.last":            "Każdy e-mail zawiera link do wypisania się.",
		// The form's errors.
		"notify.error.choose_one":  "Należy wybrać co najmniej jeden rodzaj e-maili.",
		"notify.error.address":     "Ten adres e-mail wygląda na nieprawidłowy.",
		"notify.error.no_township": "Nie udało się ustalić gminy tego domu. Można zapisać się na stronie właściwej gminy.",
		// The answer to every signup.
		"notify.thanks.title": "Prosimy sprawdzić skrzynkę e-mail: powinien tam być link do potwierdzenia.",
		"notify.thanks.body":  "Zwykle przychodzi w ciągu godziny. Jeśli w ciągu ostatniej doby wysłaliśmy już taki link, należy użyć tamtego. Do czasu potwierdzenia nie wysyłamy nic więcej.",
		// The page around the answer, and the form's region name.
		"notify.page_title": "Powiadomienia e-mail",
		"notify.region":     "Powiadomienia e-mail",

		// Under each mail page.
		"mail.back":  "Wróć do AssessGap",
		"mail.dates": "Terminy odwołań według gmin",
		// The confirm link's page.
		"mail.confirm.title":  "Potwierdź adres e-mail",
		"mail.confirm.asked":  "Zamówione powiadomienia:",
		"mail.confirm.button": "Potwierdź",
		// After confirming.
		"mail.confirmed.title": "Adres e-mail został potwierdzony",
		"mail.confirmed.unsub": "Każdy e-mail zawiera link do wypisania się.",
		// The unsubscribe link's page.
		"mail.unsub.title":        "Rezygnacja ze wszystkich e-maili od AssessGap",
		"mail.unsub.body":         "Spowoduje to zatrzymanie wszystkich e-maili na ten adres i usunięcie go z naszej listy. Przez rok formularz zapisu nie pozwoli ponownie dodać tego adresu.",
		"mail.unsub.button":       "Wypisz się",
		"mail.unsubscribed.title": "Adres został wypisany",
		"mail.unsubscribed.body":  "Usunęliśmy ten adres z naszej listy. Nie wyślemy na niego więcej e-maili.",
		// {email}: the support address.
		"mail.unsubscribed.again": "Aby w ciągu roku znowu otrzymywać e-maile, prosimy napisać na adres {email}.",
		// An unsubscribe link we can't read: how to stop the emails first.
		// {email}: the support address.
		"mail.unsub_invalid.title": "Ten link do wypisania się nie działa",
		"mail.unsub_invalid.stop":  "Aby zrezygnować z naszych e-maili, należy użyć linku do wypisania się z dowolnego e-maila od nas albo napisać na adres {email}.",
		"mail.unsub_invalid.why":   "Link mógł zostać ucięty.",
		// A confirm link we can't read.
		"mail.invalid.title": "Ten link nie działa",
		"mail.invalid.body":  "Mógł zostać ucięty. Link do potwierdzenia przestaje też działać po 30 dniach, gdy usuwamy niepotwierdzone zapisy.",
		// {email}: the support address.
		"mail.invalid.help": "Aby zapisać się ponownie, należy użyć formularza na stronie swojej gminy. Aby zrezygnować z naszych e-maili, prosimy napisać na adres {email}.",

		// Each signup the confirm page lists, as the confirmation email lists
		// it. {township}: a township's name; {date}: a long date; {year}:
		// Lake's tax year.
		"mail.item.condo":          "Mieszkania (condo): jeszcze ich nie sprawdzamy i nie ma terminu. W tej sprawie nic nie jest wysyłane automatycznie. Jeśli dodamy mieszkania, napiszemy jeden raz.",
		"mail.item.unsupported":    "Ten rodzaj nieruchomości: jeszcze go nie sprawdzamy i nie ma terminu. W tej sprawie nic nie jest wysyłane automatycznie. Jeśli go dodamy, napiszemy jeden raz.",
		"mail.item.lake_due":       "Gmina {township}, hrabstwo Lake: jeden e-mail z terminami na rok {year}, które hrabstwo już opublikowało. Ostatni dzień na złożenie odwołania to {date}.",
		"mail.item.lake_closed":    "Gmina {township}, hrabstwo Lake: okres składania odwołań za rok {year} zakończył się {date}.",
		"mail.item.lake_waiting":   "Gmina {township}, hrabstwo Lake: jeden e-mail, gdy hrabstwo opublikuje terminy na rok {year}.",
		"mail.item.open":           "Gmina {township} przyjmuje odwołania do {date}: e-mail z terminami i drugi na 7 dni przed zamknięciem.",
		"mail.item.open_last_week": "Gmina {township} przyjmuje odwołania do {date}: jeden e-mail z terminami.",
		"mail.item.upcoming":       "Gmina {township} zaczyna przyjmować odwołania {date}: e-mail w dniu otwarcia i drugi na 7 dni przed zamknięciem.",
		"mail.item.not_posted":     "Gmina {township}: e-mail, gdy <en>Board of Review</en> (Komisja Odwoławcza) zacznie przyjmować odwołania z tej gminy, i drugi na 7 dni przed zamknięciem.",

		// What a confirmed township signup gets next, on the confirmed page.
		"mail.next.closes_tonight": "Gmina {township} kończy przyjmowanie odwołań dzisiaj, {date}. Wysyłamy e-maile tylko między 8:00 a 20:00, więc w tym okresie nie będzie e-maila.",
		"mail.next.open_last_week": "Gmina {township} przyjmuje odwołania do {date}. Wkrótce wyślemy e-mail z jej terminami (wysyłamy między 8:00 a 20:00). To jedyny e-mail w tym okresie.",
		"mail.next.open":           "Gmina {township} przyjmuje odwołania do {date}. Wkrótce wyślemy e-mail z jej terminami (wysyłamy między 8:00 a 20:00) i jeszcze jeden na 7 dni przed zamknięciem.",
		"mail.next.upcoming":       "Gmina {township} zaczyna przyjmować odwołania {date}. Wyślemy e-mail tego dnia lub wkrótce potem, a także na 7 dni przed zamknięciem.",
		"mail.next.not_posted":     "<en>Board of Review</en> (Komisja Odwoławcza) nie opublikowała jeszcze kolejnych terminów dla gminy {township}. Wyślemy e-mail, gdy gmina zacznie przyjmować odwołania, a także na 7 dni przed zamknięciem.",
	})
}
