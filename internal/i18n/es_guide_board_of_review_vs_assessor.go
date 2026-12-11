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

		"guide.board_of_review_vs_assessor.order.p1": "Cada municipio pasa por las dos oficinas, una después de la otra: el Cook County Assessor (Tasador del Condado de Cook) y la Board of Review (Junta de Revisión). Puede presentar en una de ellas o en las dos.",
		// Numbered steps of one tax year.
		"guide.board_of_review_vs_assessor.order.step1": "Primero, el Assessor fija el valor tasado de cada propiedad del municipio. Sus apelaciones solo se pueden presentar durante ciertos períodos. El <ext>calendario del Assessor</ext>  muestra cuándo está abierto un municipio.",
		"guide.board_of_review_vs_assessor.order.step2": "Después, la Board of Review abre el municipio para apelaciones. Cada municipio está abierto al menos 30 días, y las fechas cambian cada año. Están en la <ext>página de fechas de la Board</ext>  y en nuestra página <link>fechas de apelación por municipio</link>.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.board_of_review_vs_assessor.order.step3": "En línea, usted presenta ante la Board con el tipo de apelación “{appeal_type}”. La evidencia vence en la fecha límite publicada con las fechas del municipio. Los pasos están en <link>cómo apelar por su cuenta</link>.",
		// {weeks}: a range of weeks ("8–16").
		"guide.board_of_review_vs_assessor.order.step4": "La Board dice que su decisión llega {weeks} semanas después del cierre del municipio. Esa decisión fija el valor final del condado para el año fiscal.",
		// {rereview}: the paragraph guide.after_you_file.rereview. {days}:
		// PTAB's deadline in days (30).
		"guide.board_of_review_vs_assessor.order.step5": "{rereview} Después de la Board, puede elegir el Cook County Circuit Court (Tribunal de Circuito del Condado de Cook) o la Property Tax Appeal Board (PTAB; Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois). Una apelación ante la PTAB vence dentro de los {days} días siguientes a la decisión escrita de la Board. Más en <link>después de presentar</link>.",

		// The words in “ ” quote the Board's FAQ.
		"guide.board_of_review_vs_assessor.both.p1": "Las preguntas frecuentes (FAQ) de la Board no mencionan una apelación ante el Assessor como paso previo a la Board. Cuando el Assessor termina con un municipio, dicen que “property owners may appeal the assessment set by the Assessor at the Board.” (los propietarios pueden apelar ante la Board el valor tasado que fijó el Assessor). También dicen que la Board “is not bound by the final determination of the Assessor” (no está obligada por la decisión final del Assessor) y que usted está “at no disadvantage if the Assessor has granted or denied a request to reduce the assessment.” (en ninguna desventaja si el Assessor aceptó o negó una solicitud de reducir el valor tasado). A la pregunta de si puede presentar ante la Board después de que el Assessor le dio una reducción, responden “Yes.” (Sí).",
		"guide.board_of_review_vs_assessor.both.p2": "Si el período de la Board para su municipio ya cerró, las FAQ dicen que hay que esperar al siguiente año de evaluación.",
		// A fold's summary; it opens a table comparing the offices.
		"guide.board_of_review_vs_assessor.both.fold": "Las dos oficinas, una al lado de la otra",
		// The table's column heads (the first column is the rows' heads).
		"guide.board_of_review_vs_assessor.both.th_assessor": "Assessor",
		"guide.board_of_review_vs_assessor.both.th_board":    "Board of Review",
		// The table's rows: a row head, then the Assessor, then the Board.
		"guide.board_of_review_vs_assessor.both.role":            "Su función",
		"guide.board_of_review_vs_assessor.both.role_assessor":   "Fija el valor tasado",
		"guide.board_of_review_vs_assessor.both.role_board":      "Resuelve las apelaciones del valor tasado que fijó el Assessor; su decisión fija el valor final del condado",
		"guide.board_of_review_vs_assessor.both.when":            "Cuándo",
		"guide.board_of_review_vs_assessor.both.when_assessor":   "Períodos fijos por municipio",
		"guide.board_of_review_vs_assessor.both.when_board":      "El período de cada municipio, después de que el Assessor termina con él; al menos 30 días",
		"guide.board_of_review_vs_assessor.both.where":           "Dónde",
		"guide.board_of_review_vs_assessor.both.where_assessor":  "Su página “File an Appeal Online” (presentar una apelación en línea)",
		"guide.board_of_review_vs_assessor.both.where_board":     "Portal en línea, en persona en Room 601, 118 N. Clark St., o por correo",
		"guide.board_of_review_vs_assessor.both.fixing":          "Corregir una característica registrada",
		"guide.board_of_review_vs_assessor.both.fixing_assessor": "“Correct Property Characteristics” (corregir las características de la propiedad), todo el año",
		"guide.board_of_review_vs_assessor.both.fixing_board":    "Apelación por el motivo de error de hecho, mientras el municipio está abierto",
		"guide.board_of_review_vs_assessor.both.past":            "Años fiscales pasados",
		"guide.board_of_review_vs_assessor.both.past_assessor":   "Certificate of Error (Certificado de Error)",
		"guide.board_of_review_vs_assessor.both.past_board":      "No: solo el año en curso",
		"guide.board_of_review_vs_assessor.both.hearings":        "Audiencias: la Board da una si la pide al presentar, por teléfono para quienes presentan por su cuenta. No es obligatoria, y no se le penaliza si no la pide.",

		"guide.board_of_review_vs_assessor.past_years.p1": "La Board no puede revisar un año pasado. Sus FAQ: “The Board's jurisdiction is limited by law to the current year.” (La jurisdicción de la Board se limita por ley al año en curso.)",
		"guide.board_of_review_vs_assessor.past_years.p2": "Una exención que faltó en una factura ya emitida va al Assessor como Certificate of Error (Certificado de Error). La página del Assessor indica los años fiscales 2022 a 2025 para exenciones que faltaron. Vea <link>exenciones que faltan</link>.",
		"guide.board_of_review_vs_assessor.past_years.p3": "Un Certificate of Error también puede cambiar un valor tasado después de emitida una factura. Si la Board ya revisó ese valor tasado, la Board también debe aprobarlo. El Assessor dice que puede negar estas solicitudes.",

		"guide.board_of_review_vs_assessor.characteristics.p1":  "Datos como la superficie en pies cuadrados del área habitable están registrados con el Assessor. Si uno no coincide con su vivienda, hay dos caminos publicados.",
		"guide.board_of_review_vs_assessor.characteristics.li1": "La presentación “Correct Property Characteristics” (corregir las características de la propiedad) del Assessor. El Assessor dice que “can be done year-round and is not an appeal filing.” (se puede hacer todo el año y no es una apelación). Su <ext>página de apelaciones en línea</ext>  tiene el enlace.",
		"guide.board_of_review_vs_assessor.characteristics.li2": "Una apelación ante la Board por el motivo de error de hecho, presentada antes de la fecha de cierre del municipio. La Board menciona como respaldo un plano de agrimensura, una carta de un arquitecto certificado o un dibujo de un arquitecto. Vea <link>evidencia</link>.",
		// <link>: the check on this page; <link2>: How it works.
		"guide.board_of_review_vs_assessor.characteristics.p2": "Nuestra <link>revisión</link> compara el valor tasado de la construcción por pie cuadrado con el de viviendas similares. Crea un informe de evidencia gratis (en inglés) que pone su vivienda junto a las viviendas más similares, ya sea que tengan un valor tasado más bajo o más alto. El método de comparación está en <link2>cómo funciona</link2>.",
	})
}
