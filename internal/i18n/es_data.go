package i18n

// /data: los resultados de apelaciones de la Board of Review por año y clase,
// y las descargas en CSV (que quedan en inglés). {years} es un período de
// años fiscales, "2023–2025".
func init() {
	add(Es, Catalog{
		"data.crumb.data": "Datos",
		// El encabezado de la página y el nombre del conjunto de datos.
		"data.title":       "Resultados de apelaciones ante la <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook)",
		"data.title_years": "Resultados de apelaciones ante la <en>Cook County Board of Review</en>, años fiscales {years}",
		// El título de búsqueda.
		"data.tab_title": "Resultados de apelaciones ante la <en>Cook County Board of Review</en>, {years}",
		// La descripción de búsqueda.
		"data.desc":       "Resultados de apelaciones ante la <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook) por año, clase, municipio y vecindario, presentadas por el propietario y por abogados, con archivos CSV.",
		"data.desc_years": "Resultados de apelaciones ante la <en>Cook County Board of Review</en> (Junta de Revisión del Condado de Cook) para los años fiscales {years} por año y clase, presentadas por el propietario y por abogados, con archivos CSV por municipio y vecindario.",
		// La advertencia que sigue a toda tasa de apelaciones pasadas, en las
		// páginas de municipios, vecindarios y datos. No debe leerse como una
		// predicción.
		// La advertencia sobre la selección, después de la anterior.
		"data.caveat": "Los propietarios deciden si apelan, y los abogados deciden qué casos toman, así que estas tasas describen las apelaciones que se presentaron. No comparan a los propietarios con los abogados, ni dicen qué obtendría una apelación de ninguna vivienda en particular.",
		// {rate}: un porcentaje, "62%"; {appeals}: una cantidad.
		"data.lead":          "En los datos abiertos del Condado de Cook sobre las decisiones de la <en>Board of Review</en> (Junta de Revisión) para los años fiscales {years}, el {rate} de las {appeals} apelaciones que los propietarios presentaron por su cuenta para viviendas que no son condominios obtuvo una reducción.",
		"data.unavailable":   "Las tablas de apelaciones no están disponibles en este momento. Inténtelo de nuevo en un minuto.",
		"data.by_year":       "Por año fiscal, {years}",
		"data.by_class":      "Por clase",
		"data.by_class_help": "Las clases de propiedad del <en>Assessor</en>, agrupadas. Nuestra revisión cubre el primer grupo.",
		"data.tax_year":      "Año fiscal {year}",
		// Las tablas: un título, los encabezados de columna y los nombres de fila
		// de los grupos de clases.
		"data.table_caption": "Cada celda: el porcentaje de las apelaciones presentadas que obtuvo una reducción.",
		"data.col_tax_year":  "Año fiscal",
		"data.col_class":     "Clase",
		"data.col_self":      "Presentada por el propietario",
		"data.col_attorney":  "Presentada por un abogado",
		"data.group.checked": "Casas y casas adosadas (clases 202–210, 234, 278, 295)",
		"data.group.flats":   "Edificios de 2 a 6 unidades (clases 211, 212)",
		"data.group.other":   "Otras clases residenciales, sin condominios",
		// Una celda: "62% de 130". <rate> va en negrita.
		"data.cell":    "<rate>{reduced}</rate> de {appeals}",
		"data.too_few": "muy pocas para una tasa",
		// Las descargas.
		"data.files":                "Descargar los datos",
		"data.file_townships#one":   "Por municipio, {years} (CSV, {n} municipio)",
		"data.file_townships#other": "Por municipio, {years} (CSV, {n} municipios)",
		"data.file_nbhds#one":       "Por vecindario del <en>Assessor</en>, {years} (CSV, {n} vecindario)",
		"data.file_nbhds#other":     "Por vecindario del <en>Assessor</en>, {years} (CSV, {n} vecindarios)",
		"data.file_groups":          "Por grupo de clases, {years} (CSV)",
		"data.file_classes":         "Por clase, {years} (CSV)",
		"data.files_help":           "Una fila por grupo, año fiscal y tipo de apelante, con el número de apelaciones, cuántas redujo la <en>Board</en> y el porcentaje. En una fila con menos de 50 apelaciones, las reducciones y el porcentaje quedan en blanco. Para la tabla por clase de arriba, use el archivo por grupo de clases: por esos espacios en blanco, las filas del archivo por clase no suman lo mismo. Cada archivo empieza con líneas que comienzan con # y que indican la fuente y esta advertencia.",
		"data.method":               "De dónde salen las cifras",
		// "Decrease" es la palabra de la Board en los datos. <link>: el conjunto
		// de datos del condado, en una pestaña nueva.
		"data.method_body": "Cada decisión de la <en>Board of Review</en> sobre una propiedad residencial que no es un condominio (clases 299 y 399), años fiscales {years}, de los <link>datos abiertos del Condado de Cook</link>, para propiedades que están en los datos de parcelas del <en>Assessor</en>, que indican el municipio y el vecindario. Una reducción es una decisión de la <en>Board</en> de \"Decrease\" (reducción), de cualquier tamaño. \"Presentada por el propietario\" significa que la <en>Board</en> registró que el contribuyente presentó la apelación; las demás, incluidas algunas sin apelante registrado, cuentan como presentadas por un abogado. Un grupo con menos de 50 apelaciones muestra su número pero no una tasa. Son las mismas apelaciones que hay detrás de la cifra de la página de inicio y de la página de cada municipio y vecindario.",
		"data.cite":        "Cómo citar",
		// {title}: data.title_years.
		"data.cite_body": "AssessGap, \"{title},\" https://assessgap.com/il/cook/data, a partir de los datos abiertos del Condado de Cook (apelaciones ante la <en>Board of Review</en>). Indique la fecha en que los descargó.",
		"data.outcome":   "En el año fiscal {year}, {rate} de las {appeals} apelaciones ante la <en>Board of Review</en> que propietarios del Condado de Cook presentaron por su cuenta, para viviendas que no son condominios, obtuvieron una reducción.",
	})
}
