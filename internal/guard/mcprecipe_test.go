package guard

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
)

// TestTheRecipeAnAssistantHandsOverMakesTheSameFiles takes the recipe out of an
// answer the way a person would who asked for a recipe and not for files, runs it
// with the command line, and compares every byte with what the server makes from
// the same plan.
func TestTheRecipeAnAssistantHandsOverMakesTheSameFiles(t *testing.T) {
	requests := map[string]map[string]any{
		"files": {"seed": 7, "files": []any{
			map[string]any{"id": "ok", "format": "pdf", "size": "60kb", "count": 2, "expected": "accept"},
			map[string]any{"id": "odd", "format": "txt", "size-range": "1kb-3kb", "count": 3, "name": "odd, ü {index:04}.txt"},
			map[string]any{"id": "cut", "format": "png", "size": "30kb", "damage": []any{"truncate"},
				"expected": map[string]any{"outcome": "reject", "reason": "content_malformed"}},
		}},
		"preset": {"preset": "text-encoding", "seed": 3},
	}
	c := startMCP(t, true, true)
	for what, request := range requests {
		request["folder"] = what
		plan := c.must("plan_files", request)
		text, _ := plan["recipe"].(string)
		if text == "" {
			t.Fatalf("%s: the plan holds no recipe: %v", what, plan)
		}
		made := c.must("generate_files", map[string]any{"plan": plan["plan"]})

		dir := t.TempDir()
		file := filepath.Join(dir, "recipe.yaml")
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if code, _, errOut := run(t, "generate", file, "--out", filepath.Join(dir, "out")); code != cli.ExitOK {
			t.Fatalf("%s: the command line refuses the recipe: %s\n%s", what, errOut, text)
		}
		theirs, ours := bytesOf(t, made["folder"].(string)), bytesOf(t, filepath.Join(dir, "out"))
		if len(ours) < 3 || len(theirs) != len(ours) {
			t.Errorf("%s: %d files from the server and %d from the recipe", what, len(theirs), len(ours))
		}
		for name, sum := range ours {
			if theirs[name] != sum {
				t.Errorf("%s: %s is another file from the recipe than from the server", what, name)
			}
		}

		saved := c.must("save_recipe", map[string]any{"plan": plan["plan"], "path": "my " + what + ".yaml"})
		if next := saved["next"].(string); !strings.Contains(next, `generate "`+saved["path"].(string)+`"`) && !strings.Contains(next, `generate '`+saved["path"].(string)+`'`) {
			t.Errorf("%s: the command does not name the whole path of the recipe, in quotes: %s", what, next)
		}
		if content, err := os.ReadFile(saved["path"].(string)); err != nil || string(content) != text {
			t.Errorf("%s: the saved recipe is not the one of the answer: %v", what, err)
		}
		// One from a file is shown as well, because the assistant has not seen it.
		if again := c.must("plan_files", map[string]any{"recipe_path": "my " + what + ".yaml", "folder": what + "-2"}); again["recipe"] != text {
			t.Errorf("%s: the recipe read from a file is not in the answer: %v", what, again["recipe"])
		} else if next := c.must("save_recipe", map[string]any{"plan": again["plan"], "path": what + "-2.yaml"})["next"].(string); !strings.Contains(unquoted.Replace(next), "--out "+filepath.Join(c.folder, what+"-2")) {
			// The recipe still names its own folder, so the command has to say
			// where the files of this plan go.
			t.Errorf("%s: the command does not name the folder of the plan: %s", what, next)
		}
	}
}

// unquoted is a command without its quotes, for a path that is in them on one
// computer and not on another: the temporary folder of a Windows account with a
// long name has a tilde in it.
var unquoted = strings.NewReplacer("'", "", `"`, "")

// TestARecipeIsHandedOverWhileNothingMayBeWritten asks for one with reading
// alone allowed and no folder open, which is all a person needs to allow for it.
func TestARecipeIsHandedOverWhileNothingMayBeWritten(t *testing.T) {
	c := startMCP(t, true, false)
	writeSettings(t, c.store, `{"schema":1,"read":true,"act":false,"folders":[]}`)
	// Where the app started the server is nobody's choice, so a run that stands
	// there, or one going on there, changes nothing in a plan.
	here := t.TempDir()
	t.Chdir(here)
	for _, name := range []string{"manifest.json", "a_0001.txt", filepath.Base(engine.RunLockPath(here))} {
		if err := os.WriteFile(filepath.Join(here, name), []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if code, _, _ := run(t, "generate", "--format", "txt", "--size", "300", "--id", "a", "--out", ".", "--dry-run"); code == cli.ExitOK {
		t.Fatal("the canary: the command line plans into that folder, so nothing in it is in the way")
	}
	request := map[string]any{"files": []any{map[string]any{"id": "a", "format": "txt", "size": 300}}}
	plan := c.must("plan_files", request)
	text, _ := plan["recipe"].(string)
	if text == "" {
		t.Fatalf("no recipe: %v", plan)
	}
	if sent := c.must("plan_files", map[string]any{"recipe": text}); sent["recipe"] != nil {
		t.Error("a recipe the assistant wrote itself is sent back to it, and it is paid for twice")
	}
	var many []any
	for range 200 {
		many = append(many, map[string]any{"id": "t" + string(rune('a'+len(many)/26)) + string(rune('a'+len(many)%26)), "format": "txt", "size": 300})
	}
	long := c.must("plan_files", map[string]any{"files": many})
	if notes, _ := long["notes"].([]any); long["recipe"] != nil || len(notes) != 2 {
		t.Errorf("a recipe too long for an answer has to be left out and said so: %v", long["notes"])
	}
}

// bytesOf is every file under a folder a run made, by its name, without what the
// run wrote about itself.
func bytesOf(t *testing.T, dir string) map[string][sha256.Size]byte {
	t.Helper()
	out := map[string][sha256.Size]byte{}
	for _, name := range filesIn(t, dir) {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		out[name] = sha256.Sum256(content)
	}
	return out
}
