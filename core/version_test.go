package core

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// TestTreeIsDisk fails when the embedded sources aren't the files on disk
// that InTree accepts (a file the embed patterns missed could change the core
// without changing Tree), or when core/ holds a kind of file Tree doesn't
// cover, such as data a package embeds.
func TestTreeIsDisk(t *testing.T) {
	err := fs.WalkDir(os.DirFS("."), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || InTree(name) || strings.HasSuffix(name, "_test.go") ||
			strings.Contains("/"+name, "/testdata/") || strings.Contains("/"+name, "/.") || strings.Contains("/"+name, "/_") {
			return err
		}
		t.Errorf("core/%s: Tree covers only Go and SQL sources; remove the file, or add its kind to InTree and the embed patterns", name)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want, err := treeHash(os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}
	if got := Version().Tree; got != want {
		t.Errorf("embedded tree %s, disk %s", got, want)
	}
}

// TestTreeHash pins the hash's format, which a checkout reproduces with
// shasum (docs/dev/core-package.md). Only Go and SQL sources count: not
// tests, testdata, other files, or dot or underscore files. The value is
//
//	shasum -a 256 core/comps/comps.go core/ingest/build.sql | shasum -a 256
//
// over the two files below.
func TestTreeHash(t *testing.T) {
	fsys := fstest.MapFS{
		"comps/comps.go":               {Data: []byte("package comps\n")},
		"ingest/build.sql":             {Data: []byte("SELECT 1;\n")},
		"comps/comps_test.go":          {Data: []byte("package comps\n")},
		"comps/testdata/x":             {Data: []byte("x")},
		"comps/.DS_Store":              {Data: []byte("x")},
		"packet/report.pdf":            {Data: []byte("x")},
		"internal/socrata/_scratch.go": {Data: []byte("x")},
	}
	const want = "sha256:a57bad979e3e2da9e54c5195dc30f26865bb5f183f73b1c6aa17cef375221a08"
	if got, err := treeHash(fsys); err != nil || got != want {
		t.Errorf("treeHash = %s, %v; want %s", got, err, want)
	}
}
