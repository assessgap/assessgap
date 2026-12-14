package i18n

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPathAndSplit(t *testing.T) {
	on := []Lang{Es, Pl}
	for _, c := range []struct {
		lang      Lang
		path, url string
	}{
		{Es, "/", "/es"},
		{Es, "/#check", "/es#check"},
		{Es, "/il/cook/townships/worth", "/es/il/cook/townships/worth"},
		{Pl, "/il/cook/check/13331030130000/file?home=yes", "/pl/il/cook/check/13331030130000/file?home=yes"},
		{Es, "/il/lake/check/0207401105", "/es/il/lake/check/0207401105"},
		{En, "/il/cook/townships", "/il/cook/townships"},
		// The same file in every language: never prefixed.
		{Es, "/il/cook/check/13331030130000/report.pdf?home=yes", "/il/cook/check/13331030130000/report.pdf?home=yes"},
		{Es, "/static/app.css?v=1", "/static/app.css?v=1"},
		{Es, "/il/cook/data/board-appeals.csv", "/il/cook/data/board-appeals.csv"},
		{Es, "/il/cook/townships/bloom.ics", "/il/cook/townships/bloom.ics"},
		{Es, "/sitemap.xml", "/sitemap.xml"},
		{Es, "/il/cook/guides/notes.txt", "/es/il/cook/guides/notes.txt"},
		// Already in a language: unchanged, never "/es/es/…".
		{Es, "/es/il/cook/townships", "/es/il/cook/townships"},
		{Pl, "/es", "/es"},
		// Not a site path.
		{Es, "https://www.cookcountyboardofreview.com/", "https://www.cookcountyboardofreview.com/"},
		{Es, "//evil.example/x", "//evil.example/x"},
		{Es, "#main", "#main"},
		{Es, "mailto:support@assessgap.com", "mailto:support@assessgap.com"},
	} {
		if got := Path(c.lang, c.path); got != c.url {
			t.Errorf("Path(%s, %q) = %q, want %q", c.lang, c.path, got, c.url)
		}
	}
	for _, c := range []struct {
		url  string
		on   []Lang
		lang Lang
		path string
	}{
		{"/es", on, Es, "/"},
		{"/es/il/cook/townships", on, Es, "/il/cook/townships"},
		{"/pl/il/cook/check/1/file", on, Pl, "/il/cook/check/1/file"},
		{"/espanol", on, En, "/espanol"},
		{"/il/cook/townships", on, En, "/il/cook/townships"},
		// Off: the prefix stays, so the mux answers 404.
		{"/es/il/cook/townships", nil, En, "/es/il/cook/townships"},
		{"/pl/il/cook/townships", []Lang{Es}, En, "/pl/il/cook/townships"},
	} {
		l, p := Split(c.url, c.on)
		if l != c.lang || p != c.path {
			t.Errorf("Split(%q, %v) = %s %q, want %s %q", c.url, c.on, l, p, c.lang, c.path)
		}
	}
}

func TestParseList(t *testing.T) {
	if _, err := ParseList("es"); err == nil && !slices.Contains(Ready, Es) {
		t.Error("ParseList accepted a language that isn't ready")
	}
	if _, err := ParseList("fr"); err == nil {
		t.Error("ParseList accepted an unknown language")
	}
	if ls, err := ParseList(" , en"); err != nil || len(ls) != 0 {
		t.Errorf("ParseList(en) = %v, %v; want none", ls, err)
	}
}

func TestMessages(t *testing.T) {
	m := "We couldn't find {n} homes. See <link>dates for {town}</link> or <strong>call</strong> &amp; ask. {Not a slot} <b class=\"x\">x</b>"
	if got := Text(m, A("n", 3), A("town", "Worth")); got != `We couldn't find 3 homes. See dates for Worth or call & ask. {Not a slot} <b class="x">x</b>` {
		t.Errorf("Text = %q", got)
	}
	if got := strings.Join(Names(m), " "); got != "<link> <link>{town} <strong> {n}" {
		t.Errorf("Names = %q", got)
	}
	// Crossed tags leave a closing tag as text: a structure English lacks.
	if got := strings.Join(Names("<a>x<b>y</a>z</b>"), " "); got != "<a> <a><b> stray </a>" {
		t.Errorf("Names(crossed) = %q", got)
	}
	// A slot moved out of its link is a different structure.
	if a, b := strings.Join(Names("<link>to {town}</link>"), " "), strings.Join(Names("<link>to</link> {town}"), " "); a == b {
		t.Errorf("Names doesn't see a slot leave its link: %q", a)
	}
	// A value's text is never decoded; the message's own entities are.
	if got := Text("{q} &amp; more", A("q", "&lt;b&gt;")); got != "&lt;b&gt; & more" {
		t.Errorf("Text decoded a value: %q", got)
	}
	// An unclosed tag is text.
	if got := Text("a <link>b"); got != "a <link>b" {
		t.Errorf("unclosed: %q", got)
	}
}

// TestCatalogs: no key is defined twice, and every language that may be
// enabled (Ready) has every English message, with the same {slots} and
// <tags>, its plural forms, and nothing English lacks.
func TestCatalogs(t *testing.T) {
	for _, d := range duplicates {
		t.Errorf("key defined twice: %s", d)
	}
	en := Keys(En)
	base := func(k string) (string, bool) {
		b, _, plural := strings.Cut(k, "#")
		return b, plural
	}
	for _, l := range Ready {
		c := Keys(l)
		for k, m := range en {
			b, plural := base(k)
			if plural {
				// A form may leave out {n} ("1 home" is "one home", "last
				// day"); every other slot and tag must be English's.
				for _, f := range Forms(l) {
					tr, ok := c[b+"#"+f]
					if !ok {
						t.Errorf("%s lacks %s#%s", l, b, f)
					} else if got, want := withoutN(tr), withoutN(m); got != want {
						t.Errorf("%s %s#%s has %q, English %s has %q", l, b, f, got, k, want)
					}
				}
				continue
			}
			tr, ok := c[k]
			if !ok {
				t.Errorf("%s lacks %s", l, k)
				continue
			}
			if got, want := strings.Join(Names(tr), " "), strings.Join(Names(m), " "); got != want {
				t.Errorf("%s %s has %q, English has %q", l, k, got, want)
			}
		}
		for k := range c {
			b, plural := base(k)
			if _, ok := en[k]; !ok && (!plural || !hasPlural(en, b)) {
				t.Errorf("%s has %s, which English lacks", l, k)
			}
		}
	}
}

// withoutN is a message's Names without {n}, joined.
func withoutN(m string) string {
	return strings.Join(slices.DeleteFunc(Names(m), func(n string) bool { return n == "{n}" }), " ")
}

func hasPlural(c Catalog, base string) bool {
	_, ok := c[base+"#other"]
	return ok
}

// TestLookupN: a language missing a plural form falls back to English's
// form for the count, never to the bare key.
func TestLookupN(t *testing.T) {
	add(En, Catalog{"test.homes#one": "1 home", "test.homes#other": "{n} homes"})
	defer func() { delete(catalogs[En], "test.homes#one"); delete(catalogs[En], "test.homes#other") }()
	if got := TN(Pl, "test.homes", 3); got != "3 homes" {
		t.Errorf("TN(Pl, 3) = %q, want English's form", got)
	}
	if got := TN(Pl, "test.homes", 1); got != "1 home" {
		t.Errorf("TN(Pl, 1) = %q", got)
	}
}

// TestPortalValuesEnglish: the Board portal's own choices, quoted so a
// homeowner can find them on its English page ("Submit an Appeal",
// "Owner"), are the same words in every language.
func TestPortalValuesEnglish(t *testing.T) {
	en := Keys(En)
	n := 0
	for k, m := range en {
		if !strings.HasPrefix(k, "flow.file.step.") || !strings.HasSuffix(k, "_value") {
			continue
		}
		n++
		for _, l := range Ready {
			if tr := Keys(l)[k]; tr != m {
				t.Errorf("%s %s = %q, want the portal's English %q", l, k, tr, m)
			}
		}
	}
	if n == 0 {
		t.Error("no flow.file.step.*_value keys: the test checks nothing")
	}
}

// TestGlossary keeps the maintainer's term choices (docs/design/i18n.md,
// "Glossary"): a rejected word appears in no message of its language.
func TestGlossary(t *testing.T) {
	rejected := map[Lang]*regexp.Regexp{
		Es: regexp.MustCompile(`(?i)rec(a|á|a\x{0301})mara`), // "dormitorio" (2026-12-11); with or without the accent, composed or not
	}
	for l, re := range rejected {
		for k, m := range Keys(l) {
			if w := re.FindString(m); w != "" {
				t.Errorf("%s %s uses %q: %q", l, k, w, m)
			}
		}
	}
}

// TestEnglishNamesTagged: in Spanish and Polish, an English office, form,
// button or field name is wrapped in <en>…</en>, so the page marks it
// lang="en" (WCAG 3.1.2) and a Spanish or Polish voice doesn't read it. Only
// whole words count: Polish inflects some ("Assessorze"), which are its own.
func TestEnglishNamesTagged(t *testing.T) {
	names := []string{"Board of Review", "Board", "Assessor", "Property Tax Appeal Board", "Certificate of Error",
		"Certificates of Error", "Homeowner Exemption", "Complaint Form", "Submit an Appeal", "File an Appeal",
		"Smartfile", "Chief County Assessment Office", "Cook County Circuit Court", "Department of Veterans Affairs",
		"Property Index Number", "Residential Appeal", "Correct Property Characteristics", "Property Over-Assessed"}
	enPart := regexp.MustCompile(`<en>.*?</en>`)
	var found []*regexp.Regexp
	for _, n := range names {
		found = append(found, regexp.MustCompile(`(^|[^\pL])`+regexp.QuoteMeta(n)+`($|[^\pL])`))
	}
	for _, l := range Ready {
		for k, m := range Keys(l) {
			if strings.HasSuffix(k, "_value") {
				continue // a portal value, all English: the template marks the whole of it
			}
			rest := enPart.ReplaceAllString(m, "")
			for i, re := range found {
				if re.MatchString(rest) {
					t.Errorf("%s %s: %q untagged: %s", l, k, names[i], m)
				}
			}
		}
	}
	// The tag is a translation's own: it isn't part of a message's shape.
	if got := Names("La <en>Board</en> y <link>la <en>Board</en> {x}</link>"); strings.Join(got, " ") != "<link> <link>{x}" {
		t.Errorf("Names with <en>: %q", got)
	}
}

func TestPluralForm(t *testing.T) {
	for _, c := range []struct {
		l    Lang
		n    int
		want string
	}{
		{En, 1, "one"}, {En, 0, "other"}, {En, 2, "other"},
		{Es, 1, "one"}, {Es, 5, "other"},
		{Pl, 1, "one"}, {Pl, 2, "few"}, {Pl, 4, "few"}, {Pl, 5, "many"}, {Pl, 12, "many"},
		{Pl, 14, "many"}, {Pl, 22, "few"}, {Pl, 25, "many"}, {Pl, 0, "many"}, {Pl, 112, "many"}, {Pl, 104, "few"},
	} {
		if got := PluralForm(c.l, c.n); got != c.want {
			t.Errorf("PluralForm(%s, %d) = %s, want %s", c.l, c.n, got, c.want)
		}
	}
}

func TestFormats(t *testing.T) {
	d := time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct{ got, want string }{
		{Money(En, 12345.4), "$12,345"},
		{Money(Es, 12345.4), "$12,345"},
		{Money(Pl, 12345.4), "12 345 $"},
		{Money(Pl, 1234), "1234 $"},
		{Money(En, -1234), "$-1,234"},
		{PerSF(En, 13.9), "$13.90"},
		{PerSF(Pl, 13.9), "13,90 $"},
		{PerSF(Pl, 12345.678), "12 345,68 $"},
		{Num(En, 1234567), "1,234,567"},
		{Num(Pl, 1234567), "1 234 567"},
		{Pct(En, 0.123), "12%"},
		{Pct(Es, 0.123), "12 %"},
		{Pct(Pl, 0.123), "12%"},
		{Decimal(Pl, 1.5, 1), "1,5"},
		// Ties round as fmt does, as the English pages and the PDF do.
		{PerSF(Pl, 12.125), "12,12\u00a0$"},
		{PerSF(Es, 12.125), "$12.12"},
		{Decimal(Pl, 12.345, 2), "12,35"},
		{Decimal(Es, 0.125, 2), "0.12"},
		{Decimal(Pl, -0.001, 2), "0,00"},
		{LongDate(En, d), "December 10, 2026"},
		{LongDate(Es, d), "10 de diciembre de 2026"},
		{LongDate(Pl, d), "10 grudnia 2026"},
		{MonthDay(Es, d), "10 de diciembre"},
		{MonthDay(Pl, d), "10 grudnia"},
		{ShortDate(En, d), "Dec 10, 2026"},
		{ShortDate(Es, d), "10 dic 2026"},
		{MonthYear(Es, d), "diciembre de 2026"},
		{MonthYear(Pl, d), "grudzień 2026"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}
