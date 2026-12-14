package i18n

// La página de detalles (/check/{pin}/details): el encabezado y las cifras,
// el gráfico, el registro, las exenciones de la factura, las apelaciones
// pasadas, las viviendas similares y la nota al pie. Las oraciones del motor
// están en es_engine.go.
//
// Las cifras llegan formateadas: {rate} y {median} son dólares por pie
// cuadrado; {value}, {now} y {less} son valores tasados en dólares (nunca valor
// de venta ni impuesto); {pct} es un porcentaje entero.
func init() {
	add(Es, Catalog{
		// La pestaña del navegador y el fragmento de búsqueda. {name} es la
		// dirección, o report.pin cuando no hay.
		"report.title":         "Todos los detalles · {name}",
		"report.description":   "Cómo se compara el valor tasado de {name} con el de viviendas similares.",
		"report.back":          "Volver a sus pasos",
		"report.crumb.details": "Todos los detalles",
		"report.pin":           "PIN {pin}",
		// Bajo la dirección. Las palabras de <nowrap> quedan en una línea.
		"report.place":    "{location} · <nowrap>PIN {pin}</nowrap> · Año fiscal {year}",
		"report.township": "Municipio de {township}",

		// ---- El encabezado: un hecho, nunca un veredicto. Las tres partes se
		// leen como una sola oración.
		// El dato corto sobre los detalles: {lower} de {n} viviendas.
		"report.badge.too_few":     "Muy pocas viviendas similares",
		"report.badge_sentence":    "{badge}.",
		"report.result.rate#one":   "Su construcción: {rate}. La mediana (el valor del medio) de {n} vivienda similar cercana: {median}.",
		"report.result.rate#other": "Su construcción: {rate}. La mediana (el valor del medio) de {n} viviendas similares cercanas: {median}.",
		// El valor tasado a la tasa mediana de las viviendas similares. No es
		// un valor de venta ni una factura de impuestos.
		"report.result.reduction": "Con el valor tasado mediano por pie² de esas viviendas, el valor tasado de su vivienda sería {value}, no {now}: <strong>{less} menos</strong>. Su impuesto a la propiedad se calcula a partir del valor tasado, pero esto no es su factura de impuestos.",
		// Una tasa con su unidad.
		"report.per_sq_ft_short": "{rate}/pie²",

		// ---- La única tasa de apelaciones pasadas que se cita, y su
		// advertencia. {group} es uno de report.group.*; {rate} es un número
		// entero antes de "%".
		"report.appeals.heading": "Apelaciones pasadas",

		// ---- De vuelta a la revisión guiada.
		"report.next.heading":     "Qué hacer después",
		"report.next.with_report": "Las fechas de su municipio y los pasos para presentar, una pantalla a la vez, con el informe de evidencia (un PDF en inglés) si decide apelar.",
		"report.next.steps":       "Las fechas de su municipio y los pasos para presentar, una pantalla a la vez.",
		"report.next.button":      `Ir a los pasos <span aria-hidden="true">→</span>`,

		// ---- El gráfico.
		"report.compare.heading": "Cómo se compara su vivienda",
		"report.compare.lead":    "Valor tasado de la construcción por pie cuadrado, según los datos públicos del condado. El terreno no se incluye. <link>Cómo funciona →</link>",
		// La descripción del gráfico para lectores de pantalla.
		"report.chart.closest":    "{homes} (en la lista de abajo)",
		"report.chart.others":     "Otras viviendas similares",
		"report.chart.similar":    "Viviendas similares",
		"report.chart.gap_legend": "La diferencia",
		// Las viviendas del informe de evidencia; con mayúscula cuando empiezan
		// un encabezado.
		"report.most_similar#one":   "la vivienda más similar",
		"report.most_similar#other": "las {n} viviendas más similares",

		// ---- Las viviendas del informe de evidencia, bajo el gráfico. {lower}
		// dice cuántas tienen un valor tasado más bajo.
		"report.closest.heading":        "{homes}, en su informe de evidencia",
		"report.closest.lead":           "Primero la más similar ({lower}), y en qué se diferencia cada una de su vivienda.",
		"report.closest.no_differences": "ninguna en las características comparadas",
		"report.per_sq_ft":              "por pie²",
		"report.miles.under":            "<0.1 mi",
		"report.miles":                  "{mi} mi",

		// ---- Todas las viviendas similares, en una tabla que se desplaza de
		// lado. {search} es cómo se eligieron (engine.search).
		"report.grid.all_homes#one":   "{n} vivienda similar, con todos los detalles",
		"report.grid.all_homes#other": "Las {n} viviendas similares, con todos los detalles",
		"report.grid.matched":         "Criterios: {search}. Su vivienda es la primera fila.",
		"report.grid.shaded#one":      "La fila sombreada es la vivienda de su informe de evidencia, que aparece arriba.",
		"report.grid.shaded#other":    "Las filas sombreadas son las {n} viviendas de su informe de evidencia, que aparecen arriba.",
		"report.grid.scroll":          "Desplace hacia el lado para ver más.",
		"report.grid.your_home":       "Su vivienda",
		// Para lectores de pantalla, después de la dirección de una vivienda.
		"report.grid.in_report": "(en su informe de evidencia)",
		// Encabezados de columna. AV es valor tasado.
		"report.grid.col.address":      "Dirección",
		"report.grid.col.per_sf":       "Construcción por pie²",
		"report.grid.col.away":         "Distancia",
		"report.grid.col.sq_ft":        "Pies²",
		"report.grid.col.built":        "Construida",
		"report.grid.col.class":        "Clase",
		"report.grid.col.stories":      "Pisos",
		"report.grid.col.construction": "Construcción",
		"report.grid.col.beds":         "Dormitorios",
		"report.grid.col.baths":        "Baños",
		"report.grid.col.basement":     "Sótano",
		"report.grid.col.air":          "Aire central",
		"report.grid.col.fireplaces":   "Chimeneas",
		"report.grid.col.garage":       "Garaje",
		"report.grid.col.land_sq_ft":   "Pies² del terreno",
		"report.grid.col.bldg_av":      "AV de la construcción",
		"report.grid.col.land_av":      "AV del terreno",
		"report.grid.col.total_av":     "AV total",

		// ---- "Lo que el Assessor tiene registrado".
		"report.onfile.heading":         "Lo que el <en>Assessor</en> tiene registrado",
		"report.onfile.lead":            "El <en>Assessor</en> (Tasador) calcula el valor de su vivienda con estos datos, así que compárelos con la realidad. Ser distinta de viviendas similares es normal. Un dato equivocado no lo es, y puede pedir que lo corrijan.",
		"report.onfile.stand_out#one":   "{n} dato se aparta de lo usual en viviendas similares. Revíselo de nuevo.",
		"report.onfile.stand_out#other": "{n} datos se apartan de lo usual en viviendas similares. Revíselos de nuevo.",
		// Para lectores de pantalla: el título de la tabla.
		"report.onfile.caption":       "Lo que el <en>Assessor</en> tiene registrado, junto a viviendas similares",
		"report.onfile.col.detail":    "Dato",
		"report.onfile.col.on_file":   "Registrado",
		"report.onfile.col.typical":   "Lo usual en viviendas similares",
		"report.onfile.col.based_on":  "Según",
		"report.onfile.verify":        "Verifique",
		"report.onfile.not_on_record": "No está en el registro",
		// En un teléfono, bajo una fila.
		"report.onfile.typical":  "Lo usual: <figure>{typical}</figure> · {compared}",
		"report.correct.heading": "Cómo corregir un registro",
		// {date} es cuándo revisamos por última vez la página de cada oficina.
		"report.correct.lead": "Tal como cada oficina lo describe en su propio sitio web (revisado el {date}).",
		// Las formas publicadas de corregir un registro. Los nombres de
		// oficinas, formularios y páginas son los del condado.
		"report.correction.assessor.name": "Pedir al <en>Assessor</en> que lo corrija",
		"report.correction.assessor.text": `Los trámites en línea del <en>Assessor</en> incluyen "<en>Correct Property Characteristics</en>" (corregir las características de la propiedad) para propietarios de viviendas. Puede presentarlo en cualquier época del año, y no es una apelación.`,
		"report.correction.assessor.link": "Los trámites en línea del <en>Assessor</en>",
		"report.correction.board.name":    "Apelar ante la <en>Board of Review</en>",
		"report.correction.board.text":    `Mientras su municipio está abierto, la <en>Board of Review</en> (Junta de Revisión) acepta apelaciones por "an incorrect description of property like the square footage of living area" (una descripción incorrecta de la propiedad, como la superficie del área habitable). Como evidencia sugiere un plano de agrimensura, una carta de un arquitecto certificado o un dibujo de un arquitecto.`,
		"report.correction.board.link":    "Los motivos de apelación de la <en>Board of Review</en>",
		"report.correction.coe.name":      "Corregir una factura que ya salió",
		"report.correction.coe.text":      "Un <en>Certificate of Error</en> (Certificado de Error) del <en>Assessor</en> puede corregir un valor tasado después de que se emite la factura de impuestos. Si la <en>Board of Review</en> ya revisó ese año, la <en>Board</en> también tiene que aprobarlo. Las solicitudes pueden ser denegadas.",
		"report.correction.coe.link":      "La página del <en>Certificate of Error</en> del <en>Assessor</en>",

		// ---- "Exenciones en sus facturas de impuestos". {years} es un período.
		"report.exemptions.heading": "Exenciones en sus facturas de impuestos",
		"report.exemptions.lead":    "Si cada factura de impuestos de {years} tuvo la exención de propietario de vivienda (<en>Homeowner Exemption</en>).",
		"report.exemptions.coe":     "Una que faltó en estos años todavía se puede reclamar con el proceso del <en>Certificate of Error</en> (Certificado de Error) del <en>Assessor</en>.",
		// La etiqueta de cada año.
		"report.exemptions.on":      "Exención en la factura",
		"report.exemptions.off":     "Sin exención en la factura",
		"report.exemptions.no_bill": "No hay factura en el registro",
		"report.exemptions.not_yet": "Aún no está en los datos",
		// Un año sin la exención, cuando el propietario dijo que no era su
		// vivienda principal el 1 de enero de ese año.
		"report.exemptions.answered":      "No hay exención de propietario de vivienda en la factura de {year}.",
		"report.exemptions.not_main":      "Usted nos dijo que esta no era su vivienda principal el 1 de enero de {year}.",
		"report.exemptions.not_main_line": "Usted nos dijo que esta no era su vivienda principal el 1 de enero de ninguno de los años sin la exención.",
		"report.exemptions.no_bill_why":   "Un año sin factura en el registro puede ser anterior a la existencia de este PIN, como después de una división del lote o una conversión a condominios, cuando las facturas estaban a nombre del PIN de origen. O la propiedad no pagaba impuestos como vivienda ese año, como un lote vacío antes de construir una casa.",
		"report.exemptions.coe_link":      "La página del <en>Certificate of Error</en> del <en>Assessor</en>",
		// {source} es el nombre de un conjunto de datos ("PTAXSIM 2025.0.0").
		"report.exemptions.source":       "Fuente: {source}, los datos de facturas de impuestos del <en>Assessor</en>, hasta el año fiscal {year}. Su factura de impuestos es el registro oficial.",
		"report.exemptions.others":       "Exenciones para personas mayores, personas con discapacidades y veteranos",
		"report.exemptions.other":        "<strong>{name}:</strong> {who}",
		"report.exemptions.requirements": "Los requisitos de cada exención (<en>Assessor</en>)",

		// ---- Ventas registradas.
		"report.sales.heading": "Ventas registradas de esta propiedad",
		"report.sales.lead":    "Según los registros del condado.",
		"report.sales.row":     "{date}: {price}",

		// ---- La nota al pie, después de engine.disclaimer: qué valores se usaron.
		"report.stage.certified": "Usa los valores certificados de {year} del <en>Assessor</en>, que son los que revisa la <en>Board of Review</en>.",
		"report.stage.mailed":    "Usa los valores de {year} que el <en>Assessor</en> envió por correo. Los valores certificados de este municipio aún no salen, y pueden cambiar después de las apelaciones ante el <en>Assessor</en>. Actualizamos a medida que el condado publica.",
		"report.problem":         "¿Algo aquí parece incorrecto? <link>Escríbanos</link> con lo que ve, y lo compararemos con los datos del condado.",
		// El asunto del correo que inicia el enlace de arriba.
		"report.problem.subject": "Problema con el informe del PIN {pin}",

		// Una propiedad que el motor no puede comparar, cuando el motivo no
		// nombra el tipo.
		"report.unsupported.heading": "Todavía no podemos revisar esta propiedad",
	})
}
