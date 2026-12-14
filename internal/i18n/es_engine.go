package i18n

// Las oraciones del motor (internal/comps), que muestran la página de
// detalles y la revisión guiada: los motivos del informe, los datos por
// verificar, el registro junto a viviendas similares, las diferencias entre
// viviendas, las exenciones de la factura y por qué una propiedad no se puede
// comparar.
//
// Slots: {pct} es un porcentaje entero con su signo; {rate}, {median} y otras
// cifras de dinero llegan formateadas; {n} es una cantidad que elige la forma
// del plural.
func init() {
	add(Es, Catalog{
		// ---- Los motivos del informe, bajo el gráfico en la página de detalles.
		"engine.reason.too_few#one":   "Encontramos solo {n} vivienda similar en su vecindario. Son muy pocas para una comparación justa.",
		"engine.reason.too_few#other": "Encontramos solo {n} viviendas similares en su vecindario. Son muy pocas para una comparación justa.",
		// {rate} y {median} son dólares de valor tasado de la construcción por
		// pie cuadrado; {rel} es uno de engine.rel.*.
		"engine.reason.rate#one":   "Su construcción tiene un valor tasado de {rate} por pie². La mediana de {n} vivienda similar en su vecindario es {median}, así que la suya está {rel}.",
		"engine.reason.rate#other": "Su construcción tiene un valor tasado de {rate} por pie². La mediana de {n} viviendas similares en su vecindario es {median}, así que la suya está {rel}.",
		"engine.rel.in_line":       "en línea con la mediana",
		"engine.rel.above":         "{pct} por encima de la mediana",
		"engine.rel.below":         "{pct} por debajo de la mediana",
		// {search} es engine.search: cómo se eligieron las viviendas similares.
		"engine.reason.widened": "No había suficientes viviendas muy parecidas, así que ampliamos la búsqueda ({search}). Por eso la comparación es menos estrecha.",
		// {land}, {value} y {less} son valores tasados en dólares, no valores
		// de venta ni impuestos.
		"engine.reason.median_rate": "Con el valor tasado mediano por pie² de las viviendas similares, más su terreno ({land}), el valor tasado de su vivienda sería {value}, o {less} menos que ahora.",
		// Una tasa pasada y su advertencia, siempre juntas. {group} es uno de
		// engine.group.*; {rate} es un número entero, antes del signo de por ciento.
		"engine.reason.past_rate":  "En 2025, los propietarios de viviendas que apelaron por su cuenta con una construcción {group} obtuvieron una reducción alrededor del {rate} % de las veces. Eso es lo que pasó con apelaciones pasadas, no es una predicción para ninguna vivienda en particular.",
		"engine.group.0":           "al menos 1 % por encima de la mediana y por encima de tres cuartas partes o más de las viviendas similares",
		"engine.group.1":           "al menos 1 % por encima de la mediana pero por encima de menos de tres cuartas partes de las viviendas similares",
		"engine.group.2":           "a menos de 1 % de la mediana",
		"engine.group.3":           "más de 1 % por debajo de la mediana pero aún por encima de una cuarta parte o más de las viviendas similares",
		"engine.group.4":           "más de 1 % por debajo de la mediana y por encima de menos de una cuarta parte de las viviendas similares",
		"engine.reason.thin#one":   "Esto se basa en solo {n} vivienda similar.",
		"engine.reason.thin#other": "Esto se basa en solo {n} viviendas similares.",

		// ---- Cómo se eligieron las viviendas similares (una frase en
		// minúscula dentro del motivo de búsqueda ampliada y del título de la
		// tabla). {sf} es un porcentaje.
		"engine.search":                        "mismo vecindario, {who}, pies cuadrados de la construcción dentro de ±{sf}{age}{within}",
		"engine.search.age#one":                ", año de construcción dentro de ±{n} año",
		"engine.search.age#other":              ", año de construcción dentro de ±{n} años",
		"engine.search.within_mile":            ", a menos de {miles} milla",
		"engine.search.within_miles":           ", a menos de {miles} millas",
		"engine.search.class":                  "clase {class}",
		"engine.search.one_story_homes":        "casas de un piso",
		"engine.search.multi_story_homes":      "casas de varios pisos",
		"engine.search.townhome_homes":         "casas adosadas",
		"engine.search.same_house_type":        "el mismo tipo de casa",
		"engine.search.lake_multi_story_homes": "casas de más de un piso",

		// ---- Datos por verificar, bajo su fila de "Lo que el Assessor tiene
		// registrado". Las cifras son de los registros del condado.
		"engine.flag.land":    "Verifique el valor tasado de su terreno. El <en>Assessor</en> tiene un AV del terreno de {land_av} en {land_sf} pies cuadrados, o {rate} por pie². La mediana de viviendas similares es {median} por pie², y por lo general el terreno se tasa con una misma tasa en todo un vecindario.",
		"engine.flag.bldg_sf": "Verifique los pies cuadrados de su construcción. El <en>Assessor</en> tiene {sf} pies cuadrados. La mediana de {n} viviendas de su vecindario con {rooms} cuartos y {beds} dormitorios es {median} pies cuadrados. Si el registro está equivocado, corregirlo puede importar más que cualquier comparación.",
		"engine.flag.beds":    "Verifique el número de cuartos. El registro tiene {beds} dormitorios pero solo {rooms} cuartos en total.",
		"engine.flag.fbath":   "Verifique el número de baños. El registro no tiene ningún baño completo.",
		"engine.flag.yrblt":   "Verifique el año de construcción. El registro tiene {year}.",
		// {baths} es engine.baths.*; {median} puede tener un decimal ("2.5").
		"engine.flag.baths":          "Verifique el número de baños. El <en>Assessor</en> tiene {baths}. La mediana de {n} viviendas de su vecindario con {rooms} cuartos y {beds} dormitorios es {median} baños (un medio baño cuenta como medio).",
		"engine.flag.bsmt_fin":       "Verifique el acabado del sótano. El <en>Assessor</en> lo tiene como terminado (un cuarto de recreo), pero {m} de las {n} viviendas similares con sótano lo tienen sin terminar.",
		"engine.flag.air":            "Verifique el aire central. El <en>Assessor</en> tiene aire central en el registro, pero {m} de las {n} viviendas similares no lo tienen.",
		"engine.baths.full#one":      "{n} baño completo",
		"engine.baths.full#other":    "{n} baños completos",
		"engine.baths.half#one":      "{n} medio baño",
		"engine.baths.half#other":    "{n} medios baños",
		"engine.baths.full_and_half": "{full} y {half}",

		// ---- Las características registradas de una vivienda, en minúscula;
		// las tablas ponen en mayúscula la primera letra.
		"engine.word.one_story":            "de 1 piso",
		"engine.word.one_and_a_half_story": "de 1.5 pisos",
		"engine.word.two_story":            "de 2 pisos",
		"engine.word.three_plus_story":     "de 3 pisos o más",
		"engine.word.split_level":          "de niveles divididos",
		"engine.word.frame":                "madera",
		"engine.word.masonry":              "mampostería",
		"engine.word.frame_and_masonry":    "madera y mampostería",
		"engine.word.stucco":               "estuco",
		"engine.word.full_basement":        "sótano completo",
		"engine.word.partial_basement":     "sótano parcial",
		"engine.word.slab":                 "losa",
		"engine.word.crawl_space":          "espacio de acceso (crawl space)",
		// El tipo de sótano antes de su acabado: "completo, terminado".
		"engine.word.full":            "completo",
		"engine.word.partial":         "parcial",
		"engine.word.basement_finish": "{type}, {finish}",
		"engine.word.finished":        "terminado",
		"engine.word.unfinished":      "sin terminar",
		"engine.word.apartment":       "apartamento",
		// Aire central en el registro.
		"engine.word.yes": "sí",
		"engine.word.no":  "no",
		// Sin garaje o sin chimenea.
		"engine.word.none": "no tiene",
		// El tamaño de un garaje: "para 2 autos".
		"engine.word.cars": "para {n} auto(s)",

		// ---- En qué se diferencia una vivienda similar de la suya: frases
		// cortas unidas con " · ". En "{theirs} vs. {yours}" la vivienda similar
		// va primero.
		"engine.diff.under_tenth_mile":      "a menos de 0.1 mi",
		"engine.diff.miles":                 "a {miles} mi",
		"engine.diff.vs":                    "{theirs} vs. {yours}",
		"engine.diff.vs_finish":             "sótano {theirs} vs. {yours}",
		"engine.diff.class":                 "clase {theirs} vs. {yours}",
		"engine.diff.house_type":            "otro tipo de casa",
		"engine.diff.larger":                "{pct} más grande",
		"engine.diff.smaller":               "{pct} más pequeña",
		"engine.diff.built_later#one":       "construida {n} año después",
		"engine.diff.built_later#other":     "construida {n} años después",
		"engine.diff.built_earlier#one":     "construida {n} año antes",
		"engine.diff.built_earlier#other":   "construida {n} años antes",
		"engine.diff.full_bath_more#one":    "{n} baño completo más",
		"engine.diff.full_bath_more#other":  "{n} baños completos más",
		"engine.diff.full_bath_fewer#one":   "{n} baño completo menos",
		"engine.diff.full_bath_fewer#other": "{n} baños completos menos",
		"engine.diff.half_bath_more#one":    "{n} medio baño más",
		"engine.diff.half_bath_more#other":  "{n} medios baños más",
		"engine.diff.half_bath_fewer#one":   "{n} medio baño menos",
		"engine.diff.half_bath_fewer#other": "{n} medios baños menos",
		"engine.diff.air_vs_none":           "aire central vs. sin aire central",
		"engine.diff.no_air_vs_air":         "sin aire central vs. aire central",
		"engine.diff.no_fireplace":          "sin chimenea",
		"engine.diff.fireplaces#one":        "{n} chimenea",
		"engine.diff.fireplaces#other":      "{n} chimeneas",
		// {size} es engine.word.cars.
		"engine.diff.garage":    "garaje {size}",
		"engine.diff.no_garage": "sin garaje",
		"engine.diff.none":      "No hay diferencias en las características registradas que comparamos",

		// ---- Por qué una propiedad no se puede comparar: el encabezado o el
		// texto de la página de detalles y del paso 1. "Assessor" y "Township
		// Assessor" son nombres de oficinas ({valuer}).
		"engine.unsupported.condo":             "Todavía no podemos revisar condominios.",
		"engine.unsupported.two_to_six_flat":   "Todavía no podemos revisar edificios de 2 a 6 unidades.",
		"engine.unsupported.no_type":           "El condado no tiene un tipo de propiedad registrado para este PIN, así que no hay con qué compararla.",
		"engine.unsupported.exempt":            "Esta propiedad está exenta de impuestos, así que no hay nada que comparar.",
		"engine.unsupported.not_home":          "Esto no es una vivienda, así que no podemos compararlo con viviendas. Revisamos casas unifamiliares y casas adosadas.",
		"engine.unsupported.other_kind":        "Revisamos casas unifamiliares y casas adosadas, no este tipo de propiedad.",
		"engine.unsupported.townhouse":         "Todavía no podemos revisar casas adosadas.",
		"engine.unsupported.lake_multi":        "Todavía no podemos revisar edificios de dos unidades ni otros edificios con más de una vivienda.",
		"engine.unsupported.lake_x":            "Revisamos casas unifamiliares. En los registros del condado, la mayoría de las viviendas de este tipo de casa son condominios, casas adosadas o edificios con más de una vivienda, así que todavía no podemos compararla.",
		"engine.unsupported.lake_not_home":     "Esto no es una vivienda, así que no podemos compararlo con viviendas. Revisamos casas unifamiliares.",
		"engine.unsupported.lake_no_type":      "El condado no tiene un tipo de casa registrado para este PIN, así que no hay con qué compararla.",
		"engine.unsupported.lake_cuba":         "Todavía no podemos comparar viviendas en el municipio (township) de {township}. Comparamos las viviendas por su tamaño en los registros de parcelas GIS del condado de Lake, y los registros de tamaño del condado para {township} no se actualizan desde que el tasador del municipio dejó de enviarle datos al condado en 2019. Cuando revisamos 20 viviendas de {township} contra los registros del propio tasador del municipio en diciembre de 2026, el tamaño del condado era menor en 4.",
		"engine.unsupported.lake_small_sqft":   "No podemos comparar esta vivienda. El registro del condado le da {sf} pies cuadrados de superficie habitable, menos de los {min} pies cuadrados que necesitamos para comparar una vivienda. Verifique los datos de su vivienda con el {valuer}.",
		"engine.unsupported.lake_rebuilt_none": "No podemos comparar esta vivienda. El condado no tiene registrado un valor de construcción para ella en {since}, y sí lo tiene en {year}. El tasador del municipio (township) de {township} dejó de enviar los registros de las viviendas al condado en 2019, así que el tamaño registrado puede estar desactualizado.",
		"engine.unsupported.lake_rebuilt_low":  "No podemos comparar esta vivienda. El valor de su construcción en {since} era menos de una quinta parte de su valor de {year}. El tasador del municipio (township) de {township} dejó de enviar los registros de las viviendas al condado en 2019, así que el tamaño registrado puede estar desactualizado.",
		"engine.unsupported.no_chars":          "No hay características de la construcción registradas para este PIN.",
		"engine.unsupported.multi_card":        "Esta propiedad tiene más de una construcción en el registro. Todavía no podemos revisar esas propiedades.",
		"engine.unsupported.no_sqft":           "No hay pies cuadrados de la construcción registrados para este PIN. Verifique los datos de su vivienda con el {valuer}.",
		"engine.unsupported.no_av":             "No hay valor tasado registrado para el año fiscal {year}.",
		"engine.unsupported.no_split":          "El registro del {valuer} para este PIN en el año fiscal {year} no divide el valor tasado entre construcción y terreno, así que la construcción no se puede comparar con viviendas similares.",
		"engine.unsupported.no_nbhd":           "No hay un vecindario del {valuer} registrado para este PIN.",
		"engine.valuer.assessor":               "<en>Assessor</en> (Tasador)",
		"engine.valuer.township_assessor":      "<en>Township Assessor</en> (tasador del municipio)",

		// ---- La exención de propietario de vivienda en la factura de un año.
		// {eav} son dólares de valor tasado ecualizado; {rate} es un porcentaje
		// con hasta tres decimales, antes del signo de por ciento; {tax} son
		// dólares y centavos; {source} es el nombre de un conjunto de datos.
		"engine.exemption.on":      "Exención de propietario de vivienda (<en>Homeowner Exemption</en>) de {eav} en valor tasado ecualizado (EAV) en la factura de {year}.",
		"engine.exemption.off":     "No hay exención de propietario de vivienda (<en>Homeowner Exemption</en>) en la factura de {year}. Si esta era su vivienda principal el 1 de enero de {year}, puede solicitarla con el proceso del <en>Certificate of Error</en> (Certificado de Error) del <en>Assessor</en>.",
		"engine.exemption.tax":     "Con la tasa de impuestos de {year} de esta propiedad, del {rate} %, la exención usual de {eav} equivale a {tax} de impuesto.",
		"engine.exemption.not_yet": "Las facturas de {year} aún no están en {source}.",
		"engine.exemption.no_bill": "No hay factura de impuestos residencial registrada para este PIN en {year}.",
		// Por qué solo se muestra la exención de propietario de vivienda.
		"engine.exemptions.note": "Las facturas también pueden incluir exenciones para personas mayores, personas con discapacidades y veteranos. No las mostramos para ninguna vivienda, porque revelarían la edad, la discapacidad o el servicio militar de un hogar. Si a una factura le faltó una para la que usted calificaba, el proceso del <en>Certificate of Error</en> cubre los mismos años fiscales.",
		// Para quién es cada exención que la página nunca muestra por vivienda.
		// Los nombres son los del Assessor.
		"engine.exemptions.senior.name":        "Senior exemption (exención para personas mayores)",
		"engine.exemptions.senior.who":         "propietarios de viviendas de 65 años o más durante el año fiscal, que viven en la vivienda como su residencia principal.",
		"engine.exemptions.senior_freeze.name": "Senior freeze (congelamiento para personas mayores)",
		"engine.exemptions.senior_freeze.who":  "personas mayores con ingresos del hogar por debajo del límite del <en>Assessor</en>. Puede mantener el valor gravable de la vivienda al nivel de un año anterior, y se renueva cada año.",
		"engine.exemptions.disability.name":    "Persons with disabilities (personas con discapacidades)",
		"engine.exemptions.disability.who":     "propietarios de viviendas con una discapacidad, demostrada con documentos como una resolución de beneficios por discapacidad.",
		"engine.exemptions.veterans.name":      "Veterans with disabilities (veteranos con discapacidades)",
		"engine.exemptions.veterans.who":       "veteranos con una discapacidad relacionada con el servicio, certificada por el U.S. <en>Department of Veterans Affairs</en> (Departamento de Asuntos de Veteranos de EE. UU.).",
		"engine.exemptions.returning.name":     "Returning veterans (veteranos que regresan)",
		"engine.exemptions.returning.who":      "veteranos que regresan del servicio activo en un conflicto armado, para el año en que regresan.",

		// ---- "Lo que el Assessor tiene registrado": el nombre de cada fila, y
		// el registro y el valor usual al lado.
		"engine.onfile.label.bldg_sf":   "Tamaño de la construcción",
		"engine.onfile.label.land_sf":   "Tamaño del terreno",
		"engine.onfile.label.rooms":     "Cuartos",
		"engine.onfile.label.beds":      "Dormitorios",
		"engine.onfile.label.baths":     "Baños",
		"engine.onfile.label.bsmt":      "Sótano",
		"engine.onfile.label.bsmt_fin":  "Acabado del sótano",
		"engine.onfile.label.garage":    "Garaje",
		"engine.onfile.label.air":       "Aire central",
		"engine.onfile.label.frpl":      "Chimeneas",
		"engine.onfile.label.yrblt":     "Año de construcción",
		"engine.onfile.sqft":            "{n} pies²",
		"engine.onfile.baths_full":      "completos: {full}",
		"engine.onfile.baths_full_half": "completos: {full}, medios: {half}",
		"engine.onfile.no_basement":     "Sin sótano",
		// De qué viviendas sale el valor usual. {layout} es
		// engine.compared.layout; {m} de {n} viviendas tienen el valor usual.
		"engine.compared.layout#one":           "en el vecindario con {rooms} cuartos y {n} dormitorio",
		"engine.compared.layout#other":         "en el vecindario con {rooms} cuartos y {n} dormitorios",
		"engine.compared.rooms_unknown":        "cuartos no registrados",
		"engine.compared.no_other_home":        "ninguna otra vivienda {layout}",
		"engine.compared.none_similar":         "ninguna vivienda similar lo tiene registrado",
		"engine.compared.only_similar#one":     "solo {n} vivienda similar lo tiene registrado",
		"engine.compared.only_similar#other":   "solo {n} viviendas similares lo tienen registrado",
		"engine.compared.only_layout#one":      "solo {n} vivienda {layout} lo tiene registrado",
		"engine.compared.only_layout#other":    "solo {n} viviendas {layout} lo tienen registrado",
		"engine.compared.median_similar#one":   "mediana de {n} vivienda similar",
		"engine.compared.median_similar#other": "mediana de {n} viviendas similares",
		"engine.compared.median_layout#one":    "mediana de {n} vivienda {layout}",
		"engine.compared.median_layout#other":  "mediana de {n} viviendas {layout}",
		"engine.compared.of_similar#one":       "{m} de {n} vivienda similar",
		"engine.compared.of_similar#other":     "{m} de {n} viviendas similares",
		"engine.compared.of_layout#one":        "{m} de {n} vivienda {layout}",
		"engine.compared.of_layout#other":      "{m} de {n} viviendas {layout}",

		// ---- La última línea de cada informe de Cook (y de Lake).
		"engine.disclaimer":      "Esto compara valores tasados (AV) de los datos públicos del <en>Assessor</en>. No es una tasación, y no calcula en cuánto se vendería ninguna vivienda.",
		"engine.lake_disclaimer": "Esto compara valores tasados (AV) de los datos públicos del Condado de Lake. No es una tasación, y no calcula en cuánto se vendería ninguna vivienda.",
	})
}
