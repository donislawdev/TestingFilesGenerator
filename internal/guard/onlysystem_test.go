package guard

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/legal"
)

// A library of Windows is never taken from the folder the program stands in.
//
// Measured on 2026-12-28 with tools/probes/planted-dlls.py: the window with
// fifteen libraries of the system copied beside it loaded three of them from
// there, uxtheme.dll before its first line of ours had run. With
// internal/gui/onlysystem it loaded none.
//
// The rule holds from the moment that package starts, so what is asked here is
// that nothing which loads a library starts earlier. Go starts packages in the
// order of their import paths, each after the ones it needs.

const onlySystem = "internal/gui/onlysystem"

var loadsLibrary = regexp.MustCompile(`\b(NewLazyDLL|LoadDLL|MustLoadDLL|LoadLibrary|LoadLibraryEx)\(`)

func TestNothingLoadsALibraryBeforeTheRuleAboutThemIsSet(t *testing.T) {
	rule := legal.OurModule() + "/" + onlySystem
	loads, folders, set := map[string]bool{}, map[string]string{}, false
	for _, p := range listedPackages(t, listingAsk{target: "../../cmd/tfg-gui", goos: "windows"}) {
		set = set || p.path == rule
		if folders[p.module] == "" {
			folders[p.module] = moduleFolder(t, p.module)
		}
		if p.path != rule && loadsALibrary(t, folders[p.module], strings.TrimPrefix(p.path, p.module)) {
			loads[p.path] = true
		}
	}
	if !set {
		t.Fatalf("the window does not link %s, so Windows looks beside the program first", onlySystem)
	}
	if len(loads) < 3 {
		t.Fatalf("only %d package(s) were found loading a library, so this would pass on seeing nothing", len(loads))
	}
	if len(startsBefore(loads, "zz/onlysystem")) == 0 {
		t.Fatal("canary: a rule that is set after everything else was not objected to")
	}
	for _, early := range startsBefore(loads, rule) {
		t.Errorf("%s loads a library of Windows and starts before %s, so the rule comes too late for it", early, onlySystem)
	}

	// What a package needs starts before it, and all of that would be ahead of
	// the rule too.
	files, err := filepath.Glob(filepath.Join(repoRoot(t), filepath.FromSlash(onlySystem), "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no file of %s was found: %v", onlySystem, err)
	}
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		for _, one := range file.Imports {
			if one.Path.Value != `"syscall"` {
				t.Errorf("%s imports %s. It may need nothing but syscall, or it starts later", filepath.Base(path), one.Path.Value)
			}
		}
	}
}

// startsBefore is every package of the set whose path stands before the rule's.
// Two of ours stand there too. They ask for libraries that Windows itself never
// looks for beside a program, which hardening_test.go holds them to.
func startsBefore(loads map[string]bool, rule string) []string {
	var early []string
	for path := range loads {
		if path < rule && !strings.HasPrefix(path, legal.OurModule()+"/") {
			early = append(early, path)
		}
	}
	return early
}

// loadsALibrary reads the sources of one package of a module.
func loadsALibrary(t *testing.T, module, path string) bool {
	t.Helper()
	dir := filepath.Join(module, filepath.FromSlash(path))
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("reading %s: %v", e.Name(), err)
		}
		if loadsLibrary.Match(raw) {
			return true
		}
	}
	return false
}
