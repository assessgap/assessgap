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
// import. It has two halves. The core (core/...) is what another app can
// import: it never imports the site, and TestCoreDependencies holds it to the
// standard library and two modules (docs/dev/core-package.md). The site
// (internal/..., cmd, tools) is built on top of it. Within each, leaves import
// little, presentation never reaches the database build, and nothing but cli
// imports web. A new edge or a new package is a design decision: update
// docs/architecture.md with it.
var allowedImports = map[string][]string{
	// The core. Leaves: rules, facts and formatting, with no imports but
	// format, address and the state layer.
	"core":          nil, // the core's own version (core.Version), from its embedded sources
	"core/illinois": nil, // the state layer: Illinois facts for every county
	"core/bor":      {"core/illinois"},
	"core/assessor": nil,
	"core/comps":    nil,
	"core/format":   nil,
	"core/address":  nil, // the unit in a street address: the property's, or a condo's from its mailing address
	"core/search":   {"core/address", "core/format"},
	"core/pdftext":  nil, // where each character sits on a PDF's pages (Lake's docket books)
	// The HTTP clients the adapters use; under core/internal, so nothing
	// outside the core can import them.
	"core/internal/socrata": nil,
	"core/internal/arcgis":  nil, // a public ArcGIS REST layer, page by page

	// County profiles: each county's data shape and procedure, above the
	// engine (docs/design/multi-county.md).
	"core/county": {"core/comps", "core/illinois"},

	// Building the database (the write side).
	"core/store":   {"core", "core/internal/socrata"},                       // core: the build record names the core that built it
	"core/ingest":  {"core/address", "core/internal/socrata", "core/store"}, // address: a condo's unit (Units)
	"core/refresh": {"core/ingest"},
	// Lake County's adapter (docs/design/multi-county.md); ingest for SplitSQL.
	"core/lakeingest": {"core/internal/arcgis", "core/ingest", "core/pdftext", "core/store"},
	"core/live":       {"core/comps", "core/ingest", "core/internal/socrata", "core/store"},

	// The evidence report.
	"core/packet": {"core/bor", "core/comps", "core/format"},

	// Test support, imported only from _test.go files (this repository's and
	// other apps'): the frozen fixture databases.
	"core/fixture": {"core", "core/ingest", "core/lakeingest", "core/store"},

	// The site.
	"cmd/assessgap":   {"internal/cli"},
	"internal/i18n":   nil,                 // the website's languages: catalog, plurals, number and date formats, URL prefix
	"internal/signup": nil,                 // the signup table's reads and writes; no PIN, no address in logs
	"internal/appdb":  {"internal/signup"}, // app.db and its migration; signup: the migration checks old addresses

	// Presentation (the read side).
	"internal/mail":      {"core/bor", "core/county", "core/format", "internal/i18n", "internal/signup"}, // the emails and their sender; Lake's dates from its profile; i18n: links in the signup's language
	"internal/web/views": {"core/assessor", "core/bor", "core/county", "internal/i18n"},                  // county: its pages' URLs (Profile.Path)
	"internal/web": {"core", "core/address", "core/assessor", "core/bor", "core/comps", "core/county", "core/format", "core/illinois", "core/packet", "core/search", "core/store",
		"internal/i18n", "internal/mail", "internal/signup", "internal/web/views"},

	// The command wires everything together.
	"internal/cli": {"core", "core/bor", "core/comps", "core/county", "core/format", "core/ingest", "core/lakeingest", "core/live", "core/packet", "core/refresh",
		"core/search", "core/store", "internal/appdb", "internal/i18n", "internal/mail", "internal/signup", "internal/web"},

	// Test support for the site. internal/e2e holds only tests (it runs the
	// command as a subprocess) and a doc.go.
	"internal/golden": nil,
	"internal/e2e":    nil,

	// A second app on the core alone, in its own module (scripts/check.sh
	// builds and tests it): core packages only.
	"examples/consumer": {"core/comps", "core/county", "core/format", "core/packet", "core/store"},

	// Developer tools.
	"tools/fixture":     {"core/address", "core/ingest", "core/store"}, // address: a mailing address is kept only as its unit
	"tools/lakefixture": {"core/store"},
	"tools/methodfigs":  nil,
	"tools/ogimage":     nil,
	"tools/prcheck":     nil,
	"tools/prloc":       nil,
	"tools/ptab":        {"core/comps", "core/pdftext", "core/store"}, // pdftext: the decisions' text
	"tools/tune":        {"core/comps", "core/ingest", "core/store"},  // ingest: build.sql's res_char, rerun on 2025 records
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

// isCore reports whether a package path relative to the module is the core:
// core itself (its version) or a package under core/.
func isCore(pkg string) bool { return pkg == "core" || strings.HasPrefix(pkg, "core/") }

// TestCoreDependencies fails when a core package imports a package of this
// module outside core/ (the site), or a module other than coreModules.
func TestCoreDependencies(t *testing.T) {
	for pkg, imports := range packageImports(t, filepath.Join("..", "..")) {
		if !isCore(pkg) {
			continue
		}
		for _, p := range imports {
			if imp, ok := strings.CutPrefix(p, module); ok {
				if !isCore(imp) {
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
