package i18n

// La lista de municipios (/townships) y la página de cada municipio
// (/townships/<slug>). {name} es siempre el nombre de un municipio ("Worth",
// "Lake View"), que queda en inglés; una fecha ya viene escrita en el idioma
// de la página.
func init() {
	add(Es, Catalog{
		// /townships
		"township.index.title": "Fechas de apelación del impuesto a la propiedad en el Condado de Cook, por municipio",
		"township.index.h1":    "Fechas de apelación ante la <en>Board of Review</en>, por municipio",
		"township.index.intro": "La <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook) abre cada uno de los 38 municipios del condado para apelaciones en cada sesión, por al menos 30 días. Elija su municipio para ver sus fechas, los resultados recientes de apelaciones y cómo presentar por su cuenta.",
		// {year}: el año de la sesión de la Board, 2026. <link>: la página de la
		// Board, que se abre en una pestaña nueva.
		"township.index.source":    "Según el calendario de {year} de la <en>Board</en>, revisado el {date}. <link>Las fechas y plazos de la <en>Board</en></link>",
		"township.index.az":        "Los 38 municipios, de la A a la Z",
		"township.index.find":      "Busque su municipio",
		"township.index.find_help": "¿No sabe en qué municipio está? Busque su dirección para abrir la página de su municipio.",
		// Los enlaces a cada grupo de estado, para lectores de pantalla.
		"township.index.status_nav":  "Municipios según el estado de las apelaciones",
		"township.index.preregister": "Puede preinscribirse con la <en>Board</en> antes de que abra su municipio.",
		// Los encabezados de los grupos de estado.
		"township.group.open":        "Abierto ahora",
		"township.group.upcoming":    "Abre pronto",
		"township.group.unscheduled": "Fechas aún no publicadas",
		"township.group.closed":      "Cerrado para la sesión de {year}",
		// La línea de un municipio en la lista. {days_left}: "quedan 14 días".
		"township.row.open":        "Cierra el {date} ({days_left})",
		"township.row.upcoming":    "Abre el {open}, cierra el {close}",
		"township.row.closed":      "Cerró el {date}",
		"township.row.unscheduled": "La <en>Board</en> aún no ha publicado las fechas",

		// La página de un municipio.
		"township.page.h1":    "Apelaciones del impuesto a la propiedad en el municipio de {name}",
		"township.page.intro": "Fechas del <en>Assessor</en> (Tasador) y de la <en>Board of Review</en> (Junta de Revisión) para el municipio de {name}, resultados recientes de apelaciones y cómo presentar ante la <en>Board</en> por su cuenta.",
		// <link>: de vuelta a /townships.
		"township.page.not_this":   "¿No es {name}? <link>Fechas de apelación por municipio →</link>",
		"township.page.check_home": "Revisar una vivienda en {name}",
		// Los enlaces a los municipios anterior y siguiente, para lectores de pantalla.
		"township.page.other_nav": "Otros municipios",
		"township.page.all_dates": "Fechas de apelación por municipio",

		// El encabezado y la primera línea de la inscripción por correo.
		"township.notify.title_closed": "Reciba un correo cuando {name} vuelva a abrir",
		"township.notify.title_open":   "Reciba las fechas de {name} por correo",
		"township.notify.title":        "Reciba un correo cuando {name} abra",
		"township.notify.intro_open":   "El municipio de {name} está abierto para apelaciones hasta el {date}.",
		"township.notify.intro":        "Le escribiremos cuando la <en>Board of Review</en> abra el municipio de {name} para apelaciones.",

		// El período de presentación de la Board of Review. {year}: la sesión, 2026.
		"township.window.heading":         "Período de presentación de la <en>Board of Review</en>, sesión de {year}",
		"township.window.opens":           "Abre",
		"township.window.closes":          "Cierra",
		"township.window.evidence":        "Fecha límite para la evidencia",
		"township.window.schedule_source": "Según el calendario publicado por la <en>Board</en> (grupo {group}), revisado el {date}.",
		"township.window.no_dates":        "La <en>Board</en> abre un municipio cuando el <en>Assessor</en> termina con él, y no fija las fechas por adelantado.",
		"township.window.decision":        "Fecha de decisión",
		"township.window.rereview":        "Cierre de la nueva revisión (re-review)",
		"township.window.not_posted":      "Aún no publicada",
		// {rev}: la fecha en que la Board revisó su archivo.
		"township.window.results_source": "Según las fechas de nueva revisión y de decisión publicadas por la <en>Board</en> (revisadas el {rev}), consultado el {date}.",
		"township.window.results_link":   "Las fechas de la <en>Board</en> (PDF)",
		// {year}: el año siguiente, 2027.
		"township.window.next":        "Lo próximo para {name}: el período de {year} del <en>Cook County Assessor</en> (Tasador del Condado de Cook), y después la sesión de {year} de la <en>Board</en>. Ninguna de las dos oficinas ha publicado aún las fechas de {year}.",
		"township.window.file_portal": "Presentar en el portal de la <en>Board</en>",
		"township.window.preregister": "Preinscribirse con la <en>Board</en>",
		"township.window.board_dates": "Las fechas y plazos de la <en>Board</en>",

		// El período del Cook County Assessor.
		"township.assessor.heading":          "Período de apelaciones del <en>Cook County Assessor</en> (Tasador del Condado de Cook)",
		"township.assessor.heading_year":     "Período de apelaciones del <en>Cook County Assessor</en> (Tasador del Condado de Cook), {year}",
		"township.assessor.opens":            "Abre",
		"township.assessor.opened":           "Abrió",
		"township.assessor.label_open":       "Abierto hasta el {date}",
		"township.assessor.label_upcoming":   "Abre el {date}",
		"township.assessor.label_closed":     "Cerró el {date}",
		"township.assessor.label_not_posted": "Fechas aún no publicadas",
		"township.assessor.last_day":         "Último día para presentar",
		// Las tres zonas que el Assessor reevalúa por turno, como {triad} abajo.
		"township.triad.city":       "la ciudad de Chicago",
		"township.triad.north":      "los suburbios del norte",
		"township.triad.south_west": "los suburbios del sur y del oeste",
		// {years}: "2024 y 2027".
		"township.assessor.triad":           "{name} está en {triad}. Sus años de reevaluación son {years}.",
		"township.assessor.triad_cycle":     "El <en>Assessor</en> reevalúa cada zona cada tres años, así que la próxima reevaluación es en {year}.",
		"township.assessor.triad_notice":    "Cuando {name} abra en {year}, los propietarios recibirán por correo un Reassessment Notice (aviso de reevaluación), con el último día para presentar impreso en él.",
		"township.assessor.next_not_posted": "El <en>Assessor</en> aún no ha publicado las próximas fechas de {name}. Abre cada municipio para apelaciones una vez al año.",
		"township.assessor.missed":          "El <en>Assessor</en> dice que, si usted no presenta a tiempo en un año de reevaluación, puede apelar el año siguiente cuando abra su municipio.",
		"township.assessor.order":           "Cada año, primero abre el período del <en>Assessor</en> y después el de la <en>Board of Review</en>. No tiene que apelar ante el <en>Assessor</en> antes de ir a la <en>Board</en>: la <en>Board</en> dice que usted no tiene ninguna desventaja si el <en>Assessor</en> concedió o negó una reducción. Después de una decisión de la <en>Board</en>, puede seguir ante la <en>Property Tax Appeal Board</en> (Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois) o el tribunal de circuito.",
		"township.assessor.source":          "Según el calendario del <en>Assessor</en>, revisado el {date}.",
		"township.assessor.file_online":     "Las apelaciones en línea del <en>Assessor</en>",
		"township.assessor.calendar":        "El calendario del <en>Assessor</en>",
		"township.assessor.differ":          "En qué se diferencian las dos oficinas",
		// El enlace del archivo de calendario (el archivo queda en inglés).
		"township.assessor.ics_ahead":     "Las fechas de {name} para su calendario (.ics, en inglés)",
		"township.assessor.ics_past":      "Las fechas pasadas de {name} (.ics, en inglés)",
		"township.assessor.all_deadlines": "Las fechas límite de todos los municipios",
		"township.assessor.ics_all_past":  "Todas las fechas del archivo de {name} ya pasaron. Descárguelo de nuevo cuando se publiquen fechas nuevas.",

		// Los datos del condado sobre el municipio.
		"township.facts.heading": "El municipio de {name} en los datos del condado",
		// {homes}: una cantidad, "12,345".
		"township.facts.homes":    "<strong>{homes}</strong> casas unifamiliares y casas adosadas (clases 202–210, 234, 278 y 295). Podemos revisar la mayoría. Algunas, como las parcelas con más de una construcción, todavía no.",
		"township.facts.outcomes": "Resultados recientes en la <en>Board of Review</en>",
		// Los encabezados de columna de las tablas de resultados.
		"township.facts.col_filed_by": "Presentada por",
		"township.facts.col_appeals":  "Apelaciones",
		"township.facts.col_reduced":  "Obtuvo una reducción",
		"township.facts.col_avg_cut":  "Reducción promedio",
		"township.facts.row_pro_se":   "Presentada por el propietario",
		"township.facts.row_attorney": "Presentada por un abogado",
		// {years}: "2023–2025". {past_results}: la oración data.past_results.
		"township.facts.source":     "Decisiones de la <en>Board of Review</en> según los datos abiertos del condado, años fiscales {years}, para viviendas que no son condominios. La reducción promedio cuenta solo las apelaciones que obtuvieron una, como porcentaje del valor tasado. {past_results}",
		"township.facts.no_records": "No tenemos registros recientes de apelaciones ante la <en>Board of Review</en> para el municipio de {name}.",

		// Los resultados del Assessor por año, en una sección plegable.
		"township.outcomes.summary":      "Resultados de apelaciones ante el <en>Assessor</en>, por año",
		"township.outcomes.col_year":     "Año",
		"township.outcomes.reassessment": "reevaluación",
		// Para lectores de pantalla, en lugar de una raya.
		"township.outcomes.few_cuts":       "Menos de 10 reducciones",
		"township.outcomes.note_undecided": "Todavía faltan decisiones",
		"township.outcomes.note_few":       "Menos de {n} apelaciones",
		// {past_results}: la oración data.past_results.
		"township.outcomes.source": "Decisiones del <en>Assessor</en> según los datos abiertos del condado, para las clases de vivienda de arriba, propietarios y abogados juntos. {past_results} Una reducción significa que el valor del <en>Assessor</en> después de la apelación fue más bajo que antes. El promedio cuenta solo esas, como porcentaje del valor antes de la apelación, y necesita al menos 10 (una raya significa menos). Un año con menos de 10 apelaciones decididas no muestra cifras. Cada oficina parte de un valor distinto, así que esta tabla y la de la <en>Board</en> no comparan las dos oficinas.",

		// Cómo presentar ante la Board, en cinco pasos. “Submit an Appeal” y
		// “Property Over-Assessed” son las palabras del propio portal.
		"township.file.heading":  "Cómo presentar ante la <en>Board of Review</en> por su cuenta",
		"township.file.own_name": "Puede presentar por una vivienda a su propio nombre. Para presentar por otra persona se necesita un abogado (Regla 1 de la <en>Board</en>).",
		"township.file.step1":    "Busque su PIN de 14 dígitos. Está en su factura de impuestos, y la búsqueda de arriba también lo muestra.",
		// Paso 2, según el estado del municipio.
		"township.file.step2_open":     "Mientras la <en>Board</en> tenga abierto {name}, vaya al portal de apelaciones de la <en>Board</en> y elija “<en>Submit an Appeal</en>” (presentar una apelación), y luego el tipo de apelación “<en>Property Over-Assessed</en>” (propiedad con valor tasado excesivo). Puede presentar con una cuenta o como invitado; los invitados reciben la decisión solo por correo postal.",
		"township.file.step2_closed":   "Cuando la <en>Board</en> vuelva a abrir {name}, vaya al portal de apelaciones de la <en>Board</en> y elija “<en>Submit an Appeal</en>” (presentar una apelación), y luego el tipo de apelación “<en>Property Over-Assessed</en>” (propiedad con valor tasado excesivo). Puede presentar con una cuenta o como invitado; los invitados reciben la decisión solo por correo postal.",
		"township.file.step2_upcoming": "Cuando la <en>Board</en> abra {name} el {date}, vaya al portal de apelaciones de la <en>Board</en> y elija “<en>Submit an Appeal</en>” (presentar una apelación), y luego el tipo de apelación “<en>Property Over-Assessed</en>” (propiedad con valor tasado excesivo). Puede presentar con una cuenta o como invitado; los invitados reciben la decisión solo por correo postal.",
		"township.file.step2":          "Cuando la <en>Board</en> abra {name}, vaya al portal de apelaciones de la <en>Board</en> y elija “<en>Submit an Appeal</en>” (presentar una apelación), y luego el tipo de apelación “<en>Property Over-Assessed</en>” (propiedad con valor tasado excesivo). Puede presentar con una cuenta o como invitado; los invitados reciben la decisión solo por correo postal.",
		"township.file.step3_dated":    "Después de presentar, suba su evidencia a más tardar en la fecha límite para la evidencia, el {date}. La <en>Board</en> no acepta evidencia tardía. Su Regla 14 pide un brief (escrito con su caso) que incluya una foto a color del frente de la vivienda tomada en los últimos 12 meses. Incluir una lista de viviendas comparables es opcional: los analistas de la <en>Board</en> buscan las suyas.",
		// Cerrado, con la fecha límite para la evidencia aún por delante.
		"township.file.step3_closed": "Si presentó la apelación antes del cierre, suba su evidencia a más tardar en la fecha límite para la evidencia, el {date}. Si presenta en una sesión posterior, su fecha límite es la que la <en>Board</en> publique con esas fechas. La <en>Board</en> no acepta evidencia tardía. Su Regla 14 pide un brief (escrito con su caso) que incluya una foto a color del frente de la vivienda tomada en los últimos 12 meses. Incluir una lista de viviendas comparables es opcional: los analistas de la <en>Board</en> buscan las suyas.",
		"township.file.step3":        "Después de presentar, suba su evidencia a más tardar en la fecha límite para la evidencia que la <en>Board</en> publica con las fechas del municipio. La <en>Board</en> no acepta evidencia tardía. Su Regla 14 pide un brief (escrito con su caso) que incluya una foto a color del frente de la vivienda tomada en los últimos 12 meses. Incluir una lista de viviendas comparables es opcional: los analistas de la <en>Board</en> buscan las suyas.",
		// {weeks}: "8–16".
		"township.file.step4": "Puede pedir una audiencia al presentar. Las audiencias para quienes presentan por su cuenta son por teléfono, y no se le penaliza si no participa en una. La <en>Board</en> dice que las decisiones salen {weeks} semanas después de que cierra el municipio.",
		// {days}: 3 (Regla 26 de la Board). {ptab_days}: 30.
		"township.file.step5":      "Si no está de acuerdo, puede pedir a la <en>Board</en> una nueva revisión (re-review) dentro de los {days} días siguientes a la fecha impresa en la carta de decisión. La Regla 26 de la <en>Board</en> no dice si son días calendario o días hábiles. Pídala por escrito (en línea, por fax o en persona) con su número de reclamo (complaint number) y su PIN, y nombre uno de los motivos que enumera la regla. No se permiten argumentos nuevos. También puede apelar ante la <en>Property Tax Appeal Board</en> (Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois) dentro de los {ptab_days} días siguientes a la decisión escrita de la <en>Board</en>.",
		"township.file.link_forms": "El formulario, y qué enviar con él",
		"township.file.link_brief": "Declaración escrita",
		"township.file.link_how":   "Cómo funciona",
		"township.file.link_notes": "Nuestras notas sobre la presentación, con fuentes",
	})
}
