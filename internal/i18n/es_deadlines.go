package i18n

// /deadlines: cada período de apelación y cada fecha límite para la evidencia
// que el Cook County Assessor y la Board of Review han publicado. Los archivos
// de calendario (.ics) que enlaza quedan en inglés.
func init() {
	add(Es, Catalog{
		"deadlines.title": "Fechas límite de apelación del <en>Cook County Assessor</en> y de la <en>Board of Review</en>",
		// La descripción de búsqueda. {year}: el año siguiente, 2027.
		"deadlines.desc":            "Todas las fechas límite de apelación del <en>Cook County Assessor</en> (Tasador del Condado de Cook) y de la <en>Board of Review</en> (Junta de Revisión) publicadas hasta ahora, por municipio, con la fuente oficial. El <en>Assessor</en> aún no ha publicado las fechas de {year}.",
		"deadlines.crumb.deadlines": "Fechas límite",
		"deadlines.h1":              "Fechas límite de apelación del impuesto a la propiedad en el Condado de Cook",
		"deadlines.intro":           "Cada período de apelación y cada fecha límite para la evidencia que el <en>Cook County Assessor</en> (Tasador del Condado de Cook) y la <en>Board of Review</en> (Junta de Revisión) han publicado. Cada municipio tiene sus propias fechas en cada oficina. Primero aparece lo que está abierto, y después lo que viene, empezando por lo más próximo.",
		// <link>: la guía sobre las dos oficinas.
		"deadlines.order":         "Cada año, primero abre el período del <en>Assessor</en> para un municipio y después el de la <en>Board of Review</en>. No tiene que apelar ante el <en>Assessor</en> antes de ir a la <en>Board</en>. <link>En qué se diferencian las dos oficinas</link>",
		"deadlines.find_township": "¿No sabe cuál es su municipio? Búsquelo por dirección",
		"deadlines.calendars":     "Archivos de calendario por municipio",
		"deadlines.current":       "Abierto ahora y próximamente",
		"deadlines.none":          "No hay nada abierto, y no se ha publicado nada para más adelante.",
		// {year}: 2027. {city_year}: el próximo año de reevaluación de la ciudad de Chicago.
		"deadlines.next_year.heading": "Fechas del <en>Assessor</en> para {year}: aún no publicadas",
		"deadlines.next_year.body":    "El <en>Assessor</en> aún no ha publicado ninguna fecha de {year} (revisado el {date}). Abre cada municipio para apelaciones cada año. Los ocho municipios de la ciudad de Chicago también se reevalúan en {city_year}.",
		// Las páginas de las propias oficinas, de donde salen las fechas.
		"deadlines.source.assessor": "El calendario del <en>Assessor</en>",
		"deadlines.source.bor":      "Las fechas y plazos de la <en>Board</en>",
		// El inglés dice "townships" también para uno, como siempre en la página.
		"deadlines.not_posted.heading#one":   "Fechas de la <en>Board of Review</en> aún no publicadas ({n} municipio)",
		"deadlines.not_posted.heading#other": "Fechas de la <en>Board of Review</en> aún no publicadas ({n} municipios)",
		"deadlines.not_posted.body":          "Revisado el {date}. Puede preinscribirse con la <en>Board</en> antes de que abra un municipio.",
		"deadlines.preregister":              "Preinscribirse con la <en>Board</en>",
		"deadlines.calendars_body":           "Cada archivo tiene las fechas publicadas del municipio como eventos de todo el día para su calendario. No se actualiza solo, así que descárguelo de nuevo cuando se publiquen fechas nuevas.",
		// El resumen de una lista plegable. {n}: cuántos.
		"deadlines.past":     "Períodos y fechas límite pasados ({n})",
		"deadlines.reopened": "Reabierto",
		// Después del enlace de la fuente: "El calendario del Assessor, revisado el 6 de diciembre de 2026".
		"deadlines.checked": "revisado el {date}",
		// Qué es una fila. {group}: el número de grupo de la Board.
		"deadlines.what.assessor": "Período de apelaciones del <en>Assessor</en>",
		"deadlines.what.evidence": "Fecha límite para la evidencia de la <en>Board of Review</en>, grupo {group}",
		"deadlines.what.bor":      "Período de presentación de la <en>Board of Review</en>, grupo {group}",
		// El estado de una fila, contado en días desde hoy.
		"deadlines.status.opens_in#one":   "Abre en {n} día",
		"deadlines.status.opens_in#other": "Abre en {n} días",
		"deadlines.status.past":           "Pasado",
		"deadlines.status.due_today":      "Vence hoy",
		"deadlines.status.due_tomorrow":   "Vence mañana",
		"deadlines.status.due_in#one":     "Vence en {n} día",
		"deadlines.status.due_in#other":   "Vence en {n} días",
		// Un período abierto. {days_left}: window.days_left, contando hoy:
		// "quedan 21 días", "último día".
		"deadlines.status.open": "Abierto · {days_left}",
		// El enlace al archivo de calendario de un municipio: su nombre y, para
		// lectores de pantalla, lo que descarga.
		"deadlines.calendar_link": "{name}<sr> (archivo de calendario)</sr>",
	})
}
