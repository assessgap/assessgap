package i18n

// Los períodos de apelación del municipio tal como los dice el sitio: el aviso
// del informe, las etiquetas, títulos y descripciones de las páginas de
// municipios, la primera oración de /townships, el período del Assessor y las
// fechas de decisión de la Board. {township} es solo el nombre del municipio
// ("Hyde Park"). {year} es un año ("2026"). Las fechas llegan formateadas.
func init() {
	add(Es, Catalog{
		// El aviso de la página del informe, según el período de la Board of Review.
		// {date}, {open}, {close}: mes y día.
		"window.banner.open":             "El municipio de {township} está abierto para apelaciones ante la <en>Board of Review</en> (Junta de Revisión). Presente la apelación a más tardar el {date} ({days_left}).",
		"window.banner.upcoming":         "El municipio de {township} abre para apelaciones ante la <en>Board of Review</en> (Junta de Revisión) el {open} y cierra el {close}.",
		"window.banner.closed":           "El período de {year} de la <en>Board of Review</en> (Junta de Revisión) para el municipio de {township} cerró el {date}. Deje su correo electrónico abajo y le avisaremos cuando abra el próximo.",
		"window.banner.not_posted":       "La <en>Board of Review</en> (Junta de Revisión) todavía no ha publicado las fechas del municipio de {township}. Puede preinscribirse con la <en>Board</en> ahora, o dejar su correo electrónico abajo y le avisaremos cuando abra.",
		"window.banner.portal_link":      "Ir al portal de presentación de la <en>Board</en>",
		"window.banner.dates_link":       "Fechas de la <en>Board of Review</en>",
		"window.banner.preregister_link": "Preinscribirse con la <en>Board</en>",

		// Días que quedan en un período abierto, entre paréntesis después del último día.
		"window.days_left#one":   "último día",
		"window.days_left#other": "quedan {n} días",

		// Una lista de nombres: {list} son los elementos hasta ahora, {item} el siguiente.
		"window.list.comma": "{list}, {item}",
		"window.list.and":   "{list} y {item}",

		// La etapa del Assessor. {first}, {second}: los años de la última
		// reevaluación del municipio.
		"window.assessor.reassessed": "{first} y {second}",
		// La línea de la revisión guiada mientras el período del Assessor está
		// abierto. {date} es el último día para presentar allí, con el año.
		"window.assessor.open": "El municipio de {township} está abierto para apelaciones ante el <en>Cook County Assessor</en> (Tasador del Condado de Cook), una oficina distinta de la <en>Board of Review</en> (Junta de Revisión), hasta el {date} ({days_left}).",

		// Título de la página de un municipio (resultados de búsqueda y vistas
		// previas de enlaces) mientras solo el Assessor acepta apelaciones. Cada
		// uno es más corto que el anterior. {date} es corto.
		"window.meta.assessor.title1": "Municipio de {township} (Condado de Cook): fecha límite para apelar ante el <en>Assessor</en>, {date}",
		"window.meta.assessor.title2": "Municipio de {township} (Cook): fecha límite para apelar ante el <en>Assessor</en>, {date}",
		"window.meta.assessor.title3": "Municipio de {township} (Cook): apelaciones al <en>Assessor</en> vencen el {date}",
		"window.meta.assessor.title4": "Municipio de {township} (Cook): fecha límite del <en>Assessor</en> {date}",
		"window.meta.assessor.title5": "{township} (Cook): fecha límite del <en>Assessor</en> {date}",
		"window.meta.assessor.title6": "Municipio de {township}: fecha límite para apelar ante el <en>Assessor</en>, {date}",
		"window.meta.assessor.title7": "Municipio de {township}: apelaciones al <en>Assessor</en> vencen el {date}",
		// Primera oración y descripción de la página de un municipio mientras
		// solo el Assessor acepta apelaciones. {date} tiene el año.
		"window.meta.assessor.lead":             "El municipio de {township}, en el Condado de Cook, está abierto para apelaciones ante el <en>Cook County Assessor</en> (Tasador del Condado de Cook) hasta el {date}.",
		"window.meta.assessor.desc":             "El municipio de {township}, en el Condado de Cook, está abierto para apelaciones ante el <en>Assessor</en> (Tasador) hasta el {date}.",
		"window.meta.assessor.board_not_posted": "La <en>Board of Review</en> (Junta de Revisión) todavía no ha publicado sus fechas de {year}.",
		"window.meta.assessor.board_upcoming":   "Las apelaciones ante la <en>Board of Review</en> (Junta de Revisión) abren el {date}.",
		"window.meta.assessor.board_closed":     "El período de {year} de la <en>Board of Review</en> (Junta de Revisión) cerró el {date}.",
		// Se añade a la descripción de la página de un municipio cuando cabe.
		"window.meta.desc_more_long":  "Resultados pasados de apelaciones, y cómo apelar por su cuenta.",
		"window.meta.desc_more_short": "Resultados pasados de apelaciones.",

		// Primera oración (también la descripción) y título de la página de un
		// municipio mientras el período de la Board está abierto.
		"window.meta.open.lead":   "El municipio de {township}, en el Condado de Cook, está abierto para apelaciones ante la <en>Board of Review</en> (Junta de Revisión) hasta el {close}. La evidencia vence el {evidence}.",
		"window.meta.open.title1": "Municipio de {township} (Condado de Cook): fecha límite para apelar, {date}",
		"window.meta.open.title2": "Municipio de {township} (Cook): fecha límite para apelar, {date}",
		"window.meta.open.title3": "Municipio de {township} (Cook): apelaciones vencen el {date}",
		"window.meta.open.title4": "Municipio de {township}: fecha límite para apelar, {date}",

		// …antes de que abra el período de la Board.
		"window.meta.upcoming.lead":   "El municipio de {township}, en el Condado de Cook, abre para apelaciones ante la <en>Board of Review</en> (Junta de Revisión) el {open}. El último día para presentar es el {close}.",
		"window.meta.upcoming.title1": "Municipio de {township} (Condado de Cook): apelaciones abren el {open}, fecha límite {close}",
		"window.meta.upcoming.title2": "Municipio de {township} (Cook): apelaciones abren el {open}, fecha límite {close}",
		"window.meta.upcoming.title3": "Municipio de {township} (Cook): apelaciones del {open} al {close}",
		"window.meta.upcoming.title4": "Municipio de {township} (Cook): apelaciones abren el {open}",
		"window.meta.upcoming.title5": "Municipio de {township}: apelaciones abren el {open}, fecha límite {close}",
		"window.meta.upcoming.title6": "Municipio de {township}: apelaciones del {open} al {close}",

		// …después de que cerró el período de la Board.
		"window.meta.closed.lead":   "Municipio de {township}, Condado de Cook: el período de apelaciones de {year} de la <en>Board of Review</en> (Junta de Revisión) cerró el {date}.",
		"window.meta.closed.title1": "Municipio de {township} (Condado de Cook): apelaciones cerradas el {date}",
		"window.meta.closed.title2": "Municipio de {township} (Cook): apelaciones cerradas el {date}",
		"window.meta.closed.title3": "Municipio de {township} (Cook): apelaciones terminaron el {date}",
		"window.meta.closed.title4": "Municipio de {township}: apelaciones cerradas el {date}",

		// …mientras la Board no ha publicado las fechas del municipio.
		// {checked} es la fecha en que revisamos el calendario de la Board.
		"window.meta.not_posted.desc":        "La <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook) todavía no ha publicado las fechas de apelación de {year} del municipio de {township} (revisado el {checked}).",
		"window.meta.not_posted.preregister": "Puede preinscribirse con la <en>Board</en> ahora.",
		"window.meta.not_posted.title1":      "Municipio de {township} (Condado de Cook): fechas de apelación aún no publicadas",
		"window.meta.not_posted.title2":      "Municipio de {township} (Cook): fechas de apelación aún no publicadas",
		"window.meta.not_posted.title3":      "Municipio de {township} (Cook): fechas de apelación no publicadas",
		"window.meta.not_posted.title4":      "Municipio de {township}: fechas de apelación aún no publicadas",

		// Primera oración y descripción de /townships. {date}: hoy, con el año;
		// {next}: el último día para presentar más próximo.
		"window.townships.all":              "Fechas de apelación ante la <en>Board of Review</en> (Junta de Revisión) para los 38 municipios.",
		"window.townships.none_open":        "Al {date}, ningún municipio del Condado de Cook está abierto para apelaciones ante la <en>Board of Review</en> (Junta de Revisión).",
		"window.townships.next_opens":       "El próximo abre el {date}.",
		"window.townships.unposted":         "La <en>Board</en> todavía no ha publicado fechas para {n} de los 38.",
		"window.townships.open_count#one":   "Al {date}, 1 municipio está abierto para apelaciones ante la <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook). La próxima fecha límite para presentar es el {next}.",
		"window.townships.open_count#other": "Al {date}, {n} municipios están abiertos para apelaciones ante la <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook). La próxima fecha límite para presentar es el {next}.",
		// {townships}: los nombres de los municipios abiertos, como lista.
		"window.townships.open_list": "Al {date}, abiertos para apelaciones ante la <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook): {townships}. La próxima fecha límite para presentar es el {next}.",

		// Etiqueta del período de la Board en la página de un municipio.
		"window.label.open":       "Abierto ahora",
		"window.label.upcoming":   "Abre pronto",
		"window.label.closed":     "Cerrado para la sesión de {year}",
		"window.label.not_posted": "Fechas aún no publicadas",

		// El último paso de la revisión guiada, sobre cuándo decide la Board,
		// después de que cerró el período del municipio. {weeks}: "8–16".
		"window.decision.posted":     "Para la sesión de {year}, la <en>Board</en> publicó el {decision} como fecha de decisión del municipio de {township} y el {rereview} como fecha de cierre de la nueva revisión (re-review).",
		"window.decision.not_posted": "La <en>Board</en> todavía no ha publicado una fecha de decisión para la sesión de {year} del municipio de {township}. Decide {weeks} semanas después de que cierra un municipio.",
	})
}
