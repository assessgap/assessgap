package i18n

// The Board of Review vs Assessor guide's body
// (/guides/board-of-review-vs-assessor). Names in “ ” are the offices' own
// names for filings and buttons, or their words quoted: keep them in English.
// <ext> wraps an official link (it opens in a new tab); <link> and <link2>
// wrap links on this site. The doubled spaces after some links are as the
// English page has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Es, Catalog{
		// Section headings.
		"guide.board_of_review_vs_assessor.order.title":           "El orden, en un año fiscal",
		"guide.board_of_review_vs_assessor.both.title":            "Cómo presentar en las dos oficinas",
		"guide.board_of_review_vs_assessor.past_years.title":      "Años pasados y exenciones que faltaron",
		"guide.board_of_review_vs_assessor.characteristics.title": "Si un dato registrado no coincide con su vivienda",

		"guide.board_of_review_vs_assessor.order.p1": "Cada municipio pasa por las dos oficinas, una después de la otra: el <en>Cook County Assessor</en> (Tasador del Condado de Cook) y la <en>Board of Review</en> (Junta de Revisión). Puede presentar en una de ellas o en las dos.",
		// Numbered steps of one tax year.
		"guide.board_of_review_vs_assessor.order.step1": "Primero, el <en>Assessor</en> fija el valor tasado de cada propiedad del municipio. Sus apelaciones solo se pueden presentar durante ciertos períodos. El <ext>calendario del <en>Assessor</en></ext>  muestra cuándo está abierto un municipio.",
		"guide.board_of_review_vs_assessor.order.step2": "Después, la <en>Board of Review</en> abre el municipio para apelaciones. Cada municipio está abierto al menos 30 días, y las fechas cambian cada año. Están en la <ext>página de fechas de la <en>Board</en></ext>  y en nuestra página <link>fechas de apelación por municipio</link>.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.board_of_review_vs_assessor.order.step3": "En línea, usted presenta ante la <en>Board</en> con el tipo de apelación “{appeal_type}”. La evidencia vence en la fecha límite publicada con las fechas del municipio. Los pasos están en <link>cómo apelar por su cuenta</link>.",
		// {weeks}: a range of weeks ("8–16").
		"guide.board_of_review_vs_assessor.order.step4": "La <en>Board</en> dice que su decisión llega {weeks} semanas después del cierre del municipio. Esa decisión fija el valor final del condado para el año fiscal.",
		// {rereview}: the paragraph guide.after_you_file.rereview. {days}:
		// PTAB's deadline in days (30).
		"guide.board_of_review_vs_assessor.order.step5": "{rereview} Después de la <en>Board</en>, puede elegir el <en>Cook County Circuit Court</en> (Tribunal de Circuito del Condado de Cook) o la <en>Property Tax Appeal Board</en> (PTAB; Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois). Una apelación ante la PTAB vence dentro de los {days} días siguientes a la decisión escrita de la <en>Board</en>. Más en <link>después de presentar</link>.",

		// The words in “ ” quote the Board's FAQ.
		"guide.board_of_review_vs_assessor.both.p1": "Las preguntas frecuentes (FAQ) de la <en>Board</en> no mencionan una apelación ante el <en>Assessor</en> como paso previo a la <en>Board</en>. Cuando el <en>Assessor</en> termina con un municipio, dicen que “property owners may appeal the assessment set by the <en>Assessor</en> at the <en>Board</en>.” (los propietarios pueden apelar ante la <en>Board</en> el valor tasado que fijó el <en>Assessor</en>). También dicen que la <en>Board</en> “is not bound by the final determination of the <en>Assessor</en>” (no está obligada por la decisión final del <en>Assessor</en>) y que usted está “at no disadvantage if the <en>Assessor</en> has granted or denied a request to reduce the assessment.” (en ninguna desventaja si el <en>Assessor</en> aceptó o negó una solicitud de reducir el valor tasado). A la pregunta de si puede presentar ante la <en>Board</en> después de que el <en>Assessor</en> le dio una reducción, responden “Yes.” (Sí).",
		"guide.board_of_review_vs_assessor.both.p2": "Si el período de la <en>Board</en> para su municipio ya cerró, las FAQ dicen que hay que esperar al siguiente año de evaluación.",
		// A fold's summary; it opens a table comparing the offices.
		"guide.board_of_review_vs_assessor.both.fold": "Las dos oficinas, una al lado de la otra",
		// The table's column heads (the first column is the rows' heads).
		"guide.board_of_review_vs_assessor.both.th_assessor": "<en>Assessor</en>",
		"guide.board_of_review_vs_assessor.both.th_board":    "<en>Board of Review</en>",
		// The table's rows: a row head, then the Assessor, then the Board.
		"guide.board_of_review_vs_assessor.both.role":            "Su función",
		"guide.board_of_review_vs_assessor.both.role_assessor":   "Fija el valor tasado",
		"guide.board_of_review_vs_assessor.both.role_board":      "Resuelve las apelaciones del valor tasado que fijó el <en>Assessor</en>; su decisión fija el valor final del condado",
		"guide.board_of_review_vs_assessor.both.when":            "Cuándo",
		"guide.board_of_review_vs_assessor.both.when_assessor":   "Períodos fijos por municipio",
		"guide.board_of_review_vs_assessor.both.when_board":      "El período de cada municipio, después de que el <en>Assessor</en> termina con él; al menos 30 días",
		"guide.board_of_review_vs_assessor.both.where":           "Dónde",
		"guide.board_of_review_vs_assessor.both.where_assessor":  "Su página “<en>File an Appeal Online</en>” (presentar una apelación en línea)",
		"guide.board_of_review_vs_assessor.both.where_board":     "Portal en línea, en persona en Room 601, 118 N. Clark St., o por correo",
		"guide.board_of_review_vs_assessor.both.fixing":          "Corregir una característica registrada",
		"guide.board_of_review_vs_assessor.both.fixing_assessor": "“<en>Correct Property Characteristics</en>” (corregir las características de la propiedad), todo el año",
		"guide.board_of_review_vs_assessor.both.fixing_board":    "Apelación por el motivo de error de hecho, mientras el municipio está abierto",
		"guide.board_of_review_vs_assessor.both.past":            "Años fiscales pasados",
		"guide.board_of_review_vs_assessor.both.past_assessor":   "<en>Certificate of Error</en> (Certificado de Error)",
		"guide.board_of_review_vs_assessor.both.past_board":      "No: solo el año en curso",
		"guide.board_of_review_vs_assessor.both.hearings":        "Audiencias: la <en>Board</en> da una si la pide al presentar, por teléfono para quienes presentan por su cuenta. No es obligatoria, y no se le penaliza si no la pide.",

		"guide.board_of_review_vs_assessor.past_years.p1": "La <en>Board</en> no puede revisar un año pasado. Sus FAQ: “The <en>Board</en>'s jurisdiction is limited by law to the current year.” (La jurisdicción de la <en>Board</en> se limita por ley al año en curso.)",
		"guide.board_of_review_vs_assessor.past_years.p2": "Una exención que faltó en una factura ya emitida va al <en>Assessor</en> como <en>Certificate of Error</en> (Certificado de Error). La página del <en>Assessor</en> indica los años fiscales 2022 a 2025 para exenciones que faltaron. Vea <link>exenciones que faltan</link>.",
		"guide.board_of_review_vs_assessor.past_years.p3": "Un <en>Certificate of Error</en> también puede cambiar un valor tasado después de emitida una factura. Si la <en>Board</en> ya revisó ese valor tasado, la <en>Board</en> también debe aprobarlo. El <en>Assessor</en> dice que puede negar estas solicitudes.",

		"guide.board_of_review_vs_assessor.characteristics.p1":  "Datos como la superficie en pies cuadrados del área habitable están registrados con el <en>Assessor</en>. Si uno no coincide con su vivienda, hay dos caminos publicados.",
		"guide.board_of_review_vs_assessor.characteristics.li1": "La presentación “<en>Correct Property Characteristics</en>” (corregir las características de la propiedad) del <en>Assessor</en>. El <en>Assessor</en> dice que “can be done year-round and is not an appeal filing.” (se puede hacer todo el año y no es una apelación). Su <ext>página de apelaciones en línea</ext>  tiene el enlace.",
		"guide.board_of_review_vs_assessor.characteristics.li2": "Una apelación ante la <en>Board</en> por el motivo de error de hecho, presentada antes de la fecha de cierre del municipio. La <en>Board</en> menciona como respaldo un plano de agrimensura, una carta de un arquitecto certificado o un dibujo de un arquitecto. Vea <link>evidencia</link>.",
		// <link>: the check on this page; <link2>: How it works.
		"guide.board_of_review_vs_assessor.characteristics.p2": "Nuestra <link>revisión</link> compara el valor tasado de la construcción por pie cuadrado con el de viviendas similares. Crea un informe de evidencia gratis (en inglés) que pone su vivienda junto a las viviendas más similares, ya sea que tengan un valor tasado más bajo o más alto. El método de comparación está en <link2>cómo funciona</link2>.",
	})
}
