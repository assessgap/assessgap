package i18n

// Lake County, Illinois's pages (internal/web/lake.go, views/lake*.templ):
// its frame, /lake, its search, its townships, the two check screens and its
// error pages. "Lake County Board of Review", "Smartfile", "Township
// Assessor's Office", "Lake County Comparable Property Grid" and "Property
// Tax Appeal Board" are official names: keep them in English (with a
// translation in parentheses the first time on a page). Township names are
// data and stay English.
func init() {
	add(Es, Catalog{
		// The county's name: beside the brand in the header and footer, a
		// breadcrumb, the footer's heading.
		"lake.county": "Condado de Lake",
		// The header's and footer's link to the search on /lake.
		"lake.check_home": "Revisar una vivienda",
		// A link and heading: the list of Lake's townships.
		"lake.townships": "Municipios",
		// A home with no address: its 10-digit PIN ("PIN 02-07-401-105").
		"lake.pin": "PIN {pin}",

		// The footer.
		// A link to the county's page of each township's filing dates (the
		// county posts them, Rules II.F).
		"lake.footer.dates": "Fechas de presentación por municipio",
		// A link to the Board of Review's rules (a PDF); {year} is their year.
		"lake.footer.rules": "Las reglas de {year} de la <en>Board</en>",
		// {year} is the year of the Board's rules the steps follow.
		"lake.footer.sources":    "Los valores tasados, los registros de construcción y las ventas vienen de los datos públicos del Condado de Lake: la capa de parcelas GIS del condado y su Data Extract (extracto de datos del Condado de Lake). Los pasos para presentar siguen las reglas de {year} de la <en>Lake County Board of Review</en> (Junta de Revisión del Condado de Lake).",
		"lake.footer.disclaimer": "AssessGap es una herramienta gratis e independiente de AssessGap LLC. No estamos afiliados con el Condado de Lake, su <en>Board of Review</en>, la <en>Chief County Assessment Office</en> (oficina principal de evaluación del condado), ningún tasador de municipio ni ninguna oficina de gobierno. No somos un bufete de abogados, no damos asesoría legal, y nada aquí es una tasación.",

		// /lake: the tab title, the search engines' description, the page.
		"lake.home.title":   "Revisión para apelar el impuesto a la propiedad en el Condado de Lake",
		"lake.home.desc":    "Compare la evaluación de una vivienda del Condado de Lake, Illinois, con la de viviendas similares cercanas.",
		"lake.home.heading": "Condado de Lake, Illinois",
		"lake.home.lead":    "Compare el valor tasado de la construcción por pie cuadrado de su vivienda con el de viviendas similares de su vecindario, con los datos públicos del condado.",
		// For screen readers: the search's section.
		"lake.home.check_label": "Revisar una vivienda del Condado de Lake",
		// 35 ILCS 200/16-55 is the Illinois law that sets the deadline; keep it.
		"lake.home.appeals": "Las apelaciones se presentan ante la <en>Lake County Board of Review</en> (Junta de Revisión del Condado de Lake). Cada municipio tiene sus propias fechas: las apelaciones vencen 30 días después de que se publican sus valores tasados (35 ILCS 200/16-55).",
		// After lake.home.appeals, and on /il/lake/townships: whether the
		// county has posted any township's dates for {year}, the coming session.
		"lake.home.dates_none": "El condado todavía no ha publicado las fechas de {year} de ningún municipio. La página de cada municipio ofrece un correo cuando se publiquen.",
		"lake.home.dates_some": "La página de cada municipio tiene sus fechas de {year}, o un correo para cuando el condado las publique.",

		// The search form.
		"lake.search.label":  "Su dirección en el Condado de Lake o su PIN de 10 dígitos",
		"lake.search.button": "Revisar",
		"lake.search.hint":   "Casas unifamiliares. También sirve el PIN de 10 dígitos de su factura de impuestos, con o sin guiones.",
		// The search's results page.
		"lake.search.title": "Buscar en el Condado de Lake",
		// A Cook County PIN typed in Lake's search; the link opens it in Cook's check.
		"lake.search.cook": "Ese es un PIN de 14 dígitos del Condado de Cook. <link>Revíselo en el Condado de Cook</link>",
		// {q} is what the reader typed.
		"lake.search.none": "Ninguna vivienda del Condado de Lake coincide con \"{q}\". Pruebe con el número y el nombre de la calle, o con el PIN de 10 dígitos de su factura de impuestos.",

		// The check's two screens: their names in the step bar and the tab title.
		"lake.check.stand": "Cómo se compara",
		"lake.check.file":  "Cómo apelar",
		// The main button on the first screen, for a home above similar homes.
		"lake.check.next": "Siguiente: cómo apelar en el Condado de Lake",
		// The same button for any other home, and on the PDF's no-report page.
		"lake.check.see_how": "Ver cómo funcionan las apelaciones en el Condado de Lake",
		// Back to the search; also the second screen's last button.
		"lake.check.another": "Revisar otra vivienda",
		// A link to the home's township page: "Ela Township".
		"lake.check.township": "Municipio de {township}",
		// The first screen's link to the home's township page (its filing
		// window, the email signup, the rules): "Ela Township's appeal page".
		"lake.check.township_page": "Página de apelaciones del municipio de {township}",
		// The home's values as the county has them: dollar amounts and square feet.
		"lake.check.record": "Valor tasado de {av} (construcción {building}, terreno {land}). {sqft} pies cuadrados de área habitable sobre el nivel del suelo.",
		// Which values the page compares. {year} is the roll year.
		"lake.check.year_published": "Estos son los valores tasados de {year} que publicó el tasador del municipio, antes de cualquier cambio de la <en>Lake County Board of Review</en> (Junta de Revisión del Condado de Lake).",
		"lake.check.year_board":     "Estos son los valores tasados de {year} después de la <en>Lake County Board of Review</en> (Junta de Revisión del Condado de Lake).",
		// Added when those values' appeals are past: {year} is theirs, {next} the coming one.
		"lake.check.year_next": "Las apelaciones de los valores de {year} vencieron en {year}. La próxima apelación será sobre los valores tasados de {next}, cuando cada municipio publique los suyos, y entonces estas cifras cambiarán.",
		// For screen readers: the card with the home's recent sale.
		"lake.check.sale_label": "La venta reciente de esta vivienda",
		// The recent sale, as a fact: {price}, {date}; {year} is the year of the
		// appeal the page points to.
		"lake.check.sale": "Esta vivienda se vendió por {price} el {date}, una venta que los registros del condado marcan como calificada. La <en>Board of Review</en> considera una venta entre partes independientes a 12 meses o menos del 1 de enero de {year} como posible evidencia del valor de una vivienda.",
		// The same for a sale on record that falls before the window of the
		// appeal the page points to ({year}).
		"lake.check.sale_outside": "Esta vivienda se vendió por {price} el {date}, una venta que los registros del condado marcan como calificada. Esta venta fue más de 12 meses antes del 1 de enero de {year}, la fecha que usa la regla de la <en>Board</en> para la apelación de {year}.",

		// The township's filing window. {township} is its name, {year} the
		// session's year, dates are written out.
		// The county, not the Board, posts the dates (Rules II.F).
		"lake.window.unposted": "El condado no ha publicado las fechas de presentación de {year} del municipio de {township}.",
		"lake.window.notify":   "Recibir un correo cuando se publiquen",
		"lake.window.upcoming": "Los valores tasados del municipio de {township} se publicarán el {published}; el último día para presentar es el {deadline}.",
		"lake.window.open":     "El municipio de {township} está abierto para apelaciones ante la <en>Board of Review</en> hasta el {deadline}.",
		"lake.window.closed":   "El período de presentación de {year} del municipio de {township} cerró el {deadline}.",

		// The second screen: how to appeal.
		"lake.file.heading": "Apelar ante la <en>Lake County Board of Review</en>",
		"lake.file.homes":   "Las viviendas más similares a la suya",
		// Each similar home's rate ({rate}, dollars per sq ft) against the reader's home.
		"lake.file.home_higher": "{rate}, con un valor tasado más alto por pie²",
		"lake.file.home_lower":  "{rate}, con un valor tasado más bajo por pie²",
		"lake.file.home_same":   "{rate}, con el mismo valor tasado por pie²",
		"lake.file.intro":       "Su vivienda no tiene un valor tasado por pie cuadrado más alto que la mayoría de las viviendas similares, así que esta comparación no la muestra tasada por encima de ellas.",
		"lake.file.report":      "Su informe de evidencia",
		// {closest} is "3 most similar homes"; {lower} is "2 of 3 assessed lower per sq ft than yours".
		"lake.file.report_text": "Un PDF (en inglés) que pone su vivienda junto a sus {closest} ({lower}), con estos pasos.",
		"lake.file.download":    "Descargar el informe (PDF, en inglés)",

		// The Board's published steps (from its 2026 rules). {township} is
		// "Ela Township".
		"lake.steps.grid":                   "Elija sus viviendas comparables",
		"lake.steps.grid_text":              "En <en>Smartfile</en> (portal de presentación en línea de la <en>Board</en> del Condado de Lake) usted arma el <en>Lake County Comparable Property Grid</en> (cuadro de propiedades comparables del Condado de Lake): la <en>Board</en> pide al menos 3 viviendas comparables, y el cuadro admite 5. Usted escribe el PIN de cada vivienda, y el cuadro llena sus datos con los registros del condado.",
		"lake.steps.grid_text_nonreporting": "La <en>Board</en> pide al menos 3 viviendas comparables. La mayoría de los municipios usa el <en>Lake County Comparable Property Grid</en> (cuadro de propiedades comparables del Condado de Lake) de <en>Smartfile</en>, que llena los datos de cada vivienda con los registros del condado. Para el {township}, las reglas de la <en>Board</en> dicen que las apelaciones presentadas en <en>Smartfile</en> se basan en preparar un cuadro de propiedades comparables que se encuentra en el sitio web del tasador del municipio. Las reglas no dan la dirección de ese sitio. La <en>Chief County Assessment Office</en> (oficina principal de evaluación del condado) y su <en>Township Assessor's Office</en> (oficina del tasador del municipio) ayudan con la presentación en línea.",
		"lake.steps.grid_ours":              "Lo que aportamos es la elección de viviendas: abajo están las viviendas de su vecindario más similares a la suya, las mismas de su informe de evidencia, ya sea con un valor tasado más bajo o más alto. Usted elige cuáles ingresar.",
		"lake.steps.talk":                   "Hable con el tasador de su municipio",
		"lake.steps.talk_text":              "Las reglas de la <en>Board</en> aconsejan hablar con su <en>Township Assessor's Office</en> (oficina del tasador del municipio) antes de presentar. La fecha límite no cambia por eso.",
		"lake.steps.file":                   "Presente en <en>Smartfile</en> antes de la fecha límite de su municipio",
		"lake.steps.file_text":              "Las apelaciones se presentan en línea en el portal <en>Smartfile</en> de la <en>Board</en>, un caso por propiedad: una propiedad con varios PIN es un solo caso. La fecha límite es 30 días después de que se publican los valores tasados de {township}. La <en>Board</en> exige su evidencia cuando presenta.",
		// The link to the Board's online filing portal (its name).
		"lake.steps.smartfile": "<en>Smartfile</en>",
		"lake.steps.after":     "Después de presentar",
		// {days} is the number of days to appeal to the state board (30).
		"lake.steps.after_text": "Puede pedir una decisión basada solo en la evidencia, o una audiencia por teléfono, por video o en persona. La <en>Board</en> puede confirmar, bajar o subir un valor tasado. Decide en la audiencia y envía su decisión escrita cuando terminan las audiencias del municipio. Si no está de acuerdo, puede apelar ante la <en>Property Tax Appeal Board</en> (Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois) dentro de los {days} días siguientes a esa decisión escrita.",
		"lake.steps.rules":      "Las reglas de 2026 de la <en>Board</en> (PDF)",
		// On a township's page; {township} is "Ela".
		"lake.nonreporting":          "Según las reglas de la <en>Board</en>, {township} es uno de seis municipios cuyas apelaciones usan un cuadro de propiedades comparables del sitio web del tasador del municipio.",
		"lake.township.not_compared": "Todavía no podemos comparar viviendas en {township}: los registros del condado sobre el tamaño de las viviendas allí están desactualizados para algunas viviendas. Las fechas y los pasos para presentar la apelación siguen vigentes.",

		// /il/lake/townships and each township's page. {name} is the township's name.
		"lake.townships.title": "Municipios del Condado de Lake",
		"lake.township.title":  "Municipio de {name}, Condado de Lake",
		// {year} is the filing session's year.
		"lake.township.window": "Período de presentación ante la <en>Lake County Board of Review</en> (Junta de Revisión del Condado de Lake), {year}",
		"lake.township.dates":  "El condado publica los valores tasados de cada municipio en su propia fecha, y las apelaciones vencen 30 días después. Las fechas de cada municipio están en la <link>página de fechas límite de presentación</link> del condado.",
		// 35 ILCS 200/9-145 is the Illinois law; keep it.
		"lake.township.level": "El Condado de Lake tasa las viviendas a un tercio de su valor justo en efectivo (fair cash value, 35 ILCS 200/9-145).",
		// {level} is the sentence above; the link is the Board's page that states it.
		"lake.township.level_page": "{level} <link>La página de apelaciones de la <en>Board</en></link> dice lo mismo.",
		// The link is the Board's rules (a PDF).
		"lake.township.rules":  "Las apelaciones siguen las <link>reglas de 2026</link> de la <en>Board of Review</en>.",
		"lake.township.notify": "Recibir un correo cuando se publiquen las fechas",

		// Lake's 404, error, email-signup result and no-report pages.
		"lake.notfound.title":   "No encontrada",
		"lake.notfound.heading": "No encontramos esa página ni ese PIN",
		"lake.notfound.text":    "Busque una vivienda del Condado de Lake por dirección o PIN, o elija un municipio.",
		"lake.error.title":      "Algo salió mal",
		"lake.error.heading":    "Algo salió mal de nuestro lado",
		// {email} is the support address, as a link.
		"lake.error.text":   "Inténtelo de nuevo en un minuto. Si sigue pasando, escriba a <link>{email}</link>.",
		"lake.notify.title": "Avisos por correo",
		"lake.links.home":   "Página principal del Condado de Lake",
		// {name} is the home's address.
		"lake.noreport.title": "Informe de evidencia · {name}",
		"lake.noreport.text":  "El informe de evidencia compara una vivienda con viviendas similares cercanas, así que no hay uno para esta. Dónde y cómo presentar ante la <en>Board of Review</en> es igual para todas las viviendas.",
	})
}
