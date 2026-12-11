package i18n

// The address/PIN search: the box, its suggestions, /search, and the answer
// to a 10-digit PIN.
func init() {
	add(Es, Catalog{
		"search.label": "La dirección o el PIN de su vivienda",
		// The search button: opens the home's check, or finds its township.
		"search.check": "Revisar",
		"search.find":  "Buscar",
		// The example in the empty box: an address as Cook County writes it.
		"search.placeholder": "p. ej. 1234 W Main St",
		// The line under the box.
		"search.hint.pin":  "También sirve el PIN de 14 dígitos de su factura de impuestos.",
		"search.hint.home": "Casas y casas adosadas del Condado de Cook. <strong>Todavía no cubrimos condominios ni edificios de 2 a 6 unidades.</strong> También sirve el PIN de 14 dígitos de su factura de impuestos.",

		// The heading of the suggestions.
		"search.matches.home#one":      "{n} vivienda que coincide",
		"search.matches.home#other":    "{n} viviendas que coinciden",
		"search.matches.address#one":   "{n} dirección que coincide",
		"search.matches.address#other": "{n} direcciones que coinciden",
		// A suggestion's property type, beside its PIN.
		"search.kind.condo":        "Condominio",
		"search.kind.multi_family": "Multifamiliar",
		"search.kind.townhome":     "Casa adosada",
		"search.kind.home":         "Vivienda",
		"search.kind.other":        "Otro",
		// {township} is a township's name ("Hyde Park").
		"search.township_dates": "Fechas del municipio de {township}",
		"search.township":       "Municipio de {township}",
		"search.no_township":    "No tenemos el municipio de esta vivienda.",

		// What a search with no match says. {q} is what the reader typed; {n}
		// how many digits it has (fewer than 14).
		"search.miss.short":   "Escriba al menos 3 caracteres: el comienzo de su dirección, o el PIN de 14 dígitos de su factura de impuestos.",
		"search.miss.address": "Ninguna dirección del Condado de Cook comienza con “{q}”. Revise cómo se escribe la calle, o escriba solo el número de la casa y el comienzo del nombre de la calle, como “1234 W Ma”.",
		// What was typed doesn't start with a digit.
		"search.miss.no_number": "Ninguna dirección del Condado de Cook comienza con “{q}”. Comience con el número de la casa, como “1234 W Main”.",
		// Above the closest spellings of an address that matches nothing.
		"search.near":              "Ninguna dirección del Condado de Cook comienza con “{q}”. ¿Es alguna de estas?",
		"search.miss.pin":          "Ninguna vivienda en nuestros datos tiene el PIN “{q}”. Compárelo con su factura de impuestos.",
		"search.miss.digits#one":   "Ninguna dirección del Condado de Cook comienza con “{q}”, y no es un PIN: un PIN tiene 14 dígitos, y esto tiene {n}.",
		"search.miss.digits#other": "Ninguna dirección del Condado de Cook comienza con “{q}”, y no es un PIN: un PIN tiene 14 dígitos, y esto tiene {n}.",

		// The /search page: its tab title, description and heading.
		"search.page.title":       "Buscar",
		"search.page.desc":        "Busque su vivienda en el Condado de Cook.",
		"search.page.h1_home":     "Busque su vivienda",
		"search.page.h1_township": "Busque su municipio",

		// A 10-digit PIN: Cook's have 14, Lake County's 10.
		"search.short_pin.title":        "No es un PIN completo del Condado de Cook",
		"search.short_pin.h1":           "Eso no es un PIN completo del Condado de Cook",
		"search.short_pin.not_full":     "Eso no es un PIN completo del Condado de Cook.",
		"search.short_pin.not_cook":     "Revisamos viviendas del Condado de Cook, cuyos PIN tienen 14 dígitos. Escriba los 14 de su factura de impuestos.",
		"search.short_pin.lake":         "Parece un PIN del Condado de Lake.",
		"search.short_pin.cook_if_cook": "Si su vivienda está en el Condado de Cook, escriba los 14 dígitos de su PIN, de su factura de impuestos.",
		// The link to the Lake home or township.
		"search.short_pin.lake_township": "Municipio de {township}, Condado de Lake",
		"search.short_pin.lake_home":     "{home}, en el Condado de Lake",
		"search.short_pin.lake_pin":      "PIN {pin}",
	})
}
