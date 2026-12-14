package core

import (
	"os"
	"testing"
	"testing/fstest"
)

// TestTreeIsDisk fails when the embedded sources aren't the files on disk
// that InTree accepts: a file the embed pattern missed could change the core
// without changing Tree.
func TestTreeIsDisk(t *testing.T) {
	want, err := treeHash(os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}
	if got := Version().Tree; got != want {
		t.Errorf("embedded tree %s, disk %s", got, want)
	}
}

// TestTreeHash pins the hash's format, which a checkout reproduces with
// shasum (docs/dev/core-package.md). Tests, testdata and dot or underscore
// files don't count. The value is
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
		"internal/socrata/_scratch.go": {Data: []byte("x")},
	}
	const want = "sha256:a57bad979e3e2da9e54c5195dc30f26865bb5f183f73b1c6aa17cef375221a08"
	if got, err := treeHash(fsys); err != nil || got != want {
		t.Errorf("treeHash = %s, %v; want %s", got, err, want)
	}
}
