package i18n

func init() {
	add(Es, Catalog{
		"search.in_county":   "{city}, {county}",
		"search.county.cook": "Condado de Cook",
		"search.county.lake": "Condado de Lake",

		"home.title_counties":                "Revisión gratuita para apelar el impuesto a la propiedad en los condados de Cook y Lake",
		"home.desc_counties":                 "¿Es el valor tasado de su vivienda en el Condado de Cook o de Lake más alto que el de sus vecinos? Compare el valor tasado de su vivienda con viviendas similares cercanas. Gratis, con datos públicos del condado.",
		"home.township.body_counties":        "Cuándo abre cada uno de los 38 municipios del Condado de Cook para apelaciones ante la <en>Board of Review</en>, una vez que la <en>Board</en> publica las fechas.",
		"search.hint.home_counties":          "Casas de los condados de Cook y Lake, y casas adosadas del Condado de Cook. <strong>Todavía no cubrimos condominios ni edificios de 2 a 6 unidades.</strong> También sirve el PIN de su factura de impuestos.",
		"search.page.desc_counties":          "Busque su vivienda en el Condado de Cook o de Lake.",
		"search.miss.short_counties":         "Escriba al menos 3 caracteres: el comienzo de su dirección, o el PIN de su factura de impuestos.",
		"search.miss.address_counties":       "Ninguna dirección de los condados de Cook o Lake comienza con “{q}”. Revise cómo se escribe la calle, o escriba solo el número de la casa y el comienzo del nombre de la calle, como “1234 W Ma”.",
		"search.miss.no_number_counties":     "Ninguna dirección de los condados de Cook o Lake comienza con “{q}”. Comience con el número de la casa, como “1234 W Main”.",
		"search.near_counties":               "Ninguna dirección de los condados de Cook o Lake comienza con “{q}”. ¿Es alguna de estas?",
		"search.miss.digits_counties#one":    "Ninguna dirección de los condados de Cook o Lake comienza con “{q}”, y no es un PIN: un PIN tiene 14 dígitos en el Condado de Cook y 10 en el de Lake, y esto tiene {n}.",
		"search.miss.digits_counties#other":  "Ninguna dirección de los condados de Cook o Lake comienza con “{q}”, y no es un PIN: un PIN tiene 14 dígitos en el Condado de Cook y 10 en el de Lake, y esto tiene {n}.",
		"search.short_pin.not_cook_counties": "Ninguna vivienda del Condado de Lake tiene ese PIN, y un PIN del Condado de Cook tiene 14 dígitos. Compárelo con su factura de impuestos.",
		"frame.footer.disclaimer_counties":   "AssessGap es una herramienta gratuita e independiente de AssessGap LLC. No estamos afiliados con el <en>Cook County Assessor</en> (Tasador del Condado de Cook), el Condado de Lake, la <en>Board of Review</en> (Junta de Revisión) de ninguno de los dos condados ni ninguna oficina de gobierno. No somos un bufete de abogados, no damos asesoría legal, y nada aquí es una tasación.",
		"frame.share.title_counties":         "AssessGap: revisión gratuita para apelar el impuesto a la propiedad en los condados de Cook y Lake",
		"frame.share.desc_counties":          "Revisión gratuita y de código abierto que compara el valor tasado de una vivienda de los condados de Cook o Lake con viviendas similares cercanas, con datos públicos del condado.",
	})
}
