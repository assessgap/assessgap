package i18n

// The after-you-file guide's body (/guides/after-you-file). <ext> wraps an
// official link (it opens in a new tab); <link> wraps a link on this site.
// The doubled spaces around some links are as the English page has them.
func init() {
	add(Es, Catalog{
		// Section headings.
		"guide.after_you_file.timeline.title": "De la presentación a su factura de impuestos",
		"guide.after_you_file.hearing.title":  "La audiencia es opcional",
		"guide.after_you_file.status.title":   "Cómo revisar el estado de su apelación",
		"guide.after_you_file.paying.title":   "Cómo pagar su factura mientras espera",
		"guide.after_you_file.disagree.title": "Si no está de acuerdo con la decisión",

		// Numbered steps, filing to the tax bill.
		"guide.after_you_file.timeline.step1": "Se cierra el período de presentación de su municipio. Busque la fecha en <link>fechas de apelación por municipio</link>.",
		"guide.after_you_file.timeline.step2": "La fecha límite para la evidencia llega unos 10 días después. Suba la evidencia en el  <ext>portal de apelaciones</ext>  de la <en>Board of Review</en> (Junta de Revisión). La <en>Board</en> no acepta evidencia tardía. Vea <link>la guía de evidencia</link>.",
		"guide.after_you_file.timeline.step3": "Una audiencia por teléfono, solo si la pidió al presentar.",
		// {weeks}: a range of weeks ("8–16").
		"guide.after_you_file.timeline.step4": "La decisión. La <en>Board</en> dice que llega {weeks} semanas después de la fecha límite de presentación del municipio. Se envía por correo electrónico y por correo postal si presentó con una cuenta, y solo por correo postal si presentó como invitado.",
		"guide.after_you_file.timeline.step5": "Su factura. La <en>Board</en> dice que las decisiones aparecen en la factura de impuestos del año siguiente.",
		// A fold's summary.
		"guide.after_you_file.timeline.fold":    "Fechas de decisión recientes",
		"guide.after_you_file.timeline.recent1": "En la sesión de 2026, el Grupo 1 cerró el 1 de septiembre de 2026 y su fecha de decisión fue el 26 de octubre de 2026, unas 8 semanas después. El Grupo 2 cerró el 29 de septiembre de 2026 y su fecha de decisión fue el 2 de diciembre de 2026. Los otros grupos no tenían fechas de decisión en la lista de la <en>Board</en> revisada el 2 de diciembre de 2026.",
		"guide.after_you_file.timeline.recent2": "En la sesión de 2025, las decisiones salieron del 3 de febrero al 1 de junio de 2026.",
		"guide.after_you_file.timeline.recent3": "La <en>Board</en> publica las fechas de cada municipio en su  <ext>PDF de fechas de nueva revisión y de decisión</ext> .",

		"guide.after_you_file.hearing.p1":  "Usted decide si quiere una audiencia cuando presenta la apelación.",
		"guide.after_you_file.hearing.li1": "No se le penaliza si no la pide. Los analistas de la <en>Board</en> hacen la misma revisión, pida o no una audiencia.",
		"guide.after_you_file.hearing.li2": "Las audiencias para quienes presentan por su cuenta son por teléfono. La <en>Board</en> envía por correo un aviso con la fecha y la hora, y la oficina del secretario (the Clerk's office) se comunica con usted con las instrucciones para la llamada.",
		"guide.after_you_file.hearing.li3": "Una audiencia no extiende la fecha límite para la evidencia.",
		// {email}: the Board's hearings contact.
		"guide.after_you_file.hearing.p2": "Las preguntas sobre audiencias van a {email}, el contacto que aparece en la página de audiencias de la <en>Board</en>.",

		"guide.after_you_file.status.p1": "Use la  <ext>búsqueda de decisiones</ext>  de la <en>Board</en>. Puede buscar por número de reclamo (complaint number), PIN, apelante, abogado o dirección. Muestra el estado de este año y 5 años de decisiones pasadas.",
		"guide.after_you_file.status.p2": "Su número de reclamo es el comprobante de que presentó la apelación, así que guárdelo.",

		// The question and answer quote the Board's FAQ.
		"guide.after_you_file.paying.p1":  `Las preguntas frecuentes (FAQ) de la <en>Board</en> responden "Should I wait to pay my taxes until I receive a decision from the <en>Board of Review</en>?" (¿Debo esperar a pagar mis impuestos hasta recibir una decisión de la <en>Board of Review</en>?) con "No."`,
		"guide.after_you_file.paying.li1": "La primera cuota es, por ley, el 55% de la factura total del año anterior.",
		"guide.after_you_file.paying.li2": "Las FAQ de la <en>Board</en> dicen que la factura de la segunda cuota no se emite hasta después de que se haya recibido su decisión de la <en>Board</en>.",

		// "Administrative No Change" is the Board's name for a decision.
		"guide.after_you_file.disagree.p1": `Aquí se explican dos caminos, cada uno con una fecha límite corta: la nueva revisión (re-review) en la <en>Board</en> y la <en>Property Tax Appeal Board</en> (Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois). La Regla 27 de la <en>Board</en> dice que una decisión "Administrative No Change" (decisión administrativa sin cambio) conserva su derecho a apelar ante el <en>Cook County Circuit Court</en> (Tribunal de Circuito del Condado de Cook) o la PTAB.`,
		// Small headings.
		"guide.after_you_file.disagree.rereview_head": "Nueva revisión en la <en>Board</en>",
		"guide.after_you_file.disagree.ptab_head":     "La <en>Property Tax Appeal Board</en> (PTAB) del estado",
		// The quoted words are Board Rule 26's.
		"guide.after_you_file.disagree.grounds": `La regla nombra diez motivos, entre ellos un error de matemáticas o de cálculo, otras decisiones de la <en>Board</en> sobre propiedades similares y una "intervening sale, demolition, destruction or change of use of the property" (venta, demolición, destrucción o cambio de uso de la propiedad ocurridos en el intervalo). La <en>Board</en> publica la fecha de cierre de la nueva revisión de cada municipio en su  <ext>PDF de fechas de nueva revisión y de decisión</ext> . En 2026, los períodos publicados cerraron 2 días después de la fecha de decisión (del 26 al 28 de octubre, y del 2 al 4 de diciembre).`,
		// {days}: PTAB's deadline in days (30).
		"guide.after_you_file.disagree.ptab":      "Presente dentro de los {days} días siguientes a la decisión escrita de la <en>Board</en>, o al aviso escrito de los multiplicadores finales de la <en>Board</en> para el municipio. La PTAB rechaza las apelaciones tardías. Presente por correo (cuenta la fecha del matasellos) o por el portal eFiling (presentación electrónica) de la PTAB. La PTAB no acepta apelaciones por fax ni por correo electrónico.",
		"guide.after_you_file.disagree.ptab_site": "Las instrucciones de la propia PTAB están en  <ext>ptab.illinois.gov</ext> .",
		// A fold's summary.
		"guide.after_you_file.disagree.fold":  "Más sobre la PTAB y otros caminos",
		"guide.after_you_file.disagree.more1": "En el Condado de Cook, si cuenta sus 30 días desde la fecha en que la <en>Board</en> envió su decisión al <en>Assessor</en>, la PTAB pide una copia que muestre esa fecha de envío. El PDF de fechas de decisión de la <en>Board</en> indica la fecha de envío de cada municipio.",
		"guide.after_you_file.disagree.more2": `La PTAB acepta evidencia que no se mostró a la <en>Board</en>. Si marca "Equity" (equidad) en el formulario de la PTAB, le pide datos de valor tasado de al menos tres propiedades en su cuadro, completos.`,
		"guide.after_you_file.disagree.more3": "Las FAQ de la <en>Board</en> también nombran el <en>Cook County Circuit Court</en> como un camino después de la <en>Board</en>. No hemos confirmado sus pasos ni sus fechas límite, así que no los explicamos aquí.",

		// Board Rule 26's re-review as a homeowner acts on it: the same words
		// as bor.ReReview, which the guided check and the evidence report use.
		// Shown in three guides. Plain text (no tags). {days}: the rule's
		// number of days (3).
		"guide.after_you_file.rereview": "Si no está de acuerdo, puede pedir a la <en>Board</en> una nueva revisión (re-review) dentro de los {days} días siguientes a la fecha impresa en la carta de decisión. " +
			"La Regla 26 de la <en>Board</en> no dice si son días calendario o días hábiles. " +
			"Pídala por escrito (en línea, por fax o en persona) con su número de reclamo y su PIN, y nombre uno de los motivos que indica la regla. " +
			"No se permiten argumentos nuevos.",
	})
}
