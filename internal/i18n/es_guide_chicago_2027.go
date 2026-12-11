package i18n

// The Chicago 2027 reassessment guide's body
// (/guides/chicago-2027-reassessment). Township names are data and stay in
// English. Words in “ ” quote the Assessor or the Board. <ext> wraps an
// official link (it opens in a new tab); <link> and <link2> wrap links on
// this site. The doubled spaces after some links are as the English page have
// them.
func init() {
	add(Es, Catalog{
		// Section headings.
		"guide.chicago_2027.townships.title": "Los 8 municipios de la ciudad",
		"guide.chicago_2027.order.title":     "El orden: el Assessor y después la Board of Review",
		"guide.chicago_2027.dates.title":     "Períodos de apelación de 2027: aún no publicados",
		"guide.chicago_2027.covers.title":    "Lo que cubre hoy nuestra revisión",
		"guide.chicago_2027.numbers.title":   "En cifras, calculadas con datos del condado",

		"guide.chicago_2027.townships.p1": "La <ext>página del sistema de impuestos a la propiedad</ext>  del Cook County Assessor (Tasador del Condado de Cook) indica que los años de reevaluación de la ciudad de Chicago son 2024 y 2027, y nombra estos municipios:",
		// {township}: a township's name, linked. The Assessor's shorter name
		// for it follows in “ ”.
		"guide.chicago_2027.townships.north": "{township} (“North” para el Assessor)",
		"guide.chicago_2027.townships.south": "{township} (“South”)",
		"guide.chicago_2027.townships.west":  "{township} (“West”)",
		"guide.chicago_2027.townships.p2":    "El Assessor reevalúa cada parte del condado una vez cada tres años. Los suburbios del norte y los suburbios del sur y del oeste ocupan los otros dos años.",

		// Numbered steps.
		"guide.chicago_2027.order.step1": "El Assessor abre los municipios uno por uno. En un año de reevaluación, el calendario del Assessor dice que los propietarios “will receive a Reassessment Notice in the mail” (recibirán por correo un aviso de reevaluación) cuando abre su municipio, y su página de apelaciones dice que la última fecha para presentar “is printed on your notice.” (está impresa en su aviso). Agrega: “Typically, you have 30 days to file an appeal after receiving your reassessment notice.” (Normalmente, tiene 30 días para presentar una apelación después de recibir su aviso de reevaluación.) El Assessor dice que presentar es gratis y que no necesita contratar a nadie.",
		"guide.chicago_2027.order.step2": "Después de que el Assessor fija el valor tasado de cada propiedad de un municipio, la Board of Review (Junta de Revisión) lo abre para sus propias apelaciones, por al menos 30 días. Las preguntas frecuentes (FAQ) de la Board dicen que la Board “is not bound by the final determination of the Assessor” (no está obligada por la decisión final del Assessor) y que usted está “at no disadvantage if the Assessor has granted or denied a request to reduce the assessment.” (en ninguna desventaja si el Assessor aceptó o negó una solicitud de reducir el valor tasado).",
		// <link>: the on-your-own guide; <link2>: the Board vs Assessor guide.
		"guide.chicago_2027.order.step3": "La decisión de la Board fija el valor final del condado para el año. Los pasos para presentar allí están en <link>cómo apelar por su cuenta</link>, y en qué se diferencian las dos oficinas está en <link2>la Board of Review frente al Assessor</link2>.",

		"guide.chicago_2027.dates.p1": "Ninguna de las dos oficinas ha publicado un período de apelación de 2027 para ningún municipio: no hay fechas de avisos de reevaluación del Assessor, ni una sesión de 2027 de la Board of Review. El <ext>calendario</ext>  del Assessor muestra solo 2026 (revisado el 8 de diciembre de 2026). No predecimos fechas a partir de años pasados. La página de cada municipio de la ciudad muestra sus fechas cuando se publican, y acepta un correo electrónico para avisarle cuando la Board lo abra.",

		"guide.chicago_2027.covers.p1": "Nuestra revisión compara el valor tasado por pie cuadrado de una casa o casa adosada con el de viviendas similares cercanas (clases 202–210, 234, 278 y 295). No cubre condominios ni edificios de 2 a 6 unidades. Para cualquier vivienda, la revisión guiada muestra si sus facturas de impuestos tienen la exención de propietario de vivienda (Homeowner Exemption).",

		// {year}: the City's last reassessment year (2024).
		"guide.chicago_2027.numbers.p1": "Contamos estas cifras con los datos abiertos del condado, no a partir de una declaración del Assessor ni de la Board. Las viviendas son las casas y casas adosadas que cubre nuestra revisión. Las apelaciones ante el Assessor son las que se presentaron sobre esas viviendas en {year}, el último año de reevaluación de la ciudad, por propietarios y abogados juntos.",
		// The table's column heads.
		"guide.chicago_2027.numbers.th_township": "Municipio",
		"guide.chicago_2027.numbers.th_homes":    "Viviendas que revisamos",
		// {year}: the City's last reassessment year (2024).
		"guide.chicago_2027.numbers.th_appeals": "Apelaciones ante el Assessor, {year}",
		// The table's total row's label, when all 8 City townships are in it.
		"guide.chicago_2027.numbers.total_all": "Los 8",
		// The total row's label when only {n} of the 8 are in the data.
		"guide.chicago_2027.numbers.total_these#one":   "Este {n}",
		"guide.chicago_2027.numbers.total_these#other": "Estos {n}",
	})
}
