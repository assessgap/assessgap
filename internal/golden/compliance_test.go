package golden_test

// The legal scope line, in one place (docs/testing.md, "compliance wording").
// AssessGap compares assessed values. It never states a market value, calls
// anything an appraisal, labels a home with a verdict or tells anyone to
// appeal, and never shows a price for itself. These tests scan everything a
// homeowner sees for every golden case: the report JSON's text, the evidence
// report's text and the website's pages.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/cli"
	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/fixture"
	"github.com/assessgap/assessgap/internal/golden"
	"github.com/assessgap/assessgap/internal/i18n"
	"github.com/assessgap/assessgap/internal/packet"
	"github.com/assessgap/assessgap/internal/store"
	"github.com/assessgap/assessgap/internal/web"
	"github.com/assessgap/assessgap/internal/web/views"

	"github.com/a-h/templ"
)

// banned are phrases that must never appear. Each is matched case-insensitively
// unless it says otherwise.
var banned = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bmarket value`),
	regexp.MustCompile(`(?i)\bfair market\b`),
	regexp.MustCompile(`(?i)\b(would|will|could) sell for \$`),
	regexp.MustCompile(`(?i)\b(strong|weak|good|winning|solid) case\b`),
	regexp.MustCompile(`(?i)\b(you|homeowners?) should (appeal|file)\b`),
	regexp.MustCompile(`(?i)\bwe (recommend|advise)\b`),
	regexp.MustCompile(`(?i)\b(likely|sure|certain) to win\b`),
	// A price for AssessGap itself.
	regexp.MustCompile(`(?i)\bcoming soon\b`),
	regexp.MustCompile(`(?i)\bpaid us\b`),
	regexp.MustCompile(`(?i)\b(one-time|flat|our) fee\b`),
	regexp.MustCompile(`(?i)\$\d+(\.\d\d)? (report|packet|per report)\b`),
	// Exemptions (roadmap item 1): state what the bill records and what the
	// published procedure is, never that a refund is due or likely.
	regexp.MustCompile(`(?i)\b(you|homeowners?)(['’]re| are| were)? owed\b`),
	regexp.MustCompile(`(?i)\b(you|homeowners?|this home) (may |might |would |could |probably |likely )?qualif(y|ies)\b`),
	regexp.MustCompile(`(?i)\b(you|homeowners?|this home)(['’]re| are| is| may be| might be| would be)? (likely |probably )?eligible\b`),
	regexp.MustCompile(`(?i)\bchances? (of|to|that)\b`),
	regexp.MustCompile(`(?i)\b(entitled to|owed) a refund\b`),
	// The methodology page (2026-12-01): backtest results describe groups of
	// past appeals. Never a personal probability, a win rate or an accuracy
	// claim about a home.
	regexp.MustCompile(`(?i)\b(your|the) (odds|probability)\b`),
	regexp.MustCompile(`(?i)\b(win|success) rate\b`),
	regexp.MustCompile(`(?i)\b\d+(\.\d+)?% accurate\b`),
	regexp.MustCompile(`(?i)\b(you|your home|this home) (will|would) (get|receive|win) a reduction\b`),
	regexp.MustCompile(`(?i)\bpredicts? (whether|that|if) (you|your)\b`),
	// What the Assessor has on file (roadmap item 2): state the record and the
	// peers' records, and ask the owner to verify. Never say a record is wrong
	// (asserted, not "if the record is wrong"), that the Assessor erred, what a
	// correction would do to the assessment, or what the owner should do
	// beyond the published routes.
	regexp.MustCompile(`(?i)(^|[.;:!?]\s+|\b(so|and|but|because)\s+)(your|the|this|their) (assessor's )?records? (is|are|was|were|looks?|seems?|appears?) (to be )?(wrong|incorrect|inaccurate|in error|mistaken|an error|a mistake)\b`),
	regexp.MustCompile(`(?i)\b(is|are|was|were) (wrong|incorrect|inaccurate|mis-?recorded) (on|in) (your|the|this) (record|assessor's record)`),
	regexp.MustCompile(`(?i)\b(the )?assessor (made|has made) (an? )?(error|mistake)\b`),
	regexp.MustCompile(`(?i)\b(the )?assessor (has|got) (it|this|your \w+) wrong\b`),
	regexp.MustCompile(`(?i)\boverstat(e|es|ed|ing)\b`),
	regexp.MustCompile(`(?i)\bcorrect(ing|ion|ed)?\b[^.]{0,60}\b(will|would|should) (lower|reduce|cut)\b`),
	regexp.MustCompile(`(?i)\b(you|homeowners?) (should|must|need to) (correct|fix|change|update) (the|your|this) (record|characteristics?)\b`),
	// The report's next steps (2026-12-03): the steps are the published
	// procedure, framed "if you decide to appeal". Never a call on whether an
	// appeal would help, or a saving, which the usability study's agents asked for.
	regexp.MustCompile(`(?i)\b(un)?likely to (help|succeed|work|lower)\b`),
	regexp.MustCompile(`(?i)\b(an |your )?appeal (is|looks|seems) (un)?likely\b`),
	regexp.MustCompile(`(?i)\byou(['’]ll| will| would| could| can| may| might) save\b`),
	regexp.MustCompile(`(?i)\b(no|little|nothing) (point|reason) (in|to) (appeal|filing)`),
	// The guided check (2026-12-04): its personas asked for a verdict on a
	// home's value, a refund figure for a missed exemption, and "money you may
	// be owed". The check states the bills and the published route instead.
	regexp.MustCompile(`(?i)\b(you|homeowners?)(['’]re| are)? (may|might|could|probably|likely) (be )?owed\b`),
	regexp.MustCompile(`(?i)\b(fairly|correctly|properly|accurately) assessed\b`),
	regexp.MustCompile(`(?i)\b(your|the|this) (assessment|value) (is|looks|seems) (fair|right|correct|too high|too low)\b`),
	regexp.MustCompile(`(?i)\bget (about |roughly )?\$[\d,]+ back\b`),
	// Flow UX (2026-12-04): "Build my appeal" read as the site preparing or
	// filing it, and a wrong size as a sure win. The site never files, and a
	// changed record only changes the comparison.
	regexp.MustCompile(`(?i)\b(we|we['’]ll|AssessGap) (will )?(build|file|submit|prepare) (your|the) appeal\b`),
	regexp.MustCompile(`(?i)\b(build|file|submit) my appeal\b`),
	regexp.MustCompile(`(?i)\b(your|the) appeal is ready\b`),
	regexp.MustCompile(`(?i)\b(fixing|correcting) (the|your) (size|record)\b[^.]{0,40}\b(will|would) (put|make) you (above|over)\b`),
	// Emails (2026-12-06): the reminders state the Board's dates. No urgency
	// pitch, no saving, no nudge to appeal.
	regexp.MustCompile(`(?i)\b(don['’]t|do not) miss\b`),
	regexp.MustCompile(`(?i)\b(last|final) chance\b`),
	regexp.MustCompile(`(?i)\bact (now|today)\b`),
	regexp.MustCompile(`(?i)\bhurry\b`),
	regexp.MustCompile(`(?i)\b(lower|cut|reduce) your (tax(es)?|tax bill|bill)\b`),
	regexp.MustCompile(`(?i)\bsave (money|on your|hundreds|thousands)\b`),
	regexp.MustCompile(`(?i)\b(it['’]s|now is) (time|your turn) to (appeal|file)\b`),
	// The Assessor stage (2026-12-06): state the order of the offices and each
	// window, never which office to file at or in what order to try them.
	regexp.MustCompile(`(?i)\b(file|appeal)(ing)? (at|with|to) the (assessor|board of review|board)( first| instead)\b`),
	regexp.MustCompile(`(?i)\b(should|better to|best to|it's best to|we suggest you) (file|appeal|start|go) (at|with|to) the (assessor|board)\b`),
	regexp.MustCompile(`(?i)\b(start|begin) (with|at) the assessor\b`),
	regexp.MustCompile(`(?i)\b(skip|don['’]t bother with) the (assessor|board)\b`),
	// /data (2026-12-08): self-filed and attorney-filed rates side by side
	// describe the appeals filed. Never that one filer does better, or that a
	// group's rate is a home's.
	regexp.MustCompile(`(?i)\b(attorneys?|lawyers?|owners?|homeowners?|self-filers?) (do|does|did|get|gets|got|win|wins|won|fare|fares|fared) (better|worse|more|less)\b`),
	regexp.MustCompile(`(?i)\b(better|worse) off (with|without) an? (attorney|lawyer)\b`),
	regexp.MustCompile(`(?i)\b(your|this) home['’]s (reduction )?rate\b`),
	// After you file (2026-12-08, #141): "A change shows up on the following
	// year's tax bill" read as a change that is coming. Only "if the Board
	// lowers it" may lead to a change.
	regexp.MustCompile(`(?i)(^|[.!?]\s+)(a|the|your) (change|reduction|lower assessment) (shows|will show|appears|will appear) (up )?on\b`),
	// Lowercase "worth" (the capitalized Worth Township and city are fine).
	regexp.MustCompile(`\bworth\b`),
}

// allowedWorth are the uses of "worth" that say nothing about value.
var allowedWorth = []string{"worth double-checking", "worth a second look", "worth your time", "what my home is worth?"}

// negatable words may appear only right after a denial ("it is not an
// appraisal", "nothing here is an appraisal", "never guaranteed").
var negatable = regexp.MustCompile(`(?i)\b(apprais\w*|guarantee[ds]?)\b`)
var negation = regexp.MustCompile(`(?i)\b(not|never|isn't|nothing here is)\s+(an?\s+|be\s+)?$`)

// violations lists banned phrases in text, with some context.
func violations(text string) []string {
	text = strings.Join(strings.Fields(text), " ")
	lower := strings.ToLower(text)
	clean := text
	for _, a := range allowedWorth {
		for i := strings.Index(strings.ToLower(clean), a); i >= 0; i = strings.Index(strings.ToLower(clean), a) {
			clean = clean[:i] + strings.Repeat("_", len(a)) + clean[i+len(a):]
		}
	}
	var out []string
	ctx := func(i, j int) string { return "…" + text[max(0, i-40):min(len(text), j+40)] + "…" }
	for _, re := range banned {
		for _, m := range re.FindAllStringIndex(clean, -1) {
			out = append(out, ctx(m[0], m[1]))
		}
	}
	for _, m := range negatable.FindAllStringIndex(lower, -1) {
		if !negation.MatchString(lower[max(0, m[0]-40):m[0]]) {
			out = append(out, ctx(m[0], m[1]))
		}
	}
	return out
}

// bannedIn are each translation's own banned phrases, on top of the English
// ones (a translated page still quotes English names, so those apply too).
// Stems, since both languages inflect: Spanish "ahorrar", "ahorrará",
// "ahorro"; Polish "zaoszczędzić", "zaoszczędzą", "oszczędności".
var bannedIn = map[i18n.Lang][]*regexp.Regexp{
	i18n.Es: {
		// Savings, winning, overpaying: every form ("ahorra", "ahorró",
		// "ganando"); "gana" alone too, since Spanish says "si gana".
		regexp.MustCompile(`(?i)\bahorr\pL*`),
		regexp.MustCompile(`(?i)\bgan(ar|ará|arán|aría|arían|e|en|ó|aron|ado|ando|aremos)(\s|[.,;:!?]|$)`),
		regexp.MustCompile(`(?i)\b(pag\pL*|cobr\pL*) de más\b`),
		regexp.MustCompile(`(?i)\b(sobrepag\pL*|pago en exceso)`),
		// Market value and a sale price.
		regexp.MustCompile(`(?i)\bvalor (justo |real )?(de|en el) mercado\b`),
		regexp.MustCompile(`(?i)\bvalor comercial\b`),
		regexp.MustCompile(`(?i)\bprecio de venta\b`),
		regexp.MustCompile(`(?i)\bse vender\pL* (en|por) \$`),
		// Verdicts and advice. Spanish drops the subject, so "Debería apelar."
		// is caught at a sentence start; "No le decimos si debe apelar" isn't.
		regexp.MustCompile(`(?i)\b(un |su )?(caso|argumento) (sólido|fuerte|débil|ganador|bueno)`),
		regexp.MustCompile(`(?i)\bbuen caso\b`),
		regexp.MustCompile(`(?i)(^|[.;:!?¿¡]\s*|\b(usted|ustedes|los propietarios?)\s+)(debe|debería|deberían|deben|tiene que|tienen que)\s+(apelar|presentar)`),
		regexp.MustCompile(`(?i)\bvale la pena (apelar|presentar)`),
		regexp.MustCompile(`(?i)\b(le |les )?(recomendamos|aconsejamos|sugerimos)\b`),
		regexp.MustCompile(`(?i)\ble conviene\b`),
		regexp.MustCompile(`(?i)\b(probablemente|seguramente) (gane|ganará|obtendrá|consiga)`),
		regexp.MustCompile(`(?i)\bes probable que (obtenga|gane|consiga|reciba)`),
		regexp.MustCompile(`(?i)\b(sus|las) (probabilidades|posibilidades) de\b`),
		regexp.MustCompile(`(?i)\btasa de éxito\b`),
		// Refunds and eligibility.
		regexp.MustCompile(`(?i)\b(recibirá|obtendrá|le devolverán) (un )?reembolso`),
		regexp.MustCompile(`(?i)\btiene derecho a (un )?reembolso`),
		regexp.MustCompile(`(?i)\ble (deben|adeudan) dinero\b`),
		regexp.MustCompile(`(?i)\brecuperar\pL* (unos |alrededor de )?\$`),
		regexp.MustCompile(`(?i)\b(usted|su vivienda) (califica|es elegible|podría calificar|probablemente califica)(\s|[.,;:!?]|$)`),
		// Lower your taxes, a fair or wrong assessment, an Assessor's error.
		regexp.MustCompile(`(?i)\b(bajar|reducir|rebajar) (sus|su) (impuestos?|factura)`),
		regexp.MustCompile(`(?i)\btasad[ao]s? (correctamente|justamente|de forma justa)`),
		regexp.MustCompile(`(?i)\bsu (valor tasado|evaluación) (es|parece) (justo|justa|correcto|correcta|demasiado alt[oa]|demasiado baj[oa])`),
		regexp.MustCompile(`(?i)\bel (asesor|assessor|tasador) (cometió|ha cometido|se equivocó|tiene un error)`),
		regexp.MustCompile(`(?i)(^|[.;:!?]\s+)(su|el|este) registro (está|es) (equivocado|incorrecto|erróneo)`),
		// We never file, and an appeal is never "ready".
		regexp.MustCompile(`(?i)\b(presentaremos|prepararemos|enviaremos) su apelación`),
		regexp.MustCompile(`(?i)\bsu apelación está lista\b`),
		regexp.MustCompile(`(?i)\ba los abogados les va mejor\b`),
		// Urgency.
		regexp.MustCompile(`(?i)\b(no se (lo )?pierda|última oportunidad|actúe (ya|hoy|ahora))`),
	},
	i18n.Pl: {
		regexp.MustCompile(`(?i)\b(za)?oszczędz\pL*`),
		regexp.MustCompile(`(?i)\boszczędnoś\pL*`),
		regexp.MustCompile(`(?i)\bwygr(a|y)\pL*`),
		regexp.MustCompile(`(?i)\bprzepłac\pL*`),
		regexp.MustCompile(`(?i)\bnadpłat\pL*`),
		regexp.MustCompile(`(?i)\bwartoś\pL* rynkow\pL*`),
		regexp.MustCompile(`(?i)\bcen\pL* sprzedaży`),
		regexp.MustCompile(`(?i)\b(mocn|siln|słab)\pL* (sprawa|sprawy|sprawę|argument\pL*)`),
		// "should appeal", "one must/ought to/it's worth appealing", said as
		// a statement (a FAQ may ask it; the site's own denial is worded
		// "Nie oceniamy, czy składać odwołanie").
		regexp.MustCompile(`(?i)\b(powinni|powinien|powinna) (Państwo )?(się odwołać|złożyć odwołanie)`),
		regexp.MustCompile(`(?i)(^|[.!?]\s+)[^.!?]*\b(należy|trzeba|warto|powinno się) (się odwołać|odwołać się|złożyć odwołanie|wnieść odwołanie)[^.!?]*[.!]`),
		regexp.MustCompile(`(?i)\b(zalecamy|radzimy|polecamy)`),
		regexp.MustCompile(`(?i)\bszans\pL* (na|że)`),
		regexp.MustCompile(`(?i)\bskutecznoś\pL*`),
		regexp.MustCompile(`(?i)\b(otrzymają|dostaną|należy się) (Państwo )?zwrot\pL*`),
		// "lowers your/the tax bill" said as a statement; a question about
		// what a reduction does to the bill is the FAQ's.
		regexp.MustCompile(`(?i)(^|[.!?]\s+)[^.!?]*\b(obniż|zmniejsz)\pL* (Państwa |swój |swoje |swoich )?(podat|rachun)\pL*[^.!?]*[.!]`),
		regexp.MustCompile(`(?i)\b(asesor|Assessor) (popełnił|się pomylił)`),
		regexp.MustCompile(`(?i)\b(ostatnia szansa|nie przegap\pL*|działaj\pL* (teraz|dziś))`),
	},
}

// negatableIn are words a translation may use only right after a denial
// ("no es una tasación", "nie jest to wycena", "no garantiza").
var negatableIn = map[i18n.Lang][2]*regexp.Regexp{
	i18n.Es: {regexp.MustCompile(`(?i)\b(tasaci\pL*|avalú\pL*|garantiz\pL*|garantía\pL*)`), regexp.MustCompile(`(?i)\b(no|nunca|ni|nada aquí|sin|renunciamos a toda)\s+(es\s+|son\s+|se\s+|lo\s+|está\s+|están\s+)?(una?\s+)?$`)},
	i18n.Pl: {regexp.MustCompile(`(?i)\b(wycen\pL*|operat\pL* szacunkow\pL*|gwarant\pL*)`), regexp.MustCompile(`(?i)\b(nie|nigdy|ani)\s+(jest\s+(to\s+)?|są\s+|stanowi\s+)?$`)},
}

// violationsIn lists banned phrases in text in language l: the English ones
// (a translated page still quotes English names) and l's own.
func violationsIn(l i18n.Lang, text string) []string {
	out := violations(text)
	if l == i18n.En {
		return out
	}
	text = strings.Join(strings.Fields(text), " ")
	lower := strings.ToLower(text)
	ctx := func(i, j int) string { return "…" + text[max(0, i-40):min(len(text), j+40)] + "…" }
	for _, re := range bannedIn[l] {
		for _, m := range re.FindAllStringIndex(text, -1) {
			out = append(out, ctx(m[0], m[1]))
		}
	}
	if n := negatableIn[l]; n[0] != nil {
		for _, m := range n[0].FindAllStringIndex(lower, -1) {
			if !n[1].MatchString(lower[max(0, m[0]-40):m[0]]) {
				out = append(out, ctx(m[0], m[1]))
			}
		}
	}
	return out
}

// rateIn and caveatIn are a translation's quoted reduction rate and its
// caveat, as uncaveated checks English's.
var (
	rateIn = map[i18n.Lang]*regexp.Regexp{
		i18n.Es: regexp.MustCompile(`(?i)\b(obtuv\pL*|consigui\pL*) una reducción`),
		i18n.Pl: regexp.MustCompile(`(?i)\b(uzyska\pL* obniżeni\pL*|obniżeni\pL* uzyska\pL*|zakończy\pL* się obniżeniem)`),
	}
	caveatIn = map[i18n.Lang]*regexp.Regexp{
		i18n.Es: regexp.MustCompile(`(?i)\bno (es )?una predicción para ninguna vivienda`),
		i18n.Pl: regexp.MustCompile(`(?i)\bnie jest to prognoza dla żadnego`),
	}
)

// uncaveatedIn is uncaveated for language l.
func uncaveatedIn(l i18n.Lang, text string) []string {
	if l == i18n.En {
		return uncaveated(text)
	}
	text = strings.Join(strings.Fields(text), " ")
	var out []string
	for _, m := range rateIn[l].FindAllStringIndex(text, -1) {
		if !caveatIn[l].MatchString(text[m[0]:min(len(text), m[1]+caveatReach)]) {
			out = append(out, "rate without the caveat: …"+text[max(0, m[0]-60):min(len(text), m[1]+60)]+"…")
		}
	}
	return out
}

// TestViolationsIn: each translation's own banned phrases, and its denials.
func TestViolationsIn(t *testing.T) {
	for _, tt := range []struct {
		l    i18n.Lang
		text string
		bad  bool
	}{
		{i18n.Es, "Podría ahorrar $500 al año.", true},
		{i18n.Es, "Usted ahorrará dinero.", true},
		{i18n.Es, "Si gana, verá el cambio.", false},
		{i18n.Es, "Usted ganará.", true},
		{i18n.Es, "Usted debería apelar ahora.", true},
		{i18n.Es, "Es probable que gane su apelación.", true},
		{i18n.Es, "Esto no es una tasación.", false},
		{i18n.Es, "Una tasación de su vivienda.", true},
		{i18n.Es, "Los resultados nunca están garantizados.", false},
		{i18n.Es, "Resultado garantizado.", true},
		{i18n.Es, "Su valor de mercado es mayor.", true},
		{i18n.Es, "Ha pagado de más por años.", true},
		{i18n.Es, "Usted ahorra $500 al año.", true},
		{i18n.Es, "Debería apelar.", true},
		{i18n.Es, "No le decimos si debe apelar.", false},
		{i18n.Es, "El Assessor se equivocó.", true},
		{i18n.Es, "Si el registro está equivocado, pídale que lo corrija.", false},
		{i18n.Es, "Su vivienda califica.", true},
		{i18n.Es, "Con el valor tasado mediano por pie², sería $20,615.", false},
		{i18n.Pl, "Można zaoszczędzić 500 $.", true},
		{i18n.Pl, "To nie jest wycena.", false},
		{i18n.Pl, "Wycena domu.", true},
		{i18n.Pl, "Wygrana jest pewna.", true},
		{i18n.Pl, "Właściciele przepłacają.", true},
		{i18n.Pl, "Sprawdzenie wartości szacunkowej.", false},
		{i18n.Pl, "Jego wartość rynkowa jest wyższa.", true},
		{i18n.Pl, "Nie jest to wycena.", false},
		{i18n.Pl, "Oszczędności są pewne.", true},
		{i18n.Pl, "Nie oceniamy, czy składać odwołanie.", false},
		{i18n.Pl, "Należy złożyć odwołanie.", true},
		{i18n.Pl, "Jeśli dom jest oszacowany wyżej, warto złożyć odwołanie.", true},
		{i18n.Pl, "Odwołanie obniży rachunek podatkowy.", true},
		{i18n.Pl, "Czy trzeba odwołać się do Assessora?", false},
		{i18n.Pl, "Powinni Państwo się odwołać.", true},
		{i18n.Pl, "To obniży Państwa podatki.", true},
		{i18n.Pl, "Czy obniżenie zmniejszy rachunek podatkowy?", false},
	} {
		if got := len(violationsIn(tt.l, tt.text)) > 0; got != tt.bad {
			t.Errorf("violationsIn(%s, %q) = %v, want banned=%v", tt.l, tt.text, violationsIn(tt.l, tt.text), tt.bad)
		}
	}
}

// TestComplianceCatalogs scans every message of every language a server may
// enable, as written (slots unfilled), for its banned phrases.
func TestComplianceCatalogs(t *testing.T) {
	for _, l := range i18n.Ready {
		for k, m := range i18n.Keys(l) {
			for _, bad := range violationsIn(l, i18n.Text(m)) {
				t.Errorf("%s %s: %s", l, k, bad)
			}
		}
	}
}

// A quoted reduction rate ("61% got a reduction", "got a reduction about 92%
// of the time") must carry the caveat close by: it is what happened to past
// appeals, never a prediction for the homeowner reading it.
var (
	rateQuote = regexp.MustCompile(`(?i)\bgot a reduction\b`)
	caveat    = regexp.MustCompile(`(?i)\b(not|aren't|isn't) a prediction for any one home\b`)
)

// caveatReach is how far after a quoted rate, in characters of visible text,
// the caveat may be: far enough for the rows of a small table, short of the
// next section.
const caveatReach = 600

// uncaveated lists quoted reduction rates in text with no caveat after them.
func uncaveated(text string) []string {
	text = strings.Join(strings.Fields(text), " ")
	var out []string
	for _, m := range rateQuote.FindAllStringIndex(text, -1) {
		if !caveat.MatchString(text[m[0]:min(len(text), m[1]+caveatReach)]) {
			out = append(out, "rate without the caveat: …"+text[max(0, m[0]-60):min(len(text), m[1]+60)]+"…")
		}
	}
	return out
}

func TestUncaveated(t *testing.T) {
	tests := []struct {
		text string
		bad  bool
	}{
		{"Homeowners like this got a reduction about 92% of the time. This is what happened to past appeals like this one; it is not a prediction for any one home.", false},
		{"61% got a reduction (170 appeals). These are outcomes for people who chose to appeal. They aren't a prediction for any one home.", false},
		{"Homeowners like this got a reduction about 92% of the time.", true},
		{"61% got a reduction. They aren't a prediction for your home.", true},
		{"It is not a prediction for any one home. 61% got a reduction.", true},
		{"Nothing quoted here.", false},
	}
	for _, tt := range tests {
		if got := len(uncaveated(tt.text)) > 0; got != tt.bad {
			t.Errorf("uncaveated(%q) = %v, want bad=%v", tt.text, uncaveated(tt.text), tt.bad)
		}
	}
}

// TestComplianceCLIText scans the terminal report ("check", no -json) for every case.
func TestComplianceCLIText(t *testing.T) {
	db := fixture.Path(t)
	for _, c := range golden.Cases {
		var out bytes.Buffer
		env := &cli.Env{Stdout: &out, Stderr: io.Discard, Getenv: func(string) string { return "" }}
		cli.Run(context.Background(), env, append([]string{"check", "-db", db}, c.Args...))
		for _, bad := range append(violations(out.String()), uncaveated(out.String())...) {
			t.Errorf("%s (%s): terminal report: %s", c.Name, c.Args[0], bad)
		}
	}
}

// TestComplianceEmails scans every email the sender writes, as its golden
// file has it (internal/mail renders them: the text and the HTML).
func TestComplianceEmails(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(golden.Dir, "mail", "*.txt"))
	if err != nil || len(files) < 3 {
		t.Fatalf("email goldens: %v %v", files, err)
	}
	tags := regexp.MustCompile(`<[^>]*>`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := html.UnescapeString(tags.ReplaceAllString(string(b), " "))
		for _, bad := range append(violations(text), uncaveated(text)...) {
			t.Errorf("%s: %s", filepath.Base(f), bad)
		}
	}
}

func TestViolations(t *testing.T) {
	tests := []struct {
		text string
		bad  bool
	}{
		{"It is not an appraisal and does not estimate what any property would sell for.", false},
		{"Worth double-checking: the record shows no full bathrooms.", false},
		{"Oak Lawn · Worth Township", false},
		{"Appeal outcomes are never guaranteed.", false},
		{"This appraisal shows your home is over-assessed.", true},
		{"Your home's market value is $300,000.", true},
		{"You have a strong case.", true},
		{"You should appeal before the deadline.", true},
		{"Your home is worth more than similar homes.", true},
		{"Results are guaranteed.", true},
		{"Download the report for $29 one-time fee", true},
		{"We don't estimate what your home would sell for, and nothing here is an appraisal.", false},
		{"is not an appraisal or an opinion of any kind", false},
		{"This is not only an appraisal but a plan.", true},
		{"No fee. This appraisal shows the gap.", true},
		{"Not sure? Results guaranteed.", true},
		{"You're owed $703.90 for 2022.", true},
		{"File at the Assessor first, then the Board.", true},
		{"The Board decides in 8–16 weeks. A change shows up on the following year's tax bill.", true},
		{"If the Board lowers your assessment, the change shows up on the following year's tax bill.", false},
		{"You should appeal to the Assessor before December 17.", true},
		{"Start with the Assessor.", true},
		{"Each year the Assessor's window comes first, then the Board of Review's.", false},
		{"Bloom Township is open for appeals at the Cook County Assessor, a separate office from the Board of Review, until December 17, 2026.", false},
		{"You qualify for the homeowner exemption.", true},
		{"You may qualify for a refund.", true},
		{"You're eligible for a refund.", true},
		{"This home is likely eligible.", true},
		{"There's a good chance of a refund.", true},
		{"You are entitled to a refund.", true},
		{"No homeowner exemption is recorded for tax year 2023. If this was your main home on January 1, 2023, the Assessor's Certificate of Error process covers missed exemptions for that year.", false},
		{"Homeowners 65 or older by the end of the tax year can apply for the senior exemption.", false},
		{"Please verify your building square footage. If the record is wrong, correcting it may matter more than comparables.", false},
		{"Please verify central air. The Assessor records central air conditioning; 28 of the 30 similar homes have none on record.", false},
		{"Your record is wrong: you have 2 full baths.", true},
		{"The record shows 3 baths. The record appears to be incorrect.", true},
		{"Central air is wrong on your record.", true},
		{"The Assessor made a mistake with your basement.", true},
		{"Your square footage is overstated.", true},
		{"Correcting the basement finish would lower your assessment.", true},
		{"You should correct the record before you appeal.", true},
		{"Don't miss the deadline: Lake Township closes December 30.", true},
		{"Last chance to appeal.", true},
		{"Act now and lower your taxes.", true},
		{"Filing for Lake Township at the Cook County Board of Review closes on Wednesday, December 30, 2026.", false},
		{"Homeowners do better without a lawyer.", true},
		{"Attorneys get more reductions.", true},
		{"You're better off with an attorney.", true},
		{"Your home's rate is 59%.", true},
		{"Of the 205,305 Cook County Board of Review appeals that owners filed on their own for homes other than condos in tax years 2023–2025, 59% got a reduction; of the 516,000 filed by attorneys, 44% did.", false},
	}
	for _, tt := range tests {
		if got := len(violations(tt.text)) > 0; got != tt.bad {
			t.Errorf("violations(%q) = %v, want banned=%v", tt.text, violations(tt.text), tt.bad)
		}
	}
}

// TestComplianceReportJSON scans every string in "check -json" for every case.
func TestComplianceReportJSON(t *testing.T) {
	db := fixture.Path(t)
	for _, c := range golden.Cases {
		var out bytes.Buffer
		env := &cli.Env{Stdout: &out, Stderr: io.Discard, Getenv: func(string) string { return "" }}
		code := cli.Run(context.Background(), env, append([]string{"check", "-json", "-db", db}, c.Args...))
		if out.Len() == 0 {
			if code == 0 {
				t.Errorf("%s: exit 0 with no report to scan", c.Name)
			}
			continue
		}
		var v any
		if err := json.Unmarshal(out.Bytes(), &v); err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		for _, s := range stringsIn(v) {
			// Each string stands alone (the CLI and others quote reasons one at a time).
			for _, bad := range append(violations(s), uncaveated(s)...) {
				t.Errorf("%s (%s): report text: %s", c.Name, c.Args[0], bad)
			}
		}
	}
}

// TestCompliancePacket scans the evidence report text for every supported case.
func TestCompliancePacket(t *testing.T) {
	e := comps.New(fixture.Open(t))
	for _, c := range golden.Cases {
		r, err := e.Report(context.Background(), c.Args[0], 0)
		if err != nil {
			continue // unknown PINs: covered by the goldens
		}
		// With every answer from the guided check, so the sentences they add
		// are scanned too.
		txt, err := packet.TextFor(r, generated, packet.Owner{RecordWrong: true, Mismatched: []string{"sqft", "year", "beds", "baths"}, LivedHere: true})
		if errors.Is(err, packet.ErrUnsupported) {
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		for _, bad := range append(violations(txt), uncaveated(txt)...) {
			t.Errorf("%s (%s): evidence report: %s", c.Name, c.Args[0], bad)
		}
	}
}

// TestComplianceWebsite scans the site's pages and the report page for every case.
func TestComplianceWebsite(t *testing.T) {
	app, err := store.OpenApp(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	site, err := web.New(fixture.Open(t), app, false, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	<-site.Ready() // township pages with their Assessor outcomes
	site.EnableLangs(i18n.Ready)
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)

	// Every indexed page (the sitemap: the static pages, /townships and each
	// township's page), plus the report page for every case.
	// A redirect (followed to the page), both 404 pages and the search page.
	paths := []string{"/il/cook/townships/lakeview", "/il/cook/townships/springfield", "/no-such-page", "/search?q=2329+n+lock"}
	for _, l := range i18n.Ready {
		for _, p := range paths[:4] {
			paths = append(paths, i18n.Path(l, p))
		}
	}
	notFound := map[string]bool{"/il/cook/townships/springfield": true, "/no-such-page": true}
	resp, err := http.Get(ts.URL + "/sitemap.xml")
	if err != nil {
		t.Fatal(err)
	}
	sitemap, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`<loc>([^<]*)</loc>`).FindAllStringSubmatch(string(sitemap), -1) {
		paths = append(paths, strings.TrimPrefix(m[1], ts.URL))
	}
	if len(paths) < 2 {
		t.Fatalf("no pages in the sitemap:\n%s", sitemap)
	}
	for _, c := range golden.Cases {
		// The guided check's screens, with the answers that add the most text,
		// and the full report.
		base := "/il/cook/check/" + c.Args[0]
		const no = "?rec=no&wrong=sqft&wrong=year&home=yes"
		for _, l := range append([]i18n.Lang{i18n.En}, i18n.Ready...) {
			b := i18n.Path(l, base)
			paths = append(paths, b, b+"/checks"+no, b+"/packet", b+"/packet"+no,
				b+"/file"+no, b+"/after"+no, b+"/details")
		}
	}
	tags := regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]*>`)
	// Attribute text a person can see or hear: meta descriptions, tooltips, alt text, labels.
	attrs := regexp.MustCompile(`\b(?:content|title|alt|aria-label|placeholder)="([^"]*)"`)
	for _, p := range paths {
		resp, err := http.Get(ts.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		// Every case's page exists (unknown PINs get the 404 page, which is scanned too).
		wantStatus := 200
		l, plain := i18n.Split(p, i18n.Ready)
		if strings.HasPrefix(plain, "/il/cook/check/99999") || notFound[plain] {
			wantStatus = 404
		}
		if resp.StatusCode != wantStatus {
			t.Errorf("%s: status %d", p, resp.StatusCode)
		}
		text := tags.ReplaceAllString(string(body), " ")
		for _, m := range attrs.FindAllStringSubmatch(string(body), -1) {
			if strings.HasPrefix(m[1], "https://") || strings.HasPrefix(m[1], "http://") {
				continue // og:url and og:image are URLs, not prose ("/il/cook/townships/worth")
			}
			text += " " + m[1]
		}
		text = html.UnescapeString(text)
		for _, bad := range append(violationsIn(l, text), uncaveatedIn(l, text)...) {
			t.Errorf("%s: page: %s", p, bad)
		}
	}
}

// TestComplianceTownshipStates scans the township pages' copy for every window
// state. TestComplianceWebsite sees only the states the schedule has on the
// day it runs, so this renders each one, plus the signup result page a
// browser without JavaScript gets.
func TestComplianceTownshipStates(t *testing.T) {
	ctx := views.WithShare(context.Background(), views.Share{Origin: "https://assessgap.com", URL: "https://assessgap.com/il/cook/townships/x"})
	appeals := &views.TownshipAppeals{Appeals: "1,000", Reduced: "60%", AvgCut: "8%", Years: "2023–2025"}
	var pages []templ.Component
	for _, st := range []string{"open", "upcoming", "closed", "unscheduled"} {
		w := views.TownshipWindow{State: st, Label: st, DaysLeft: "3 days left"}
		if st != "unscheduled" {
			w.Group, w.Open, w.Close, w.EvidenceDue = "1", "August 3, 2026", "September 1, 2026", "September 11, 2026"
		}
		d := views.TownshipData{Name: "Worth", Slug: "worth", Window: w, ScheduleAsOf: "November 24, 2026", Homes: "41,487", ProSe: appeals, Attorney: appeals}
		pages = append(pages, views.Township(views.Site{}, d))
		d.ProSe, d.Attorney = nil, nil
		pages = append(pages, views.Township(views.Site{}, d))
	}
	// The Assessor stage in each state, with a stated and a derived next year.
	for _, st := range []string{"open", "upcoming", "closed", "not-posted"} {
		a := views.TownshipAssessor{State: st, Triad: "the City of Chicago", Reassessed: "2024 and 2027", Next: "2027", AsOf: "December 6, 2026"}
		if st != "not-posted" {
			a.Year, a.Open, a.LastFile, a.DaysLeft = "2026", "November 3, 2026", "December 17, 2026", "3 days left"
		}
		if st == "closed" {
			a.Triad, a.Reassessed, a.Next, a.NextDerived = "the north suburbs", "2022 and 2025", "2028", true
		}
		pages = append(pages, views.Township(views.Site{}, views.TownshipData{Name: "Worth", Slug: "worth", Assessor: a}))
	}
	links := []views.TownshipLink{{Name: "Worth", Slug: "worth", Dates: "Closes September 1, 2026 (3 days left)"}}
	pages = append(pages,
		views.Townships(views.Site{}, views.TownshipIndex{Groups: []views.TownshipGroup{
			{State: "open", Heading: "Open now", Townships: links}, {State: "upcoming", Heading: "Opening soon", Townships: links},
			{State: "unscheduled", Heading: "Dates not posted yet", Townships: links}, {State: "closed", Heading: "Closed", Townships: links},
		}}),
		views.NotifyPage(views.Site{}, views.NotifyThanks()),
		views.NotifyPage(views.Site{}, views.NotifyFormFor("", "worth", []string{"township-opens"}, nil, "That email address doesn't look right.", "", "")),
		views.NotifyPage(views.Site{}, views.NotifyFormFor("1", "", []string{"township-opens"}, nil, "", "", "Worth")),
		views.NotifyPage(views.Site{}, views.NotifyFormFor("", "", []string{"condo-support"}, nil, "", "", "")),
		views.NotifyPage(views.Site{}, views.NotifyFormFor("1", "", []string{"township-opens", "unsupported"}, []string{"unsupported"}, "Choose at least one of the emails.", "", "Worth")),
		views.NoReport(views.Site{}, "PIN 13-33-112-041-1001", "We can't check condos yet.", "/il/cook/check/13331120411001", false),
		views.NoReport(views.Site{}, "5411 W Fullerton Ave", "This property is tax-exempt, so there's nothing to compare.", "/il/cook/check/13331000020000", true),
		views.ConfirmAsk(views.Site{}, []string{"Worth Township: an email when the Board of Review opens it for appeals, and one 7 days before it closes."}, "/confirm?t=x"),
		views.Confirmed(views.Site{}, []string{"Worth Township opens for appeals on December 1, 2026. We'll email you that day and 7 days before it closes."}),
		views.UnsubscribeAsk(views.Site{}, "/unsubscribe?t=x"),
		views.Unsubscribed(views.Site{}),
		views.MailLinkInvalid(views.Site{}),
		views.UnsubscribeLinkInvalid(views.Site{}),
	)
	tags := regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]*>`)
	for _, l := range append([]i18n.Lang{i18n.En}, i18n.Ready...) {
		for i, p := range pages {
			var b strings.Builder
			if err := p.Render(i18n.With(ctx, l), &b); err != nil {
				t.Fatal(err)
			}
			text := html.UnescapeString(tags.ReplaceAllString(b.String(), " "))
			for _, bad := range append(violationsIn(l, text), uncaveatedIn(l, text)...) {
				t.Errorf("%s township page %d: %s", l, i, bad)
			}
		}
	}
}

func stringsIn(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, e := range x {
			out = append(out, stringsIn(e)...)
		}
		return out
	case map[string]any:
		var out []string
		for _, e := range x {
			out = append(out, stringsIn(e)...)
		}
		return out
	}
	return nil
}
