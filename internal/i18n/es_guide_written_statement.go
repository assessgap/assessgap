package i18n

// The written statement guide's body (/guides/written-statement). The
// fill-in template's words in [brackets] are blanks the reader replaces:
// translate them, keeping the brackets. Text in " " quotes the Board's rules
// or FAQ. <ext> wraps an official link (it opens in a new tab); <link> wraps
// a link on this site. The doubled spaces after some links are as the
// English page has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Es, Catalog{
		// Section headings.
		"guide.written_statement.template.title": "Una plantilla de los hechos para llenar",
		"guide.written_statement.asks.title":     "Lo que pide la <en>Board</en>",
		"guide.written_statement.hand_in.title":  "Cómo entregarla",

		"guide.written_statement.template.p1": "Esta plantilla presenta los hechos en el orden en que los enumera la Regla 14(A). Reemplace todo lo que está entre [corchetes].",
		// The fill-in template, one line each, in the order Rule 14(A) lists
		// the facts. h_* are its small headings.
		"guide.written_statement.template.statement":       "Declaración para la <en>Board of Review</en> (Junta de Revisión), sesión de [año fiscal]",
		"guide.written_statement.template.pin":             "PIN: [PIN de 14 dígitos]",
		"guide.written_statement.template.property":        "Propiedad: [dirección], municipio de [municipio]",
		"guide.written_statement.template.complaint":       "Número de reclamo (complaint number): [su número de reclamo, cuando lo tenga]",
		"guide.written_statement.template.h_property":      "La propiedad",
		"guide.written_statement.template.characteristics": "[Clase], [pies cuadrados de la construcción] pies cuadrados, construida en [año], [dormitorios] dormitorios, [baños] baños, según el registro del <en>Assessor</en>.",
		"guide.written_statement.template.h_history":       "Historial de valores tasados",
		"guide.written_statement.template.history":         "[año fiscal]: [terreno], [construcción], [total] de valor tasado",
		"guide.written_statement.template.history_earlier": "[año fiscal anterior]: [terreno], [construcción], [total] de valor tasado",
		"guide.written_statement.template.h_reasons":       "Motivos",
		"guide.written_statement.template.reasons":         "[Sus motivos, en sus propias palabras]",
		"guide.written_statement.template.h_similar":       "Viviendas similares (opcional)",
		"guide.written_statement.template.similar":         "[Para cada vivienda similar: dirección, PIN y valor tasado del terreno, de la construcción y total]",
		"guide.written_statement.template.similar_record":  "[Para cada vivienda similar: su registro de propiedad impreso del sitio del <en>Assessor</en>, adjunto]",
		"guide.written_statement.template.report":          "[Si adjunta el informe de evidencia:] Estas viviendas aparecen en el informe de evidencia adjunto, del [fecha].",
		"guide.written_statement.template.h_photo":         "Foto",
		"guide.written_statement.template.photo":           "Exhibit A: foto a color del frente de la propiedad, tomada el [fecha].",
		"guide.written_statement.template.signed":          "Firma: [su nombre], [fecha]",
		// A small heading over the list of sources.
		"guide.written_statement.template.sources":     "De dónde salen los hechos",
		"guide.written_statement.template.sources_pin": "Su PIN: su factura de impuestos o la <ext>búsqueda por dirección del <en>Assessor</en></ext>",
		// <link>: the check on this page, by its heading "Check my home".
		"guide.written_statement.template.sources_similar": "Viviendas similares: la <ext>página de uniformidad</ext>  de la <en>Board</en> pide la dirección, el PIN y el valor tasado de cada vivienda, con terreno, construcción y total, y lo mismo para la suya. Incluir viviendas similares es opcional; los analistas de la <en>Board</en> buscan las suyas. Nuestro informe de evidencia gratis (<link>Revisar mi vivienda</link>) enumera las viviendas más parecidas a la suya, ya sea que tengan un valor tasado más bajo o más alto, con estos números.",
		"guide.written_statement.template.more":            "Más sobre qué adjuntar: <link>evidencia para su apelación</link>.",

		"guide.written_statement.asks.p1":  "La Regla 14(A) de la <en>Board</en> dice que cada parte presenta un brief (escrito) como parte de su evidencia. Esa es la declaración escrita.",
		"guide.written_statement.asks.p2":  "La regla recomienda mucho que el brief de un contribuyente incluya:",
		"guide.written_statement.asks.li1": "un resumen de las características o una descripción de la propiedad",
		"guide.written_statement.asks.li2": "el historial de valores tasados, incluido el año fiscal actual",
		"guide.written_statement.asks.li3": "los motivos de la reducción que pide y la evidencia de valor en la que se basa",
		// {condo_photo}: the sentence guide.written_statement.condo_photo.
		"guide.written_statement.asks.photo":       "Una parte es obligatoria: una foto a color del frente de la vivienda, tomada en los últimos 12 meses, que muestre su estado en la fecha de gravamen (lien date). Puede ir en el cuerpo del brief o adjuntarse como anexo. Las preguntas frecuentes (FAQ) de la <en>Board</en> piden que la fecha de la foto esté bien marcada. {condo_photo}",
		"guide.written_statement.asks.signed":      `Las FAQ también animan a quienes agregan evidencia a presentar "a signed statement setting forth the reasons why they believe their property is over-assessed." (una declaración firmada que explique por qué creen que su propiedad tiene un valor tasado excesivo).`,
		"guide.written_statement.asks.not_covered": "La lista de la regla también menciona argumentos legales, jurisprudencia y leyes. No cubrimos eso, y no escribimos la declaración por usted.",
		// A fold's summary; it opens the rule's text.
		"guide.written_statement.asks.fold":       "Lo que dice la regla",
		"guide.written_statement.asks.rule_intro": "La Regla 14(A), de las reglas oficiales de la <en>Board</en>:",
		// The Board's Rule 14(A), quoted word for word.
		"guide.written_statement.asks.rule_a": `"All parties shall submit a brief as part of their evidence. In the brief, it is highly recommended that the Taxpayer provide a Summary of the Characteristics/Description of the Subject; Assessment History including the current Tax Year; the Rationale of the Requested Relief and the Valuation Evidence relied upon for said request including any and all legal arguments and the caselaw and/or statutes relied upon. The brief shall include a color photo of the front of the subject property taken within the previous twelve months that accurately shows the condition of the property as of the lien date." (Todas las partes presentarán un brief como parte de su evidencia. En el brief, se recomienda mucho que el contribuyente incluya un resumen de las características o una descripción de la propiedad; el historial de valores tasados, incluido el año fiscal actual; los motivos de la reducción pedida y la evidencia de valor en la que se basa, incluidos todos los argumentos legales y la jurisprudencia o las leyes en que se apoya. El brief incluirá una foto a color del frente de la propiedad, tomada en los doce meses anteriores, que muestre con precisión el estado de la propiedad en la fecha de gravamen.)`,
		// The rule's note, quoted word for word.
		"guide.written_statement.asks.rule_note": `"Note: The color photo can either be included in the body of the brief or attached as an Exhibit." (Nota: la foto a color puede ir en el cuerpo del brief o adjuntarse como anexo.)`,
		"guide.written_statement.asks.rule_b":    "La Regla 14(B), el <en>Historical Summary Form</en> (formulario de resumen histórico), es para propiedades que generan ingresos, que no sean viviendas de clase 2. Esa excepción cubre solo el formulario, no el brief.",
		// <ext>: the Board's rules, by their official title.
		"guide.written_statement.asks.full_text": "Lea el texto completo: <ext><en>Board of Review</en> official rules</ext> (reglas oficiales)",
		// A condo owner's question about the rule's photo: the same words as
		// bor.CondoPhoto, which the guided check uses. Plain text (no tags).
		"guide.written_statement.condo_photo": "Para un condominio, las reglas de la <en>Board</en> no dicen si se trata del frente del edificio o de la unidad. El personal de la <en>Board</en> ayuda con cualquier parte de una apelación: (312) 603-5542.",

		// Numbered steps. {appeal_type}: the portal's appeal type, in English
		// ("Property Over-Assessed").
		"guide.written_statement.hand_in.step1": "Mientras su municipio esté abierto, presente su reclamo en el <ext>portal de apelaciones de la <en>Board</en></ext>  y elija “{appeal_type}”. Su número de reclamo es el comprobante de que presentó. Las fechas de su municipio están en nuestra página de <link>fechas de apelación por municipio</link>.",
		"guide.written_statement.hand_in.step2": "Después de enviar, suba la declaración con el resto de su evidencia. La charla de 2026 de la <en>Board</en> para abogados dice que se deben tachar los números de Seguro Social y los números de cuenta (deje solo los últimos 4 dígitos), y que todo lo que se presenta está sujeto a solicitudes de registros públicos (FOIA).",
		"guide.written_statement.hand_in.step3": "Súbala antes de la fecha límite para la evidencia, unos 10 días después del cierre de su municipio. La <ext>página de fechas y plazos</ext>  de la <en>Board</en> la indica. La <en>Board</en> no acepta evidencia tardía, y una audiencia no extiende la fecha límite.",
		"guide.written_statement.hand_in.next":  "Lo que pasa después: <link>después de presentar</link>.",
	})
}
