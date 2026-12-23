package guard

import (
	"errors"
	"fmt"
	"go/build"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// modulePath must match go.mod. A mismatch makes every import look external
// and would silently switch all four guards off.
const modulePath = "github.com/donislawdev/TestingFilesGenerator"

// pkg is one package of this module, described by its module relative path.
type pkg struct {
	rel     string   // for example "internal/engine"
	dir     string   // absolute directory
	imports []string // module relative imports, non test files only
	all     []string // module relative imports, tests included
	files   []string // absolute paths of non test .go files
	// tests holds the _test.go files, kept SEPARATE rather than folded
	// into files above. Every guard reading files expects production code
	// only, and widening that field would change what all of them measure
	// in one edit nobody would see. Added 2026-08-27 for the ceiling on
	// test files, which is half the tree and had no ceiling at all.
	tests []string // absolute paths of _test.go files
}

// repoRoot walks up from this test file until it finds go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// moduleRoot walks up from the working directory - the package's own, where
// go test starts the binary - until it finds go.mod. TestMain needs it before
// there is a test to fail, so it reports rather than fails.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("working directory: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found above the test directory")
		}
		dir = parent
	}
}

// nestedModules are the directories packages() skipped as modules of their
// own on its last walk, module relative and slash separated. Recorded so a
// guard can ask that the set is exactly the one expected: a go.mod dropped
// into a first party directory would otherwise take that directory out of
// every guard reading packages(), silently.
var nestedModules []string

// ownTree reads a folder without asking whether it lies in GOROOT or GOPATH.
// go/build asks that by resolving every link on the way to each of them, again
// for each folder, and no answer of it is used here. On Windows that was 3.4 of
// the 5 seconds a guard here took (2026-12-23).
var ownTree = func() build.Context {
	c := build.Default
	c.GOROOT, c.GOPATH = "", ""
	return c
}()

// goFolder reads the package in a folder, or answers nil when it holds none
// for this system. A folder without a Go file is not read as a package: six in
// seven are pages of the site.
func goFolder(dir string) *build.Package {
	entries, err := os.ReadDir(dir)
	if err != nil || !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return strings.HasSuffix(e.Name(), ".go") }) {
		return nil
	}
	bp, err := ownTree.ImportDir(dir, 0)
	if err != nil {
		return nil
	}
	return bp
}

// packages lists every package of this module.
//
// It fails when it finds none. A walk that quietly matches nothing is the
// classic way a guard test turns into decoration.
func packages(t *testing.T) []pkg {
	t.Helper()
	root := repoRoot(t)

	var out []pkg
	nestedModules = nil
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		// A folder that is gone by the time the walk opens it held no
		// package of this module. The guard of a path that leads into the
		// tree (packagingrefusal_test.go) makes one in the root for its own
		// run, and the commit gate runs guards side by side, so another
		// guard's walk once listed it and failed to open it (2026-12-16).
		if err != nil && p != root && errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		name := d.Name()
		// tools/ holds internal scripts and measurement probes. It is excluded
		// from the repository and from every rule that governs shipped code -
		// any language, no tests required. Walking into it would judge a probe
		// by the rules of the tool it measures.
		if p != root && (name == ".git" || name == ".github" || name == "docs" ||
			name == "testdata" || name == "tools") {
			return filepath.SkipDir
		}
		// A directory with a go.mod of its own is another module, and the
		// toolchain already draws that line: "./..." never enters it, so
		// nothing here builds, vets or lints it as part of this one. The
		// first such directory arrived on 2026-09-17 - a copy of the OpenGL
		// binding under third_party, 2.3 MB of generated code with C in its
		// comments, which this walk would otherwise have handed to every
		// guard that judges the shape of OUR code. The rule is the
		// toolchain's rather than a name on the list above, so that the next
		// nested module is left alone the day it arrives.
		if p != root {
			if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
				if rel, err := filepath.Rel(root, p); err == nil {
					nestedModules = append(nestedModules, filepath.ToSlash(rel))
				}
				return filepath.SkipDir
			}
		}

		bp := goFolder(p)
		if bp == nil {
			return nil
		}

		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			rel = ""
		}

		var files []string
		for _, f := range bp.GoFiles {
			files = append(files, filepath.Join(p, f))
		}
		var tests []string
		for _, f := range concat(bp.TestGoFiles, bp.XTestGoFiles) {
			tests = append(tests, filepath.Join(p, f))
		}

		out = append(out, pkg{
			rel:     rel,
			dir:     p,
			imports: internalOnly(bp.Imports),
			all:     internalOnly(concat(bp.Imports, bp.TestImports, bp.XTestImports)),
			files:   files,
			tests:   tests,
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walking the repository: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("no packages found - this guard would pass without checking anything")
	}
	return out
}

// rawImports returns every import of a package including standard library
// ones, tests included.
func rawImports(t *testing.T, p pkg) []string {
	t.Helper()
	bp, err := ownTree.ImportDir(p.dir, 0)
	if err != nil {
		t.Fatalf("reading %s: %v", p.rel, err)
	}
	return concat(bp.Imports, bp.TestImports, bp.XTestImports)
}

// internalOnly keeps imports that belong to this module and strips the module
// prefix, so ".../internal/core" becomes "internal/core".
func internalOnly(imports []string) []string {
	var out []string
	for _, imp := range imports {
		if imp == modulePath {
			out = append(out, "")
			continue
		}
		if strings.HasPrefix(imp, modulePath+"/") {
			out = append(out, path.Clean(strings.TrimPrefix(imp, modulePath+"/")))
		}
	}
	return out
}

func concat(groups ...[]string) []string {
	var out []string
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}
