package i18n

// The appealing-on-your-own guide's body (/guides/appeal-on-your-own). The
// portal's button and field names in “ ” are official names: keep them in
// English. <ext> wraps an official link (it opens in a new tab); <link> and
// <link2> wrap links on this site. The doubled spaces around some links are
// as the English page has them.
//
// Inside <ext>, an apostrophe is written &#39; (the link's words were
// escaped on the English page); write it the same way in a translation.
func init() {
	add(Es, Catalog{
		// Section headings.
		"guide.appeal_on_your_own.steps.title":      "Los pasos, desde las fechas de su municipio hasta la decisión",
		"guide.appeal_on_your_own.who.title":        "Quién puede presentar sin abogado",
		"guide.appeal_on_your_own.other_ways.title": "Presentación en papel y ayuda de la Board",

		// Numbered steps; a step may have more than one paragraph.
		"guide.appeal_on_your_own.steps.step1":     "Busque el período de presentación de su municipio. La Board of Review (Junta de Revisión) abre cada municipio por al menos 30 días, después de que el Assessor (Tasador del Condado de Cook) termina con él. Las fechas no se fijan con anticipación. Nuestra página <link>fechas de apelación por municipio</link> muestra lo que la Board ha publicado.",
		"guide.appeal_on_your_own.steps.step1_pre": "¿Todavía no está abierto? Preinscríbase en el <ext>portal de apelaciones de la Board</ext>  o llame al (312) 603-5542 con su municipio, nombre, dirección y PIN. Cuando un municipio cierra, hay que esperar al siguiente año de evaluación.",
		"guide.appeal_on_your_own.steps.step2":     "Busque su PIN de 14 dígitos. Está en su factura de impuestos, o busque su dirección en la <ext>búsqueda por dirección del Assessor</ext>.",
		// “Correct Property Characteristics” is the Assessor's name for the filing.
		"guide.appeal_on_your_own.steps.step3": "Revise lo que el Assessor tiene registrado para su vivienda, como el área habitable. <link>La guía de evidencia</link> muestra dónde buscar. Para cambiar una característica registrada, el Assessor tiene una presentación disponible todo el año, <ext>Correct Property Characteristics</ext>  (corregir las características de la propiedad), que no es una apelación.",
		"guide.appeal_on_your_own.steps.step4": "Mientras su municipio esté abierto, presente la apelación en el <ext>portal de la Board</ext>. Las instrucciones de la Board indican estas pantallas:",
		// The portal's screens, as the Board's how-to lists them.
		"guide.appeal_on_your_own.steps.screen1": "Haga clic en “Submit an Appeal” (presentar una apelación) y luego cree una cuenta, inicie sesión o continúe como invitado.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.appeal_on_your_own.steps.screen2":    "Elija “{appeal_type}” como tipo de apelación y escriba su PIN.",
		"guide.appeal_on_your_own.steps.screen3":    "Responda si es abogado ante la Board of Review (las instrucciones dicen que la respuesta suele ser No).",
		"guide.appeal_on_your_own.steps.screen4":    "Escriba los PIN adicionales, si los hay, su teléfono, su correo electrónico y el tipo de apelante (propietario, beneficiario, albacea y otros).",
		"guide.appeal_on_your_own.steps.screen5":    "Indique si quiere una audiencia formal, y dé el año en que compró la vivienda (o “Older”, más antiguo).",
		"guide.appeal_on_your_own.steps.screen6":    "Las viviendas comparables son opcionales. Los analistas de la Board buscan las suyas.",
		"guide.appeal_on_your_own.steps.screen7":    "Revise, ponga sus iniciales, marque la casilla de confirmación y envíe.",
		"guide.appeal_on_your_own.steps.step4_keep": "Guarde su número de reclamo (complaint number). La Board lo llama el comprobante de que se presentó una apelación. Las audiencias para quienes presentan por su cuenta son por teléfono, y no se le penaliza si no pide una.",
		"guide.appeal_on_your_own.steps.step5":      "Suba su evidencia antes de la fecha límite para la evidencia del municipio, unos 10 días después del cierre. La Board no acepta evidencia tardía, y una audiencia no extiende la fecha límite.",
		// <link>: the written statement guide; <link2>: the check on this page.
		"guide.appeal_on_your_own.steps.step5_brief": "La Regla 14 de la Board dice que cada parte presenta un brief (escrito), y el brief debe incluir una foto a color del frente de su vivienda tomada en los últimos 12 meses. <link>La guía de la declaración escrita</link> explica qué incluir. Si menciona viviendas similares, nuestro informe de evidencia gratis (un PDF en inglés) muestra las más parecidas a la suya, ya sea que tengan un valor tasado más bajo o más alto: empiece en <link2>Revisar mi vivienda</link2>.",
		// {weeks}: a range of weeks ("8–16"). {tax_bill}: the sentence
		// guide.appeal_on_your_own.tax_bill.
		"guide.appeal_on_your_own.steps.step6": "Espere la decisión. La Board dice que llega {weeks} semanas después de la fecha límite de presentación del municipio, por correo electrónico y por correo postal si inició sesión, y solo por correo postal si presentó como invitado. También puede buscarla en la <ext>búsqueda de decisiones de la Board</ext>. {tax_bill} Más en <link>después de presentar</link>.",
		// {rereview}: the paragraph guide.after_you_file.rereview. {days}:
		// PTAB's deadline in days (30).
		"guide.appeal_on_your_own.steps.step7": "{rereview} O puede apelar ante la Property Tax Appeal Board (Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois) dentro de los {days} días siguientes a la decisión escrita de la Board. Más en <link>después de presentar</link>.",
		// When a Board decision reaches the bill: the same words as
		// bor.TaxBill, which the guided check uses. Plain text (no tags).
		"guide.appeal_on_your_own.tax_bill": "Si la Board baja su valor tasado, el cambio aparece en la factura de impuestos del año siguiente.",

		"guide.appeal_on_your_own.who.p1": "Puede presentar por una vivienda que está a su nombre. Cualquier otra persona que presente por un propietario tiene que ser abogado.",
		// A fold's summary.
		"guide.appeal_on_your_own.who.fold": "La Regla 1 de la Board y los casos especiales",
		// The words in “ ” quote Board Rule 1.
		"guide.appeal_on_your_own.who.rule1": "Regla 1: “Individual taxpayers may represent properties titled in their own names pro se, or they may retain an attorney to represent them before the Board.” (Los contribuyentes individuales pueden representar por sí mismos (pro se) las propiedades a su nombre, o pueden contratar a un abogado que los represente ante la Board.) Y: “A person who is not an attorney may not represent a taxpayer before the Board of Review.” (Una persona que no es abogado no puede representar a un contribuyente ante la Board of Review.)",
		"guide.appeal_on_your_own.who.li1":   "Un consultor no puede representar a un propietario de vivienda ante la Board.",
		"guide.appeal_on_your_own.who.li2":   "Una vivienda que pertenece a una corporación o a una LLC tiene que apelarla un abogado.",
		"guide.appeal_on_your_own.who.li3":   "El contribuyente o su abogado firma el reclamo (Regla 16).",
		"guide.appeal_on_your_own.who.li4":   "Un familiar que presenta por un propietario: ninguna página de la Board dice que esto se permita, y la Regla 1 apunta en contra.",
		"guide.appeal_on_your_own.who.li5":   "Si usted presenta y un abogado también presentó por el mismo PIN, su reclamo reemplaza al del abogado (Regla 10).",

		"guide.appeal_on_your_own.other_ways.p1": "También puede presentar el Complaint Form (formulario de reclamo) oficial en persona en Room 601, 118 N. Clark St., o por correo, donde la fecha del matasellos es la fecha de presentación. No se aceptan formularios por fax, y cada propiedad necesita su propio reclamo. <link>La guía de formularios</link> tiene los detalles.",
		"guide.appeal_on_your_own.other_ways.p2": "Las preguntas frecuentes (FAQ) de la Board dicen que presentar es gratis y que su personal ayuda con cualquier parte de una apelación. Puede presentar ante la Board aunque ya haya apelado ante el Assessor: <link>en qué se diferencian las dos</link>.",
	})
}
