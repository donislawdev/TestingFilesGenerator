package guard

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
)

// listedPackage is one package a binary links, as the build says it.
type listedPackage struct {
	module, version, path string
	embeds                []string
}

// listingAsk is one question put to the compiler: what target links on goos,
// or what its test binary does.
type listingAsk struct {
	target, goos string
	withTests    bool
}

// listingAnswers keeps each answer for as long as this process runs. The tree
// does not change under the guards, and the ones about the licences, the bill
// of materials and the embedded files asked the same twelve questions one
// after another: 128 s of the tests on Windows (CI, 2026-12-25).
var listingAnswers sync.Map // listingAsk -> func() ([]listedPackage, error)

// listedPackages asks the compiler what a target links on one system.
//
// CGO_ENABLED is what a release for that system has rather than what this shell
// has, and the build tags are the ones every binary is built with. A listing
// without either reports less, which would turn every guard asking here into one
// that passes by seeing nothing.
func listedPackages(t *testing.T, ask listingAsk) []listedPackage {
	t.Helper()
	answer, _ := listingAnswers.LoadOrStore(ask, sync.OnceValues(ask.compiler))
	linked, err := answer.(func() ([]listedPackage, error))()
	if err != nil {
		t.Skipf("go list for %s is not available here: %v", ask.goos, err)
	}
	return linked
}

func (a listingAsk) compiler() ([]listedPackage, error) {
	args := []string{"list", "-tags", buildTags(), "-deps"}
	if a.withTests {
		args = append(args, "-test")
	}
	args = append(args, "-f", "{{if .Module}}{{.Module.Path}}|{{.Module.Version}}|{{.ImportPath}}|"+
		"{{range .EmbedFiles}}{{.}} {{end}}{{end}}", a.target)
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOOS="+a.goos, "CGO_ENABLED="+cgoFor(a.goos))
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var linked []listedPackage
	for line := range strings.Lines(string(out)) {
		if parts := strings.SplitN(strings.TrimSpace(line), "|", 4); len(parts) == 4 {
			linked = append(linked, listedPackage{parts[0], parts[1], parts[2], strings.Fields(parts[3])})
		}
	}
	return linked, nil
}

// cgoFor is what a release for one system sets CGO_ENABLED to: the window needs C
// on macOS alone.
func cgoFor(goos string) string {
	if goos == "darwin" {
		return "1"
	}
	return "0"
}
