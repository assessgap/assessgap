package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/assessgap/assessgap/"

// allowedImports is the dependency rule from docs/architecture.md: the only
// packages of this module each package's production code (not its tests) may
// import. Leaves (bor, comps, search, socrata) import none, presentation never
// reaches the database build, and nothing but cli imports web. A new edge or a
// new package is a design decision: update docs/architecture.md with it.
var allowedImports = map[string][]string{
	"cmd/assessgap": {"internal/cli"},

	// Leaves: rules, facts and formatting, with no internal imports but format
	// and the state layer.
	"internal/illinois": nil, // the state layer: Illinois facts for every county
	"internal/bor":      {"internal/illinois"},
	"internal/assessor": nil,
	"internal/comps":    nil,
	"internal/format":   nil,
	"internal/i18n":     nil, // the website's languages: catalog, plurals, number and date formats, URL prefix
	"internal/address":  nil, // the unit in a street address: the property's, or a condo's from its mailing address
	"internal/search":   {"internal/address", "internal/format"},
	"internal/socrata":  nil,
	"internal/arcgis":   nil, // a public ArcGIS REST layer, page by page
	"internal/pdftext":  nil, // where each character sits on a PDF's pages (Lake's docket books)
	"internal/signup":   nil, // the signup table's reads and writes; no PIN, no address in logs

	// County profiles: each county's data shape and procedure, above the
	// engine (docs/design/multi-county.md).
	"internal/county": {"internal/comps", "internal/illinois"},

	// Building the database (the write side).
	"internal/store":   {"internal/signup", "internal/socrata"},                    // signup: the migration checks old addresses
	"internal/ingest":  {"internal/address", "internal/socrata", "internal/store"}, // address: a condo's unit (Units)
	"internal/refresh": {"internal/ingest"},
	// Lake County's adapter (docs/design/multi-county.md); ingest for SplitSQL.
	"internal/lakeingest": {"internal/arcgis", "internal/ingest", "internal/pdftext", "internal/store"},
	"internal/live":       {"internal/comps", "internal/ingest", "internal/socrata", "internal/store"},

	// Presentation (the read side).
	"internal/packet":    {"internal/bor", "internal/comps", "internal/format"},
	"internal/mail":      {"internal/bor", "internal/county", "internal/format", "internal/i18n", "internal/signup"}, // the emails and their sender; Lake's dates from its profile; i18n: links in the signup's language
	"internal/web/views": {"internal/assessor", "internal/bor", "internal/county", "internal/i18n"},                  // county: its pages' URLs (Profile.Path)
	"internal/web": {"internal/address", "internal/assessor", "internal/bor", "internal/comps", "internal/county", "internal/format", "internal/i18n", "internal/illinois",
		"internal/packet", "internal/search", "internal/mail", "internal/signup", "internal/web/views"},

	// The command wires everything together.
	"internal/cli": {"internal/bor", "internal/comps", "internal/county", "internal/format", "internal/i18n", "internal/ingest", "internal/lakeingest", "internal/live",
		"internal/mail", "internal/packet", "internal/refresh", "internal/search", "internal/signup", "internal/store", "internal/web"},

	// Test support, imported only from _test.go files. internal/e2e holds only
	// tests (it runs the command as a subprocess) and a doc.go.
	"internal/fixture": {"internal/ingest", "internal/lakeingest", "internal/store"},
	"internal/golden":  nil,
	"internal/e2e":     nil,

	// Developer tools.
	"tools/fixture":     {"internal/address", "internal/ingest", "internal/store"}, // address: a mailing address is kept only as its unit
	"tools/lakefixture": {"internal/store"},
	"tools/methodfigs":  nil,
	"tools/ogimage":     nil,
	"tools/prcheck":     nil,
	"tools/prloc":       nil,
	"tools/ptab":        {"internal/comps", "internal/pdftext", "internal/store"}, // pdftext: the decisions' text
	"tools/tune":        {"internal/comps", "internal/ingest", "internal/store"},  // ingest: build.sql's res_char, rerun on 2025 records
}

// TestImports fails when a package imports one of this module's packages that
// the rule above doesn't allow, or when a package isn't in the rule at all.
// (An entry for a package that doesn't exist yet is allowed, so a branch that
// adds a package can be listed before it merges.)
func TestImports(t *testing.T) {
	for pkg, imports := range moduleImports(t, filepath.Join("..", "..")) {
		allowed, known := allowedImports[pkg]
		if !known {
			t.Errorf("%s is a new package: add it and its allowed imports to allowedImports and docs/architecture.md", pkg)
			continue
		}
		for _, imp := range imports {
			if !slices.Contains(allowed, imp) {
				t.Errorf("%s imports %s, which the dependency rule doesn't allow (docs/architecture.md)", pkg, imp)
			}
		}
	}
}

// moduleImports maps each package directory under root (as a slash path) to
// the module packages its non-test files import, sorted. Git-ignored scratch
// directories (data*, bin) are skipped.
func moduleImports(t *testing.T, root string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path == root {
				return nil
			}
			// Go ignores these at any depth. The scratch directories are
			// git-ignored only at the root (/data*, /bin, /dist), so a
			// package named internal/dataset is still checked.
			atRoot := filepath.Dir(path) == root
			if strings.HasPrefix(name, ".") || name == "testdata" || name == "node_modules" ||
				atRoot && (strings.HasPrefix(name, "data") || name == "bin" || name == "dist") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(rel)
		if _, ok := out[pkg]; !ok {
			out[pkg] = nil
		}
		for _, spec := range f.Imports {
			p, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if imp, ok := strings.CutPrefix(p, module); ok && !slices.Contains(out[pkg], imp) {
				out[pkg] = append(out[pkg], imp)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, imps := range out {
		sort.Strings(imps)
	}
	return out
}
