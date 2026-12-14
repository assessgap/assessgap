package i18n

// The evidence guide's body (/guides/evidence). Names in " " are the Board's
// own (a page title, its words quoted): keep them in English. <ext> wraps an
// official link (it opens in a new tab); <link> and <link2> wrap links on
// this site. The doubled spaces before some links are as the English page
// has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Es, Catalog{
		// Section headings.
		"guide.evidence.photo.title":         "La foto que las reglas exigen en su brief",
		"guide.evidence.similar_homes.title": "Viviendas similares para una apelación por uniformidad",
		"guide.evidence.by_ground.title":     "Lo que la <en>Board</en> indica para cada motivo",
		"guide.evidence.deadline.title":      "Cuándo vence la evidencia",

		"guide.evidence.photo.p1":  "La Regla 14(A) de la <en>Board of Review</en> (Junta de Revisión) dice que cada parte presenta un brief (escrito) como parte de su evidencia. El brief tiene que incluir una foto a color del frente de su vivienda:",
		"guide.evidence.photo.li1": "Tomada en los últimos 12 meses.",
		"guide.evidence.photo.li2": "Que muestre el estado de la vivienda en la fecha de gravamen (lien date).",
		"guide.evidence.photo.li3": "Marcada con la fecha en que se tomó (las preguntas frecuentes (FAQ) de la <en>Board</en> dicen que en el reverso de una foto impresa).",
		"guide.evidence.photo.p2":  `La foto puede ir en el cuerpo del brief o adjuntarse como anexo. Las FAQ dicen que las fotos de viviendas comparables son "strongly encouraged" (muy recomendadas). Para el resto del brief, vea la guía <link>Declaración escrita</link>.`,

		"guide.evidence.similar_homes.p1": "Cuando presenta en línea, incluir viviendas comparables es opcional. Los analistas de la <en>Board</en> buscan las suyas de todos modos. Si usted las incluye, la página de uniformidad de la <en>Board</en> sugiere de 3 a 5 y explica cómo elegirlas.",
		// Numbered steps for picking similar homes. "2-03" is a class code.
		"guide.evidence.similar_homes.step1": "Use viviendas de su vecindario con el mismo código de clase que la suya (una 2-03 se compara con otras 2-03). La página prefiere su misma cuadra, o una o dos cuadras más allá.",
		"guide.evidence.similar_homes.step2": "Busque viviendas parecidas a la suya en tamaño, tipo de construcción, antigüedad, materiales y estado general.",
		"guide.evidence.similar_homes.step3": "Para cada vivienda, divida el valor tasado de la construcción entre los pies cuadrados de la construcción. El resultado es el valor tasado de la construcción por pie cuadrado de esa vivienda, el número que compara la <en>Board</en>.",
		"guide.evidence.similar_homes.step4": "Debajo de la foto de cada vivienda, escriba su dirección, su PIN y su valor tasado, con los montos del terreno y de la construcción y el total. Haga lo mismo para su propia vivienda.",
		// CookViewer is the county's map's name.
		"guide.evidence.similar_homes.p2": "Las FAQ de la <en>Board</en> recomiendan CookViewer, el mapa del condado, para buscar viviendas comparables  <ext>en cookcountypropertyinfo.com</ext> . El personal de la <en>Board</en> también puede ayudarle a encontrarlas.",
		// <link>: the check on this page; <link2>: How it works.
		"guide.evidence.similar_homes.p3": "Nuestra <link>revisión</link> hace la misma comparación por pie cuadrado. Cuando suficientes viviendas similares tienen un valor tasado más bajo que la suya, ofrece un PDF gratis (en inglés) que pone su vivienda junto a las viviendas más similares, ya sea que tengan un valor tasado más bajo o más alto. <link2>Cómo funciona</link2>.",

		// "How to Present a Case" is the title of the Board's page.
		"guide.evidence.by_ground.p1": `La página "<en>How to Present a Case</en>" (cómo presentar un caso) de la <en>Board</en> nombra cinco motivos comunes para quienes presentan por su cuenta. Cuál corresponde, si alguno, lo decide usted.`,
		// A fold's summary; it opens a table of the grounds.
		"guide.evidence.by_ground.fold": "Evidencia por motivo, según la página de la <en>Board</en>",
		// The table's column heads.
		"guide.evidence.by_ground.th_ground": "Motivo",
		"guide.evidence.by_ground.th_lists":  "Lo que indica la <en>Board</en>",
		// The table's rows: a ground of appeal, then the evidence the Board lists for it.
		"guide.evidence.by_ground.uniformity":       "Falta de uniformidad",
		"guide.evidence.by_ground.uniformity_lists": "Viviendas similares de su vecindario y su clase, comparadas por valor tasado de la construcción por pie cuadrado",
		"guide.evidence.by_ground.purchase":         "Compra reciente",
		"guide.evidence.by_ground.purchase_lists":   "Sus documentos de cierre, para una compra entre partes independientes en los últimos 3 años",
		"guide.evidence.by_ground.sales":            "Ventas recientes de viviendas similares",
		"guide.evidence.by_ground.sales_lists":      "Ventas de viviendas similares en los últimos 3 años",
		"guide.evidence.by_ground.factual":          "Error de hecho",
		"guide.evidence.by_ground.factual_lists":    "Un plano de agrimensura, una carta de un arquitecto certificado o un dibujo de un arquitecto (por ejemplo, para la superficie en pies cuadrados del área habitable)",
		"guide.evidence.by_ground.special":          "Circunstancias especiales",
		"guide.evidence.by_ground.special_lists":    "Incendio, inundación, demolición u otra cosa imprevisible que dejó la vivienda inhabitable",
		"guide.evidence.by_ground.rule18":           "Sea cual sea el motivo, la Regla 18 de la <en>Board</en> dice que una compra dentro de los 3 años de la fecha de gravamen debe declararse, con los documentos de la venta.",

		"guide.evidence.deadline.p1": "Cuando presenta en línea, sube la evidencia después de enviar la apelación, en el  <ext>portal de apelaciones</ext>  de la <en>Board</en>.",
		// <link>: appeal dates on this site; <ext>: the Board's own dates page.
		"guide.evidence.deadline.p2": "Vence en la fecha límite para la evidencia de su municipio, unos 10 días después del cierre del municipio. La <en>Board</en> no acepta evidencia tardía, y pedir una audiencia no extiende la fecha límite. Busque la suya en <link>fechas de apelación por municipio</link> o en  <ext>la página de fechas de la <en>Board</en></ext> .",
		// A fold's summary.
		"guide.evidence.deadline.fold":    "Antes de subir",
		"guide.evidence.deadline.before1": "La charla de 2026 de la <en>Board</en> para abogados pide quitar los datos personales de los documentos: números de Seguro Social o de identificación fiscal, y todos los dígitos de los números de cuenta menos los últimos 4.",
		"guide.evidence.deadline.before2": "También dice que todo lo que presentan los contribuyentes está sujeto a solicitudes de registros públicos (FOIA).",
		"guide.evidence.deadline.next":    "Para lo que pasa después, vea <link>después de presentar</link>.",
	})
}
