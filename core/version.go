// Package core names the core itself: Version says which core/ tree a
// program was built from, so another app built on the core can record the
// core it used beside the figures it computed (docs/dev/core-package.md).
package core

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
)

// sources are the core's Go and SQL files as compiled into this binary,
// tests included (embed can't leave them out; treeHash does). File patterns,
// not directories: a directory pattern would fail the build on an empty or
// junk-only directory and take in ignored files (a stray PDF or database).
// TestTreeIsDisk fails when a source the patterns miss appears (a deeper
// package). About 0.7 MB of read-only data, read once.
//
//go:embed *.go */*.go */*.sql */*/*.go
var sources embed.FS

// module is this repository's module path.
const module = "github.com/assessgap/assessgap"

// Info identifies the core a binary was built from.
type Info struct {
	// Tree is the identity to compare: "sha256:" and the hex SHA-256 of the
	// core's source files (InTree). Two binaries with the same Tree were
	// built from the same core source, however they were built (go build,
	// go run, go test, a dependency, a replace directive, a source archive
	// without .git); any change to a core source file changes it, and a
	// change outside core/ (the site, docs) doesn't. It doesn't cover the
	// Go toolchain or the dependencies' versions (SQLite's among them).
	Tree string `json:"tree"`
	// Module is this module's version as Go recorded it: a pseudo-version
	// (with "+dirty" for uncommitted changes) when built in a checkout of
	// this repository, "(devel)" when built without VCS information, a tag
	// or pseudo-version when another app requires it, "" when unknown (a
	// replace directive). For people to read; Tree is what to compare.
	Module string `json:"module"`
	// Revision is the commit of this repository the binary was built from,
	// when built inside a git checkout of it with VCS stamping (go build;
	// not go run, go test or -buildvcs=false), and Modified whether that
	// checkout had uncommitted changes. "" when unknown.
	Revision string `json:"revision"`
	Modified bool   `json:"modified"`
}

// Version returns the identity of the core this binary was built from.
func Version() Info { return version() }

var version = sync.OnceValue(func() Info {
	tree, err := treeHash(sources)
	if err != nil {
		// The embedded files are in the binary, so this isn't expected; a
		// value no build can match keeps a comparison from passing.
		tree = "unreadable: " + err.Error()
	}
	v := Info{Tree: tree}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return v
	}
	if bi.Main.Path == module {
		v.Module = bi.Main.Version
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				v.Revision = s.Value
			case "vcs.modified":
				v.Modified = s.Value == "true"
			}
		}
		return v
	}
	for _, d := range bi.Deps {
		if d.Path == module && d.Replace == nil {
			v.Module = d.Version
		}
	}
	return v
})

// InTree reports whether a file under core/ (a slash path relative to
// core/) is part of Tree: the Go and SQL files, except tests, testdata and
// names starting with "." or "_" (which Go ignores).
func InTree(name string) bool {
	if strings.HasSuffix(name, "_test.go") || !strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, ".sql") {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "testdata" || strings.HasPrefix(part, ".") || strings.HasPrefix(part, "_") {
			return false
		}
	}
	return true
}

// treeHash is the SHA-256 of "<hex sha256>  core/<name>\n" for each file of
// fsys InTree accepts, in byte order: sha256sum's output piped through
// sha256sum, so a checkout can reproduce it (docs/dev/core-package.md).
func treeHash(fsys fs.FS) (string, error) {
	var names []string
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && InTree(name) {
			names = append(names, name)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(names)
	h := sha256.New()
	for _, name := range names {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%x  %s\n", sha256.Sum256(b), path.Join("core", name))
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}
