package i18n

// The appeal-forms guide's body (/guides/appeal-forms). Form names, the
// portal's button and field names and the Board's rule numbers are official
// names: keep them in English. <ext> wraps an official link (it opens in a
// new tab); <link> and <link2> wrap links on this site.
func init() {
	add(Es, Catalog{
		// Section headings.
		"guide.appeal_forms.complaint_form.title": "El <en>Complaint Form</en> (formulario de reclamo) de la <en>Board of Review</en>",
		"guide.appeal_forms.online.title":         "Cómo presentar en línea",
		"guide.appeal_forms.paper.title":          "Cómo presentar en papel",
		"guide.appeal_forms.evidence.title":       "Lo que acompaña al formulario",
		"guide.appeal_forms.three_forms.title":    "Presentaciones ante el <en>Assessor</en>, la <en>Board of Review</en> y la PTAB",

		"guide.appeal_forms.complaint_form.p1":  `El formulario de la <en>Board of Review</en> (Junta de Revisión) es el <en>Complaint Form</en> (formulario de reclamo). La versión de 2026 se titula "2026 Real Estate Assessed Valuation Complaint" (reclamo sobre el valor tasado de bienes raíces de 2026). La <en>Board</en> dice que las apelaciones deben presentarse en ese formulario, y presentarlo es gratis.`,
		"guide.appeal_forms.complaint_form.p2":  "Puede enviar por correo o entregar el formulario en papel, o presentar en línea en el portal de la <en>Board</en>. La <en>Board</en> dice que el número de reclamo (complaint number) es el comprobante de que se presentó una apelación.",
		"guide.appeal_forms.complaint_form.li1": "Presente un reclamo por cada propiedad (Regla 9 de la <en>Board</en>).",
		"guide.appeal_forms.complaint_form.li2": "Usted o su abogado firma el reclamo, y la firma declara que los hechos son verdaderos (Regla 16).",
		"guide.appeal_forms.complaint_form.li3": "Puede representarse a sí mismo si la vivienda está a su nombre. Cualquier otra persona necesita un abogado ante la <en>Board</en> (Regla 1).",
		// A fold's summary; it opens the list of the Board's forms.
		"guide.appeal_forms.complaint_form.fold":       "Todo lo que hay en la página de formularios de la <en>Board</en>",
		"guide.appeal_forms.complaint_form.forms_page": "La <ext>página de formularios</ext>  de la <en>Board</en> incluye:",
		// The forms the Board's forms page lists, by their official names.
		"guide.appeal_forms.complaint_form.form1":     "<en>Complaint Form</en> (formulario de reclamo)",
		"guide.appeal_forms.complaint_form.form2":     "<en>Attorney Authorization Form</en> (formulario de autorización de abogado; sesiones de 2026 y 2027)",
		"guide.appeal_forms.complaint_form.form3":     "<en>Substitution of Representation Form</en> (formulario de sustitución de representación)",
		"guide.appeal_forms.complaint_form.form4":     "General Affidavit (declaración jurada general)",
		"guide.appeal_forms.complaint_form.form5":     "Vacancy / Occupancy Affidavit (declaración jurada de desocupación / ocupación)",
		"guide.appeal_forms.complaint_form.form6":     "<en>Short Form Affidavit</en> (declaración jurada abreviada)",
		"guide.appeal_forms.complaint_form.form7":     "Surviving Spouse Abatement (reducción para cónyuge sobreviviente)",
		"guide.appeal_forms.complaint_form.form8":     "<en>Board of Review Reason Codes</en> (códigos de motivo de la <en>Board of Review</en>)",
		"guide.appeal_forms.complaint_form.no_sample": "No incluye un modelo de brief (escrito) ni de carta. Para saber qué escribir, vea la guía <link>Declaración escrita</link>.",

		"guide.appeal_forms.online.p1": "Puede presentar en el <ext>portal de apelaciones</ext>  de la <en>Board</en>. Su municipio tiene que estar abierto. Sus fechas están en <link>fechas de apelación por municipio</link>.",
		// Numbered steps on the Board's portal.
		"guide.appeal_forms.online.step1": "Busque su PIN de 14 dígitos. Está en su factura de impuestos.",
		"guide.appeal_forms.online.step2": "En el portal, cree una cuenta, inicie sesión o continúe como invitado. Los invitados reciben la decisión solo por correo postal. Con una cuenta, se envía por correo electrónico y por correo postal.",
		// {appeal_type}: the portal's appeal type, in English ("Property Over-Assessed").
		"guide.appeal_forms.online.step3": `Elija "<en>Submit an Appeal</en>" (presentar una apelación) y luego el tipo de apelación "{appeal_type}". Escriba el PIN. Cuando le pregunte si es abogado ante la <en>Board of Review</en>, la <en>Board</en> dice que la respuesta suele ser "No".`,
		"guide.appeal_forms.online.step4": "Escriba sus datos de contacto, el tipo de apelante, si quiere audiencia y el año de compra. Agregar viviendas comparables es opcional.",
		"guide.appeal_forms.online.step5": "Revise, ponga sus iniciales, marque la casilla de confirmación y envíe. Luego suba su evidencia.",
		// A small heading over a checklist.
		"guide.appeal_forms.online.ready":  "Qué tener a mano",
		"guide.appeal_forms.online.ready1": "El PIN de 14 dígitos, y cualquier otro PIN que quiera agregar",
		"guide.appeal_forms.online.ready2": `El año en que compró la vivienda ("Older" (más antiguo) es una opción)`,
		"guide.appeal_forms.online.ready3": "Su número de teléfono y su correo electrónico",
		"guide.appeal_forms.online.ready4": "Su tipo de apelante: propietario, beneficiario, albacea, etc.",
		"guide.appeal_forms.online.ready5": "Si quiere una audiencia. Lo decide al presentar. Las audiencias para quienes presentan por su cuenta son por teléfono, y no se le penaliza si no la pide.",

		"guide.appeal_forms.paper.p1": "También puede entregar o enviar por correo un <ext><en>Complaint Form</en></ext>  original. La <en>Board</en> no acepta reclamos por fax (Regla 5).",
		// A fold's summary.
		"guide.appeal_forms.paper.fold": "Dónde conseguir el formulario y adónde enviarlo",
		"guide.appeal_forms.paper.li1":  "Cómo conseguirlo: descárguelo, recójalo en cualquier oficina de la <en>Board of Review</en> o llame al (312) 603-5542 para que se lo envíen por correo.",
		"guide.appeal_forms.paper.li2":  "En persona: Room 601, 118 N. Clark St., Chicago.",
		"guide.appeal_forms.paper.li3":  "Por correo: la fecha del matasellos del USPS cuenta como fecha de presentación (Regla 8).",
		"guide.appeal_forms.paper.li4":  "Los seminarios informativos de la <en>Board</en> también reciben presentaciones.",
		"guide.appeal_forms.paper.li5":  "No se acepta ningún reclamo después de que cierra el período de presentación de su municipio (Regla 7).",

		"guide.appeal_forms.evidence.p1":  "El formulario inicia la apelación. Su evidencia se sube después de enviarlo, antes de la fecha límite para la evidencia que la <en>Board</en> publica con las fechas de su municipio, unos 10 días después del cierre. La <en>Board</en> no acepta evidencia tardía, y una audiencia no extiende la fecha límite.",
		"guide.appeal_forms.evidence.li1": "Un brief (escrito): su declaración escrita. La Regla 14(A) lo exige, con una foto a color del frente de la vivienda tomada en los últimos 12 meses. Vea la guía <link>Declaración escrita</link>.",
		"guide.appeal_forms.evidence.li2": "Las viviendas comparables son opcionales. Los analistas de la <en>Board</en> buscan las suyas.",
		"guide.appeal_forms.evidence.li3": "Si compró la vivienda dentro de los 3 años de la fecha de gravamen (lien date), la Regla 18 le exige declararlo, con los documentos de la venta.",
		// <link>: the check on this page; <link2>: the evidence guide.
		"guide.appeal_forms.evidence.p2": "Nuestra <link>revisión</link> compara el valor tasado de la construcción por pie cuadrado con el de viviendas similares y puede crear un informe de evidencia gratis (en inglés), un PDF que pone su vivienda junto a las viviendas más similares, ya sea que tengan un valor tasado más bajo o más alto. Más sobre cómo reunir evidencia: <link2>evidencia para su apelación</link2>.",

		"guide.appeal_forms.three_forms.li1": "Primero viene el período de apelación del <en>Cook County Assessor</en> (Tasador del Condado de Cook). El <en>Assessor</en> tiene su propia presentación, abierta solo durante su período para su municipio. Vea <link>la <en>Board of Review</en> frente al <en>Assessor</en></link>.",
		"guide.appeal_forms.three_forms.li2": "Después viene el <en>Complaint Form</en> de la <en>Board of Review</en>, cuando la <en>Board</en> abre su municipio. Puede presentarlo aunque el <en>Assessor</en> ya le haya dado una reducción, y la <en>Board</en> no está obligada por la decisión del <en>Assessor</en>.",
		// {days}: PTAB's deadline in days (30).
		"guide.appeal_forms.three_forms.li3": "La <en>Property Tax Appeal Board</en> (PTAB; Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois) es una junta estatal. Puede apelar allí dentro de los {days} días siguientes a la decisión escrita de la <en>Board</en>. Vea <link>después de presentar</link>.",
		// A fold's summary; it opens a table of the three filings.
		"guide.appeal_forms.three_forms.fold": "Las tres, una al lado de la otra",
		// The table's column heads.
		"guide.appeal_forms.three_forms.th_filing": "Presentación",
		"guide.appeal_forms.three_forms.th_when":   "Cuándo",
		"guide.appeal_forms.three_forms.th_how":    "Cómo",
		// The table's rows: the filing, when, how.
		"guide.appeal_forms.three_forms.assessor":      "Apelación ante el <en>Cook County Assessor</en>",
		"guide.appeal_forms.three_forms.assessor_when": "Durante el período del <en>Assessor</en> para su municipio",
		"guide.appeal_forms.three_forms.assessor_how":  "La presentación propia del <en>Assessor</en>",
		"guide.appeal_forms.three_forms.board":         "<en>Complaint Form</en> de la <en>Board of Review</en>",
		"guide.appeal_forms.three_forms.board_when":    "Mientras la <en>Board</en> tenga abierto su municipio",
		"guide.appeal_forms.three_forms.board_how":     "En línea, por correo o en persona",
		"guide.appeal_forms.three_forms.ptab":          "Apelación ante la PTAB",
		// {days}: PTAB's deadline in days (30).
		"guide.appeal_forms.three_forms.ptab_when": "Dentro de los {days} días siguientes a la decisión escrita de la <en>Board</en>",
		"guide.appeal_forms.three_forms.ptab_how":  "Por correo o por el portal eFiling (presentación electrónica) de la PTAB; no por fax ni por correo electrónico",
		// {weeks}: a range of weeks ("8–16"). <ext>: the Board's decision
		// search; <ext2>: PTAB's filing page.
		"guide.appeal_forms.three_forms.decisions": "La <en>Board</en> dice que las decisiones llegan {weeks} semanas después del cierre del municipio. Puede buscar una en su <ext>búsqueda de decisiones</ext> . Las reglas de la propia PTAB están en su <ext2>página de presentación</ext2> .",
	})
}
