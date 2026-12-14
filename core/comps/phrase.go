package comps

// The engine words its sentences in English for the CLI, the PDF and the
// report JSON. The website reads in other languages too (docs/design/i18n.md),
// so each sentence also comes as a Phrase: a message key and its arguments,
// which internal/web words from the catalog (internal/i18n/en_engine.go holds
// the same English). A test in internal/web renders every golden home's
// phrases in English and requires the engine's own strings, so the two can't
// drift. Phrases are never in the report JSON.

// Phrase is one of the engine's sentences (or a piece of one) as a message
// key and its arguments. A Key ending in "#" is a plural message, picked by
// its "n" argument ("engine.diff.more_full#" is engine.diff.more_full#one or
// #other). An empty Key with one argument is that argument alone (a number, a
// word as recorded); the zero Phrase is no text.
type Phrase struct {
	Key  string
	Args []PhraseArg
}

// PhraseArg is the value of a phrase's {Name} slot. Kind says how the website
// formats Value in the reader's language.
type PhraseArg struct {
	Name  string
	Kind  string
	Value any
}

// Kinds of PhraseArg, with the English the engine writes for each.
const (
	KindMoney  = "money"  // float64 dollars to the dollar: "$12,345"
	KindCents  = "cents"  // float64 dollars to the cent: "$1,120.52"
	KindPerSF  = "persf"  // float64 rate to the cent: "$12.34"
	KindPerSF3 = "persf3" // float64 rate to a tenth of a cent: "$0.123"
	KindPct    = "pct"    // float64 fraction as a whole percent: 0.12 is "12%"
	KindNum    = "num"    // int64, thousands grouped: "1,850"
	KindInt    = "int"    // int, as is: a year or a count ("1925", "30")
	KindDec1   = "dec1"   // float64 to one decimal: "0.3"
	KindFloat  = "float"  // float64 in the fewest digits: "2.5", "6.619"
	KindText   = "text"   // data shown as recorded (a class code, a source name)
	KindPhrase = "phrase" // a Phrase
	KindCap    = "cap"    // a Phrase with its first letter capitalized
)

// Wording is an English text and its phrase, built side by side.
type Wording struct {
	Text   string
	Phrase Phrase
}

func ph(key string, args ...PhraseArg) Phrase { return Phrase{Key: key, Args: args} }

func arg(name, kind string, v any) PhraseArg { return PhraseArg{Name: name, Kind: kind, Value: v} }

// alone is the phrase of a single value: a number, or a word as recorded.
func alone(kind string, v any) Phrase {
	return Phrase{Args: []PhraseArg{{Name: "v", Kind: kind, Value: v}}}
}

// capPhrase is p with its first letter capitalized, as capitalize does to its
// English.
func capPhrase(p Phrase) Phrase {
	if p.Key == "" && len(p.Args) == 0 {
		return p
	}
	return alone(KindCap, p)
}

func sub(name string, p Phrase) PhraseArg { return arg(name, KindPhrase, p) }

func wording(text string, p Phrase) Wording { return Wording{Text: text, Phrase: p} }
