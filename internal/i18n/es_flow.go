package i18n

// The guided check (/check/{pin} and its steps): the result, the chart, the
// quick checks, the evidence, filing at the Board of Review, after filing,
// and the step bar. {township} is a township's name alone ("Hyde Park").
// The Board of Review portal's own choices and field names ("Submit an
// Appeal", "Property Over-Assessed", "Owner") stay as the portal shows them.
func init() {
	add(Es, Catalog{
		// The step bar and the screens' names (also each page's title).
		"flow.screen.stand":           "Su posición",
		"flow.screen.checks":          "Revisiones rápidas",
		"flow.screen.packet":          "Su evidencia",
		"flow.screen.packet_other":    "Lo que puede hacer",
		"flow.screen.file":            "Presente su apelación",
		"flow.screen.after":           "Después de presentar",
		"flow.optional":               "Si decide apelar",
		"flow.progress":               "Paso {step} de {total}",
		"flow.progress_label":         "Progreso",
		"flow.step_of":                "Paso {step} de {total}:",
		"flow.back":                   "Atrás",
		"flow.another":                "Revisar otra vivienda",
		"flow.name_pin":               "PIN {pin}",
		"flow.details.back":           "Volver a sus pasos",
		"flow.details.title":          "Todos los detalles",
		"flow.details.link":           "Ver todos los detalles",
		"flow.stand.back":             "Revisar otra vivienda",
		"flow.stand.next":             "Siguiente: unas revisiones rápidas",
		"flow.stand.next_unsupported": "Ver lo que todavía puede hacer",
		"flow.stand.condo_detail":     "Aun así, podemos mostrarle si las facturas de impuestos de esta vivienda tienen la exención de propietario de vivienda (<en>Homeowner Exemption</en>).",
		// After engine.unsupported.exempt, for a property the county lists as
		// tax-exempt. A fact about this site's steps, not about exemptions.
		"flow.stand.exempt_detail": "Nuestros pasos son para apelar la evaluación de una vivienda que paga impuestos, así que no hay ninguno para esta propiedad.",

		// Step 1's headline. <gap>…</gap> is drawn in the gap color. {pct}: "45%".
		"flow.headline.too_few": "Encontramos muy pocas viviendas similares cercanas para comparar.",
		"flow.headline.in_line": "Su vivienda tiene un valor tasado por pie cuadrado parecido al de viviendas similares cercanas.",
		"flow.headline.higher":  "Su vivienda tiene un valor tasado <gap>{pct} más alto</gap> por pie cuadrado que viviendas similares cercanas.",
		"flow.headline.lower":   "Su vivienda tiene un valor tasado {pct} más bajo por pie cuadrado que viviendas similares cercanas.",
		// Under the headline: {below} of {n} similar homes.
		"flow.badge.lower#one":   "{below} de {n} vivienda similar tiene un valor tasado más bajo por pie²",
		"flow.badge.lower#other": "{below} de {n} viviendas similares tienen un valor tasado más bajo por pie²",
		// The same when none is: {n} is always several homes.
		"flow.badge.lower_none": "Ninguna de las {n} viviendas similares tiene un valor tasado más bajo por pie²",
		// The past-appeal rate. {group} is one of flow.rate.group.*; {pct}: "37%".
		"flow.rate":              "De los propietarios de viviendas que apelaron por su cuenta en 2025 con una vivienda {group}, como la suya, alrededor del {pct} obtuvo una reducción.",
		"flow.rate.group.top":    "cerca de lo más alto entre viviendas similares",
		"flow.rate.group.above":  "por encima del medio entre viviendas similares",
		"flow.rate.group.middle": "en el medio entre viviendas similares",
		"flow.rate.group.below":  "por debajo del medio entre viviendas similares",
		"flow.rate.group.bottom": "cerca de lo más bajo entre viviendas similares",

		// The chart. {rate}: "$12.34/sq ft" (flow.chart.per_sf).
		"flow.chart.caption":        "Valor tasado de la construcción por pie²",
		"flow.chart.legend.home":    "Su vivienda",
		"flow.chart.legend.similar": "Viviendas similares cercanas",
		"flow.chart.legend.gap":     "La diferencia",
		"flow.chart.your_home":      "Su vivienda {rate}",
		"flow.chart.median":         "Mediana {rate}",
		// The gap's label above the chart: {sign} is + or −, {rate} a dollar amount.
		"flow.chart.gap": "{sign}{pct} · {rate} por pie²",
		// A dot's tooltip.
		"flow.chart.dot_address": "{address}, PIN {pin}: {rate}",
		"flow.chart.dot_pin":     "PIN {pin}: {rate}",
		// The chart for screen readers: {home} and {median} are the labels above.
		"flow.chart.aria":     "{home}; {median}",
		"flow.chart.aria_gap": "{home}; {median}; la diferencia: {gap}",

		// The township's Board of Review window on step 1 and the filing screens.
		"flow.window.open":              "El municipio de {township} está abierto para apelaciones ante la <en>Board of Review</en> (Junta de Revisión) hasta el {date} ({days_left}).",
		"flow.window.upcoming":          "El municipio de {township} abre para apelaciones ante la <en>Board of Review</en> (Junta de Revisión) el {open} y cierra el {close}.",
		"flow.window.closed":            "El período de {year} de la <en>Board of Review</en> (Junta de Revisión) para el municipio de {township} cerró el {date}.",
		"flow.window.not_posted":        "La <en>Board of Review</en> (Junta de Revisión) todavía no ha publicado las fechas del municipio de {township}.",
		"flow.status.label":             "Las fechas de apelación de su municipio",
		"flow.status.email_opens":       "Recibir un correo cuando abra",
		"flow.status.email_opens_again": "Recibir un correo cuando vuelva a abrir",

		// Quick checks.
		"flow.checks.title": "Unas revisiones rápidas",
		"flow.checks.lead":  "Un dato incorrecto o una exención que falta puede subir una factura de impuestos.",
		// {sqft}: a number; {year}: a year or flow.checks.year_unknown; {rooms}:
		// the bedrooms and bathrooms, as a list.
		"flow.checks.record":           "Tenemos registrada su vivienda con {sqft} pies cuadrados, construida en {year}, con {rooms}.",
		"flow.checks.year_unknown":     "un año desconocido",
		"flow.checks.bedrooms#one":     "{n} dormitorio",
		"flow.checks.bedrooms#other":   "{n} dormitorios",
		"flow.checks.no_full_bath":     "ningún baño completo",
		"flow.checks.full_baths#one":   "{n} baño completo",
		"flow.checks.full_baths#other": "{n} baños completos",
		"flow.checks.half_baths#one":   "{n} medio baño",
		"flow.checks.half_baths#other": "{n} medios baños",
		// {record} is flow.checks.record.
		"flow.checks.record_q": "{record} ¿Es correcto?",
		"flow.checks.yes":      "Sí",
		"flow.checks.no":       "No",
		"flow.checks.which":    "¿Qué datos no parecen correctos? Puede omitir esto.",
		// The checkboxes for which details look wrong.
		"flow.checks.detail.sqft":  "Tamaño",
		"flow.checks.detail.year":  "Año de construcción",
		"flow.checks.detail.beds":  "Dormitorios",
		"flow.checks.detail.baths": "Baños",
		// Each detail's value on record, in parentheses after its checkbox.
		"flow.checks.value.sqft":         "{sqft} pies²",
		"flow.checks.value.year_unknown": "desconocido",
		"flow.checks.value.baths_full":   "{full} completos",
		"flow.checks.value.baths":        "{full} completos, {half} medios",
		// A detail that stands out; {detail} is one of flow.checks.flagged.*
		// (with its article: "el tamaño").
		"flow.checks.flagged":              "En el registro, {detail} se aparta de lo usual entre viviendas similares, así que revíselo otra vez.",
		"flow.checks.flagged.size":         "el tamaño",
		"flow.checks.flagged.beds":         "el número de dormitorios",
		"flow.checks.flagged.baths":        "el número de baños",
		"flow.checks.flagged_no_full_bath": "El registro no muestra ningún baño completo, lo cual se aparta de lo usual entre viviendas similares, así que revíselo otra vez.",
		// {years}: tax years, as a list ("2023 and 2024").
		"flow.checks.exempt_lead#one":   "Su factura de impuestos de {years} no muestra la exención de propietario de vivienda (<en>Homeowner Exemption</en>).",
		"flow.checks.exempt_lead#other": "Sus facturas de impuestos de {years} no muestran la exención de propietario de vivienda (<en>Homeowner Exemption</en>).",
		"flow.checks.exempt_q.one":      "¿Vivía aquí como su vivienda principal el 1 de enero de ese año?",
		"flow.checks.exempt_q.two":      "¿Vivía aquí como su vivienda principal el 1 de enero de alguno de esos dos años?",
		"flow.checks.exempt_q.many":     "¿Vivía aquí como su vivienda principal el 1 de enero de alguno de esos años?",
		"flow.checks.exempt_ok":         "Todas las facturas de impuestos que tenemos de {first} a {last} muestran la exención de propietario de vivienda.",
		"flow.checks.others":            "Aquí no revisamos las exenciones para personas mayores, por discapacidad ni para veteranos. <link>El <en>Assessor</en> las enumera</link>.",
		"flow.checks.continue":          "Continuar",

		// What the answers call for. {what}: flow.fix.record.details or the
		// details named (flow.fix.detail.*), as a list, each with its article.
		"flow.fix.record.title":     "Pida al <en>Assessor</en> (Tasador) que corrija en el registro {what}",
		"flow.fix.record.details":   "los datos",
		"flow.fix.record.text_many": "Usted nos dijo que, en el registro, {what} no coinciden con su vivienda.",
		"flow.fix.record.text_one":  "Usted nos dijo que, en el registro, {what} no coincide con su vivienda.",
		"flow.fix.detail.sqft":      "el tamaño",
		"flow.fix.detail.year":      "el año de construcción",
		"flow.fix.detail.beds":      "los dormitorios",
		"flow.fix.detail.baths":     "los baños",
		// The correction routes, as the Assessor's and the Board's pages word
		// them.
		"flow.route.assessor.text": "Los trámites en línea del <en>Assessor</en> incluyen \"<en>Correct Property Characteristics</en>\" (corregir las características de la propiedad) para propietarios de viviendas. Puede presentarlo en cualquier época del año, y no es una apelación.",
		"flow.route.assessor.link": "Los trámites en línea del <en>Assessor</en>",
		"flow.route.board.text":    "Mientras su municipio esté abierto, la <en>Board of Review</en> (Junta de Revisión) acepta apelaciones por \"an incorrect description of property like the square footage of living area\" (una descripción incorrecta de la propiedad, como la superficie del área habitable). Como evidencia, sugiere un plano de agrimensura, una carta de un arquitecto certificado o un dibujo de un arquitecto.",
		"flow.fix.exempt.title":    "Solicite la exención que falta",
		"flow.fix.exempt.text_one": "El <en>Certificate of Error</en> (Certificado de Error) del <en>Assessor</en> cubre una exención de propietario de vivienda (<en>Homeowner Exemption</en>) que falta en su factura de impuestos de {year}. Las solicitudes pueden ser rechazadas.",
		// {years}: tax years, as a list.
		"flow.fix.exempt.text_many": "El <en>Certificate of Error</en> (Certificado de Error) del <en>Assessor</en> cubre una exención de propietario de vivienda (<en>Homeowner Exemption</en>) que falta en la factura de cada año en que usted vivía aquí como su vivienda principal el 1 de enero. Sus facturas de impuestos de {years} no la muestran. Las solicitudes pueden ser rechazadas.",
		"flow.fix.exempt.link":      "La página del <en>Certificate of Error</en> del <en>Assessor</en>",

		// Your evidence / What you can do.
		"flow.packet.size_note":             "En el paso 1 comparamos su vivienda con el tamaño registrado, {sqft} pies cuadrados. La comparación es por pie cuadrado, así que un tamaño menor pondría su vivienda más arriba y uno mayor más abajo, y las viviendas similares también podrían cambiar.",
		"flow.packet.intro":                 "La <en>Board of Review</en> (Junta de Revisión) exige una foto y una declaración escrita breve. Su informe de evidencia (en inglés) está listo para agregarlo.",
		"flow.packet.intro_purchase":        "La <en>Board of Review</en> (Junta de Revisión) exige una foto y una declaración escrita breve, y su Regla 18 exige los documentos de la venta. Su informe de evidencia (en inglés) está listo para agregarlo.",
		"flow.packet.upload_open":           "Puede presentar la apelación ahora y subirlas después, a más tardar el {date}.",
		"flow.packet.upload_upcoming":       "Puede presentar la apelación cuando abra el municipio, el {open}, y subirlas a más tardar el {evidence}.",
		"flow.packet.upload_later":          "Puede presentar la apelación primero y subirlas después.",
		"flow.packet.photo.title":           "Una foto del frente de su vivienda",
		"flow.packet.photo.text":            "A color, tomada en los últimos 12 meses, con la fecha en que se tomó escrita debajo. Va dentro de su declaración.",
		"flow.packet.statement.title":       "Una declaración escrita breve",
		"flow.packet.statement.text":        "La <en>Board</en> la llama brief (escrito) y la exige, con la foto incluida. No tiene un formulario para ella ni fija una extensión.",
		"flow.packet.statement.link":        "Qué incluir, con una plantilla",
		"flow.packet.purchase.title":        "Los documentos de la venta",
		"flow.packet.purchase.text":         "Los registros del condado muestran una venta de esta vivienda el {date}. Según la Regla 18 de la <en>Board</en>, el contribuyente “debe declarar el precio de compra de la propiedad” y “la fecha de compra si ocurrió dentro de los tres años de la fecha de gravamen” (lien date), y “presentar ante la <en>Board of Review</en> todos los documentos de venta apropiados y pertinentes”. La fecha de gravamen es el {lien}.",
		"flow.packet.purchase.link":         "Las reglas de la <en>Board</en>",
		"flow.packet.next":                  "Siguiente: cómo presentar",
		"flow.packet.also":                  "Aparte de su apelación",
		"flow.packet.nothing":               "Nada que corregir según estas revisiones.",
		"flow.packet.decide":                "Si decide apelar",
		"flow.packet.file_link":             "Cómo presentar",
		"flow.packet.file_link_email":       "Cómo presentar, y avisos por correo",
		"flow.packet.file_text":             "No necesita una lista de otras viviendas para apelar. Los analistas de la <en>Board</en> buscan las suyas para cada apelación.",
		"flow.packet.file_text_unsupported": "Puede apelar ante la <en>Board of Review</en> (Junta de Revisión) por una vivienda a su nombre. No necesita una lista de otras viviendas: los analistas de la <en>Board</en> buscan las suyas para cada apelación.",

		// The evidence report. {closest}: flow.closest; {lower}: flow.closest_lower.*.
		"flow.report.title":       "Su informe de evidencia",
		"flow.report.text":        "Un PDF (en inglés) que pone su vivienda junto a {closest} ({lower}), con los pasos de la <en>Board</en> para presentar.",
		"flow.report.answers":     "Incluye lo que usted nos dijo.",
		"flow.report.link":        "Descargar el informe (PDF, en inglés)",
		"flow.closest#one":        "la vivienda más similar",
		"flow.closest#other":      "las {n} viviendas más similares",
		"flow.closest_lower.none": "ninguna con un valor tasado por pie² más bajo que la suya",
		"flow.closest_lower.all":  "las {n} con un valor tasado por pie² más bajo que la suya",
		"flow.closest_lower.some": "{n} de {total} con un valor tasado por pie² más bajo que la suya",

		// File it.
		"flow.file.title":              "Presentar ante la <en>Board of Review</en> (Junta de Revisión)",
		"flow.file.portal":             "El portal de la <en>Board</en>",
		"flow.file.portal_open":        "Abrir el portal de la <en>Board</en>",
		"flow.file.portal_preregister": "Preinscribirse en el portal de la <en>Board</en>",
		"flow.file.next":               "Qué pasa después de presentar",
		"flow.file.window_unknown":     "Consulte las fechas de su municipio en el sitio web de la <en>Board of Review</en>.",
		"flow.file.lead_open":          "En el portal de la <en>Board</en>",
		"flow.file.lead_opens":         "Cuando abra, en el portal de la <en>Board</en>",
		"flow.file.lead_opens_again":   "Cuando vuelva a abrir, en el portal de la <en>Board</en>",
		// {evidence} is flow.file.evidence_by or flow.file.evidence_deadline.
		"flow.file.evidence_by":       "a más tardar el {date}",
		"flow.file.evidence_deadline": "a más tardar en la fecha límite para la evidencia de su municipio",
		"flow.file.due_open":          "Presente la evidencia {evidence}. Puede presentar la apelación ahora y subir la declaración y la foto después.",
		"flow.file.due":               "Presente la evidencia {evidence}.",
		"flow.file.due_closed":        "Si presentó la apelación antes del cierre, presente la evidencia {evidence}.",
		"flow.file.wait_closed":       "La <en>Board</en> abre cada municipio una vez por sesión, y no fija las fechas por adelantado.",
		"flow.file.wait_not_posted":   "La <en>Board</en> abre cada municipio durante al menos 30 días una vez que el <en>Assessor</en> ha fijado el valor tasado de todas sus propiedades. Ahí es cuando presenta la apelación. Preinscribirse es opcional: puede hacerlo ahora en el portal de la <en>Board</en> con el municipio, su nombre, la dirección y el PIN.",
		// {assessor} is window.assessor.open.
		"flow.file.assessor":        "{assessor} Recibe apelaciones en su propio sitio. Los pasos de aquí son los de la <en>Board</en>.",
		"flow.file.assessor_link":   "Las apelaciones en línea del <en>Assessor</en>",
		"flow.file.copy":            "Copiar",
		"flow.file.copied":          "Copiado",
		"flow.file.downloaded":      "Descargado",
		"flow.file.download_again":  "Descargar de nuevo",
		"flow.file.show_pins#one":   "Mostrar {n} PIN",
		"flow.file.show_pins#other": "Mostrar los {n} PIN",
		"flow.file.comparables":     "Los analistas de la <en>Board</en> buscan las suyas para cada apelación.",
		// Followed by the PINs to copy.
		"flow.file.comparables_report": "Los analistas de la <en>Board</en> buscan las suyas de todos modos. Si usted agrega algunas, estas son las viviendas de su informe de evidencia ({lower}):",
		// The Board's portal, step by step. Each step is the words, then the
		// value to choose or type in bold (the portal's own English), then a note.
		"flow.file.step.choose":            "Elija",
		"flow.file.step.choose_value":      "Submit an Appeal",
		"flow.file.step.choose_after":      "Luego inicie sesión, cree una cuenta o continúe como invitado. Los invitados reciben la decisión solo por correo postal.",
		"flow.file.step.type":              "<en>Type of appeal</en> (tipo de apelación):",
		"flow.file.step.type_value":        "Property Over-Assessed",
		"flow.file.step.type_after":        "El nombre que la <en>Board</en> da a una apelación de la evaluación.",
		"flow.file.step.pin":               "PIN:",
		"flow.file.step.attorney":          "<en>Are you a Board of Review attorney?</en> (¿Es usted abogado ante la <en>Board of Review</en>?)",
		"flow.file.step.attorney_value":    "No",
		"flow.file.step.appellant":         "<en>Appellant type</en> (tipo de apelante):",
		"flow.file.step.appellant_value":   "Owner",
		"flow.file.step.appellant_after":   "También pregunta el año en que compró la vivienda, y si quiere una audiencia. La audiencia es opcional y por teléfono, y la <en>Board</en> dice que no tenerla no cuenta en su contra.",
		"flow.file.step.comparables":       "Comparable properties (propiedades comparables):",
		"flow.file.step.comparables_value": "Optional",
		"flow.file.step.submit":            "Revísela, ponga sus iniciales, marque la casilla de confirmación y envíela.",
		"flow.file.step.submit_after":      "Anote su número de reclamo (complaint number).",
		// The upload step: _full for a home off the full path, _short for one
		// on it; _report adds the evidence report.
		"flow.file.upload_full":         "Suba su evidencia {evidence}: una declaración escrita breve (la <en>Board</en> la llama brief) con una foto a color del frente de su vivienda tomada en los últimos 12 meses. La <en>Board</en> no acepta evidencia tardía.",
		"flow.file.upload_full_report":  "Suba su evidencia {evidence}: una declaración escrita breve (la <en>Board</en> la llama brief) con una foto a color del frente de su vivienda tomada en los últimos 12 meses, y el informe de evidencia (en inglés) si quiere usarlo. La <en>Board</en> no acepta evidencia tardía.",
		"flow.file.upload_short":        "Suba su declaración con la foto {evidence}. La <en>Board</en> no acepta evidencia tardía.",
		"flow.file.upload_short_report": "Suba su declaración con la foto {evidence}, y el informe de evidencia (en inglés) si quiere usarlo. La <en>Board</en> no acepta evidencia tardía.",
		"flow.file.step.upload_link":    "Qué incluir en la declaración, con una plantilla",
		"flow.file.step.upload_posts":   "La <en>Board</en> publica la fecha límite para la evidencia de cada municipio junto con sus fechas de presentación.",
		"flow.file.step.upload_email":   "Nuestro correo con las fechas de su municipio la incluye.",
		"flow.file.step.dates_link":     "Las fechas de la <en>Board</en> por municipio",
		// For a condo.
		"flow.bor.condo_photo": "Para un condominio, las reglas de la <en>Board</en> no dicen si se trata del frente del edificio o de la unidad. El personal de la <en>Board</en> ayuda con cualquier parte de una apelación: (312) 603-5542.",

		// After you file. {weeks}: "8–16".
		"flow.after.upload.title":   "Suba su evidencia",
		"flow.after.upload.text":    "Suba su declaración y su foto a más tardar el {date} si todavía no lo hizo. La <en>Board of Review</en> (Junta de Revisión) no acepta evidencia tardía.",
		"flow.after.exempt.title":   "La exención que falta",
		"flow.after.exempt.text":    "Aparte de la apelación, la exención de propietario de vivienda (<en>Homeowner Exemption</en>) que falta se solicita con un <en>Certificate of Error</en> (Certificado de Error) ante el <en>Assessor</en> (Tasador).",
		"flow.after.decides":        "La <en>Board</en> decide {weeks} semanas después del cierre de su municipio.",
		"flow.after.decides_on":     "La <en>Board</en> decide {weeks} semanas después del cierre del municipio de {township}, el {date}.",
		"flow.after.decision.title": "La decisión",
		"flow.after.decision.mail":  "Envía la decisión por correo postal, y también por correo electrónico si presentó la apelación con una cuenta.",
		"flow.after.decision.link":  "Consultar el estado",
		"flow.after.bill.title":     "Su factura de impuestos",
		"flow.after.rereview.title": "Nueva revisión o la junta estatal",
		"flow.after.rereview.ptab":  "O puede apelar ante la <en>Property Tax Appeal Board</en> (Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois) dentro de los {days} días siguientes a la decisión escrita de la <en>Board of Review</en>.",
		"flow.after.rereview.link":  "Las fechas de nueva revisión que publica la <en>Board</en>, por municipio (PDF)",
		// {days}: bor.ReReviewDays.
		"flow.bor.tax_bill": "Si la <en>Board</en> reduce su valor tasado, el cambio aparece en la factura de impuestos del año siguiente.",
		"flow.bor.rereview": "Si no está de acuerdo, puede pedir a la <en>Board</en> una nueva revisión (re-review) dentro de los {days} días siguientes a la fecha impresa en la carta de decisión. La Regla 26 de la <en>Board</en> no dice si son días calendario o hábiles. Pídala por escrito (en línea, por fax o en persona) con su número de reclamo y su PIN, e indique uno de los motivos que enumera la regla. No se permiten argumentos nuevos.",
	})
}
