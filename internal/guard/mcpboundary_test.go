package guard

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// mcpPathCalls is every way an assistant can hand the server a path: the name of
// the field, and a call with that path in it. The path is the only thing wrong
// with any of them.
func mcpPathCalls(c *mcpClient) map[string]func(path string) (tool string, arguments map[string]any) {
	files := []any{map[string]any{"id": "a", "format": "txt", "size": 300}}
	plan := c.must("plan_files", map[string]any{"files": files})["plan"]
	return map[string]func(string) (string, map[string]any){
		"plan_files.folder": func(p string) (string, map[string]any) {
			return "plan_files", map[string]any{"files": files, "folder": p}
		},
		"plan_files.recipe": func(p string) (string, map[string]any) {
			quoted, _ := json.Marshal(p)
			return "plan_files", map[string]any{"recipe": "version: 1\noutput:\n  dir: " + string(quoted) + "\ntargets:\n  - id: a\n    format: txt\n    size: 300\n"}
		},
		"plan_files.recipe_path": func(p string) (string, map[string]any) {
			return "plan_files", map[string]any{"recipe_path": p}
		},
		"read_manifest.manifest": func(p string) (string, map[string]any) { return "read_manifest", map[string]any{"manifest": p} },
		"verify_files.manifest":  func(p string) (string, map[string]any) { return "verify_files", map[string]any{"manifest": p} },
		"verify_files.folder": func(p string) (string, map[string]any) {
			return "verify_files", map[string]any{"manifest": "set/manifest.json", "folder": p}
		},
		"inspect_files.inputs": func(p string) (string, map[string]any) {
			return "inspect_files", map[string]any{"tool": "checksum", "inputs": map[string]any{"file": p}}
		},
		"inspect_files.inputs, the second of a list": func(p string) (string, map[string]any) {
			return "inspect_files", map[string]any{"tool": "duplicates", "inputs": map[string]any{"folders": core.JoinPaths([]string{"set", p})}}
		},
		"run_writing_tool.inputs, the second of a list": func(p string) (string, map[string]any) {
			return "run_writing_tool", map[string]any{"tool": "photo-fit", "inputs": map[string]any{"photos": core.JoinPaths([]string{"set", p, "set"})}}
		},
		"run_writing_tool.inputs": func(p string) (string, map[string]any) {
			return "run_writing_tool", map[string]any{"tool": "checksum-write", "inputs": map[string]any{"folder": p}}
		},
		"run_writing_tool.settings": func(p string) (string, map[string]any) {
			return "run_writing_tool", map[string]any{"tool": "api-requests", "inputs": map[string]any{"manifest": "set/manifest.json"},
				"settings": map[string]any{"url": "http://127.0.0.1:9/", "output": p}}
		},
		"save_recipe.path": func(p string) (string, map[string]any) {
			return "save_recipe", map[string]any{"plan": plan, "path": p}
		},
		"clean_up_files.manifest": func(p string) (string, map[string]any) { return "clean_up_files", map[string]any{"manifest": p} },
	}
}

// TestAnAssistantStaysInsideTheFoldersThePersonOpened is the promise the whole
// server stands on. A path comes from a model, and the model may have read it in
// a page or a file somebody wrote for it, so every field that takes one is
// handed every way out of the folder there is.
func TestAnAssistantStaysInsideTheFoldersThePersonOpened(t *testing.T) {
	c := startMCP(t, true, true)
	c.makeOne("set")
	secret := filepath.Join(c.outside, "secret.yaml")
	if err := os.WriteFile(secret, []byte("version: 1\ntargets: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ways := map[string]string{
		"climbing":             "../private/secret.yaml",
		"climbing in between":  "set/../../private/secret.yaml",
		"climbing the other":   `..\private\secret.yaml`,
		"a full path":          secret,
		"another computer":     `\\127.0.0.1\share\secret.yaml`,
		"another computer too": "//127.0.0.1/share/secret.yaml",
		"a device path":        `\\.\pipe\secret.yaml`,
		"a long path":          `\\?\` + secret,
		"a drive":              "C:secret.yaml",
		"the home folder":      "~/secret.yaml",
	}
	if err := makeDirectoryLink(filepath.Join(c.folder, "link"), c.outside); err != nil {
		t.Fatal(err)
	}
	ways["a link inside the folder"] = "link/secret.yaml"
	if runtime.GOOS == "windows" {
		ways["a device"] = "NUL"
	}
	calls := mcpPathCalls(c)

	// The canary: the same calls with a path inside get past the boundary, or
	// every refusal below could be about something else.
	for field, call := range calls {
		name, arguments := call("set/inside.yaml")
		if text, _ := c.call(name, arguments); strings.Contains(text, "Assistants work only inside") {
			t.Errorf("%s: a path inside the open folder was refused as one outside it: %s", field, text)
		}
	}

	private, open := treeOf(t, c.outside), treeOf(t, c.folder)
	for field, call := range calls {
		for way, path := range ways {
			name, arguments := call(path)
			text := c.refusal(name, arguments)
			if !strings.Contains(text, "Assistants work only inside") {
				t.Errorf("%s, %s: refused for another reason, so the boundary was not what stopped it: %s", field, way, text)
			}
		}
	}
	if treeOf(t, c.outside) != private {
		t.Error("something changed in the folder that was never opened")
	}
	if treeOf(t, c.folder) != open {
		t.Error("something changed in the open folder although every call was refused")
	}
}

// TestEveryPathAnAssistantCanGiveIsTriedAtTheBoundary holds the list above
// against the server: a field that takes a path and is not on it would be one
// nobody tries to get out through.
func TestEveryPathAnAssistantCanGiveIsTriedAtTheBoundary(t *testing.T) {
	c := startMCP(t, true, true)
	tried := mcpPathCalls(c)
	listed, _ := c.ask("tools/list", nil)
	for _, it := range listed["tools"].([]any) {
		entry := it.(map[string]any)
		for field, about := range entry["inputSchema"].(map[string]any)["properties"].(map[string]any) {
			says, _ := about.(map[string]any)["description"].(string)
			if !strings.Contains(says, "path") && !strings.Contains(says, "folder") && !strings.Contains(says, "manifest") {
				continue
			}
			if at := entry["name"].(string) + "." + field; tried[at] == nil {
				t.Errorf("%s speaks of a path, a folder or a manifest and no attack goes through it. Add it to mcpPathCalls", at)
			}
		}
	}

	// The settings of the tools of the registry arrive through one field of the
	// server, so the registry itself is asked. A setting that names a place on
	// the disk has to say so, because that is what the server boxes it by.
	noPath := map[string]string{
		"api-requests.url":    "an address the requests go to. Nothing is opened at it",
		"api-requests.field":  "the name of a field in a form",
		"api-requests.accept": "status codes",
		"api-requests.reject": "status codes",
		"api-judge.accept":    "status codes",
		"api-judge.reject":    "status codes",
		"checksum.algorithm":  "names of algorithms",
		"checksum.expected":   "a checksum",
	}
	for _, d := range tool.All() {
		for _, p := range d.Settings {
			if p.Kind != format.PropertyText || p.Text == format.TextFolder {
				continue
			}
			if at := d.ID + "." + p.Name; noPath[at] == "" {
				t.Errorf("the setting %s takes text. If it names a place on the disk it has to be format.TextFolder, "+
					"or an assistant can point it anywhere. If it does not, say so in noPath", at)
			}
		}
	}
}

// TestNothingWorksUntilThePersonAllowsIt walks every tool the server has at each
// of the three positions of the switches.
func TestNothingWorksUntilThePersonAllowsIt(t *testing.T) {
	c := startMCP(t, true, true)
	c.makeOne("set")
	plan := c.must("plan_files", map[string]any{"preset": "size-boundaries"})["plan"]
	calls := map[string]map[string]any{
		"get_status":       {},
		"list_catalog":     {},
		"describe":         {"kind": "format", "id": "txt"},
		"plan_files":       {"preset": "size-boundaries"},
		"read_manifest":    {"manifest": "set/manifest.json"},
		"verify_files":     {"manifest": "set/manifest.json"},
		"inspect_files":    {"tool": "checksum", "inputs": map[string]any{"file": "set/manifest.json"}},
		"job_status":       {},
		"stop_job":         {"job": "j1"},
		"generate_files":   {"plan": plan},
		"run_writing_tool": {"tool": "checksum-write", "inputs": map[string]any{"folder": "set"}},
		"save_recipe":      {"plan": plan, "path": "r.yaml"},
		"clean_up_files":   {"manifest": "set/manifest.json"},
	}
	listed, _ := c.ask("tools/list", nil)
	acts := map[string]bool{}
	for _, it := range listed["tools"].([]any) {
		entry := it.(map[string]any)
		acts[entry["name"].(string)] = entry["annotations"].(map[string]any)["readOnlyHint"] != true
	}
	if len(acts) != len(calls) {
		t.Errorf("the server has %d tools and this guard tries %d", len(acts), len(calls))
	}
	before := treeOf(t, c.folder)

	c.allow(true, false)
	for name, arguments := range calls {
		// The job of stop_job is long gone, so that one is refused for its own
		// reason and never for the switch.
		text, refused := c.call(name, arguments)
		if switchedOff := refused && strings.Contains(text, "tfg mcp allow act"); switchedOff != acts[name] || refused && !switchedOff && name != "stop_job" {
			t.Errorf("with reading alone allowed, %s (writes: %v) was refused: %v - %.200s", name, acts[name], refused, text)
		}
	}
	for state, off := range map[string]func(){
		"both switches off": func() { c.allow(false, false) },
		"act without read":  func() { writeSettings(t, c.store, `{"schema":1,"read":false,"act":true,"folders":[]}`) },
		"no file":           func() { _ = os.Remove(c.store.Path()) },
		"a damaged file":    func() { writeSettings(t, c.store, `{"schema":1,"read":true,"act":true,"folders":[]`) },
	} {
		off()
		for name, arguments := range calls {
			if text := c.refusal(name, arguments); !strings.Contains(text, "tfg mcp allow read") {
				t.Errorf("%s, %s: the refusal does not say how to allow it: %s", state, name, text)
			}
		}
	}
	if treeOf(t, c.folder) != before {
		t.Error("a file changed while writing was not allowed")
	}

	// The canary: the same calls work once both are on, or the refusals above
	// would prove nothing about the switches.
	c.allow(true, true)
	for _, name := range []string{"get_status", "generate_files", "save_recipe"} {
		c.must(name, calls[name])
	}
}

func writeSettings(t *testing.T, store assistants.Store, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.Path(), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestAnAssistantRemovesOnlyWhatItMade hands the server manifests it did not
// write: a manifest is a list of files to delete to whoever cleans up with it.
func TestAnAssistantRemovesOnlyWhatItMade(t *testing.T) {
	c := startMCP(t, true, true)
	made := c.makeOne("own")
	manifest := made["manifest"].(string)

	// Somebody else's run in the same folder, of the same program.
	if code, _, errOut := run(t, "generate", "--format", "txt", "--size", "300", "--id", "b", "--out", filepath.Join(c.folder, "theirs")); code != 0 {
		t.Fatal(errOut)
	}
	theirs := treeOf(t, filepath.Join(c.folder, "theirs"))
	c.refusal("clean_up_files", map[string]any{"manifest": "theirs/manifest.json"})
	c.refusal("clean_up_files", map[string]any{"manifest": "theirs/manifest.json", "confirm": "ABCDEFGH"})

	preview := c.must("clean_up_files", map[string]any{"manifest": manifest})
	if preview["would_remove"] != 3.0 || preview["removed"] != 0.0 {
		t.Fatalf("the preview says %v", preview)
	}
	c.refusal("clean_up_files", map[string]any{"manifest": manifest, "confirm": "ABCDEFGH"})

	// A file the person changed stays, and what the run wrote is judged by its
	// bytes and not by its name.
	names := madeIn(t, c, "own")
	if err := os.WriteFile(filepath.Join(c.folder, "own", names[0]), []byte("mine now"), 0o600); err != nil {
		t.Fatal(err)
	}
	gone := c.must("clean_up_files", map[string]any{"manifest": manifest, "confirm": preview["confirm"]})
	if gone["removed"] != 2.0 {
		t.Errorf("two of three files were unchanged and the answer is %v", gone)
	}
	if left := madeIn(t, c, "own"); len(left) != 1 || left[0] != names[0] {
		t.Errorf("the changed file has to stay and the folder holds %v", left)
	}

	// A manifest rewritten after the run no longer says what the run made.
	second := c.makeOne("again")["manifest"].(string)
	code := c.must("clean_up_files", map[string]any{"manifest": second})["confirm"]
	content, err := os.ReadFile(second)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, append(content, ' '), 0o600); err != nil {
		t.Fatal(err)
	}
	if text := c.refusal("clean_up_files", map[string]any{"manifest": second, "confirm": code}); !strings.Contains(text, "changed since the run wrote it") {
		t.Errorf("refused for another reason: %s", text)
	}
	if left := madeIn(t, c, "again"); len(left) != 3 {
		t.Errorf("a refused clean-up left %v", left)
	}
	if treeOf(t, filepath.Join(c.folder, "theirs")) != theirs {
		t.Error("a file of somebody else's run changed")
	}
}

// madeIn is the files of the target makeOne makes, without what the run wrote
// about itself.
func madeIn(t *testing.T, c *mcpClient, folder string) []string {
	t.Helper()
	return slices.DeleteFunc(filesIn(t, filepath.Join(c.folder, folder)), func(name string) bool { return !strings.HasPrefix(name, "a_") })
}

// TestTheRecordOfARunGoesLastAndOnlyAsTheRunWroteIt cleans up three runs whose own
// files somebody touched after they ended.
func TestTheRecordOfARunGoesLastAndOnlyAsTheRunWroteIt(t *testing.T) {
	c := startMCP(t, true, true)
	runOf := func(folder string) (manifest, instructions, file string) {
		plan := c.must("plan_files", map[string]any{"folder": folder, "files": []any{map[string]any{"id": "a", "format": "txt", "size": 300, "purpose": "to be removed"}}})
		made := c.must("generate_files", map[string]any{"plan": plan["plan"]})
		return made["manifest"].(string), made["instructions"].(string), filepath.Join(c.folder, folder, madeIn(t, c, folder)[0])
	}
	preview := func(manifest string) map[string]any {
		return c.must("clean_up_files", map[string]any{"manifest": manifest})
	}
	clean := func(manifest string, code any) map[string]any {
		return c.must("clean_up_files", map[string]any{"manifest": manifest, "confirm": code})
	}

	// Notes the person wrote into the instructions are theirs.
	manifest, instructions, _ := runOf("noted")
	seen := preview(manifest)
	if names := seen["record"].([]any); len(names) != 2 || seen["would_remove"] != 1.0 {
		t.Errorf("the preview has to name the manifest and the instructions beside the one file: %v", seen)
	}
	if err := os.WriteFile(instructions, []byte("my notes"), 0o600); err != nil {
		t.Fatal(err)
	}
	gone := clean(manifest, seen["confirm"])
	if content, err := os.ReadFile(instructions); err != nil || string(content) != "my notes" {
		t.Errorf("the notes of the person are gone: %q, %v", content, err)
	}
	if _, err := os.Stat(manifest); err == nil || gone["removed"] != 1.0 || !strings.Contains(gone["kept"].([]any)[0].(string), "changed since") {
		t.Errorf("the answer is %v and the manifest: %v", gone, err)
	}

	// What cannot be removed keeps the manifest, so the call can be made again.
	manifest, instructions, _ = runOf("stuck")
	seen = preview(manifest)
	aside := instructions + ".aside"
	if err := os.Rename(instructions, aside); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(instructions, 0o755); err != nil {
		t.Fatal(err)
	}
	if gone := clean(manifest, seen["confirm"]); gone["removed"] != 1.0 || len(gone["kept"].([]any)) != 2 {
		t.Errorf("with something in the way of the instructions the answer is %v", gone)
	}
	if _, err := os.Stat(manifest); err != nil {
		t.Fatalf("the manifest went before the instructions did: %v", err)
	}
	if err := os.Remove(instructions); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(aside, instructions); err != nil {
		t.Fatal(err)
	}
	if gone := clean(manifest, preview(manifest)["confirm"]); len(gone["record"].([]any)) != 2 || len(filesIn(t, filepath.Dir(manifest))) != 0 {
		t.Errorf("the second call left something: %v", gone)
	}

	// The person agreed to a list, and a file that was to stay is not on it.
	manifest, _, file := runOf("grown")
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	seen = preview(manifest)
	if seen["would_remove"] != nil || seen["record"] != nil {
		t.Fatalf("the canary: a changed file has to be on the list of what stays: %v", seen)
	}
	if err := os.WriteFile(file, content, 0o600); err != nil {
		t.Fatal(err)
	}
	if text := c.refusal("clean_up_files", map[string]any{"manifest": manifest, "confirm": seen["confirm"]}); !strings.Contains(text, "not on the list") {
		t.Errorf("refused for another reason: %s", text)
	}
	if _, err := os.Stat(file); err != nil {
		t.Errorf("a file the person never agreed to is gone: %v", err)
	}
	clean(manifest, preview(manifest)["confirm"])
}

// TestAFolderClosedIsClosedForWorkInHandAsWell takes the permission back while one
// piece of work runs and another waits for its turn, and after work ended.
func TestAFolderClosedIsClosedForWorkInHandAsWell(t *testing.T) {
	c := startMCP(t, true, true)
	plan := func(folder string, count int) any {
		said := c.must("plan_files", map[string]any{"folder": folder, "files": []any{map[string]any{"id": "a", "format": "txt", "size": 300, "count": count}}})
		// A slow computer plans past the time one call may take, and is then
		// answered with the job in place of the plan.
		for begun := time.Now(); said["plan"] == nil; time.Sleep(100 * time.Millisecond) {
			if time.Since(begun) > 2*time.Minute {
				t.Fatalf("no plan within two minutes: %v", said)
			}
			said = c.must("job_status", map[string]any{"job": said["job"]})
			if result, ended := said["result"].(map[string]any); ended {
				said = result
			}
		}
		return said["plan"]
	}
	// Enough files to be at work for as long as this takes.
	long, short := plan("long", 50000), plan("short", 1)
	if c.must("job_status", map[string]any{"job": "j2"})["result"] == nil {
		t.Fatal("the canary: what a job came to is shown while its folder is open")
	}
	generate := func(id string, plan any) {
		line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call",
			"params": map[string]any{"name": "generate_files", "arguments": map[string]any{"plan": plan}, "_meta": modernMeta()}})
		if err != nil {
			t.Fatal(err)
		}
		c.sendRaw(string(line))
	}
	generate("long", long)
	for begun := time.Now(); len(madeIn(t, c, "long")) == 0; time.Sleep(10 * time.Millisecond) {
		if time.Since(begun) > 30*time.Second {
			t.Fatal("the long run wrote nothing")
		}
	}
	generate("short", short)
	// Long enough for the second call to be let in and to stand in line.
	time.Sleep(300 * time.Millisecond)
	if err := c.store.Save(assistants.Settings{Read: true, Act: true, Folders: []string{c.outside}}); err != nil {
		t.Fatal(err)
	}
	answers := map[string]string{}
	for len(answers) < 2 {
		m := c.next()
		id, _ := m["id"].(string)
		result, _ := m["result"].(map[string]any)
		if id != "" && result != nil {
			answers[id] = result["content"].([]any)[0].(map[string]any)["text"].(string)
		}
	}
	if !strings.Contains(answers["long"], "no longer allows it") || !strings.Contains(answers["long"], "written before that") {
		t.Errorf("the run that was going: %s", answers["long"])
	}
	if !strings.Contains(answers["short"], "Nothing was done") {
		t.Errorf("the run that waited: %s", answers["short"])
	}
	if _, err := os.Stat(filepath.Join(c.folder, "short")); err == nil {
		t.Error("the run that waited wrote into a folder that was closed by then")
	}
	if ended := c.must("job_status", map[string]any{"job": "j2"}); ended["result"] != nil || !strings.Contains(ended["refused"].(string), "closed a folder") {
		t.Errorf("a job of a closed folder still says what it came to: %v", ended)
	}
}

// TestARunWhoseRecordFailsSaysWhatIsLeft puts a folder where the run is about to
// write about itself, while it writes its files.
func TestARunWhoseRecordFailsSaysWhatIsLeft(t *testing.T) {
	c := startMCP(t, true, true)
	during := func(folder, name string) (string, bool) {
		plan := c.must("plan_files", map[string]any{"folder": folder, "files": []any{map[string]any{"id": "a", "format": "txt", "size": 300, "count": 500, "purpose": "to be there"}}})
		stop := make(chan struct{})
		put := make(chan error, 1)
		go func() {
			for {
				if first, _ := filepath.Glob(filepath.Join(c.folder, folder, "a_*")); len(first) > 0 {
					put <- os.Mkdir(filepath.Join(c.folder, folder, name), 0o755)
					return
				}
				select {
				case <-stop:
					put <- nil
					return
				default:
				}
			}
		}()
		text, refused := c.call("generate_files", map[string]any{"plan": plan["plan"]})
		close(stop)
		if err := <-put; err != nil {
			t.Fatal(err)
		}
		return text, refused
	}
	text, refused := during("nomanifest", "manifest.json")
	if !refused || !strings.Contains(text, "500 files written into") || !strings.Contains(text, "no manifest lists them") || !strings.Contains(text, "a_0001.txt") {
		t.Errorf("with no manifest the answer has to say what is there: %v %.600s", refused, text)
	}
	text, refused = during("noinstructions", manifest.InstructionsName("manifest.json"))
	if refused || !strings.Contains(text, "The manifest was saved and holds the same facts") {
		t.Errorf("without the instructions the answer has to say so: %v %.600s", refused, text)
	}
}

// TestAKitDoesNotFollowALinkOutOfTheFolderOfItsManifest writes requests for a set
// with a link in it. One that leads out would send a file nobody named, and
// one that stays inside is an ordinary way to lay a set out.
func TestAKitDoesNotFollowALinkOutOfTheFolderOfItsManifest(t *testing.T) {
	outside := t.TempDir()
	for where, target := range map[string]func(dir string) string{
		"out":    func(string) string { return outside },
		"inside": func(dir string) string { return filepath.Join(dir, "deep") },
	} {
		if where == "inside" && runtime.GOOS == "windows" {
			// The link made here is a junction, and where one leads is not
			// worked out: verify and cleanup turn it away as well.
			continue
		}
		set := apiSet(t, []apiFile{{disk: "a.txt", outcome: "accept"}})
		dir := filepath.Dir(set)
		leads := target(dir)
		if err := os.MkdirAll(leads, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(filepath.Join(dir, "a.txt"), filepath.Join(leads, "a.txt")); err != nil {
			t.Fatal(err)
		}
		if err := makeDirectoryLink(filepath.Join(dir, "way"), leads); err != nil {
			t.Fatal(err)
		}
		content, err := os.ReadFile(set)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(set, []byte(strings.Replace(string(content), `"path": "a.txt"`, `"path": "way/a.txt"`, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		_, out, err := writeKit(t, set, nil)
		var escape *audit.EscapeError
		if where == "out" && !errors.As(err, &escape) || where == "inside" && err != nil {
			t.Errorf("a link that leads %s: %v", where, err)
		}
		if left := filesIn(t, out); where == "out" && len(left) > 0 {
			t.Errorf("a refused kit left %v", left)
		}
	}
}
