package packet

import (
	"bytes"
	"compress/zlib"
	"context"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/assessgap/assessgap/internal/comps"
	"github.com/assessgap/assessgap/internal/fixture"
)

// TestTaggedPDF reads a rendered evidence report back as a screen reader's
// PDF library would (#184): the catalog declares the language, a displayed
// title and a structure tree; every text run on every page is marked content
// of a structure element, or an artifact (the footer); every line and box is
// an artifact; the parent tree maps each marked-content ID back to its
// element; and reading the tree in order visits every run once, in the order
// it's drawn, with the footer drawn after the page's body and the
// not-affiliated line, printed only in the footer, read once, last. Grid
// headers broken over two lines or abbreviated, and shortened addresses,
// read in full (/ActualText); list items have labels.
func TestTaggedPDF(t *testing.T) {
	r, err := comps.New(fixture.Open(t)).Report(context.Background(), "13331030130000", 0)
	if err != nil {
		t.Fatal(err)
	}
	var cook bytes.Buffer
	if err := Render(&cook, r, when); err != nil {
		t.Fatal(err)
	}
	var county bytes.Buffer
	c := County{Name: "Lake County", PIN: func(s string) string { return s }, Steps: []string{"One.", "Two."}}
	if err := RenderCounty(&county, threeComps(), when, c); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, title string
		pdf         []byte
		steps       int    // items in page 3's list
		cut         string // an address the grid shortens, "" for none
	}{
		{"cook", "Evidence report, PIN 13-33-103-013-0000, tax year 2026", cook.Bytes(), 11, "2329 N Lockwood Ave"},
		{"county", "Evidence report, PIN 13331030130000, Lake County, 2026", county.Bytes(), 2, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			objs := readObjects(t, tt.pdf)
			cat := objs[1].dict
			for _, want := range []string{"/Lang (en-US)", "/ViewerPreferences << /DisplayDocTitle true >>", "/MarkInfo << /Marked true >>"} {
				if !strings.Contains(cat, want) {
					t.Errorf("catalog lacks %s: %s", want, cat)
				}
			}
			if xmp := objs[ref(t, cat, "Metadata")].stream; !bytes.Contains(xmp, []byte(`<rdf:li xml:lang="x-default">`+tt.title+`</rdf:li>`)) {
				t.Errorf("XMP metadata lacks the title %q:\n%s", tt.title, xmp)
			}

			// Each page's marked content, in stream order.
			pageObjs := refs(regexp.MustCompile(`/Kids \[([^\]]*)\]`).FindStringSubmatch(objs[2].dict)[1])
			marked := make([][]string, len(pageObjs)) // role of each MCID, by page
			for i, po := range pageObjs {
				pd := objs[po].dict
				if !strings.Contains(pd, fmt.Sprintf("/StructParents %d ", i)) {
					t.Errorf("page %d: no /StructParents %d: %s", i+1, i, pd)
				}
				var after []string
				marked[i], after = markedContent(t, i+1, string(objs[ref(t, pd, "Contents")].stream))
				// After the footer artifact: nothing, but on the last page the
				// not-affiliated line, as a paragraph.
				var want []string
				if i == len(pageObjs)-1 {
					want = []string{"P"}
				}
				if !slices.Equal(after, want) {
					t.Errorf("page %d: marked content after the footer %v, want %v", i+1, after, want)
				}
			}
			for _, want := range []string{"Fireplaces", "Building assessed value per square foot", "Neighborhood"} {
				if !anyObject(objs, "/S /TH ", "/ActualText ("+want+")") {
					t.Errorf("no TH reads %q", want)
				}
			}
			if tt.cut != "" && !anyObject(objs, "/S /TD ", "/ActualText ("+tt.cut+")") {
				t.Errorf("the shortened address %q has no TD reading it in full", tt.cut)
			}

			// The parent tree maps each page's MCIDs to their elements.
			root := objs[ref(t, cat, "StructTreeRoot")].dict
			nums := regexp.MustCompile(`(\d+) \[([^\]]*)\]`).FindAllStringSubmatch(objs[ref(t, root, "ParentTree")].dict, -1)
			if len(nums) != len(pageObjs) {
				t.Fatalf("parent tree has %d pages, want %d", len(nums), len(pageObjs))
			}
			for i, n := range nums {
				parents := refs(n[2])
				if len(parents) != len(marked[i]) {
					t.Errorf("page %d: parent tree has %d elements for %d marked runs", i+1, len(parents), len(marked[i]))
					continue
				}
				for id, e := range parents {
					ed := objs[e].dict
					if role := field(ed, "S"); role != marked[i][id] {
						t.Errorf("page %d MCID %d: marked /%s, element is /%s", i+1, id, marked[i][id], role)
					}
					if pg := ref(t, ed, "Pg"); pg != pageObjs[i] {
						t.Errorf("page %d MCID %d: element's /Pg is %d, want %d", i+1, id, pg, pageObjs[i])
					}
				}
			}

			// Walk the tree in order: every run once, in stream order.
			roles := map[string]int{}
			var order []run
			var trs [][]string // the roles of each table row's cells
			var walk func(obj, depth int)
			walk = func(obj, depth int) {
				d := objs[obj].dict
				role := field(d, "S")
				roles[role]++
				pg := -1
				if strings.Contains(d, "/Pg ") {
					pg = ref(t, d, "Pg")
				}
				k := regexp.MustCompile(`/K \[([^\]]*)\]`).FindStringSubmatch(d)
				if k == nil {
					t.Fatalf("element %d has no /K array: %s", obj, d)
				}
				var cells []string
				f := strings.Fields(k[1])
				for j := 0; j < len(f); j++ {
					n, _ := strconv.Atoi(f[j])
					if j+2 < len(f) && f[j+1] == "0" && f[j+2] == "R" {
						j += 2
						cells = append(cells, field(objs[n].dict, "S"))
						walk(n, depth+1)
						continue
					}
					page := -1
					for i, po := range pageObjs {
						if po == pg {
							page = i
						}
					}
					if page < 0 || n != len(order)-countBefore(order, page) {
						t.Errorf("element %d (/%s) has MCID %d on page object %d out of order", obj, role, n, pg)
					}
					order = append(order, run{role, page})
				}
				if role == "TR" {
					trs = append(trs, cells)
				}
				if role == "LI" && !slices.Equal(cells, []string{"Lbl", "LBody"}) {
					t.Errorf("list item %d has kids %v, want Lbl and LBody", obj, cells)
				}
			}
			walk(ref(t, root, "K"), 0)
			total := 0
			for _, m := range marked {
				total += len(m)
			}
			if len(order) != total {
				t.Errorf("the structure tree reaches %d runs, want all %d", len(order), total)
			}
			if marked[0][0] != "H1" || marked[1][0] != "H1" || marked[2][0] != "H1" {
				t.Errorf("each page should open with its H1: %v %v %v", marked[0][0], marked[1][0], marked[2][0])
			}
			if roles["H1"] != 3 || roles["H2"] < 3 || roles["Document"] != 1 || roles["THead"] != 1 {
				t.Errorf("structure: %v; want one H1 per page, 3 or more H2, one Document and one THead", roles)
			}
			// The grid's rows have a cell for each column, or one spanning
			// them (a group's label); the header row has every column's TH.
			header := 0
			for _, tr := range trs {
				if len(tr) == len(columns) && tr[1] == "TH" {
					header++
				} else if len(tr) != len(columns) && len(tr) != 1 && len(tr) != 2 { // page 1's key/value rows have 2
					t.Errorf("table row with %d cells: %v", len(tr), tr)
				}
			}
			if header != 1 {
				t.Errorf("%d grid header rows of %d TH, want 1", header, len(columns))
			}
			if got := lastList(objs, ref(t, root, "K")); got != tt.steps {
				t.Errorf("page 3's list has %d items, want %d", got, tt.steps)
			}
		})
	}
}

// run is a marked text run the structure tree reaches.
type run struct {
	role string
	page int
}

// anyObject reports whether one object's dictionary has every one of parts.
func anyObject(objs map[int]pdfObject, parts ...string) bool {
	for _, o := range objs {
		all := true
		for _, s := range parts {
			all = all && strings.Contains(o.dict, s)
		}
		if all {
			return true
		}
	}
	return false
}

// countBefore counts the runs on pages other than page (all before it, when
// the tree is in order).
func countBefore(rs []run, page int) int {
	n := 0
	for _, r := range rs {
		if r.page != page {
			n++
		}
	}
	return n
}

var (
	mcidRun  = regexp.MustCompile(`^/(\w+) <</MCID (\d+)>> BDC BT .* Tj ET EMC$`)
	refField = regexp.MustCompile(`/(\w+) (\d+) 0 R`)
)

// markedContent checks a page's content stream and returns the tag of each
// marked-content ID in order, and the tags of those drawn after the footer
// (a pagination artifact): every run of text is marked content or inside an
// artifact, every path is inside an artifact, and the IDs count up from 0.
func markedContent(t *testing.T, page int, s string) (roles, afterFooter []string) {
	t.Helper()
	depth, footer := 0, -1
	for i, ln := range strings.Split(strings.TrimSpace(s), "\n") {
		switch m := mcidRun.FindStringSubmatch(ln); {
		case m != nil:
			if depth > 0 {
				t.Errorf("page %d line %d: marked content inside an artifact: %s", page, i, ln)
			}
			if id, _ := strconv.Atoi(m[2]); id != len(roles) {
				t.Errorf("page %d line %d: MCID %d, want %d", page, i, id, len(roles))
			}
			roles = append(roles, m[1])
			if footer >= 0 {
				afterFooter = append(afterFooter, m[1])
			}
		case strings.HasPrefix(ln, "/Artifact << /Type /Pagination"):
			footer = i
			depth++
		case strings.HasPrefix(ln, "/Artifact BMC "):
			depth++
		case ln == "EMC":
			depth--
		case depth == 0:
			t.Errorf("page %d line %d: neither marked content nor an artifact: %s", page, i, ln)
		}
	}
	if depth != 0 || footer < 0 {
		t.Errorf("page %d: artifacts unbalanced (%d) or no footer artifact (%d)", page, depth, footer)
	}
	return roles, afterFooter
}

// lastList counts the items of the structure's last list (page 3's steps).
func lastList(objs map[int]pdfObject, obj int) int {
	n := -1
	var walk func(obj int)
	walk = func(obj int) {
		d := objs[obj].dict
		kids := refs(regexp.MustCompile(`/K \[([^\]]*)\]`).FindStringSubmatch(d)[1])
		if field(d, "S") == "L" {
			n = len(kids)
		}
		for _, k := range kids {
			walk(k)
		}
	}
	walk(obj)
	return n
}

type pdfObject struct {
	dict   string
	stream []byte // decoded
}

// readObjects reads every object of a PDF this package wrote, by its xref
// table.
func readObjects(t *testing.T, pdf []byte) map[int]pdfObject {
	t.Helper()
	m := regexp.MustCompile(`\nxref\n0 (\d+)\n`).FindSubmatchIndex(pdf)
	if m == nil {
		t.Fatal("no xref table")
	}
	n, _ := strconv.Atoi(string(pdf[m[2]:m[3]]))
	objs := map[int]pdfObject{}
	for i := 1; i < n; i++ {
		entry := pdf[m[1]+20*i : m[1]+20*i+10]
		off, err := strconv.Atoi(string(entry))
		if err != nil {
			t.Fatalf("xref entry %d: %v", i, err)
		}
		head := fmt.Sprintf("%d 0 obj\n", i)
		if !bytes.HasPrefix(pdf[off:], []byte(head)) {
			t.Fatalf("object %d isn't at its xref offset %d", i, off)
		}
		body := pdf[off+len(head):]
		end := bytes.Index(body, []byte("\nendobj\n"))
		if end < 0 {
			t.Fatalf("object %d has no endobj", i)
		}
		var o pdfObject
		if s := bytes.Index(body, []byte("\nstream\n")); s >= 0 && s < end {
			o.dict = string(body[:s])
			length, _ := strconv.Atoi(field(o.dict, "Length"))
			o.stream = body[s+8 : s+8+length]
			if strings.Contains(o.dict, "/FlateDecode") {
				zr, err := zlib.NewReader(bytes.NewReader(o.stream))
				if err != nil {
					t.Fatal(err)
				}
				if o.stream, err = io.ReadAll(zr); err != nil {
					t.Fatal(err)
				}
			}
		} else {
			o.dict = string(body[:end])
		}
		objs[i] = o
	}
	return objs
}

// field is the value of /key in dict: a name without its slash, or a number.
func field(dict, key string) string {
	m := regexp.MustCompile(`/` + key + ` /?(\w+)`).FindStringSubmatch(dict)
	if m == nil {
		return ""
	}
	return m[1]
}

// ref is the object number /key refers to in dict.
func ref(t *testing.T, dict, key string) int {
	t.Helper()
	for _, m := range refField.FindAllStringSubmatch(dict, -1) {
		if m[1] == key {
			n, _ := strconv.Atoi(m[2])
			return n
		}
	}
	t.Fatalf("no /%s reference in %s", key, dict)
	return 0
}

// refs lists the object numbers of "n 0 R" references in s.
func refs(s string) []int {
	var out []int
	for _, m := range regexp.MustCompile(`(\d+) 0 R`).FindAllStringSubmatch(s, -1) {
		n, _ := strconv.Atoi(m[1])
		out = append(out, n)
	}
	return out
}
