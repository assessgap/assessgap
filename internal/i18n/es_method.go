package i18n

// The /methodology page: how similar homes are picked and how the method did
// on past Board of Review appeals. Every {slot} that holds a figure gets it
// already formatted for the language.
func init() {
	add(Es, Catalog{
		// The page's tab title, heading and meta description.
		"method.title": "Metodología",
		"method.h1":    "Cómo elegimos las viviendas similares y cómo le fue al método con apelaciones pasadas",
		"method.desc":  "Cómo AssessGap elige las viviendas similares y cómo le fue al método frente a decisiones pasadas de la <en>Board of Review</en> (Junta de Revisión).",
		// {appeals}: how many appeals the test year had, "123,456".
		"method.lead": "Cómo elegimos las viviendas similares de su informe y cómo le fue al método con {appeals} apelaciones pasadas ante la <en>Board of Review</en> (Junta de Revisión). Solo comparamos valores tasados. Nunca calculamos en cuánto se vendería una vivienda.",

		// The "On this page" links to the page's sections.
		"method.toc.compare":   "Qué comparamos",
		"method.toc.similar":   "Cómo elegimos viviendas similares",
		"method.toc.accuracy":  "Cómo le fue",
		"method.toc.checks":    "Datos por verificar",
		"method.toc.limits":    "Límites",
		"method.toc.reproduce": "Revíselo usted mismo",

		"method.compare.title":         "Qué comparamos",
		"method.compare.two_parts":     "Su valor tasado tiene dos partes: la construcción y el terreno. Comparamos la construcción: su valor tasado dividido entre su superficie en pies cuadrados, para su vivienda y para cada vivienda similar.",
		"method.compare.why_not_total": "¿Por qué no el total? El <en>Assessor</en> (Tasador) valora el terreno por separado, por lo general con una sola tasa por pie cuadrado de terreno para todo el vecindario. Si dividiéramos el total entre el tamaño de la construcción, una vivienda en un lote más grande parecería tener un valor tasado excesivo, aunque su construcción esté tasada a la misma tasa que la de sus vecinos. Las decisiones de la <en>Property Tax Appeal Board</en> (Junta de Apelaciones de Impuestos a la Propiedad, del estado de Illinois) también comparan la parte de la construcción por pie cuadrado.",
		// {tolerance}: a percent, "1%".
		"method.compare.land": "Revisamos el terreno aparte. Si su terreno tiene un valor tasado por pie cuadrado que se aleja más de {tolerance} de la mediana de las viviendas similares, el informe le pide que lo verifique.",

		"method.similar.title": "Cómo se eligen las viviendas similares",
		"method.similar.start": "Empezamos con todas las viviendas de su vecindario del <en>Assessor</en>, para el mismo año fiscal, que podemos comparar: casas unifamiliares y casas adosadas con una sola construcción en la parcela, un tamaño de construcción registrado y un valor tasado dividido en construcción y terreno. Luego buscamos por pasos, empezando por lo más estrecho:",
		// The list of search steps, for screen readers.
		"method.similar.steps_label": "Pasos de la búsqueda, del más estrecho al más amplio",
		// Between two search steps. {n}: the fewest similar homes a step must find.
		"method.similar.widen": "¿Menos de {n} viviendas? Se amplía:",
		// A search step's heading; {n} is 1, 2, 3…
		"method.similar.step": "Paso {n}",
		// {class}: method.step.same_class or same_group; {size}: "±25%"; {age}: method.step.age.
		"method.similar.step_rule":     "{class}, tamaño de la construcción dentro de {size}, año de construcción dentro de {age}",
		"method.similar.never_relaxed": "Dos reglas nunca se relajan: el mismo vecindario y el mismo grupo de clases. Cuando la búsqueda se amplía, el informe lo dice, porque la coincidencia es menos estrecha. Los grupos de clases siguen la división del propio <en>Assessor</en>:",
		// {name}: method.class_group.*; {classes}: the county's class codes, "202, 203, 204, 234".
		"method.similar.class_group": "<strong>{name}</strong>: clases {classes}",
		// {max}: how many similar homes are kept; {miles}: points per mile, "4"; {size}: method.points ("1 point").
		"method.similar.score":        "Entre las viviendas que encuentra un paso, cada una recibe un puntaje según cuánto se diferencia de la suya (más bajo es más parecida), y nos quedamos con las {max} más parecidas. La cercanía es lo que más cuenta: {miles} puntos por milla de distancia, frente a {size} por cada 100 % de diferencia en el tamaño de la construcción. Cuando dos viviendas tienen el mismo puntaje, va primero la más cercana.",
		"method.similar.exact_score":  "El puntaje exacto",
		"method.similar.points_added": "Puntos que se suman por cada diferencia con su vivienda:",
		// <code> is a file name in the code; <link> opens the full rules on GitHub (keep the file name).
		"method.similar.left_out": "Una vivienda con menos de {min} viviendas similares no se compara: el informe dice que hay muy pocas. Las parcelas con más de una construcción, sin tamaño de construcción o sin la división entre construcción y terreno quedan fuera, tanto como su vivienda como entre las viviendas similares. El código está en <code>internal/comps/select.go</code>; las reglas completas están en <link>docs/methodology.md</link>.",
		// {in_line}: a percent, "1%"; {min} and {min_evidence}: counts of homes.
		"method.similar.report_states": "Luego el informe indica la mediana (el valor del medio) del valor tasado de la construcción por pie cuadrado de esas viviendas, a qué distancia está la suya y cuántas de ellas tienen una construcción con un valor tasado más bajo por pie cuadrado que la suya. Toda vivienda con {min} o más viviendas similares recibe el informe de evidencia gratis, que muestra las más similares, con valores más bajos y más altos. Cuando la suya está al menos {in_line} por encima de la mediana y al menos {min_evidence} de ellas tienen un valor tasado más bajo, la revisión guiada sigue a los pasos para presentar la apelación; si no, esos pasos quedan a un enlace de distancia.",

		"method.accuracy.title": "Cómo le fue al método con apelaciones pasadas",
		"method.accuracy.ran":   "Aplicamos el método a apelaciones pasadas ante la <en>Board of Review</en> para las viviendas que cubre, con los valores de los que partió la <en>Board</en>, y lo comparamos con lo que decidió la <en>Board</en>: una reducción de cualquier tamaño o ningún cambio.",
		// {tuning_years}: method.years_and; {year}: the test year.
		"method.accuracy.chose": "Elegimos las reglas (los pesos de arriba, cuántas viviendas conservar, cómo comparar) usando solo {tuning_appeals} apelaciones de {tuning_years}. Luego las probamos una sola vez con {holdout_appeals} apelaciones de {year}, que no se usaron para elegirlas. Todas las cifras de {year} de abajo salen de esa prueba.",
		// {per100}: a whole number out of 100; {auc}: a decimal, "0.819".
		"method.accuracy.take_two":   "Tome dos apelaciones de {year} presentadas por propietarios de viviendas: una que la <en>Board</en> redujo y otra que no. El método puso la reducida más arriba {per100} veces de cada 100. Al azar se obtienen 50. (Los estadísticos lo llaman AUC: {auc}.) Describe las apelaciones en conjunto, no cómo le irá a una vivienda en particular.",
		"method.accuracy.auc_detail": "El AUC en detalle",
		// AUC figures are decimals ("0.819"); {low} to {high} is a 95% interval.
		"method.accuracy.auc_holdout": "Presentadas por el propietario, {year} ({n} apelaciones con {min} o más viviendas similares): {rank} (intervalo del 95 %: {low} a {high}, remuestreando vecindarios). Presentadas por un abogado ({att_n} apelaciones): {att_rank} ({att_low} a {att_high}).",
		"method.accuracy.auc_records": "Cada vivienda se califica con su registro de construcción de {year}. Hasta diciembre de 2026 calificábamos todos los años con los registros de hoy y mostrábamos {pro_se} (presentadas por el propietario) y {attorney} (abogado).",
		// Gains are signed decimals, "+0.028".
		"method.accuracy.auc_previous":   "Frente al método que se usaba antes de noviembre de 2026, con los registros de hoy: {latest} frente a {previous} en las presentadas por el propietario, un aumento de {gain} (intervalo del 95 %: {gain_low} a {gain_high}); abogado: {att_latest} frente a {att_previous} ({att_gain}, intervalo {att_gain_low} a {att_gain_high}).",
		"method.accuracy.auc_tuning":     "En los años de ajuste, presentadas por el propietario ({n} apelaciones, cada año con sus propios registros): {rank}.",
		"method.accuracy.five_groups":    "Cada informe cita la tasa de reducción de uno de cinco grupos, según qué tan lejos está el valor tasado por pie cuadrado de su construcción de la mediana y cuántas viviendas similares tienen un valor tasado más bajo. Para los propietarios de viviendas que apelaron por su cuenta en {year}:",
		"method.accuracy.groups_caption": "Apelaciones ante la <en>Board of Review</en> presentadas por el propietario, año fiscal {year}, según los grupos del informe.",
		// Column headings of the groups table.
		"method.accuracy.col_rate":    "Valor tasado por pie² de su construcción frente a viviendas similares",
		"method.accuracy.col_appeals": "Apelaciones",
		"method.accuracy.col_reduced": "Obtuvieron una reducción",
		// {past_results}: the site's one caveat after a past-appeal rate (a sentence).
		"method.accuracy.homes_above":   "{past_results} Las viviendas con un valor tasado más alto que la mayoría de sus viviendas similares más cercanas obtuvieron reducciones con mucha más frecuencia, en cada año que probamos y para ambos tipos de apelante.",
		"method.accuracy.attorneys":     "Las apelaciones presentadas por abogados obtuvieron reducciones con menos frecuencia en cada grupo, en el mismo orden:",
		"method.accuracy.filer_caption": "Tasas de reducción según quién presentó la apelación, con los años de ajuste para comparar.",
		// Column headings of the second table; {years} is a tax year or "2023–24".
		"method.accuracy.col_group":      "Grupo",
		"method.accuracy.col_self_filed": "Propietario, {years}",
		"method.accuracy.col_attorney":   "Abogado, {year}",
		// Under an attorney rate: how many appeals it's out of.
		"method.accuracy.of_n": "de {n}",
		// {share}: a percent; {n} of {of}: counts.
		"method.accuracy.offered": "La revisión guiada habría seguido a los pasos para presentar la apelación en {share} de las apelaciones de {year} presentadas por el propietario ({n} de {of}).",

		"method.checks.title": "Los datos \"por verificar\"",
		// {tuning_rate} and {holdout_rate}: percents.
		"method.checks.lead": "Algunos informes le piden que verifique un dato que el <en>Assessor</en> tiene registrado. Medimos cada revisión en apelaciones presentadas por el propietario: la proporción de apelaciones marcadas que la <en>Board</en> redujo, dividida entre la proporción del resto. Eso es el lift (aumento relativo). Un lift de 1 significa que no hay diferencia, y uno por debajo de 1 significa que las apelaciones marcadas se redujeron con menos frecuencia. Como referencia, se redujeron {tuning_rate} de todas las apelaciones presentadas por el propietario en {tuning_years} y {holdout_rate} en {year}.",
		// <lift> shows a lift figure in bold; lifts are decimals ("1.23"), rates percents.
		"method.checks.lift":     "Lift <lift>{tuning_lift}</lift> en {tuning_years} ({tuning_flagged} marcadas; {tuning_rate} reducidas, frente a {tuning_other} del resto) y <lift>{holdout_lift}</lift> en {year} ({holdout_flagged} marcadas; {holdout_rate} frente a {holdout_other}).",
		"method.checks.too_rare": "Muy poco frecuente para medirlo: {tuning_flagged} apelaciones marcadas en {tuning_years} y {holdout_flagged} en {year} (necesitamos al menos {min} en cada período para indicar un lift).",
		"method.checks.added":    "Agregamos las últimas tres revisiones (baños, acabado del sótano, aire central) porque las apelaciones marcadas se redujeron con más frecuencia en ambos períodos, con reglas que dejamos por escrito antes de abrir los resultados de {year}. Las dos revisiones más antiguas no van con más reducciones: el tamaño de la construcción queda cerca de 1, y la tasa del terreno por debajo (esas viviendas suelen estar en lotes poco comunes). Las mostramos de todos modos. Un dato por verificar trata de si el registro del condado sobre su vivienda es correcto, no del resultado de una apelación.",

		"method.limits.title":     "Límites",
		"method.limits.records":   "La prueba de cada año usa los registros de construcción de ese año (superficie en pies cuadrados, cuartos, etc.). El condado todavía puede corregir el registro de un año más tarde, así que una corrección hecha después de una apelación puede aparecer en él. Los datos por verificar de arriba se midieron con los registros de hoy.",
		"method.limits.certified": "La prueba usó los valores certificados de los que partió la <en>Board</en>. Los informes usan sobre todo los valores que el <en>Assessor</en> envió por correo para el año en curso, que pueden cambiar antes de que la <en>Board</en> los vea.",
		"method.limits.sample":    "Quienes apelan suelen tener un motivo para hacerlo, así que las viviendas detrás de estas tasas no son una muestra al azar de viviendas.",
		"method.limits.why":       "La <en>Board</en> no registra por qué redujo un valor. Una reducción puede venir de algo distinto a la uniformidad (una desocupación, una venta reciente, un error en el registro), y no podemos separar esos casos.",

		"method.reproduce.title": "Revíselo usted mismo",
		// <link> opens the code on GitHub.
		"method.reproduce.open_source": "AssessGap es <link>gratis y de código abierto</link>. Cada cifra de esta página se lee de estos archivos de resultados del repositorio, y una prueba falla si la página y los archivos no coinciden:",
		"method.reproduce.rerun":       "Para repetir la prueba con apelaciones pasadas, descargue todos los datos públicos del condado (unos 45 minutos y 9 GB) y luego ejecútela para cada período:",
		"method.reproduce.tune":        "Las tablas de datos por verificar salen de la herramienta de ajuste, con la misma descarga:",
		// Each tag opens a log on GitHub (in English).
		"method.reproduce.logs": "El condado actualiza sus registros constantemente, así que una descarga nueva puede diferir un poco de los resultados guardados. Cómo se eligieron las reglas, cada regla que probamos y las que no funcionaron están en <tune>el registro de ajuste</tune>, <retest>la nueva prueba con los registros de cada año</retest> y <onfile>el registro de datos por verificar</onfile>.",

		// The links at the page's end.
		"method.check_my_home": "Revisar mi vivienda",
		"method.how_it_works":  "Cómo funciona",

		// The search steps.
		"method.step.same_class": "Misma clase",
		"method.step.same_group": "Mismo grupo de clases",
		// "built within ±15 years".
		"method.step.age#one":   "±{n} año",
		"method.step.age#other": "±{n} años",
		// A distance in the score: "1 mile".
		"method.miles#one":   "{n} milla",
		"method.miles#other": "{n} millas",
		// Points of the similarity score.
		"method.points#one":   "{n} punto",
		"method.points#other": "{n} puntos",
		// A multiple: "1.5 times" the median.
		"method.times": "{n} veces",
		// Two tax years: "2023 and 2024".
		"method.years_and": "{a} y {b}",

		// The class groups (the county's split of home classes).
		"method.class_group.one_story":   "de 1 piso",
		"method.class_group.multi_story": "de varios pisos",
		"method.class_group.townhome":    "casa adosada",

		// The similarity score, term by term: what differs, then its points.
		// {w} is a number of points; {cap} is method.miles.
		"method.score.distance":        "Distancia entre las dos viviendas",
		"method.score.distance_points": "{w} por milla, contando hasta {cap} (una vivienda sin ubicación registrada cuenta como {cap})",
		"method.score.size":            "Tamaño de la construcción",
		"method.score.size_points":     "{w} por cada 100 % de diferencia",
		"method.score.age":             "Antigüedad",
		"method.score.age_points":      "{w} por cada {scale} años de diferencia",
		"method.score.baths":           "Baños",
		"method.score.baths_points":    "{w} por cada baño de diferencia (un medio baño cuenta como medio)",
		"method.score.lot":             "Tamaño del lote",
		"method.score.lot_points":      "{w} por cada 100 % de diferencia, como máximo {w}",
		"method.score.stories":         "Número de pisos (tipo de residencia)",
		"method.score.stories_points":  "{w} si es distinto",
		"method.score.wall":            "Pared exterior",
		"method.score.wall_points":     "{w} si es distinta",
		"method.score.class":           "Clase de propiedad, dentro del mismo grupo",
		"method.score.class_points":    "{w} si es distinta",

		// Shares of similar homes, as words, used in {share} and {most} below.
		"method.share.three_quarters": "tres cuartas partes",
		"method.share.a_quarter":      "una cuarta parte",
		"method.share.half":           "la mitad",

		// The five groups a report quotes: how far the building rate is from
		// the median ({pct}: a percent), then how many similar homes are lower.
		"method.group.above":       "Al menos {pct} por encima de la mediana",
		"method.group.within":      "A {pct} o menos de la mediana",
		"method.group.below":       "Más de {pct} por debajo de la mediana",
		"method.group.share_least": "más alto que al menos {share} de ellas",
		"method.group.share_fewer": "más alto que menos de {share} de ellas",

		// The please-verify checks: a name, then the rule (the page adds a
		// period). {peers}: a count of homes; {most}: method.share.*.
		"method.flag.bldg_sf.name":  "Tamaño de la construcción",
		"method.flag.bldg_sf.rule":  "Superficie de la construcción en pies cuadrados mayor que {times} la mediana de al menos {peers} viviendas del vecindario con los mismos cuartos y dormitorios, o menor que esa mediana dividida entre {factor}",
		"method.flag.land.name":     "Tasa del terreno",
		"method.flag.land.rule":     "Valor tasado del terreno por pie cuadrado de terreno que se aleja más de {tolerance} de la mediana de las viviendas similares",
		"method.flag.beds.name":     "Dormitorios y cuartos",
		"method.flag.beds.rule":     "Más dormitorios que cuartos en total",
		"method.flag.fbath.name":    "Baños completos",
		"method.flag.fbath.rule":    "Ningún baño completo registrado",
		"method.flag.yrblt.name":    "Año de construcción",
		"method.flag.yrblt.rule":    "Falta o no es creíble",
		"method.flag.baths.name":    "Baños",
		"method.flag.baths.rule":    "Al menos {n} baños más (un medio baño cuenta como medio) que la mediana de al menos {peers} viviendas del vecindario con los mismos cuartos y dormitorios",
		"method.flag.bsmt_fin.name": "Acabado del sótano",
		"method.flag.bsmt_fin.rule": "Un sótano terminado registrado, cuando al menos {most} de al menos {peers} viviendas similares con sótano lo tienen sin terminar",
		"method.flag.air.name":      "Aire central",
		"method.flag.air.rule":      "Aire central registrado, cuando al menos {most} de al menos {peers} viviendas similares no lo tienen",

		// What each committed results file holds (beside its file name).
		"method.source.holdout_backtest": "Año fiscal {year}: tasas de reducción por grupo, AUC, con qué frecuencia la revisión guiada sigue a los pasos para presentar la apelación",
		"method.source.tuning_backtest":  "Años fiscales {years} (los años de ajuste): las mismas tablas",
		"method.source.holdout_auc":      "Año fiscal {year}: el AUC con los registros de construcción de ese año y con los de hoy, con intervalos",
		"method.source.previous_auc":     "Año fiscal {year}: el método actual frente al anterior, con los registros de hoy",
		"method.source.flags_tuning":     "Datos por verificar, años fiscales {years}",
		"method.source.flags_holdout":    "Datos por verificar, año fiscal {year}",
	})
}
