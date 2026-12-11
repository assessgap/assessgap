package i18n

// The missing-exemption guide's body (/guides/missing-exemption). Text in
// " " quotes the Assessor's or the Board's pages: translate the sentence
// around it, and keep the office and form names ("Certificate of Error",
// "Taxable Property Certificate of Error") in English. <ext> wraps an
// official link (it opens in a new tab); <link> and <link2> wrap links on
// this site. The extra spaces around some links are as the English page has
// them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Es, Catalog{
		// Section headings.
		"guide.missing_exemption.which_office.title": "Lo atiende el Assessor, no la Board",
		"guide.missing_exemption.years.title":        "Años fiscales que indica el Assessor",
		"guide.missing_exemption.steps.title":        "Cómo pedir un Certificate of Error",
		"guide.missing_exemption.paying.title":       "Si también presentó una apelación ante la Board",

		"guide.missing_exemption.which_office.p1": `Una exención que falta en una factura ya emitida va al Cook County Assessor (Tasador del Condado de Cook), mediante un Certificate of Error (Certificado de Error). La página del Assessor lo dice así: "Illinois law provides the Certificate of Error procedure to allow the Cook County Assessor to apply changes to a property tax bill that has already been issued." (La ley de Illinois establece el procedimiento del Certificate of Error para que el Cook County Assessor pueda hacer cambios en una factura de impuestos a la propiedad que ya se emitió.)`,
		"guide.missing_exemption.which_office.p2": `Una apelación ante la Board of Review (Junta de Revisión) es una presentación distinta. Trata del valor tasado del año en curso, y las preguntas frecuentes (FAQ) de la Board dicen que no puede revisar un año anterior: "The Board's jurisdiction is limited by law to the current year." (La jurisdicción de la Board se limita por ley al año en curso.)`,
		"guide.missing_exemption.which_office.p3": `Las FAQ de la Board también nombran las exenciones entre lo que determina su factura: "many factors other than your level of assessment including exemptions, local tax levies &amp; tax rates, determine the amount of your tax bill." (muchos factores además de su nivel de valor tasado, incluidas las exenciones, los gravámenes fiscales locales y las tasas de impuestos, determinan el monto de su factura de impuestos).`,

		"guide.missing_exemption.years.p1": "Para exenciones que faltan, la página de Certificates of Error del Assessor indica los años fiscales 2025, 2024, 2023 y 2022 (al 30 de noviembre de 2026). La página puede cambiar, así que revise los años allí.",
		// <link>: the check on this page, by its heading "Check my home".
		"guide.missing_exemption.years.p2": "Nuestra revisión en <link>Revisar mi vivienda</link> muestra si las facturas de impuestos que tenemos de una vivienda muestran una exención de propietario de vivienda (Homeowner Exemption).",

		// Numbered steps.
		"guide.missing_exemption.steps.step1": "Busque su PIN de 14 dígitos. Está en su factura de impuestos.",
		"guide.missing_exemption.steps.step2": "Abra la  <ext>página de Certificates of Error</ext>   del Assessor y busque el tipo para exenciones que faltan y los años fiscales que indica.",
		"guide.missing_exemption.steps.step3": `Presente la solicitud como lo describe esa página. La página dice claramente que "Certificate of Error applications can be denied." (las solicitudes de Certificate of Error pueden ser negadas).`,

		"guide.missing_exemption.paying.p1": `Las FAQ de la Board responden "Should I wait to pay my taxes until I receive a decision from the Board of Review?" (¿Debo esperar a pagar mis impuestos hasta recibir una decisión de la Board of Review?) con "No." Puede buscar una decisión de la Board en la  <ext>búsqueda de decisiones de la Board</ext> .`,
		// <link>: the Board vs Assessor guide; <link2>: appeal dates by township.
		"guide.missing_exemption.paying.p2": "Para ver cómo se reparten el trabajo las dos oficinas, vea <link>la Board of Review y el Assessor</link>. Para las fechas de apelación de este año, vea <link2>fechas de apelación por municipio</link2>.",

		// A fold's summary.
		"guide.missing_exemption.other.fold": "El otro tipo: un Certificate of Error sobre el valor tasado",
		"guide.missing_exemption.other.p1":   `La página del Assessor dice: "There are two types of Certificates of Error. One is for missing exemptions for past tax years. The other is to correct a property's assessed valuation after a tax bill has been issued." (Hay dos tipos de Certificates of Error. Uno es para exenciones que faltaron en años fiscales pasados. El otro es para corregir el valor tasado de una propiedad después de emitida una factura de impuestos.)`,
		"guide.missing_exemption.other.p2":   `Para el tipo sobre el valor tasado: "If the property's assessment has been previously reviewed by the Board of Review, the Board of Review must approve the Certificate of Error as well." (Si la Board of Review ya revisó el valor tasado de la propiedad, la Board of Review también debe aprobar el Certificate of Error.) La página no indica qué años fiscales cubre.`,
		"guide.missing_exemption.other.p3":   `Sus formularios incluyen el "Taxable Property Certificate of Error" (Certificado de Error para propiedad gravable), y dice "You can file online if you are submitting a Certificate of Error with an appeal filing for the current year." (Puede presentar en línea si presenta un Certificate of Error junto con una apelación del año en curso.)`,
		"guide.missing_exemption.other.p4":   "Una apelación ante la Board sobre el valor tasado del año en curso se presenta mientras su municipio está abierto. Vea <link>cómo apelar por su cuenta</link>.",
	})
}
