package web

import (
	"fmt"
	"html"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/i18n"
)

// phraseText words one of the engine's phrases in language l, as plain text
// for the page to escape. In English it is the engine's own string
// (TestPhrasesMatchEngine), so an English page doesn't change.
func phraseText(l i18n.Lang, p comps.Phrase) string {
	if p.Key == "" {
		var b strings.Builder
		for _, a := range p.Args {
			b.WriteString(phraseArg(l, a))
		}
		return b.String()
	}
	key := p.Key
	if base, ok := strings.CutSuffix(key, "#"); ok {
		n := 0
		for _, a := range p.Args {
			if a.Name == "n" {
				n, _ = a.Value.(int)
			}
		}
		key = i18n.N(l, base, n)
	}
	var b strings.Builder
	fillPhrase(&b, i18n.Parse(i18n.Lookup(l, key)), l, p.Args)
	return b.String()
}

func fillPhrase(b *strings.Builder, ps []i18n.Part, l i18n.Lang, args []comps.PhraseArg) {
	for _, part := range ps {
		switch {
		case part.Slot != "":
			for _, a := range args {
				if a.Name == part.Slot {
					b.WriteString(phraseArg(l, a))
					break
				}
			}
		case part.Wrap != "":
			fillPhrase(b, part.Children, l, args)
		default:
			b.WriteString(html.UnescapeString(part.Text))
		}
	}
}

// phraseArg formats one argument by its kind, in l's style. Each English form
// is the engine's own (comps.KindMoney and the rest).
func phraseArg(l i18n.Lang, a comps.PhraseArg) string {
	f, _ := a.Value.(float64)
	switch a.Kind {
	case comps.KindMoney:
		return i18n.Money(l, f)
	case comps.KindCents:
		return dollarsIn(l, i18n.Decimal(l, f, 2))
	case comps.KindPerSF:
		return i18n.PerSF(l, f)
	case comps.KindPerSF3:
		if l == i18n.Pl {
			return dollarsIn(l, i18n.Decimal(l, f, 3))
		}
		return fmt.Sprintf("$%.3f", f)
	case comps.KindPct:
		return i18n.Pct(l, f)
	case comps.KindNum:
		n, _ := a.Value.(int64)
		return i18n.Num(l, float64(n))
	case comps.KindDec1:
		return decimalSep(l, strconv.FormatFloat(f, 'f', 1, 64))
	case comps.KindFloat:
		return decimalSep(l, strconv.FormatFloat(f, 'f', -1, 64))
	case comps.KindPhrase:
		p, _ := a.Value.(comps.Phrase)
		return phraseText(l, p)
	case comps.KindCap:
		p, _ := a.Value.(comps.Phrase)
		return upperFirst(phraseText(l, p))
	}
	return fmt.Sprint(a.Value)
}

// dollarsIn puts the dollar sign where l writes it, as i18n.Money does.
func dollarsIn(l i18n.Lang, amount string) string {
	if l == i18n.Pl {
		return amount + "\u00a0$"
	}
	return "$" + amount
}

// decimalSep writes a small number's decimal point as l does.
func decimalSep(l i18n.Lang, s string) string {
	if l == i18n.Pl {
		return strings.Replace(s, ".", ",", 1)
	}
	return s
}

// upperFirst capitalizes a phrase's first letter, as the engine's capitalize
// does in English.
func upperFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// reasonText is the report's i-th reason in the page's language l (English
// when none is given), for a screen that quotes one reason.
func reasonText(r *comps.Report, i int, l ...i18n.Lang) string {
	lang := i18n.En
	if len(l) > 0 {
		lang = l[0]
	}
	return phraseText(lang, r.ReasonPhrases[i])
}

// phraseTexts words each phrase; nil for none, as the engine's lists are.
func phraseTexts(l i18n.Lang, ps []comps.Phrase) []string {
	var out []string
	for _, p := range ps {
		out = append(out, phraseText(l, p))
	}
	return out
}
