package guard

import (
	"os"
	"sort"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// isRecord says whether a name in an output directory is what the run wrote
// about itself - the manifest, or the instructions beside it - rather than a
// file of the set.
func isRecord(name string) bool {
	return name == engine.DefaultManifestName || name == manifest.InstructionsName(engine.DefaultManifestName)
}

func namesIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out
}
