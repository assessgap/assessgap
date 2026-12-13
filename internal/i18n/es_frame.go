package i18n

// The frame: the header, the phone menu, the footer, the shared components'
// own words, the link previews, the 404s and the error pages.
func init() {
	add(Es, Catalog{
		// The language strip's landmark and the footer's label over the same list.
		"frame.languages":  "Idioma",
		"frame.also_in":    "Esta página también está en español",
		"frame.translated": "Esta página se tradujo del inglés con inteligencia artificial (IA) y la revisó una segunda IA, independiente de la primera. La página en inglés es la de referencia: <link>leer esta página en inglés</link>.",

		// The header's links (the desktop bar and the phone menu).
		"frame.nav.main":      "Principal",
		"frame.nav.check":     "Revisar mi vivienda",
		"frame.nav.townships": "Fechas de apelación por municipio",
		// Short form for narrow screens.
		"frame.nav.townships_short": "Municipios",
		"frame.nav.how":             "Cómo funciona",
		// Lake County's header links.
		"frame.nav.lake_check":     "Revisar una vivienda",
		"frame.nav.lake_townships": "Municipios",
		// The phone menu's button.
		"frame.menu": "Menú",

		// The footer's two link lists, headed "Site" and "About".
		"frame.footer.site":        "Sitio",
		"frame.footer.deadlines":   "Todas las fechas límite de apelación",
		"frame.footer.guides":      "Guías para apelar",
		"frame.footer.methodology": "Metodología",
		"frame.footer.data":        "Datos de resultados de apelaciones",
		"frame.footer.about_head":  "Acerca de",
		"frame.footer.about":       "Acerca de",
		"frame.footer.terms":       "Términos",
		"frame.footer.privacy":     "Privacidad",
		// The link to the source code on GitHub.
		"frame.footer.source":     "Gratis y de código abierto",
		"frame.footer.disclaimer": "AssessGap es una herramienta gratuita e independiente de AssessGap LLC. No estamos afiliados con el <en>Cook County Assessor</en> (Tasador del Condado de Cook), la <en>Board of Review</en> (Junta de Revisión) ni ninguna oficina de gobierno. No somos un bufete de abogados, no damos asesoría legal, y nada aquí es una tasación.",

		// Read by screen readers after every link to another site.
		"frame.new_tab":    "(se abre en una pestaña nueva)",
		"frame.in_english": "en inglés",
		// The breadcrumbs' landmark, and the two crumbs many pages share.
		"frame.breadcrumb":      "Ruta de navegación",
		"frame.crumb.home":      "Inicio",
		"frame.crumb.townships": "Municipios",
		// A long page's list of its sections.
		"frame.on_this_page": "En esta página",
		// The first link on every page, for keyboard users.
		"frame.skip": "Saltar al contenido",
		// A Back link in the guided check.
		// The guided check's step bar.
		// The side column beside a long page (its landmark's name).
		"frame.side.more": "Más",

		// A link preview and the preview image's description.
		"frame.share.title":      "AssessGap: revisión gratuita para apelar el impuesto a la propiedad en el Condado de Cook",
		"frame.share.desc":       "Revisión gratuita y de código abierto que compara el valor tasado de una vivienda del Condado de Cook con viviendas similares cercanas, con datos públicos del condado.",
		"frame.share.image_alt":  "AssessGap: revisión gratuita y de código abierto para apelar el impuesto a la propiedad en el Condado de Cook",
		"frame.share.lake_title": "AssessGap: revisión gratuita para apelar el impuesto a la propiedad en el Condado de Lake",
		"frame.share.lake_desc":  "Revisión gratuita y de código abierto que compara el valor tasado de una vivienda del Condado de Lake, Illinois, con viviendas similares cercanas, con datos públicos del condado.",

		// The email signup form's errors.

		// The 404 page: its tab title, heading and line.
		"notfound.title": "No encontrado",
		"notfound.h1":    "No encontramos esa página o PIN",
		"notfound.lead":  "Busque su vivienda por dirección o PIN, o vaya a una de las páginas de abajo.",
		// The links under a 404 or the error page.
		"notfound.links.home": "Página de inicio",
		// The 404 for a township name that doesn't exist.
		"notfound.township.title": "Municipio no encontrado",
		"notfound.township.crumb": "No encontrado",
		"notfound.township.h1":    "No encontramos ese municipio",
		"notfound.township.lead":  "El Condado de Cook tiene 38 municipios. Elija el suyo abajo, o vea las <link>fechas de apelación por municipio</link>.",

		// The error page (500). {email} is the support address.
		"error.title": "Algo salió mal",
		"error.h1":    "Algo salió mal de nuestro lado",
		"error.lead":  "Inténtelo de nuevo en un minuto. Si sigue pasando, escriba a <link>{email}</link>.",
		// The page shown instead of the evidence report PDF for a home that
		// has none. {home} is its address.
		"error.no_report.title": "Informe de evidencia · {home}",
		"error.no_report.body":  "El informe de evidencia compara una vivienda con viviendas similares cercanas, así que no hay uno para esta. Aun así, puede apelar: los analistas de la <en>Board of Review</en> (Junta de Revisión) buscan sus propias viviendas similares para cada apelación.",
		"error.no_report.back":  "Ver qué puede hacer con esta vivienda",
		// The link back for a tax-exempt property, which has no steps.
		"error.no_report.back_exempt": "Volver a esta propiedad",
		"frame.past_results":          "Resultados pasados de quienes decidieron apelar, no una predicción para ninguna vivienda en particular.",
	})
}
