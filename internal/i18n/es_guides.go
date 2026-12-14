package i18n

// The guides (/guides and /guides/<slug>): the index, the frame around each
// guide, and each guide's title, description, short line, answer, questions
// and the names of its official sources. Official names stay in English with
// a translation in parentheses.
func init() {
	add(Es, Catalog{
		// The index page's tab title and meta description.
		"guides.index.title": "Guías para apelar el impuesto a la propiedad en el Condado de Cook",
		"guides.index.desc":  "Cómo apelar por su cuenta una evaluación del Condado de Cook: los formularios, la declaración escrita, los pasos, la evidencia, las exenciones y lo que pasa después de presentar.",
		"guides.index.h1":    "Guías para apelar su impuesto a la propiedad",
		"guides.index.lead":  "Cómo un propietario de vivienda del Condado de Cook apela una evaluación sin abogado, según las reglas publicadas por la <en>Board of Review</en> (Junta de Revisión) y el <en>Assessor</en> (Tasador).",
		// <link> leads to the township list.
		"guides.index.township_dates": "Cuándo abre su municipio: <link>fechas de apelación por municipio</link>.",

		// Breadcrumbs.
		"guides.crumb.guides": "Guías",

		// On each guide.
		"guides.check_my_home": "Revisar mi vivienda",
		// The section with the latest year's Board results.
		"guides.results.title": "Resultados de las apelaciones ante la <en>Board of Review</en> presentadas por el propietario",
		// {outcome}: a sentence with the latest year's rate; {past_results}: the
		// site's caveat after a past-appeal rate; <link> leads to /data.
		"guides.results.line":       "{outcome} {past_results} <link>Resultados por año, clase, municipio y vecindario</link>.",
		"guides.questions.title":    "Preguntas frecuentes",
		"guides.nav.label":          "Guías",
		"guides.nav.all":            "Todas las guías",
		"guides.nav.township_dates": "Fechas de apelación por municipio",
		// The folded list of a guide's sources. {date}: when the facts were checked.
		"guides.sources.title": "Fuentes",
		"guides.sources.lead":  "De las páginas oficiales de abajo, revisadas el {date}. Las reglas y las fechas cambian cada año, así que revise la página de la <en>Board</en> antes de presentar.",
		// Links to our notes on GitHub (in English).
		"guides.sources.notes": "Nuestras notas sobre la presentación, con todas las fuentes",
		// The box at the end of each guide, around the address search.
		"guides.check.title": "Revisar mi vivienda",
		"guides.check.lead":  "Vea gratis cómo se compara el valor tasado de su construcción con el de viviendas similares cercanas. Usted presenta la apelación ante la <en>Board</en> por su cuenta.",

		// A township's Board of Review window, in one sentence (the guided
		// check shows it). {township}: the township's name; dates are long dates.
		// In guides.window.open: the days left to file, counting today.

		// The site's description for search engines (structured data on the
		// home and About pages).
		"guides.ld.site_desc": "Una revisión gratis de cómo se compara el valor tasado de una vivienda del Condado de Cook con el de viviendas similares, con las fechas y los pasos de apelación de la <en>Board of Review</en>.",

		// The Chicago guide's table total: all 8 City townships, or fewer when
		// the data lacks some ({n}).
		"guides.city.total_all":   "Los 8",
		"guides.city.total_these": "Estos {n}",

		// /guides/appeal-on-your-own
		"guides.appeal_on_your_own.title":     "Cómo apelar su impuesto a la propiedad en el Condado de Cook sin abogado",
		"guides.appeal_on_your_own.h1":        "Cómo apelar por su cuenta su evaluación en el Condado de Cook",
		"guides.appeal_on_your_own.desc":      "Cómo apelar por su cuenta una evaluación del Condado de Cook ante la <en>Board of Review</en>: gratis, en línea o en papel mientras su municipio está abierto. PIN, brief, foto, fechas límite.",
		"guides.appeal_on_your_own.crumb":     "Apelar por su cuenta",
		"guides.appeal_on_your_own.short":     "La presentación ante la <en>Board of Review</en> paso a paso, sin abogado: fechas, PIN, portal, evidencia, decisión.",
		"guides.appeal_on_your_own.answer":    "Usted puede apelar por su cuenta ante la <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook) una vivienda que está a su nombre, y presentar es gratis. Se presenta en línea o en papel mientras su municipio está abierto. Los pasos son: su PIN, el formulario en línea y luego un brief (escrito) con una foto de su vivienda, que se sube antes de la fecha límite para la evidencia. Una reducción baja su valor tasado, no las tasas de impuestos, y aparece en la factura del año siguiente.",
		"guides.appeal_on_your_own.source.1":  "<en>Board of Review</en>: <en>How to File an Appeal Online</en> (cómo presentar una apelación en línea) (PDF)",
		"guides.appeal_on_your_own.source.2":  "<en>Board of Review</en>: Official Rules (reglas oficiales) (Reglas 1, 5, 8, 9, 10, 13, 14, 16, 26)",
		"guides.appeal_on_your_own.source.3":  "<en>Board of Review</en>: Frequently Asked Questions (preguntas frecuentes)",
		"guides.appeal_on_your_own.source.4":  "<en>Board of Review</en>: <en>How to Present a Case</en> (cómo presentar un caso)",
		"guides.appeal_on_your_own.source.5":  "<en>Board of Review</en>: <en>How to Present a Case Based on Lack of Uniformity</en> (cómo presentar un caso basado en falta de uniformidad)",
		"guides.appeal_on_your_own.source.6":  "<en>Board of Review</en>: <en>Dates and Deadlines</en> (fechas y plazos)",
		"guides.appeal_on_your_own.source.7":  "<en>Board of Review</en>: Residential Hearings (audiencias residenciales)",
		"guides.appeal_on_your_own.source.8":  "<en>Board of Review</en>: Decision Search (búsqueda de decisiones)",
		"guides.appeal_on_your_own.source.9":  "<en>Assessor</en>: <en>File an Appeal Online</en> (<en>Correct Property Characteristics</en>: corregir las características de la propiedad)",
		"guides.appeal_on_your_own.source.10": "<en>Property Tax Appeal Board</en>: Getting Started (cómo empezar)",

		// /guides/appeal-forms
		"guides.appeal_forms.title":     "Formulario de apelación del impuesto a la propiedad en el Condado de Cook: el <en>Complaint Form</en>",
		"guides.appeal_forms.h1":        "El formulario de apelación de la <en>Cook County Board of Review</en>",
		"guides.appeal_forms.desc":      "El formulario de apelación de la <en>Board of Review</en> es el <en>Complaint Form</en> (formulario de reclamo). Preséntelo en línea como invitado o con una cuenta, o envíelo por correo o entréguelo. No por fax. Uno por propiedad.",
		"guides.appeal_forms.crumb":     "Formularios de apelación",
		"guides.appeal_forms.short":     "El <en>Complaint Form</en> de la <en>Board of Review</en>, en línea o en papel, y lo que se envía con él.",
		"guides.appeal_forms.answer":    "El formulario de apelación de la <en>Board of Review</en> (Junta de Revisión) es el <en>Complaint Form</en> (formulario de reclamo). Puede enviar por correo o entregar un formulario original en papel (no por fax), o presentarlo en línea en el portal de la <en>Board</en>, con una cuenta o como invitado. Presente un reclamo por propiedad. Presentar es gratis.",
		"guides.appeal_forms.source.1":  "<en>Cook County Board of Review</en>: Forms (formularios)",
		"guides.appeal_forms.source.2":  "<en>Board of Review</en>: 2026 <en>Complaint Form</en> (formulario de reclamo de 2026) (PDF)",
		"guides.appeal_forms.source.3":  "<en>Board of Review</en>: <en>How to File an Appeal Online</en> (cómo presentar una apelación en línea) (PDF)",
		"guides.appeal_forms.source.4":  "<en>Board of Review</en>: Official Rules (reglas oficiales)",
		"guides.appeal_forms.source.5":  "<en>Board of Review</en>: <en>Residential Appeals</en> (apelaciones residenciales)",
		"guides.appeal_forms.source.6":  "<en>Board of Review</en>: <en>How to Present a Case</en> (cómo presentar un caso)",
		"guides.appeal_forms.source.7":  "<en>Board of Review</en>: Frequently Asked Questions (preguntas frecuentes)",
		"guides.appeal_forms.source.8":  "<en>Board of Review</en>: Residential Hearings (audiencias residenciales)",
		"guides.appeal_forms.source.9":  "<en>Board of Review</en>: 2026 township open/close dates (fechas de apertura y cierre por municipio de 2026) (PDF)",
		"guides.appeal_forms.source.10": "<en>Illinois Property Tax Appeal Board</en>: Getting started (cómo empezar)",
		"guides.appeal_forms.source.11": "<en>Illinois Property Tax Appeal Board</en>: Filing (presentación)",

		// /guides/written-statement
		"guides.written_statement.title":    "Carta de apelación del impuesto a la propiedad en el Condado de Cook y plantilla",
		"guides.written_statement.h1":       "Su carta de apelación: la declaración que la <en>Board of Review</en> llama brief",
		"guides.written_statement.desc":     "La <en>Board of Review</en> llama brief (escrito) a la declaración escrita. La Regla 14(A) la exige, con una foto a color del frente. Qué pide, y una plantilla para llenar.",
		"guides.written_statement.crumb":    "Declaración escrita",
		"guides.written_statement.short":    "Lo que la Regla 14(A) pide que incluya un brief, una plantilla de los hechos para llenar y cómo subirla.",
		"guides.written_statement.answer":   "Lo que la gente llama carta de apelación, la <en>Board of Review</en> (Junta de Revisión) lo llama brief (escrito). Su Regla 14(A) exige uno de cada parte, con una foto a color del frente de la vivienda tomada en los últimos 12 meses. La página de formularios de la <en>Board</en> no tiene un modelo. Abajo hay una plantilla de los hechos para llenar. Se sube con su evidencia antes de la fecha límite para la evidencia.",
		"guides.written_statement.source.1": "<en>Board of Review</en> official rules (reglas oficiales) (Regla 14)",
		"guides.written_statement.source.2": "<en>Board of Review</en> forms (formularios)",
		"guides.written_statement.source.3": "<en>Board of Review</en> frequently asked questions (preguntas frecuentes)",
		"guides.written_statement.source.4": "<en>How to Present a Case Based on Lack of Uniformity</en> (cómo presentar un caso basado en falta de uniformidad)",
		"guides.written_statement.source.5": "<en>How to Present a Case</en> (cómo presentar un caso)",
		"guides.written_statement.source.6": "<en>How to File an Appeal Online</en> (cómo presentar una apelación en línea) (PDF de la <en>Board of Review</en>)",
		"guides.written_statement.source.7": "2026 township open and close dates (fechas de apertura y cierre por municipio de 2026) (PDF de la <en>Board of Review</en>)",
		"guides.written_statement.source.8": "2026 Attorney Presentation (presentación de 2026 para abogados) (PDF de la <en>Board of Review</en>)",

		// /guides/evidence
		"guides.evidence.title":    "Evidencia para apelar el impuesto a la propiedad en el Condado de Cook",
		"guides.evidence.h1":       "Qué evidencia enviar a la <en>Board of Review</en>",
		"guides.evidence.desc":     "La <en>Board of Review</en> exige un brief (escrito) y una foto a color del frente de su vivienda de los últimos 12 meses. Las viviendas similares son opcionales. Vence en la fecha límite para la evidencia.",
		"guides.evidence.crumb":    "Evidencia y fotos",
		"guides.evidence.short":    "La foto obligatoria, las viviendas similares, la evidencia para cada motivo y cuándo vence.",
		"guides.evidence.answer":   "La Regla 14(A) de la <en>Board of Review</en> (Junta de Revisión) exige un brief (escrito) como parte de su evidencia, con una foto a color del frente de su vivienda tomada en los últimos 12 meses. Las viviendas comparables son opcionales cuando presenta en línea. Los analistas de la <en>Board</en> buscan las suyas, y su página sobre uniformidad sugiere de 3 a 5 de su vecindario y su clase si usted las trae. Todo vence en la fecha límite para la evidencia de su municipio.",
		"guides.evidence.source.1": "<en>Board of Review Official Rules</en> (reglas oficiales) (Reglas 14, 18)",
		"guides.evidence.source.2": "<en>How to Present a Case</en> (cómo presentar un caso)",
		"guides.evidence.source.3": "<en>How to Present a Case Based on Lack of Uniformity</en> (cómo presentar un caso basado en falta de uniformidad)",
		"guides.evidence.source.4": "<en>Board of Review FAQ</en> (preguntas frecuentes)",
		"guides.evidence.source.5": "<en>How to File an Appeal Online</en> (cómo presentar una apelación en línea) (PDF)",
		"guides.evidence.source.6": "2026 township open/close dates (fechas de apertura y cierre por municipio de 2026) (PDF)",
		"guides.evidence.source.7": "2026 Attorney Presentation (presentación de 2026 para abogados) (PDF)",

		// /guides/board-of-review-vs-assessor.
		"guides.board_of_review_vs_assessor.title":      "Apelaciones ante la <en>Board of Review</en> frente al <en>Assessor</en> en el Condado de Cook",
		"guides.board_of_review_vs_assessor.h1":         "Apelar ante la <en>Board of Review</en> o ante el <en>Assessor</en>: en qué se diferencian, y cómo presentar ante ambos",
		"guides.board_of_review_vs_assessor.desc":       "El <en>Cook County Assessor</en> (Tasador del Condado de Cook) y la <en>Board of Review</en> (Junta de Revisión) reciben apelaciones separadas cada año fiscal. La <en>Board</en> no está obligada por lo que decida el <en>Assessor</en> y fija el valor final del condado.",
		"guides.board_of_review_vs_assessor.crumb":      "<en>Board of Review</en> frente al <en>Assessor</en>",
		"guides.board_of_review_vs_assessor.short":      "Dos oficinas, dos apelaciones: el orden, cómo presentar ante ambas y qué sigue después de la <en>Board</en>.",
		"guides.board_of_review_vs_assessor.answer":     "El <en>Assessor</en> (Tasador) y la <en>Board of Review</en> (Junta de Revisión) son oficinas separadas, y cada una recibe su propia apelación en el mismo año fiscal. Primero el <en>Assessor</en> evalúa su municipio, y luego la <en>Board</en> lo abre para apelaciones. Las preguntas frecuentes de la <en>Board</en> no ponen la apelación ante el <en>Assessor</en> como un paso previo. La decisión de la <en>Board</en> fija el valor final del condado para ese año.",
		"guides.board_of_review_vs_assessor.faq.1.q":    "¿Tengo que apelar ante el <en>Assessor</en> antes de la <en>Board of Review</en>?",
		"guides.board_of_review_vs_assessor.faq.1.a":    "Las preguntas frecuentes de la <en>Board</en> no mencionan ese paso, y dicen que usted no queda en desventaja si el <en>Assessor</en> concedió o negó una solicitud para reducir el valor tasado.",
		"guides.board_of_review_vs_assessor.faq.1.more": "Más detalles en <link>cómo presentar en las dos oficinas</link>.",
		"guides.board_of_review_vs_assessor.faq.2.q":    "¿Puedo apelar ante la <en>Board</en> después de que el <en>Assessor</en> me dio una reducción?",
		"guides.board_of_review_vs_assessor.faq.2.a":    "Sí. Las preguntas frecuentes de la <en>Board</en> responden a esta pregunta con \"Yes.\" (Sí).",
		"guides.board_of_review_vs_assessor.faq.2.more": "Más detalles en <link>cómo presentar en las dos oficinas</link>.",
		"guides.board_of_review_vs_assessor.faq.3.q":    "¿Puedo apelar un año anterior ante la <en>Board of Review</en>?",
		"guides.board_of_review_vs_assessor.faq.3.a":    "No. Las preguntas frecuentes de la <en>Board</en> dicen que, por ley, su jurisdicción se limita al año en curso, y una exención que faltó en una factura pasada se tramita con un <en>Certificate of Error</en> (Certificado de Error) ante el <en>Assessor</en>.",
		"guides.board_of_review_vs_assessor.faq.3.more": "Más detalles en <link>años pasados y exenciones que faltaron</link>.",
		"guides.board_of_review_vs_assessor.faq.4.q":    "¿Qué sigue después de la decisión de la <en>Board of Review</en>?",
		"guides.board_of_review_vs_assessor.faq.4.a":    "Si no está de acuerdo, puede pedir a la <en>Board</en> una nueva revisión (re-review) dentro de los {days} días siguientes a la fecha impresa en la carta de decisión (la Regla 26 de la <en>Board</en> no dice si son días calendario o hábiles), o apelar ante la PTAB dentro de los {ptab_days} días siguientes a la decisión escrita de la <en>Board</en>.",
		"guides.board_of_review_vs_assessor.faq.4.more": "Más detalles en <link>el orden, en un año fiscal</link>.",
		"guides.board_of_review_vs_assessor.source.1":   "<en>Board of Review</en>: Frequently asked questions (preguntas frecuentes)",
		"guides.board_of_review_vs_assessor.source.2":   "<en>Board of Review</en>: Dates and deadlines (fechas y plazos)",
		"guides.board_of_review_vs_assessor.source.3":   "<en>Board of Review</en>: How to present a case (cómo presentar un caso)",
		"guides.board_of_review_vs_assessor.source.4":   "<en>Board of Review</en>: <en>How to File an Appeal Online</en> (cómo presentar una apelación en línea) (PDF)",
		"guides.board_of_review_vs_assessor.source.5":   "<en>Board of Review</en>: Official rules (reglas oficiales)",
		"guides.board_of_review_vs_assessor.source.6":   "<en>Assessor</en>: Assessment calendar and deadlines (calendario y plazos de evaluación)",
		"guides.board_of_review_vs_assessor.source.7":   "<en>Assessor</en>: File an appeal online (presentar una apelación en línea)",
		"guides.board_of_review_vs_assessor.source.8":   "<en>Assessor</en>: <en>Certificates of Error</en> (Certificados de Error)",
		"guides.board_of_review_vs_assessor.source.9":   "<en>Property Tax Appeal Board</en>: Getting started (cómo empezar)",

		// /guides/chicago-2027-reassessment
		"guides.chicago_2027_reassessment.title":    "Reevaluación de Chicago en 2027: apelaciones del impuesto a la propiedad en el Condado de Cook",
		"guides.chicago_2027_reassessment.h1":       "Chicago se reevalúa en 2027: qué significa para una apelación",
		"guides.chicago_2027_reassessment.desc":     "El <en>Cook County Assessor</en> (Tasador del Condado de Cook) reevalúa los 8 municipios de Chicago en 2027. Los propietarios reciben un aviso con la fecha límite para apelar ante el <en>Assessor</en>, y luego abre la <en>Board of Review</en> (Junta de Revisión).",
		"guides.chicago_2027_reassessment.crumb":    "Chicago en 2027",
		"guides.chicago_2027_reassessment.short":    "Los 8 municipios de la ciudad, el aviso del <en>Assessor</en>, luego la <en>Board</en>, y lo que cubre nuestra revisión.",
		"guides.chicago_2027_reassessment.answer":   "El <en>Cook County Assessor</en> (Tasador del Condado de Cook) reevalúa los 8 municipios de la ciudad de Chicago en 2027, como lo hace cada tres años (la última vez fue en 2024). Cuando abre un municipio de la ciudad, los propietarios reciben por correo un Reassessment Notice (aviso de reevaluación) con el último día para presentar una apelación ante el <en>Assessor</en>. Después del <en>Assessor</en>, la <en>Board of Review</en> (Junta de Revisión) abre el municipio para sus propias apelaciones. Ninguna de las dos oficinas ha publicado todavía un período de apelación para 2027 (revisado el 8 de diciembre de 2026).",
		"guides.chicago_2027_reassessment.faq.1.q":  "¿Se reevalúa Chicago en 2027?",
		"guides.chicago_2027_reassessment.faq.1.a":  "Sí. El <en>Cook County Assessor</en> indica que los años de reevaluación de la ciudad de Chicago son 2024 y 2027, y reevalúa cada parte del condado una vez cada tres años.",
		"guides.chicago_2027_reassessment.faq.2.q":  "¿Cuándo abren las apelaciones de 2027 en Chicago?",
		"guides.chicago_2027_reassessment.faq.2.a":  "Ni el <en>Assessor</en> ni la <en>Board of Review</en> han publicado todavía un período de apelación de 2027 para ningún municipio (revisado el 8 de diciembre de 2026). En un año de reevaluación, el <en>Assessor</en> envía por correo a cada propietario un aviso cuando abre el municipio, con el último día para presentar impreso en él.",
		"guides.chicago_2027_reassessment.faq.3.q":  "¿Puedo apelar ante la <en>Board of Review</en> si apelé ante el <en>Assessor</en>?",
		"guides.chicago_2027_reassessment.faq.3.a":  "Sí. Las preguntas frecuentes de la <en>Board</en> dicen que no está obligada por la determinación final del <en>Assessor</en> y que usted no queda en desventaja si el <en>Assessor</en> concedió o negó una solicitud para reducir el valor tasado.",
		"guides.chicago_2027_reassessment.source.1": "<en>Assessor</en>: Cook County property tax system (sistema de impuestos a la propiedad del Condado de Cook) (tríadas y años de reevaluación)",
		"guides.chicago_2027_reassessment.source.2": "<en>Assessor</en>: Cook County township assessors (tasadores de los municipios)",
		"guides.chicago_2027_reassessment.source.3": "<en>Assessor</en>: Assessment calendar and deadlines (calendario y plazos de evaluación)",
		"guides.chicago_2027_reassessment.source.4": "<en>Assessor</en>: Appeals (apelaciones)",
		"guides.chicago_2027_reassessment.source.5": "<en>Assessor</en>: Residential appeals (apelaciones residenciales)",
		"guides.chicago_2027_reassessment.source.6": "<en>Board of Review</en>: Frequently asked questions (preguntas frecuentes)",

		// /guides/after-you-file
		"guides.after_you_file.title":      "Después de presentar una apelación ante la <en>Cook County Board of Review</en>",
		"guides.after_you_file.h1":         "Después de presentar: audiencia, decisión y su factura de impuestos",
		"guides.after_you_file.desc":       "Las decisiones de la <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook) llegan de 8 a 16 semanas después de que cierra su municipio. Cómo revisar el estado, la audiencia opcional por teléfono, la nueva revisión y las fechas límite de la PTAB.",
		"guides.after_you_file.crumb":      "Después de presentar",
		"guides.after_you_file.short":      "Cuánto tarda una decisión, cómo revisar el estado, la audiencia, el pago de su factura y qué sigue.",
		"guides.after_you_file.answer":     "La <en>Board of Review</en> (Junta de Revisión) dice que las decisiones llegan de 8 a 16 semanas después de la fecha límite de presentación de su municipio. Se envían por correo electrónico y por correo postal si presentó con una cuenta, y solo por correo postal si presentó como invitado. Puede revisar el estado en la búsqueda de decisiones de la <en>Board</en>.",
		"guides.after_you_file.faq.1.q":    "¿Una reducción bajará mi factura de impuestos?",
		"guides.after_you_file.faq.1.a":    "Una reducción baja su valor tasado, y las preguntas frecuentes de la <en>Board</en> dicen que muchos otros factores, como las exenciones, los gravámenes fiscales locales y las tasas de impuestos, también deciden el monto de su factura.",
		"guides.after_you_file.faq.1.more": "Más detalles en <link>de la presentación a su factura de impuestos</link>.",
		"guides.after_you_file.faq.2.q":    "Se me pasó el período de mi municipio. ¿Puedo apelar un año pasado?",
		"guides.after_you_file.faq.2.a":    "No. Las preguntas frecuentes de la <en>Board</en> dicen que, por ley, su jurisdicción se limita al año en curso.",
		"guides.after_you_file.faq.3.q":    "¿Puedo apelar ante la <en>Board</en> si el <en>Assessor</en> ya me dio una reducción?",
		"guides.after_you_file.faq.3.a":    "Sí. Las preguntas frecuentes de la <en>Board</en> dicen que no está obligada por la determinación final del <en>Assessor</en> y que usted no queda en desventaja si el <en>Assessor</en> le concedió o le negó una reducción.",
		"guides.after_you_file.faq.4.q":    "¿La <en>Board of Review</en> cobra por presentar?",
		"guides.after_you_file.faq.4.a":    "No. Las preguntas frecuentes de la <en>Board</en> dicen que presentar es gratis y que su personal le ayudará con cualquier parte de su apelación.",
		"guides.after_you_file.source.1":   "<en>How to File an Appeal Online</en> (cómo presentar una apelación en línea) (PDF de la <en>Board of Review</en>)",
		"guides.after_you_file.source.2":   "Residential hearings (audiencias residenciales) (<en>Board of Review</en>)",
		"guides.after_you_file.source.3":   "Frequently asked questions (preguntas frecuentes) (<en>Board of Review</en>)",
		"guides.after_you_file.source.4":   "<en>Board of Review</en> official rules (reglas oficiales)",
		"guides.after_you_file.source.5":   "How to present a case (cómo presentar un caso) (<en>Board of Review</en>)",
		"guides.after_you_file.source.6":   "<en>Board of Review</en> decision search (búsqueda de decisiones)",
		"guides.after_you_file.source.7":   "2026 re-review and decision dates (fechas de nueva revisión y de decisión de 2026) (PDF de la <en>Board of Review</en>)",
		"guides.after_you_file.source.8":   "2025 re-review and decision dates (fechas de nueva revisión y de decisión de 2025) (PDF de la <en>Board of Review</en>)",
		"guides.after_you_file.source.9":   "2026 township open and close dates (fechas de apertura y cierre por municipio de 2026) (PDF de la <en>Board of Review</en>)",
		"guides.after_you_file.source.10":  "Getting started (cómo empezar) (<en>Property Tax Appeal Board</en>)",
		"guides.after_you_file.source.11":  "Filing an appeal (cómo presentar una apelación) (<en>Property Tax Appeal Board</en>)",
		"guides.after_you_file.source.12":  "<en>Property Tax Appeal Board</en> (página de la <en>Board of Review</en>)",

		// /guides/missing-exemption
		"guides.missing_exemption.title":    "Exención de propietario de vivienda que faltó en el Condado de Cook: <en>Certificate of Error</en>",
		"guides.missing_exemption.h1":       "Una exención que falta en su factura de impuestos",
		"guides.missing_exemption.desc":     "Una exención que faltó en una factura de impuestos pasada del Condado de Cook se corrige con el <en>Certificate of Error</en> (Certificado de Error) del <en>Assessor</en>, no con una apelación ante la <en>Board of Review</en>. Años fiscales en la lista: de 2025 a 2022.",
		"guides.missing_exemption.crumb":    "Exención que falta",
		"guides.missing_exemption.short":    "Una exención que faltó en una factura pasada se corrige con el <en>Certificate of Error</en> del <en>Assessor</en>, no ante la <en>Board</en>.",
		"guides.missing_exemption.answer":   "Si falta una exención en una factura de impuestos que ya se emitió, el <en>Cook County Assessor</en> (Tasador del Condado de Cook) puede cambiar la factura con un <en>Certificate of Error</en> (Certificado de Error). Una apelación ante la <en>Board of Review</en> (Junta de Revisión) no puede hacerlo. Para exenciones que faltan, la página del <en>Assessor</en> incluye los años fiscales 2025, 2024, 2023 y 2022 (revisado el 30 de noviembre de 2026).",
		"guides.missing_exemption.source.1": "<en>Cook County Assessor</en>: <en>Certificates of Error</en> (Certificados de Error)",
		"guides.missing_exemption.source.2": "<en>Cook County Board of Review</en>: Frequently asked questions (preguntas frecuentes)",
		"guides.missing_exemption.source.3": "<en>Cook County Board of Review</en>: Decision search (búsqueda de decisiones)",
	})
}
