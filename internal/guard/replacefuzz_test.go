package guard

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// goneFrom is every name of before that is gone or holds something else now, and
// that the manifest did not name together with what the file held.
func goneFrom(before, after map[string]string, record string) (wrongly []string) {
	// Read as a document: a name can be spelled with escapes there.
	says := map[string]bool{}
	for read := json.NewDecoder(strings.NewReader(record)); ; {
		token, err := read.Token()
		if err != nil {
			break
		}
		if word, is := token.(string); is {
			says[word] = true
		}
	}
	for _, name := range changedFrom(before, after) {
		if name != engine.DefaultManifestName && (!says[name] || !says[before[name]]) {
			wrongly = append(wrongly, name)
		}
	}
	return wrongly
}

// FuzzManifestOfTheLastRun puts any document in the place of the manifest of the
// last run. A manifest is a list of files to delete, and a folder can hold one that
// came with somebody else's archive.
//
// What has to hold: a refused run changes nothing, and what goes is what the
// document names together with the checksum of what is in it.
func FuzzManifestOfTheLastRun(f *testing.F) {
	const sum = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" // of "hello"
	entry := func(path string) string {
		return `{"path":"` + path + `","name":"` + path + `","materialized":true,"bytes":5,"hashes":{"sha256":"` + sum + `"}}`
	}
	head := `{"manifest_version":"` + manifest.Version + `","run":{"complete":true},"files":[`
	for _, record := range []string{
		head + entry("theirs.txt") + `]}`, head + entry("mine.txt") + `]}`, head + `]}`, head + entry("../theirs.txt") + `]}`,
		head + entry("theirs.txt") + `,` + entry("theirs.txt") + `,` + entry("mine.txt") + `]}`,
		head + entry(`theirs`+string(rune(92))+`u002etxt`) + `]}`, head + entry("THEIRS.TXT") + `]}`, head + entry("manifest.json") + `]}`, "", "{}", "[", `{"manifest_version":3}`,
	} {
		f.Add(record)
	}
	f.Fuzz(func(t *testing.T, record string) {
		dir := t.TempDir()
		writeOrFail(t, filepath.Join(dir, "theirs.txt"), []byte("hello"))
		writeOrFail(t, filepath.Join(dir, "mine.txt"), []byte("hello, but mine"))
		writeOrFail(t, manifestOf(dir), []byte(record))
		before := contentsOf(t, dir)
		_, err := replaces(t, context.Background(), replacingOptions(dir))
		after := contentsOf(t, dir)
		if err != nil {
			if len(changedFrom(before, after)) > 0 || len(before) != len(after) {
				t.Fatalf("the run was refused with %v, and the folder went from %v to %v", err, before, after)
			}
			return
		}
		if wrongly := goneFrom(before, after, record); len(wrongly) > 0 {
			t.Fatalf("%v went, and the manifest did not name them with what they held", wrongly)
		}
	})
}

// FuzzRunsInOneFolder makes runs beside each other and in the place of each other,
// and between them edits, deletes and adds files as a person does.
//
// What has to hold after every step: a file of somebody's own is what it was, and a
// run that was refused changed nothing.
func FuzzRunsInOneFolder(f *testing.F) {
	for _, steps := range []string{"r", "krr", "kkrerdr", "kakr", "krekrdkr", "kkkddrr"} {
		f.Add([]byte(steps))
	}
	f.Fuzz(func(t *testing.T, steps []byte) {
		dir := t.TempDir()
		mine := map[string]string{}
		for i, step := range steps[:min(len(steps), 12)] {
			before := contentsOf(t, dir)
			made := heldBy(t, dir)
			switch {
			case step%5 < 2:
				opt := replacingOptions(dir)
				opt.Seed, opt.ReplaceLast = int64(i), step%5 == 0
				_, err := replaces(t, context.Background(), opt)
				if after := contentsOf(t, dir); err != nil && (len(changedFrom(before, after)) > 0 || len(before) != len(after)) {
					t.Fatalf("step %d of %q was refused with %v and changed the folder", i, steps, err)
				}
			case step%5 == 2:
				name := "own" + string(rune('a'+i)) + ".txt"
				writeOrFail(t, filepath.Join(dir, name), []byte("mine"))
				mine[name] = contentsOf(t, dir)[name]
			case len(made) > 0:
				name := made[int(step/5)%len(made)]
				if step%5 == 3 {
					writeOrFail(t, filepath.Join(dir, name), []byte("mine, edited"))
					mine[name] = contentsOf(t, dir)[name]
				} else if err := os.Remove(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				} else {
					delete(mine, name)
				}
			}
			if lost := changedFrom(mine, contentsOf(t, dir)); len(lost) > 0 {
				t.Fatalf("after step %d of %q somebody's own %v went or changed", i, steps, lost)
			}
		}
	})
}
