package i18n

// Páginas de vecindarios (/townships/<township>/<code>) y su lista en la
// página de un municipio. Un vecindario es uno de los vecindarios del Cook
// County Assessor: {code} es su código de cinco dígitos, {township} el nombre
// de su municipio y {place} los lugares de sus registros de parcelas ("Oak
// Lawn", "Chicago (ZIP 60655)"); todos quedan en inglés.
func init() {
	add(Es, Catalog{
		"nbhd.crumb": "Vecindario {code}",
		"nbhd.h1":    "Apelaciones del impuesto a la propiedad en {place}",
		// <link>: salta al cuadro de búsqueda más abajo en la página.
		"nbhd.intro":            "Apelaciones ante la Board of Review (Junta de Revisión) en el vecindario {code} del Cook County Assessor (Tasador del Condado de Cook), municipio de {township}. El Assessor agrupa las viviendas cercanas en vecindarios como este, y nuestra revisión compara su vivienda con viviendas del mismo vecindario. ¿No está seguro de que sea el suyo? Use <link>Revisar mi vivienda</link> y la revisión usará el vecindario de su propia vivienda.",
		"nbhd.appeals.heading":  "Propietarios de viviendas que apelaron por su cuenta, {years}",
		"nbhd.appeals.appeals":  "Apelaciones",
		"nbhd.appeals.reduced":  "Obtuvo una reducción",
		"nbhd.appeals.sentence": "{reduced} de {appeals} apelaciones presentadas aquí por propietarios de viviendas sin abogado obtuvieron una reducción.",
		// {reduced}: un porcentaje, "41%".
		"nbhd.appeals.attorney":     "Apelaciones presentadas por abogados: {appeals}, y el {reduced} obtuvo una reducción.",
		"nbhd.when.heading":         "Cuándo puede presentar",
		"nbhd.when.township":        "Las fechas del municipio de {township} y cómo presentar",
		"nbhd.when.guide_own":       "Cómo apelar por su cuenta",
		"nbhd.when.guide_statement": "La declaración escrita",
		// El portal de la Board, mientras no se publican las fechas del municipio.
		"nbhd.when.preregister": "Preinscribirse con la Board",
		"nbhd.check":            "Revisar mi vivienda",
		// El período de la Board of Review del municipio. {days_left}: "quedan 14 días".
		"nbhd.window.open":        "El municipio de {township} está abierto para apelaciones ante la Board of Review hasta el {date} ({days_left}).",
		"nbhd.window.upcoming":    "El municipio de {township} abre para apelaciones ante la Board of Review el {open} y cierra el {close}.",
		"nbhd.window.closed":      "El período de {year} de la Board of Review para el municipio de {township} cerró el {date}. La Board lo abre de nuevo en la próxima sesión.",
		"nbhd.window.unscheduled": "La Board of Review aún no ha publicado las fechas del municipio de {township}. Puede preinscribirse en su portal antes de que abra.",
		// El resumen de una sección plegable.
		"nbhd.fold_summary": "Las cifras, y dónde están las viviendas",
		// Dos tablas: apelaciones según quién presentó, y dónde están las viviendas.
		"nbhd.table.filers_caption": "Apelaciones ante la Board of Review según quién presentó",
		"nbhd.table.filed_by":       "Presentada por",
		"nbhd.table.appeals":        "Apelaciones",
		"nbhd.table.reduced":        "Reducidas",
		"nbhd.table.avg_cut":        "Reducción promedio",
		"nbhd.table.row_owners":     "Propietarios por su cuenta",
		"nbhd.table.row_attorneys":  "Abogados",
		"nbhd.table.places_caption": "Dónde están las casas y casas adosadas de este vecindario",
		"nbhd.table.place":          "Lugar en el registro de la parcela",
		"nbhd.table.homes":          "Viviendas",
		"nbhd.table.share":          "Porcentaje",
		"nbhd.table.zip":            "ZIP {zip}",
		"nbhd.table.no_muni":        "Sin municipalidad en el registro",
		"nbhd.notes.appeals":        "Decisiones de la Board of Review según los datos abiertos del condado, años fiscales {years}, para propiedades residenciales que no son condominios en este vecindario. Una apelación es una propiedad en un año fiscal, así que una vivienda que apeló dos veces cuenta dos veces. La reducción promedio cuenta solo las apelaciones que obtuvieron una, como porcentaje del valor tasado.",
		// {homes}: una cantidad, "1,234".
		"nbhd.notes.places": "Los lugares salen de los registros de parcelas del Assessor para las {homes} casas y casas adosadas de aquí. Un lugar con menos de una décima parte de ellas no aparece en la lista.",
		// Los enlaces al pie de la página, para lectores de pantalla.
		"nbhd.more_nav": "Más en este municipio",
		"nbhd.back":     "Vecindarios en {township}",
		"nbhd.guides":   "Guías",

		// El nombre de un vecindario cuando no tiene uno mejor, formado a partir
		// de sus registros de parcelas. {zips}: "60625, 60630". {place}: "Oak Lawn".
		"nbhd.place.zip":          "ZIP {zips}",
		"nbhd.place.zip_area":     "Zona del ZIP {zip}",
		"nbhd.place.code":         "Vecindario {code}",
		"nbhd.place.with_zip":     "{place} (ZIP {zips})",
		"nbhd.place.chicago_area": "Zona de Chicago {zip}",
		"nbhd.place.area":         "Zona de {place}",
		// Los dos últimos de una lista de lugares: "Oak Lawn, Hometown y Chicago Ridge".
		"nbhd.place.and": "{list} y {last}",
		// Títulos de búsqueda, del más largo al más corto; se usa el más corto que cabe.
		"nbhd.title.long":  "Apelaciones del impuesto a la propiedad en {place}, vecindario {code}",
		"nbhd.title.short": "Apelaciones de impuestos en {place}, vecindario {code}",
		"nbhd.title.code":  "Apelaciones del impuesto a la propiedad, vecindario {code}",
		// Descripciones de búsqueda. {appeals}: una cantidad; {years}: "2023–2025".
		"nbhd.desc.long":  "{place}, municipio de {township}, Condado de Cook, vecindario {code}: {appeals} apelaciones ante la Board of Review presentadas por los propietarios por su cuenta en {years}, y el porcentaje que obtuvo una reducción.",
		"nbhd.desc.short": "{place}, municipio de {township}, Condado de Cook, vecindario {code}: {appeals} apelaciones ante la Board of Review presentadas por los propietarios por su cuenta en {years}.",

		// La lista en la página de un municipio. {n}: al menos 50.
		"nbhd.list.intro":     "Cómo les fue a las apelaciones en cada vecindario del Assessor con al menos {n} apelaciones de propietarios de viviendas por su cuenta, según los lugares de sus registros de parcelas.",
		"nbhd.list.row#one":   "Vecindario {code} · {appeals} apelación",
		"nbhd.list.row#other": "Vecindario {code} · {appeals} apelaciones",
		"nbhd.list.summary":   "Vecindarios en {name} ({n})",
	})
}
