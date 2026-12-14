package i18n

// The home page.
func init() {
	add(Es, Catalog{
		// The page's tab title and search-result description.
		"home.title": "Revisión gratuita para apelar el impuesto a la propiedad en el Condado de Cook",
		"home.desc":  "¿Es el valor tasado de su vivienda en el Condado de Cook más alto que el de sus vecinos? Compare el valor tasado de su vivienda con viviendas similares cercanas. Gratis, con datos públicos del condado.",
		// The small line above the headline.
		"home.eyebrow": "Gratis, sin inscribirse",
		// The headline. <gap> wraps the word that says "higher".
		"home.h1":   "¿Tiene su vivienda un valor tasado <gap>más alto</gap> por pie cuadrado que viviendas similares cercanas?",
		"home.lead": "Comparamos el valor tasado por pie cuadrado de su construcción con viviendas similares de su vecindario, con los propios datos del condado. El terreno no cuenta: el <en>Assessor</en> (Tasador) valora el terreno a una sola tasa para todo el vecindario.",

		// The sample chart beside the headline (made-up dots, no real home).
		"home.sample.caption": "Valor tasado de la construcción por pie²",
		"home.sample.label":   "Vecindario de muestra",
		"home.sample.alt":     "Ilustración: la construcción de una vivienda tiene un valor tasado por encima de la mediana de viviendas similares; la distancia entre ambos es la diferencia.",
		"home.sample.median":  "Mediana",
		"home.sample.yours":   "Su vivienda",

		// Three figures, each a big number over a line and a source.
		// {years} is "2021–2024".
		"home.facts.label":         "Datos de la <en>Board of Review</en>",
		"home.stat.rate":           "de los propietarios de viviendas que apelaron por su cuenta ante la <en>Board of Review</en> (Junta de Revisión), {years}, obtuvieron una reducción del valor tasado, de cualquier tamaño",
		"home.stat.rate_source":    "Decisiones de la <en>Board of Review</en> sobre viviendas que no son condominios, de los datos abiertos del Condado de Cook",
		"home.stat.appeals":        "apelaciones de propietarios de viviendas en nuestros datos, presentadas sin abogado",
		"home.stat.appeals_source": "<en>Board of Review</en>, {years}",
		// The big number for a count in thousands: {n} is 82 for 82,000.
		"home.stat.thousands":  "{n} mil",
		"home.stat.free":       "Gratis",
		"home.stat.free_label": "para presentar ante la <en>Board of Review</en>. No necesita abogado.",
		// The caveat after the past-appeal rate.

		"home.township.h2":   "Busque su municipio",
		"home.township.body": "Cuándo abre cada uno de los 38 municipios del condado para apelaciones ante la <en>Board of Review</en>, una vez que la <en>Board</en> publica las fechas.",

		// The three steps. {n} is "01".
		"home.step":        "Paso {n}:",
		"home.step1.title": "Busque su vivienda",
		"home.step1.body":  "Busque por dirección o PIN. Traemos su valor tasado y sus detalles de los datos públicos del <en>Assessor</en>.",
		"home.step2.title": "Vea cómo se compara",
		"home.step2.body":  "Buscamos viviendas similares en su vecindario, parecidas en tamaño, antigüedad y estilo, y comparamos el valor tasado por pie cuadrado de cada construcción.",
		"home.step3.title": "Presente la apelación por su cuenta",
		"home.step3.body":  "Si viviendas similares tienen un valor tasado más bajo, puede apelar ante la <en>Board of Review</en> por su cuenta, gratis. Nuestro informe de evidencia (en inglés) muestra las más cercanas, con valor más bajo y más alto.",
		"home.faq_link":    "Preguntas frecuentes",

		// The question at the end. Cook Viewer is the county's map site.
		"home.question.label": "Una pregunta frecuente",
		"home.question.h3":    "¿Por qué no usar Cook Viewer, o dejar que la <en>Board</en> elija las comparables?",
		"home.question.body":  "Cook Viewer y el sitio del <en>Assessor</en> muestran una vivienda a la vez. No necesita una lista de otras viviendas para apelar. Los analistas de la <en>Board</en> buscan las suyas para cada apelación, pero usted no las ve antes de decidir si presenta. Nosotros buscamos las viviendas similares y le mostramos primero cómo se compara la suya.",
	})
}
