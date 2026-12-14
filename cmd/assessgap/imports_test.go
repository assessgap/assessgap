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
	"core/illinois":    nil, // the state layer: Illinois facts for every county
	"core/bor":         {"core/illinois"},
	"core/assessor":    nil,
	"internal/comps":   nil,
	"core/format":      nil,
	"internal/i18n":    nil, // the website's languages: catalog, plurals, number and date formats, URL prefix
	"core/address":     nil, // the unit in a street address: the property's, or a condo's from its mailing address
	"internal/search":  {"core/address", "core/format"},
	"internal/socrata": nil,
	"internal/arcgis":  nil, // a public ArcGIS REST layer, page by page
	"core/pdftext":     nil, // where each character sits on a PDF's pages (Lake's docket books)
	"internal/signup":  nil, // the signup table's reads and writes; no PIN, no address in logs

	// County profiles: each county's data shape and procedure, above the
	// engine (docs/design/multi-county.md).
	"internal/county": {"internal/comps", "core/illinois"},

	// Building the database (the write side).
	"internal/store":   {"internal/signup", "internal/socrata"},                // signup: the migration checks old addresses
	"internal/ingest":  {"core/address", "internal/socrata", "internal/store"}, // address: a condo's unit (Units)
	"internal/refresh": {"internal/ingest"},
	// Lake County's adapter (docs/design/multi-county.md); ingest for SplitSQL.
	"internal/lakeingest": {"internal/arcgis", "internal/ingest", "core/pdftext", "internal/store"},
	"internal/live":       {"internal/comps", "internal/ingest", "internal/socrata", "internal/store"},

	// Presentation (the read side).
	"internal/packet":    {"core/bor", "internal/comps", "core/format"},
	"internal/mail":      {"core/bor", "internal/county", "core/format", "internal/i18n", "internal/signup"}, // the emails and their sender; Lake's dates from its profile; i18n: links in the signup's language
	"internal/web/views": {"core/assessor", "core/bor", "internal/county", "internal/i18n"},                  // county: its pages' URLs (Profile.Path)
	"internal/web": {"core/address", "core/assessor", "core/bor", "internal/comps", "internal/county", "core/format", "internal/i18n", "core/illinois",
		"internal/packet", "internal/search", "internal/mail", "internal/signup", "internal/web/views"},

	// The command wires everything together.
	"internal/cli": {"core/bor", "internal/comps", "internal/county", "core/format", "internal/i18n", "internal/ingest", "internal/lakeingest", "internal/live",
		"internal/mail", "internal/packet", "internal/refresh", "internal/search", "internal/signup", "internal/store", "internal/web"},

	// Test support, imported only from _test.go files. internal/e2e holds only
	// tests (it runs the command as a subprocess) and a doc.go.
	"internal/fixture": {"internal/ingest", "internal/lakeingest", "internal/store"},
	"internal/golden":  nil,
	"internal/e2e":     nil,

	// Developer tools.
	"tools/fixture":     {"core/address", "internal/ingest", "internal/store"}, // address: a mailing address is kept only as its unit
	"tools/lakefixture": {"internal/store"},
	"tools/methodfigs":  nil,
	"tools/ogimage":     nil,
	"tools/prcheck":     nil,
	"tools/prloc":       nil,
	"tools/ptab":        {"internal/comps", "core/pdftext", "internal/store"},    // pdftext: the decisions' text
	"tools/tune":        {"internal/comps", "internal/ingest", "internal/store"}, // ingest: build.sql's res_char, rerun on 2025 records
}

// TestImports fails when a package imports one of this module's packages that
// the rule above doesn't allow, or when a package isn't in the rule at all.
// (An entry for a package that doesn't exist yet is allowed, so a branch that
// adds a package can be listed before it merges.)
func TestImports(t *testing.T) {
	for pkg, imports := range packageImports(t, filepath.Join("..", "..")) {
		allowed, known := allowedImports[pkg]
		if !known {
			t.Errorf("%s is a new package: add it and its allowed imports to allowedImports and docs/architecture.md", pkg)
			continue
		}
		for _, p := range imports {
			imp, ok := strings.CutPrefix(p, module)
			if ok && !slices.Contains(allowed, imp) {
				t.Errorf("%s imports %s, which the dependency rule doesn't allow (docs/architecture.md)", pkg, imp)
			}
		}
	}
}

// coreModules are the only modules besides the standard library that core
// packages may import, so that a program built on the core alone needs no
// more (docs/dev/core-package.md).
var coreModules = []string{"github.com/dustin/go-humanize", "modernc.org/sqlite"}

// TestCoreDependencies fails when a core package imports a package of this
// module outside core/ (the site), or a module other than coreModules.
func TestCoreDependencies(t *testing.T) {
	for pkg, imports := range packageImports(t, filepath.Join("..", "..")) {
		if !strings.HasPrefix(pkg, "core/") {
			continue
		}
		for _, p := range imports {
			if imp, ok := strings.CutPrefix(p, module); ok {
				if !strings.HasPrefix(imp, "core/") {
					t.Errorf("%s imports %s: the core never imports the site", pkg, imp)
				}
				continue
			}
			first, _, _ := strings.Cut(p, "/")
			if !strings.Contains(first, ".") {
				continue // the standard library
			}
			if !slices.ContainsFunc(coreModules, func(m string) bool { return p == m || strings.HasPrefix(p, m+"/") }) {
				t.Errorf("%s imports %s: a core package may use only the standard library and %v", pkg, p, coreModules)
			}
		}
	}
}

// packageImports maps each package directory under root (as a slash path) to
// the import paths its non-test files use, sorted. Git-ignored scratch
// directories (data*, bin) are skipped.
func packageImports(t *testing.T, root string) map[string][]string {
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
			if !slices.Contains(out[pkg], p) {
				out[pkg] = append(out[pkg], p)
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
