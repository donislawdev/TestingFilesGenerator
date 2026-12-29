package guard

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/legal"
)

// Code of somebody else that was copied into a module we link.
//
// The library the window is drawn with holds a graphics engine, a text shaper
// and decoders, each under a licence of its own, and every question this project
// asked about licences stopped at the module: one path, one licence. These two
// guards walk inside. A licence file standing on the way from a linked package
// up to its module is somebody's terms, and the registry has to name it.

// termsOfNothing are licence files on that way whose work is not in a binary.
var termsOfNothing = map[string]string{
	"github.com/wailsapp/wails/v3/internal/fluidui/LICENSE":                    "the module's own licence once more",
	"github.com/wailsapp/wails/v3/internal/fluidui/assets/Go-Mono-LICENSE.txt": "the font it is about is not in the module",
}

var licenceFile = regexp.MustCompile(`(?i)(licen[cs]e|notice|copying|\bofl\b|-ofl)`)

func TestEveryLicenceInsideALinkedModuleIsNamed(t *testing.T) {
	linked := map[string]map[string]bool{}
	for _, goos := range []string{"windows", "linux", "darwin"} {
		for _, p := range listedPackages(t, listingAsk{target: "../../cmd/tfg-gui", goos: goos}) {
			if p.module == legal.OurModule() {
				continue
			}
			if linked[p.module] == nil {
				linked[p.module] = map[string]bool{}
			}
			linked[p.module][strings.TrimPrefix(strings.TrimPrefix(p.path, p.module), "/")] = true
		}
	}
	found := map[string]bool{}
	for module, folders := range linked {
		root := moduleFolder(t, module)
		for folder := range folders {
			for at := folder; at != "" && at != "."; at = path.Dir(at) {
				for _, name := range licencesIn(t, filepath.Join(root, filepath.FromSlash(at))) {
					found[module+"/"+at+"/"+name] = true
				}
			}
		}
	}
	if len(found) < 10 {
		t.Fatalf("only %d licence file(s) were found inside the linked modules, so this would pass on seeing nothing", len(found))
	}

	parts, assets := legal.Parts(), legal.Assets()
	for i := range parts {
		if len(parts[i].Terms) == 0 || namedTwice(parts, i) {
			continue
		}
		if len(unnamedLicences(found, slices.Delete(slices.Clone(parts), i, i+1), assets)) == 0 {
			t.Fatalf("canary: %s was taken off the registry and nothing objected", parts[i].Name)
		}
	}
	for _, one := range unnamedLicences(found, parts, assets) {
		t.Errorf("%s stands beside code this project ships and internal/legal names it nowhere.\n"+
			"Read it, add a Part or an Asset with it among the Terms, and a row in THIRD-PARTY-NOTICES.md.", one)
	}
	for _, p := range parts {
		for _, dir := range p.Dirs {
			if !holdsLinked(linked[p.Module], dir) {
				t.Errorf("%s is said to be in %s/%s and no binary links a package from there", p.Name, p.Module, dir)
			}
		}
		for _, file := range p.Terms {
			if !found[p.Module+"/"+file] {
				t.Errorf("%s names the licence file %s, which does not stand on the way to anything that is linked", p.Name, file)
			}
		}
		if len(p.Terms) == 0 && p.Note == "" {
			t.Errorf("%s names no licence file and does not say where its licence was read", p.Name)
		}
	}
	t.Logf("%d licence file(s) inside the linked modules, %d part(s) in the registry", len(found), len(parts))
}

// namedTwice says whether another part names every licence file of this one too.
func namedTwice(parts []legal.Part, i int) bool {
	return !slices.ContainsFunc(parts[i].Terms, func(file string) bool {
		for j, other := range parts {
			if j != i && other.Module == parts[i].Module && slices.Contains(other.Terms, file) {
				return false
			}
		}
		return true
	})
}

func unnamedLicences(found map[string]bool, parts []legal.Part, assets []legal.Asset) []string {
	named := map[string]bool{}
	for _, p := range parts {
		for _, file := range p.Terms {
			named[p.Module+"/"+file] = true
		}
	}
	for _, a := range assets {
		for _, file := range a.Terms {
			named[a.Module+"/"+file] = true
		}
	}
	var out []string
	for file := range found {
		if !named[file] && termsOfNothing[file] == "" {
			out = append(out, file)
		}
	}
	slices.Sort(out)
	return out
}

func holdsLinked(folders map[string]bool, dir string) bool {
	for folder := range folders {
		if strings.HasPrefix(folder+"/", dir) {
			return true
		}
	}
	return false
}

func licencesIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && !strings.HasSuffix(e.Name(), ".go") && licenceFile.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out
}

func moduleFolder(t *testing.T, module string) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", module).Output()
	if err != nil {
		t.Fatalf("asking where %s is: %v", module, err)
	}
	return strings.TrimSpace(string(out))
}

// The notices are what travels with a release, so a part that is only in the
// code is one that nobody holding a binary can read about.
func TestEveryCopiedPartIsInTheNoticesWithItsLicence(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "THIRD-PARTY-NOTICES.md"))
	if err != nil {
		t.Fatalf("reading THIRD-PARTY-NOTICES.md: %v", err)
	}
	if rowOf(string(body), "Something nobody copied", "MIT") {
		t.Fatal("canary: a part that does not exist was found in the notices")
	}
	for _, p := range legal.Parts() {
		if !rowOf(string(body), p.Name, p.SPDX) {
			t.Errorf("THIRD-PARTY-NOTICES.md has no row for %s under %s", p.Name, p.SPDX)
		}
	}
}

// rowOf says whether a table holds a row that begins with the name and has the
// licence in a cell of its own.
func rowOf(body, name, licence string) bool {
	for line := range strings.Lines(body) {
		cells := strings.Split(line, "|")
		if len(cells) > 3 && strings.TrimSpace(cells[1]) == name &&
			slices.ContainsFunc(cells[2:], func(c string) bool { return strings.TrimSpace(c) == licence }) {
			return true
		}
	}
	return false
}

// TestTheSBOMNamesTheCopyAModuleWasBuiltFrom asks for a document of a binary one
// module of which was built from a changed copy under another name. A scanner reads
// that name out of the binary, and the job that compares the two stopped on it the
// first time the window was built this way (2026-12-29).
func TestTheSBOMNamesTheCopyAModuleWasBuiltFrom(t *testing.T) {
	const module, copied, version = "github.com/wailsapp/wails/v3", "example.org/copy/v3", "v3.0.1"
	written := func(copies map[string]string) string {
		raw, err := legal.SPDX(legal.Document{Version: "1", Created: "2026-12-29T00:00:00Z", Binaries: []legal.Binary{
			{Name: "tfg-gui", Modules: map[string]string{module: "v3.0.0"}, Copies: copies}}})
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	said := written(map[string]string{module: copied + "@" + version})
	for _, want := range []string{`"name": "` + module + `"`, `"name": "` + copied + `"`,
		`"pkg:golang/` + copied + "@" + version + `"`, `"DESCENDANT_OF"`} {
		if !strings.Contains(said, want) {
			t.Errorf("the document of a window built from a copy does not say %s", want)
		}
	}
	if strings.Contains(written(nil), copied) {
		t.Error("the document names a copy nobody told it about, so finding the name proves nothing")
	}
}
