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
		// A suggestion's property type, first on its second line, from the
		// Assessor's class (search.ClassKind). flat: "2-11 Apartment building
		// with 2 to 6 units"; mixed_use: "2-12 Mixed-use commercial/residential
		// building", 6 units or fewer; apartments: rental buildings of 7 or more
		// units (major classes 3 and 9); parking and common: a condo PIN the
		// Assessor marks as a parking space or common area.
		"search.kind.condo":      "Condominio",
		"search.kind.flat":       "Edificio de 2 a 6 unidades",
		"search.kind.mixed_use":  "Local comercial con apartamentos",
		"search.kind.townhome":   "Casa adosada",
		"search.kind.house":      "Casa",
		"search.kind.coop":       "Cooperativa",
		"search.kind.land":       "Terreno baldío",
		"search.kind.garage":     "Garaje",
		"search.kind.apartments": "Edificio de apartamentos",
		"search.kind.nonprofit":  "Sin fines de lucro",
		"search.kind.commercial": "Comercial",
		"search.kind.industrial": "Industrial",
		"search.kind.exempt":     "Exento de impuestos",
		"search.kind.railroad":   "Ferrocarril",
		"search.kind.parking":    "Estacionamiento",
		"search.kind.common":     "Área común",
		"search.kind.other":      "Otra propiedad",
		// A suggestion's unit, after its street: {unit} is as the county
		// writes it ("203", "2B", "G-2").
		"search.unit": "Unidad {unit}",
		// Facts on a suggestion's second line, after its type. {sqft} is a
		// number ("1,250"); {year} a year.
		"search.fact.sqft":       "{sqft} pies²",
		"search.fact.beds#one":   "{n} dormitorio",
		"search.fact.beds#other": "{n} dormitorios",
		"search.fact.built":      "Año de construcción {year}",
		// Under the suggestions when they are all in one township.
		// {township} is a township's name ("Hyde Park").
		"search.township_dates": "Fechas de apelación del municipio de {township}",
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
