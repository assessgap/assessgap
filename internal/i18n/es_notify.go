package i18n

// The email signup form and its answers (notify.*), and the pages a
// confirm or unsubscribe link opens (mail.*). The emails themselves are in
// English; these pages describe those English emails.
func init() {
	add(Es, Catalog{
		// The signup form. A form for one list labels its field with what
		// that list sends.
		"notify.ask.township": "Enviarme por correo las fechas de apelación de mi municipio",
		"notify.ask.lake":     "Avisarme por correo cuando se publiquen las fechas de este municipio",
		"notify.ask.other":    "Avisarme por correo cuando se pueda revisar este tipo de propiedad",
		// File it while the township is open and its "7 days left" email is
		// still to come. {township}: a township's name.
		"notify.ask.township_remind":    "Enviarme por correo un recordatorio antes de que cierre el municipio de {township}",
		"notify.choice.township_remind": "Un recordatorio antes de que cierre el municipio de {township}",
		// A form offering two lists: a heading, then one checkbox each.
		"notify.choose":          "Enviarme por correo:",
		"notify.choice.township": "Las fechas de apelación de mi municipio",
		"notify.choice.condo":    "Cuando se puedan revisar condominios",
		"notify.choice.other":    "Cuando se pueda revisar este tipo de propiedad",
		// The email field's label, for screen readers.
		"notify.email": "Correo electrónico",
		// The form's button.
		"notify.submit": "Avisarme",
		// The line under the form, built from these sentences in order: the
		// first, one for each list offered, then the last. The first one
		// says the emails are in English (once per form).
		"notify.sends.first":           "Los correos están en inglés. Primero, un enlace para confirmar.",
		"notify.sends.lake":            "Luego, un correo al año, cuando el condado publique las fechas de este municipio. No enviamos nada más.",
		"notify.sends.township":        "Luego, como máximo dos correos cada vez que su municipio esté abierto para apelaciones: uno con sus fechas y otro 7 días antes de que cierre.",
		"notify.sends.township_of_two": "Fechas de apelación: como máximo dos correos cada vez que su municipio esté abierto para apelaciones, uno con sus fechas y otro 7 días antes de que cierre.",
		"notify.sends.other":           "No hay fecha para esto, y no se envía nada automáticamente. Si lo agregamos, le escribiremos una vez.",
		"notify.sends.condo_of_two":    "Condominios: no hay fecha para esto, y no se envía nada automáticamente. Si lo agregamos, le escribiremos una vez.",
		"notify.sends.other_of_two":    "Este tipo de propiedad: no hay fecha para esto, y no se envía nada automáticamente. Si lo agregamos, le escribiremos una vez.",
		"notify.sends.last":            "Cada correo tiene un enlace para cancelar la suscripción.",
		// The form's errors.
		"notify.error.choose_one":  "Elija al menos uno de los correos.",
		"notify.error.address":     "Esa dirección de correo electrónico no parece correcta.",
		"notify.error.no_township": "No encontramos el municipio de esta vivienda. Inscríbase en la página de su municipio.",
		// The answer to every signup.
		"notify.thanks.title": "Busque en su correo un enlace para confirmar.",
		"notify.thanks.body":  "Suele llegar en menos de una hora. Si le enviamos uno en las últimas 24 horas, use ese. Hasta que confirme, no enviamos nada más.",
		// The page around the answer, and the form's region name.
		"notify.page_title": "Avisos por correo",
		"notify.region":     "Avisos por correo",

		// Under each mail page.
		"mail.back":  "Volver a AssessGap",
		"mail.dates": "Fechas de apelación por municipio",
		// The confirm link's page.
		"mail.confirm.title":  "Confirme su correo electrónico",
		"mail.confirm.asked":  "Usted pidió:",
		"mail.confirm.button": "Confirmar",
		// After confirming.
		"mail.confirmed.title": "Su correo electrónico está confirmado",
		"mail.confirmed.unsub": "Cada correo tiene un enlace para cancelar la suscripción.",
		// The unsubscribe link's page.
		"mail.unsub.title":        "Dejar de recibir todos los correos de AssessGap",
		"mail.unsub.body":         "Esto detiene todos los correos a su dirección y la borra de nuestra lista. Durante un año, el formulario de inscripción no podrá volver a agregar esta dirección.",
		"mail.unsub.button":       "Cancelar la suscripción",
		"mail.unsubscribed.title": "Canceló su suscripción",
		"mail.unsubscribed.body":  "Borramos su dirección de nuestra lista. No recibirá más correos de nosotros.",
		// {email}: the support address.
		"mail.unsubscribed.again": "Para volver a recibir correos antes de que pase un año, escriba a {email}.",
		// An unsubscribe link we can't read: how to stop the emails first.
		// {email}: the support address.
		"mail.unsub_invalid.title": "Este enlace para cancelar la suscripción no funciona",
		"mail.unsub_invalid.stop":  "Para dejar de recibir nuestros correos, use el enlace para cancelar la suscripción de cualquier correo nuestro, o escriba a {email}.",
		"mail.unsub_invalid.why":   "Puede que el enlace esté cortado.",
		// A confirm link we can't read.
		"mail.invalid.title": "Este enlace no funciona",
		"mail.invalid.body":  "Puede que esté cortado. Un enlace para confirmar también deja de funcionar después de 30 días, cuando borramos las inscripciones que no se confirmaron.",
		// {email}: the support address.
		"mail.invalid.help": "Para inscribirse de nuevo, use el formulario de la página de su municipio. Para dejar de recibir nuestros correos, escriba a {email}.",

		// Each signup the confirm page lists ("You asked for:").
		// {township}: a township's name (data, in English); {date}: a long
		// date; {year}: Lake's tax year.
		"mail.item.condo":          "Condominios: todavía no podemos revisarlos, y no hay fecha. No se envía nada automáticamente para esto. Si agregamos los condominios, le escribiremos una vez.",
		"mail.item.unsupported":    "Su tipo de propiedad: todavía no podemos revisarlo, y no hay fecha. No se envía nada automáticamente para esto. Si lo agregamos, le escribiremos una vez.",
		"mail.item.lake_due":       "Municipio de {township}, Condado de Lake: un correo con sus fechas de {year}, que el condado ya publicó. El último día para presentar es el {date}.",
		"mail.item.lake_closed":    "Municipio de {township}, Condado de Lake: su período de presentación de {year} cerró el {date}.",
		"mail.item.lake_waiting":   "Municipio de {township}, Condado de Lake: un correo cuando el condado publique sus fechas de {year}.",
		"mail.item.open":           "El municipio de {township} está abierto para apelaciones hasta el {date}: un correo con sus fechas y otro 7 días antes de que cierre.",
		"mail.item.open_last_week": "El municipio de {township} está abierto para apelaciones hasta el {date}: un correo con sus fechas.",
		"mail.item.upcoming":       "El municipio de {township} abre para apelaciones el {date}: un correo cuando abra y otro 7 días antes de que cierre.",
		"mail.item.not_posted":     "Municipio de {township}: un correo cuando la <en>Board of Review</en> (Junta de Revisión) lo abra para apelaciones y otro 7 días antes de que cierre.",

		// What a confirmed township signup gets next, on the confirmed page.
		// {township}: a township's name; {date}: a long date.
		"mail.next.closes_tonight": "El período de presentación del municipio de {township} cierra hoy, {date}. Solo enviamos correos entre las 8 a. m. y las 8 p. m., así que no hay correo para este período.",
		"mail.next.open_last_week": "El municipio de {township} está abierto para apelaciones hasta el {date}. Pronto le enviaremos sus fechas por correo (enviamos entre las 8 a. m. y las 8 p. m.). Es el único correo para este período.",
		"mail.next.open":           "El municipio de {township} está abierto para apelaciones hasta el {date}. Pronto le enviaremos sus fechas por correo (enviamos entre las 8 a. m. y las 8 p. m.), y otra vez 7 días antes de que cierre.",
		"mail.next.upcoming":       "El municipio de {township} abre para apelaciones el {date}. Le escribiremos ese día o poco después, y 7 días antes de que cierre.",
		"mail.next.not_posted":     "La <en>Board of Review</en> (Junta de Revisión) todavía no ha publicado las próximas fechas del municipio de {township}. Le escribiremos cuando abra el municipio, y 7 días antes de que cierre.",
	})
}
