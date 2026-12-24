//go:build !windows

package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// On Linux and macOS ".." from a folder reached through a link leads to the
// parent of the folder the link points at, not of the link. A kit written into
// such a folder works out the way to the files from where the link leads, so
// run there it finds them. Windows takes ".." off the path as written, and the
// names are the way there (measured 2026-12-16, API-TESTING-2026-12-16.md).
func TestAKitWrittenThroughALinkedFolderFindsItsFiles(t *testing.T) {
	set := apiSet(t, []apiFile{{disk: "a.txt", outcome: manifest.OutcomeAccept}})
	root := t.TempDir()
	target := filepath.Join(root, "deep", "real", "kits")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "kits")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	// The canary: the way between the two names, the link's and the set's,
	// leads nowhere from the folder the link points at - so this layout is
	// one where the two ways differ.
	byName, err := filepath.Rel(link, filepath.Dir(set))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, byName, "a.txt")); err == nil {
		t.Fatalf("the way between the names, %s, finds the file from %s, so the link changes nothing here", byName, target)
	}

	if _, _, err := writeKit(t, set, map[string]string{"output": link, "method": "PUT"}); err != nil {
		t.Fatal(err)
	}
	kit, err := os.ReadFile(filepath.Join(target, "manifest-api.curl"))
	if err != nil {
		t.Fatal(err)
	}
	var held string
	for _, line := range strings.Split(string(kit), "\n") {
		if rest, ok := strings.CutPrefix(line, `upload-file = "`); ok {
			held = strings.TrimSuffix(rest, `"`)
		}
	}
	if held == "" {
		t.Fatalf("the kit holds no file to upload:\n%s", kit)
	}
	if _, err := os.Stat(filepath.Join(target, filepath.FromSlash(held))); err != nil {
		t.Errorf("the kit holds %s, which from the folder the link leads to finds nothing: %v", held, err)
	}
}
