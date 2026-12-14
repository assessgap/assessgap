package i18n

// How it works, About, Terms and Privacy.
func init() {
	add(Es, Catalog{
		// How it works.
		"pages.how.title":         "Cómo funciona",
		"pages.how.desc":          "Cómo AssessGap compara, paso a paso, el valor tasado de una vivienda del Condado de Cook con viviendas similares cercanas, con los datos públicos del condado.",
		"pages.how.lead":          "En el Condado de Cook, su factura de impuestos a la propiedad depende del valor tasado de su vivienda. El <en>Assessor</en> (Tasador del Condado de Cook) lo fija con un modelo que valora todas las viviendas del condado, y la <en>Board of Review</en> (Junta de Revisión) revisa las apelaciones de los propietarios que creen que el suyo es demasiado alto.",
		"pages.how.compare.title": "Qué comparamos",
		// {size}: "±25%"; {age}: pages.how.age; {max_comps}: a count;
		// <link>: to the methodology's rules.
		"pages.how.compare.body": "Un motivo que la <en>Board of Review</en> acepta es la <em>falta de uniformidad</em>: viviendas similares cercanas tienen un valor tasado más bajo que la suya. Buscamos viviendas en su vecindario del <en>Assessor</en> con la misma clase de propiedad (o el mismo grupo de clases), de tamaño similar (dentro de {size} de su superficie en pies cuadrados) y de antigüedad similar (dentro de {age}). Luego nos quedamos con las {max_comps} más parecidas. La distancia cuenta más, luego el tamaño, la antigüedad, los baños, el lote, el estilo y el exterior. <link>Las reglas exactas</link>.",
		// An age range around the home's: "±15 years".
		"pages.how.age#one":        "±{n} año",
		"pages.how.age#other":      "±{n} años",
		"pages.how.compare.parts":  "Su valor tasado tiene dos partes, la construcción y el terreno. Comparamos la construcción, por pie cuadrado, porque el <en>Assessor</en> valora el terreno por separado, a una sola tasa para el vecindario. Comparar el total haría que una vivienda en un lote más grande pareciera tener un valor tasado excesivo aunque su construcción tenga un valor tasado como el de sus vecinas. Si su construcción está muy por encima de la mediana (el valor del medio) de viviendas similares, ese es el tipo de evidencia que usa una apelación por uniformidad.",
		"pages.how.compare.land":   "Revisamos el terreno por separado. Si la tasa por pie cuadrado de su terreno es distinta de la de viviendas similares, el informe lo señala para que usted lo revise con el <en>Assessor</en>.",
		"pages.how.compare.ptab":   "Para cada vivienda similar mostramos los detalles que la <en>Property Tax Appeal Board</en> (Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois) considera al comparar viviendas: distancia, diseño, construcción, área habitable, antigüedad, baños, sótano, aire central, chimeneas y garaje, y en qué se diferencia cada uno de los de su vivienda.",
		"pages.how.describe.title": "Cómo describimos la comparación",
		// {min}: the fewest similar homes for the evidence report.
		"pages.how.describe.body": "No le decimos si debe apelar. El informe muestra cómo se compara su construcción con la mediana de viviendas similares, cuántas de ellas tienen un valor tasado más bajo, y cómo resultaron las apelaciones de viviendas en la misma posición entre viviendas similares (cerca de arriba, en el medio, cerca de abajo). Ofrecemos el informe de evidencia gratuito (un PDF, en inglés) para cualquier vivienda con {min} o más viviendas similares. Muestra las más similares, tengan un valor tasado más bajo o más alto.",
		"pages.how.tested.title":  "Cómo lo probamos",
		// The backtest. {past}: the sentence that these are past results,
		// not a prediction.
		"pages.how.tested.body": "Decidimos cómo elegir y comparar viviendas similares con {tuning_appeals} apelaciones ante la <en>Board of Review</en> de {tuning_years}, y luego probamos el resultado una sola vez con {holdout_appeals} apelaciones de {holdout_year} que esa decisión nunca usó. De los propietarios de viviendas que apelaron por su cuenta en {holdout_year} con una construcción al menos {in_line} por encima de la mediana de viviendas similares, y más alta que al menos {strong_share} de ellas, alrededor del {above_rate} obtuvo una reducción. Con una construcción más de {in_line} por debajo de la mediana, y más alta que menos de {low_share} de ellas, alrededor del {below_rate} la obtuvo. {past}",
		// Two tax years: "2023 and 2024".
		"pages.how.years": "{first} y {second}",
		// Shares of the similar homes, in "higher than at least … of them".
		"pages.how.share.three_quarters": "tres cuartas partes",
		"pages.how.share.a_quarter":      "una cuarta parte",
		"pages.how.share.half":           "la mitad",
		"pages.how.methodology":          "Metodología",
		"pages.how.if_not.title":         "Si una apelación no da resultado",
		"pages.how.if_not.body":          "Cada año fiscal puede apelar ante el <en>Assessor</en> y luego ante la <en>Board of Review</en>. Si la <en>Board of Review</en> no reduce su valor tasado, puede apelar ante la <en>Property Tax Appeal Board</en> del estado. Y puede volver a apelar el año siguiente.",
		"pages.how.dont.title":           "Lo que no hacemos",
		"pages.how.dont.value":           "No calculamos en cuánto se vendería su vivienda.",
		"pages.how.dont.file":            "No presentamos nada por usted ni lo representamos.",
		"pages.how.data.title":           "De dónde vienen los datos",
		"pages.how.data.body":            "Todo viene del portal público de datos abiertos del Condado de Cook: características de las parcelas, valores tasados, ventas y resultados de apelaciones ante la <en>Board of Review</en>. Actualizamos nuestra copia a medida que el condado publica datos nuevos. Si los datos del condado sobre su vivienda no son correctos, nuestra comparación tampoco lo será, así que revise los detalles que mostramos.",
		"pages.how.faq.title":            "Preguntas frecuentes",
		"pages.how.faq.worth.q":          "¿Esto me dice cuánto vale mi vivienda?",
		"pages.how.faq.worth.a":          "No. Comparamos valores tasados entre viviendas similares. Es una comparación de uniformidad, uno de los motivos que acepta la <en>Board of Review</en>. Nunca calculamos en cuánto se vendería una vivienda.",
		"pages.how.faq.why.q":            "¿Por qué mi valor tasado podría estar desfasado del de viviendas similares?",
		"pages.how.faq.why.a":            "El <en>Assessor</en> valora cientos de miles de viviendas con un modelo. Algunas viviendas terminan con un valor tasado más alto por pie cuadrado que vecinas casi idénticas. La <en>Board of Review</en> existe para corregir eso.",
		"pages.how.faq.official.q":       "¿Es este el sitio web del <en>Assessor</en> o de la <en>Board of Review</en>?",
		"pages.how.faq.official.a":       "No. AssessGap es independiente. Usamos los datos abiertos públicos del condado, y usted presenta la apelación ante la <en>Board of Review</en> por su cuenta.",
		"pages.how.faq.when.q":           "¿Cuándo puedo apelar?",
		// <link>: to the township list.
		"pages.how.faq.when.a": "La <en>Board of Review</en> abre cada municipio durante al menos 30 días, según su propio calendario. Vea las <link>fechas de apelación por municipio</link>, o deje su correo electrónico en la página de su municipio y le enviaremos sus fechas.",
		"pages.how.check":      "Revisar mi vivienda",
		"pages.how.dates":      "Fechas de apelación por municipio",

		// About.
		"pages.about.title":       "Acerca de",
		"pages.about.desc":        "Quién opera AssessGap, una revisión gratuita y de código abierto para apelar el impuesto a la propiedad en el Condado de Cook, cómo revisar nuestro trabajo y cómo comunicarse con nosotros.",
		"pages.about.lead":        "Comparamos el valor tasado de una vivienda del Condado de Cook con viviendas similares cercanas, con los datos públicos del condado, y preparamos el informe de evidencia (en inglés) para una apelación ante la <en>Board of Review</en> (Junta de Revisión). AssessGap LLC opera el sitio. Lo construye un desarrollador independiente.",
		"pages.about.check.title": "Cómo revisar nuestro trabajo",
		// <link>: the methodology page; <code>: the code on GitHub.
		"pages.about.check.body":    "La <link>página de metodología</link> tiene las reglas que usamos para elegir viviendas similares y cómo las probamos con apelaciones pasadas. El código es <code>abierto y está en GitHub</code>.",
		"pages.about.contact.title": "Contacto",
		// {email}: the support address.
		"pages.about.contact.body": "Escriba a {email}. Si un número de su informe no parece correcto, incluya el PIN y lo revisaremos con los datos del condado.",

		// Terms of use.
		"pages.terms.title": "Términos de uso",
		"pages.terms.desc":  "Los términos de uso de AssessGap: qué es y qué no es el sitio, sus decisiones, sin garantía, uso aceptable y cómo comunicarse con nosotros.",
		// {date}: when the page last changed.
		"pages.terms.updated":        "Última actualización: {date}.",
		"pages.terms.lead":           "AssessGap es operado por AssessGap LLC (\"nosotros\"). Al usar AssessGap, usted acepta estos términos.",
		"pages.terms.what.title":     "Qué es AssessGap",
		"pages.terms.what.body":      "AssessGap es una herramienta informativa. Compara valores tasados de viviendas similares con datos públicos del Condado de Cook. No es un bufete de abogados, no ofrece asesoría legal, no lo representa ante ningún organismo de gobierno, y no es una tasación ni una opinión sobre el valor de ninguna propiedad. AssessGap no está afiliado con el <en>Cook County Assessor</en> (Tasador del Condado de Cook), la <en>Board of Review</en> (Junta de Revisión) ni ninguna oficina de gobierno.",
		"pages.terms.yours.title":    "Sus decisiones",
		"pages.terms.yours.body":     "Decidir si apelar, y todo lo que presente, es decisión y responsabilidad suya. Puede presentar una apelación por su cuenta, sin costo, sin usar AssessGap. Los resultados dependen de datos públicos que pueden contener errores, y los resultados de una apelación nunca están garantizados.",
		"pages.terms.warranty.title": "Sin garantía",
		"pages.terms.warranty.body":  "AssessGap se ofrece \"tal cual\". En la medida en que la ley lo permita, renunciamos a toda garantía y no somos responsables de ningún daño indirecto o consecuente.",
		"pages.terms.use.title":      "Uso aceptable",
		"pages.terms.use.body":       "No extraiga datos del sitio de forma masiva, no interfiera con su funcionamiento ni lo use para nada ilegal.",
		"pages.terms.contact.title":  "Contacto",
		// {email}: the support address.
		"pages.terms.contact.body": "Preguntas: {email}.",

		// Privacy.
		"pages.privacy.title": "Privacidad",
		"pages.privacy.desc":  "Qué recopila AssessGap y por qué: registros del servidor que se guardan unos 30 días, correos de recordatorio, y nada de análisis de terceros ni cookies de rastreo.",
		// {date}: when the page last changed.
		"pages.privacy.updated":       "Última actualización: {date}.",
		"pages.privacy.collect.title": "Qué recopilamos",
		"pages.privacy.collect.logs":  "<strong>Búsquedas y páginas que usted ve.</strong> Los registros de nuestro servidor guardan cada solicitud: la dirección web (URL) de la página, su dirección IP, los datos que su navegador envía con ella (como su tipo e idioma) y la página de la que viene. En la URL de una página de informe reemplazamos el PIN por un marcador, pero un PIN o la dirección de una vivienda todavía puede aparecer en una URL registrada, por ejemplo una que usted escribió en el cuadro de búsqueda. Usamos los registros para resolver problemas, bloquear abusos y contar el uso, y los borramos después de unos 30 días. Las páginas de inscripción, confirmación y cancelación de la suscripción por correo no se registran. Los datos de las propiedades son registros públicos del condado.",
		"pages.privacy.collect.email": "<strong>Su dirección de correo electrónico, si se inscribe para recibir recordatorios</strong>, con el municipio y el tipo de recordatorio. Nunca guardamos un PIN ni una dirección postal con su correo electrónico.",
		"pages.privacy.collect.sent":  "<strong>Los correos que usted nos envía</strong>, para poder responderlos.",
		"pages.privacy.collect.none":  "No usamos rastreadores publicitarios ni análisis de terceros, y no ponemos cookies de rastreo.",
		// The emails we send are in English (for now).
		"pages.privacy.emails.title":  "Los correos que enviamos",
		"pages.privacy.emails.what":   "Los correos están en inglés. Primero, un correo con un enlace para confirmar su dirección. No enviamos nada más hasta que confirme, y si no confirma en 30 días, borramos su dirección. Después, para un municipio, como máximo dos correos cada vez que la <en>Board of Review</en> lo abre para apelaciones: uno cuando abre y otro 7 días antes de que cierre. Para un tipo de propiedad que todavía no podemos revisar, no se envía nada automáticamente.",
		"pages.privacy.emails.resend": "Resend (resend.com), un servicio de correo de EE. UU., los envía por nosotros. Recibe su dirección de correo electrónico y lo que dice cada correo: el municipio, sus fechas y los enlaces para confirmar o cancelar la suscripción. Nunca recibe un PIN ni una dirección postal. Resend guarda su propio registro de los correos que envía, según su propia política de privacidad. Nuestros correos no tienen imágenes de rastreo, y sus enlaces llevan directamente a este sitio o a la <en>Board of Review</en>.",
		"pages.privacy.unsub.title":   "Cancelar la suscripción",
		"pages.privacy.unsub.body":    "Cada correo tiene un enlace para cancelar la suscripción. Borra su dirección de nuestra lista de inmediato, para todos los municipios. Guardamos durante un año un código generado a partir de ella (no la dirección misma), para que nadie pueda volver a inscribirla, ni siquiera usted: para volver a recibir correos antes de que pase el año, escríbanos. Nuestras copias de seguridad nocturnas se guardan durante un mes aproximadamente, así que una dirección borrada sale de ellas en un mes aproximadamente.",
		"pages.privacy.use.title":     "Qué hacemos con su correo electrónico",
		"pages.privacy.use.body":      "Usamos su correo electrónico solo para los correos que usted pidió. No lo vendemos, y solo lo compartimos con Resend, para enviarlos.",
		"pages.privacy.delete.title":  "Borrar sus datos",
		// {email}: the support address.
		"pages.privacy.delete.body": "Escriba a {email} y borraremos su correo electrónico y todo lo que esté vinculado a él.",
	})
}
