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
		"guide.missing_exemption.which_office.title": "Lo atiende el <en>Assessor</en>, no la <en>Board</en>",
		"guide.missing_exemption.years.title":        "Años fiscales que indica el <en>Assessor</en>",
		"guide.missing_exemption.steps.title":        "Cómo pedir un <en>Certificate of Error</en>",
		"guide.missing_exemption.paying.title":       "Si también presentó una apelación ante la <en>Board</en>",

		"guide.missing_exemption.which_office.p1": `Una exención que falta en una factura ya emitida va al <en>Cook County Assessor</en> (Tasador del Condado de Cook), mediante un <en>Certificate of Error</en> (Certificado de Error). La página del <en>Assessor</en> lo dice así: "Illinois law provides the <en>Certificate of Error</en> procedure to allow the <en>Cook County Assessor</en> to apply changes to a property tax bill that has already been issued." (La ley de Illinois establece el procedimiento del <en>Certificate of Error</en> para que el <en>Cook County Assessor</en> pueda hacer cambios en una factura de impuestos a la propiedad que ya se emitió.)`,
		"guide.missing_exemption.which_office.p2": `Una apelación ante la <en>Board of Review</en> (Junta de Revisión) es una presentación distinta. Trata del valor tasado del año en curso, y las preguntas frecuentes (FAQ) de la <en>Board</en> dicen que no puede revisar un año anterior: "The <en>Board</en>'s jurisdiction is limited by law to the current year." (La jurisdicción de la <en>Board</en> se limita por ley al año en curso.)`,
		"guide.missing_exemption.which_office.p3": `Las FAQ de la <en>Board</en> también nombran las exenciones entre lo que determina su factura: "many factors other than your level of assessment including exemptions, local tax levies &amp; tax rates, determine the amount of your tax bill." (muchos factores además de su nivel de valor tasado, incluidas las exenciones, los gravámenes fiscales locales y las tasas de impuestos, determinan el monto de su factura de impuestos).`,

		"guide.missing_exemption.years.p1": "Para exenciones que faltan, la página de <en>Certificates of Error</en> del <en>Assessor</en> indica los años fiscales 2025, 2024, 2023 y 2022 (al 30 de noviembre de 2026). La página puede cambiar, así que revise los años allí.",
		// <link>: the check on this page, by its heading "Check my home".
		"guide.missing_exemption.years.p2": "Nuestra revisión en <link>Revisar mi vivienda</link> muestra si las facturas de impuestos que tenemos de una vivienda muestran una exención de propietario de vivienda (<en>Homeowner Exemption</en>).",

		// Numbered steps.
		"guide.missing_exemption.steps.step1": "Busque su PIN de 14 dígitos. Está en su factura de impuestos.",
		"guide.missing_exemption.steps.step2": "Abra la  <ext>página de <en>Certificates of Error</en></ext>   del <en>Assessor</en> y busque el tipo para exenciones que faltan y los años fiscales que indica.",
		"guide.missing_exemption.steps.step3": `Presente la solicitud como lo describe esa página. La página dice claramente que "<en>Certificate of Error</en> applications can be denied." (las solicitudes de <en>Certificate of Error</en> pueden ser negadas).`,

		"guide.missing_exemption.paying.p1": `Las FAQ de la <en>Board</en> responden "Should I wait to pay my taxes until I receive a decision from the <en>Board of Review</en>?" (¿Debo esperar a pagar mis impuestos hasta recibir una decisión de la <en>Board of Review</en>?) con "No." Puede buscar una decisión de la <en>Board</en> en la  <ext>búsqueda de decisiones de la <en>Board</en></ext> .`,
		// <link>: the Board vs Assessor guide; <link2>: appeal dates by township.
		"guide.missing_exemption.paying.p2": "Para ver cómo se reparten el trabajo las dos oficinas, vea <link>la <en>Board of Review</en> y el <en>Assessor</en></link>. Para las fechas de apelación de este año, vea <link2>fechas de apelación por municipio</link2>.",

		// A fold's summary.
		"guide.missing_exemption.other.fold": "El otro tipo: un <en>Certificate of Error</en> sobre el valor tasado",
		"guide.missing_exemption.other.p1":   `La página del <en>Assessor</en> dice: "There are two types of <en>Certificates of Error</en>. One is for missing exemptions for past tax years. The other is to correct a property's assessed valuation after a tax bill has been issued." (Hay dos tipos de <en>Certificates of Error</en>. Uno es para exenciones que faltaron en años fiscales pasados. El otro es para corregir el valor tasado de una propiedad después de emitida una factura de impuestos.)`,
		"guide.missing_exemption.other.p2":   `Para el tipo sobre el valor tasado: "If the property's assessment has been previously reviewed by the <en>Board of Review</en>, the <en>Board of Review</en> must approve the <en>Certificate of Error</en> as well." (Si la <en>Board of Review</en> ya revisó el valor tasado de la propiedad, la <en>Board of Review</en> también debe aprobar el <en>Certificate of Error</en>.) La página no indica qué años fiscales cubre.`,
		"guide.missing_exemption.other.p3":   `Sus formularios incluyen el "<en>Taxable Property Certificate of Error</en>" (Certificado de Error para propiedad gravable), y dice "You can file online if you are submitting a <en>Certificate of Error</en> with an appeal filing for the current year." (Puede presentar en línea si presenta un <en>Certificate of Error</en> junto con una apelación del año en curso.)`,
		"guide.missing_exemption.other.p4":   "Una apelación ante la <en>Board</en> sobre el valor tasado del año en curso se presenta mientras su municipio está abierto. Vea <link>cómo apelar por su cuenta</link>.",
	})
}
