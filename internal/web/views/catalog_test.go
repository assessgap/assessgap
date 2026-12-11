package views

import (
	"go/scanner"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ/parser/v2"
)

// TestTemplatesUseCatalog fails on text a reader sees in a template that
// doesn't come from the message catalog (docs/design/i18n.md): text between
// tags, the alt, title, aria-label, placeholder and content attributes, and
// Go string literals in template expressions and component calls that read
// as words. What isn't words (symbols, the brand, data shown as it is) is
// in allowedText, each with a reason.
func TestTemplatesUseCatalog(t *testing.T) {
	files, err := filepath.Glob("*.templ")
	if err != nil {
		t.Fatal(err)
	}
	used := make([]bool, len(allowedText))
	for _, f := range files {
		tf, err := parser.Parse(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		c := &textCheck{file: f}
		for _, n := range tf.Nodes {
			if h, ok := n.(*parser.HTMLTemplate); ok {
				c.nodes(h.Children)
			}
		}
		for _, h := range c.found {
			ok := false
			for i, a := range allowedText {
				if a.file == f && a.text == h.text {
					ok, used[i] = true, true
				}
			}
			if !ok {
				t.Errorf("%s:%d: %q isn't from the catalog: use @Msg or T (internal/i18n), or add it to allowedText with a reason", f, h.line, h.text)
			}
		}
	}
	for i, a := range allowedText {
		if !used[i] {
			t.Errorf("allowedText lists %q in %s, which no longer appears: remove it", a.text, a.file)
		}
	}
}

// allowedText is template text that isn't words to translate.
var allowedText = []struct{ file, text, why string }{
	{"data.templ", "Home", "a shared crumb name: Breadcrumbs words it from the catalog by this English name"},
	{"deadlines.templ", "Home", "a shared crumb name: Breadcrumbs words it from the catalog by this English name"},
	{"report.templ", "Home", "a shared crumb name: Breadcrumbs words it from the catalog by this English name"},
	{"layout.templ", "Home", "a shared crumb name: Breadcrumbs words it from the catalog by this English name"},
	{"layout.templ", "Townships", "a shared crumb name: Breadcrumbs words it from the catalog by this English name"},
	{"townships.templ", "Home", "a shared crumb name: Breadcrumbs words it from the catalog by this English name"},
	{"townships.templ", "Townships", "a shared crumb name: Breadcrumbs words it from the catalog by this English name"},
	{"guide_after_you_file.templ", "Allen.manuel@cookcountyil.gov", "an email address"},
	{"lake_frame.templ", "support@assessgap.com", "an email address"},
	{"layout.templ", "support@assessgap.com", "an email address"},
	{"nav.templ", "support@assessgap.com", "an email address"},
	{"notify.templ", "support@assessgap.com", "an email address"},
	{"pages.templ", "support@assessgap.com", "an email address"},
	{"guide_chicago_2027.templ", "Hyde Park", "a township's name (data)"},
	{"guide_chicago_2027.templ", "Jefferson", "a township's name (data)"},
	{"guide_chicago_2027.templ", "Lake", "a township's name (data)"},
	{"guide_chicago_2027.templ", "Lake View", "a township's name (data)"},
	{"guide_chicago_2027.templ", "North Chicago", "a township's name (data)"},
	{"guide_chicago_2027.templ", "Rogers Park", "a township's name (data)"},
	{"guide_chicago_2027.templ", "South Chicago", "a township's name (data)"},
	{"guide_chicago_2027.templ", "West Chicago", "a township's name (data)"},
	{"layout.templ", "width=device-width, initial-scale=1", "the viewport meta tag, not text"},
	{"layout.templ", "noindex, nofollow", "the robots meta tag, not text"},
	{"layout.templ", "{\"includeIndicatorStyles\":false}", "htmx's config, not text"},
	{"nav.templ", "Assess", "the wordmark (brand)"},
	{"nav.templ", "Gap", "the wordmark (brand)"},
	{"share.templ", "website", "og:type, not text"},
	{"share.templ", "AssessGap", "og:site_name (brand)"},
	{"share.templ", "summary_large_image", "twitter:card type, not text"},
	{"share.templ", "summary", "twitter:card type, not text"},
}

type textHit struct {
	line int
	text string
}

type textCheck struct {
	file  string
	found []textHit
}

// readAttrs are the attributes whose values a reader or a screen reader gets.
var readAttrs = map[string]bool{"alt": true, "title": true, "aria-label": true, "placeholder": true, "content": true, "aria-description": true}

func (c *textCheck) nodes(ns []parser.Node) {
	for _, n := range ns {
		switch n := n.(type) {
		case *parser.Text:
			if s := strings.TrimSpace(n.Value); hasWords(s) {
				c.hit(int(n.Range.From.Line), s)
			}
		case *parser.Element:
			c.attrs(n.Attributes)
			c.nodes(n.Children)
		case *parser.StringExpression:
			c.literals(n.Expression)
		case *parser.TemplElementExpression:
			c.literals(n.Expression)
			c.nodes(n.Children)
		case *parser.CallTemplateExpression:
			c.literals(n.Expression)
		case *parser.IfExpression:
			c.nodes(n.Then)
			for _, e := range n.ElseIfs {
				c.nodes(e.Then)
			}
			c.nodes(n.Else)
		case *parser.ForExpression:
			c.nodes(n.Children)
		case *parser.SwitchExpression:
			for _, k := range n.Cases {
				c.nodes(k.Children)
			}
		}
	}
}

func (c *textCheck) attrs(as []parser.Attribute) {
	for _, a := range as {
		switch a := a.(type) {
		case *parser.ConstantAttribute:
			if readAttrs[a.Key.String()] && hasWords(a.Value) {
				c.hit(int(a.Range.From.Line), a.Value)
			}
		case *parser.ExpressionAttribute:
			if readAttrs[a.Key.String()] {
				c.literals(a.Expression)
			}
		case *parser.ConditionalAttribute:
			c.attrs(a.Then)
			c.attrs(a.Else)
		}
	}
}

// literals reports the Go string literals in e that read as words.
func (c *textCheck) literals(e parser.Expression) {
	var s scanner.Scanner
	fs := token.NewFileSet()
	src := []byte(e.Value)
	s.Init(fs.AddFile("", -1, len(src)), src, nil, 0)
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return
		}
		if tok != token.STRING {
			continue
		}
		v, err := strconv.Unquote(lit)
		if err == nil && isProse(v) {
			c.hit(int(e.Range.From.Line), v)
		}
	}
}

func (c *textCheck) hit(line int, s string) {
	c.found = append(c.found, textHit{line + 1, s})
}

var letters = regexp.MustCompile(`[A-Za-z]{2,}`)

// hasWords: text between tags or in an attribute is words if it has two
// letters in a row.
func hasWords(s string) bool { return letters.MatchString(s) }

var (
	capitalWord = regexp.MustCompile(`(^|[\s("'])[A-Z][a-z]+`)
	sentence    = regexp.MustCompile(`[a-z]{2,}[ ,.?!'][ a-z]`)
	notProse    = regexp.MustCompile(`^(/|#|https?:|mailto:|[a-z0-9_]+(\.[a-z0-9_#]+)+$)`)
)

// isProse: a Go string in a template is words, not a key, path, class list
// or id, if it has a capitalized word or reads like a phrase; a class list
// ("mt-6 text-sm") has neither.
func isProse(s string) bool {
	if notProse.MatchString(s) {
		return false
	}
	if capitalWord.MatchString(s) {
		return true
	}
	for _, f := range strings.Fields(s) {
		if strings.ContainsAny(f, "-:[]/") {
			return false // a class list
		}
	}
	return sentence.MatchString(s)
}
