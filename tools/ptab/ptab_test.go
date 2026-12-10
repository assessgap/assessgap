package main

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/pdftext"
)

// synthetic is a made-up decision in PTAB's usual wording: no real case,
// name or PIN. Its header fields are tab-set, as the PDFs come out.
const synthetic = `FINAL ADMINISTRATIVE DECISION
ILLINOIS PROPERTY TAX APPEAL BOARD
APPELLANT: Pat Example
DOCKET NO.: 23 - 12345.001 - R - 1
PARCEL NO.: 99 - 99 - 999 - 001 - 0000
The Property Tax Appeal Board hereby finds A Reduction in the assessment of the property as
established by the Cook County Board of Review is warranted. The correct assessed valuation is:
LAND: $ 5,00 0
IMPR.: $ 27,000
TOTAL: $ 32,000
challenging the assessment for the 2023 tax year.
Findings of Fact
The subject property is improved with a two-story dwelling of frame construction containing
1,500 square feet of living area. The dwelling is approximately 60 years old. The property is
located in Exampleville, Sample Township, Cook County. The subject is classified as a class 2-05 property.
The appellant contends assessment inequity as the basis of the appeal. In support of this
argument the appellant submitted information on four equity comparables that have the same
assessment neighborhood code as the subject, with improvement assessments ranging from
$25,000 to $27,500 or from $16.00 to $17.50 per square foot of living area. The appellant
requested the subject's improvement assessment be reduced to $26,000.
` + "\f" + `
PTAB/1-23
Docket No: 23-12345.001-R-1
The board of review submitted its "Board of Review Notes on Appeal" disclosing the total
assessment for the subject of $35,000. The subject property has an improvement assessment of
$30,000 or $20.00 per square foot of living area. In support, the board of review submitted
information on three equity comparables with improvement assessments ranging from $31,000 to
$33,000 or from $19.50 to $21.00 per square foot of living area.
Conclusion of Law
The Board gives less weight to board of review comparables #1 and #2 due to their finished
basements and differences in dwelling size. The Board finds the best evidence of assessment
equity to be appellant's comparables #1, #3 and #4 and board of review comparable #3. These
comparables have improvement assessments ranging from $25,500 to $28,000 or from $17.00 to
$18.00 per square foot of living area. The subject's improvement assessment of $30,000 or
$20.00 per square foot of living area falls above the range established by the best comparables.`

func TestParseDecision(t *testing.T) {
	got := parseDecision(synthetic)
	want := Decision{
		Docket: "23-12345", PIN: "99999990010000", TaxYear: 2023, Municipality: "Exampleville", Township: "Sample",
		Class: "2-05", Equity: true, Outcome: "reduction",
		SubjectSF: 1500, SubjectAge: 60, SubjectImpr: 30000, SubjectRate: 20, BoardTotal: 35000,
		FinalLand: 5000, FinalImpr: 27000, FinalTotal: 32000, RequestedImpr: 26000,
		AppellantComps: 4, AppellantRange: [2]float64{16, 17.5}, BoardComps: 3, BoardRange: [2]float64{19.5, 21},
		SameNbhd: true, BestAppellant: []int{1, 3, 4}, BestBoard: []int{3}, BestRange: [2]float64{17, 18},
		Position: "above", LessWeight: []string{"basement", "size"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseDecision:\n got %+v\nwant %+v", got, want)
	}
}

func TestParseDecisionSettlement(t *testing.T) {
	d := parseDecision(`DOCKET NO.: 22-00001.001-R-1 PARCEL NO.: 99-99-999-002-0000 Prior to the hearing the parties ` +
		`reached an agreement as to the correct assessment. LAND: $1,000 IMPR.: $2,000 TOTAL: $3,000`)
	if !d.Settlement || d.Equity || uniformity(d) {
		t.Errorf("settlement parsed as %+v", d)
	}
}

func TestParseASI(t *testing.T) {
	page := `<th>1 to 2 of 2 Records</th>
<tr>
 <td class="x"><a href="property.asp?docketno=24-00001 ">2024-00001</a></td>
 <td class="x"><a href="PropertyDetails.asp?proppin=99-99-999-003-0000&docketno=2024-00001">99-99-999-003-0000  </a></td>
 <td class="x">Somebody</td>
 <td class="x"></td>
 <td class="x">Cook   </td>
 <td class="x">Sample</td>
 <td class="x">1/2/2026</td>
</tr>
<tr>
 <td class="x"><a href="property.asp?docketno=24-00002 ">2024-00002</a></td>
 <td class="x"><a href="x">99-99-999-004-0000</a></td>
 <td class="x">Somebody &amp; Else</td>
 <td class="x">Lawyer</td>
 <td class="x">Cook</td>
 <td class="x">Other</td>
 <td class="x">3/4/2026</td>
</tr>`
	rows, total, err := parseASI(page, 2024)
	if err != nil {
		t.Fatal(err)
	}
	want := []listing{
		{Docket: "2024-00001", PIN: "99999990030000", Township: "Sample", CloseDate: "1/2/2026", TaxYear: 2024},
		{Docket: "2024-00002", PIN: "99999990040000", Attorney: true, Township: "Other", CloseDate: "3/4/2026", TaxYear: 2024},
	}
	if total != 2 || !reflect.DeepEqual(rows, want) {
		t.Errorf("parseASI = %d, %+v", total, rows)
	}
}

// TestPDFText builds a two-page PDF the way a word processor writes one:
// a Flate content stream inside an object stream's neighbor, runs placed by
// Tm with no spaces between them, a TJ kerning gap, and a Type0 font with a
// ToUnicode map whose two-byte codes include a zero byte.
func TestPDFText(t *testing.T) {
	flate := func(s string) []byte {
		var b bytes.Buffer
		w := zlib.NewWriter(&b)
		if _, err := w.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	page1 := "BT /F1 10 Tf 1 0 0 1 72 700 Tm [(Docket )] TJ ET\n" +
		"BT 1 0 0 1 106.1 700 Tm [(22)] TJ ET\n" + // right after "Docket " (7 glyphs × 500/1000 × 10 = 35 pt)
		"BT 1 0 0 1 72 686 Tm [(less)-250(weight)] TJ ET\n" +
		"BT /F2 10 Tf 1 0 0 1 72 672 Tm [<0041>-2<0042>] TJ ET"
	page2 := "BT /F1 10 Tf 1 0 0 1 72 700 Tm (second \\(page\\)) Tj ET"
	cmap := "begincmap 2 beginbfchar <0041> <0024> <0042> <00BD> endbfchar endcmap"
	z1, z2, zc := flate(page1), flate(page2), flate(cmap)
	var b bytes.Buffer
	b.WriteString("%PDF-1.5\n")
	obj := func(n int, s string) { fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", n, s) }
	stream := func(n int, data []byte) {
		fmt.Fprintf(&b, "%d 0 obj\n<</Filter/FlateDecode/Length %d>>\nstream\n", n, len(data))
		b.Write(data)
		b.WriteString("\nendstream\nendobj\n")
	}
	obj(1, "<</Type/Catalog/Pages 2 0 R>>")
	obj(2, "<</Type/Pages/Count 2/Kids[ 3 0 R 4 0 R] >>")
	res := "/Resources<</Font<</F1 7 0 R/F2 8 0 R>>>>"
	obj(3, "<</Type/Page/Parent 2 0 R"+res+"/Contents 5 0 R>>")
	obj(4, "<</Type/Page/Parent 2 0 R"+res+"/Contents 6 0 R>>")
	stream(5, z1)
	stream(6, z2)
	widths := strings.TrimSpace(strings.Repeat("500 ", 95))
	obj(7, "<</Type/Font/Subtype/TrueType/Encoding/WinAnsiEncoding/FirstChar 32/LastChar 126/Widths["+widths+"]>>")
	obj(8, "<</Type/Font/Subtype/Type0/Encoding/Identity-H/ToUnicode 9 0 R>>")
	stream(9, zc)
	got, err := pdftext.Text(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	want := "Docket 22\nless weight\n$½\n\f\nsecond (page)"
	if got != want {
		t.Errorf("pdftext.Text = %q, want %q", got, want)
	}
}

func TestAUC(t *testing.T) {
	// Wins at 3 and 2 (tied with a loss), losses at 1 and 2: pairs (3,1)
	// (3,2) (2,1) win, (2,2) ties = (3 + 0.5) / 4.
	got := auc([]float64{3, 2, 1, 2}, []bool{true, true, false, false})
	if math.Abs(got-0.875) > 1e-12 {
		t.Errorf("auc = %v, want 0.875", got)
	}
}
