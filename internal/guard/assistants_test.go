package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
)

// TestEveryDoubtAboutThePermissionMeansNo writes the settings file in every way
// it can be wrong. None of them may leave anything on, and each has to say why,
// or a person who allowed something would look for the reason in the wrong place.
func TestEveryDoubtAboutThePermissionMeansNo(t *testing.T) {
	dir := t.TempDir()
	store := assistants.At(filepath.Join(dir, "settings", "assistants.json"))
	if set, err := store.Load(); err != nil || set.Read || set.Act || len(set.Folders) > 0 {
		t.Errorf("no file at all: %+v, %v", set, err)
	}
	folder, _ := json.Marshal(dir)
	whole := `{"schema":1,"read":true,"act":true,"folders":[` + string(folder) + `]}`
	writeSettings(t, store, whole)
	if set, err := store.Load(); err != nil || !set.Read || !set.Act || !slices.Equal(set.Folders, []string{dir}) {
		t.Fatalf("the canary: a file as this program writes it gives %+v, %v", set, err)
	}
	for what, content := range map[string]string{
		"an empty file":           "",
		"cut in the middle":       whole[:len(whole)/2],
		"a newer version":         strings.Replace(whole, `"schema":1`, `"schema":2`, 1),
		"no version":              strings.Replace(whole, `"schema":1,`, ``, 1),
		"yes for true":            strings.Replace(whole, `"read":true`, `"read":"yes"`, 1),
		"one for true":            strings.Replace(whole, `"read":true`, `"read":1`, 1),
		"a key twice":             strings.Replace(whole, `"read":true`, `"read":false,"read":true`, 1),
		"a key nobody knows":      strings.Replace(whole, `"read":true`, `"read":true,"everything":true`, 1),
		"a folder by half a path": strings.Replace(whole, string(folder), `"files"`, 1),
		"something after it":      whole + whole,
		"a list":                  "[" + whole + "]",
		"far too long":            whole + strings.Repeat(" ", 1<<20),
	} {
		writeSettings(t, store, content)
		set, err := store.Load()
		if set.Read || set.Act || len(set.Folders) > 0 {
			t.Errorf("%s: something is on: %+v", what, set)
		}
		if err == nil {
			t.Errorf("%s: nothing says why everything is off", what)
		}
	}
	writeSettings(t, store, strings.Replace(whole, `"read":true`, `"read":false`, 1))
	if set, err := store.Load(); err != nil || set.Act {
		t.Errorf("writing without reading: %+v, %v", set, err)
	}

	if err := os.Remove(store.Path()); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(store.Path(), 0o700); err != nil {
		t.Fatal(err)
	}
	if set, err := store.Load(); err == nil || set.Read {
		t.Errorf("a folder where the file should be: %+v, %v", set, err)
	}
}

// TestTheWallIsNeverAroundEverything asks for folders a person must not open by
// mistake, in several spellings of each.
func TestTheWallIsNeverAroundEverything(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	store, err := assistants.Open()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".testing-files-generator", "assistants.json"); store.Path() != want {
		t.Errorf("the file is %s and not %s", store.Path(), want)
	}
	project := filepath.Join(home, "project")
	for _, dir := range []string{project, filepath.Dir(store.Path())} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(home, "file.txt")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(project, "to-home")
	if err := makeDirectoryLink(link, home); err != nil {
		t.Fatal(err)
	}
	// The same disk under another folder, the way macOS has it. A link stands in
	// for it here, and on a Mac the real one is asked for too.
	realHome, err := filepath.EvalSymlinks(home)
	if err != nil {
		t.Fatal(err)
	}
	disk := t.TempDir()
	again := filepath.Join(disk, strings.TrimPrefix(realHome, filepath.VolumeName(realHome)))
	if err := os.MkdirAll(filepath.Dir(again), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := makeDirectoryLink(again, realHome); err != nil {
		t.Fatal(err)
	}
	refused := map[string]string{
		"the disk under another name": disk,
		"the home folder":             home,
		"the home folder, by climb":   filepath.Join(project, ".."),
		"what holds the home folder":  filepath.Dir(home),
		"the whole disk":              filepath.VolumeName(home) + string(filepath.Separator),
		"a link to the home folder":   link,
		"the folder of the settings":  filepath.Dir(store.Path()),
		"another computer":            `\\server\share`,
		"another computer, slashes":   "//server/share",
		"a folder that is not there":  filepath.Join(home, "missing"),
		"a file":                      file,
		"the folder of the share dot": `\\?\` + project,
	}
	if runtime.GOOS == "windows" {
		refused["the home folder in capitals"] = strings.ToUpper(home)
	}
	if runtime.GOOS == "darwin" {
		refused["the disk with everybody's files"] = "/System/Volumes/Data"
	}
	for what, folder := range refused {
		if got, err := store.Folder(folder); err == nil {
			t.Errorf("%s was opened: %s gave %s", what, folder, got)
		}
	}
	if got, err := store.Folder(project); err != nil || got != project {
		t.Errorf("the canary: an ordinary folder gave %q, %v", got, err)
	}
}

func setHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

// TestThePermissionIsGivenAndTakenBackFromTheCommandLine goes through the
// commands the way a person would, and reads what each of them left.
func TestThePermissionIsGivenAndTakenBackFromTheCommandLine(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	one, two := filepath.Join(home, "one"), filepath.Join(home, "two")
	for _, dir := range []string{one, two} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	type allowed struct {
		Read, Act bool
		Folders   []string
	}
	for _, step := range []struct {
		args []string
		code int
		want allowed
	}{
		{[]string{"status"}, cli.ExitOK, allowed{}},
		{[]string{"allow"}, cli.ExitUsage, allowed{}},
		{[]string{"allow", "everything"}, cli.ExitUsage, allowed{}},
		{[]string{"allow", "read", "--folder", home}, cli.ExitUsage, allowed{}},
		{[]string{"allow", "read"}, cli.ExitOK, allowed{Read: true}},
		{[]string{"allow", "act", "--folder", one}, cli.ExitOK, allowed{Read: true, Act: true, Folders: []string{one}}},
		{[]string{"allow", "read", "--folder", two}, cli.ExitOK, allowed{Read: true, Act: true, Folders: []string{one, two}}},
		{[]string{"allow", "read", "--folder", two}, cli.ExitOK, allowed{Read: true, Act: true, Folders: []string{one, two}}},
		{[]string{"deny", "act"}, cli.ExitOK, allowed{Read: true, Folders: []string{one, two}}},
		{[]string{"deny", "--folder", one}, cli.ExitOK, allowed{Read: true, Folders: []string{two}}},
		{[]string{"deny", "--folder", one}, cli.ExitUsage, allowed{Read: true, Folders: []string{two}}},
		{[]string{"deny", "read"}, cli.ExitUsage, allowed{Read: true, Folders: []string{two}}},
		{[]string{"deny"}, cli.ExitOK, allowed{}},
		{[]string{"allow", "act"}, cli.ExitOK, allowed{Read: true, Act: true}},
	} {
		code, out, errOut := run(t, append([]string{"mcp"}, step.args...)...)
		if code != step.code {
			t.Errorf("tfg mcp %v ended with %d, want %d: %s%s", step.args, code, step.code, out, errOut)
		}
		if (code == cli.ExitOK) != (errOut == "") || code != cli.ExitOK && out != "" {
			t.Errorf("tfg mcp %v: an answer goes to one stream and a refusal to the other:\nout %q\nerr %q", step.args, out, errOut)
		}
		var got allowed
		_, report, _ := run(t, "mcp", "status", "--json")
		if err := json.Unmarshal([]byte(report), &got); err != nil {
			t.Fatalf("%v: %s", err, report)
		}
		if got.Read != step.want.Read || got.Act != step.want.Act || !slices.Equal(got.Folders, step.want.Folders) {
			t.Errorf("after tfg mcp %v the settings are %+v, want %+v", step.args, got, step.want)
		}
	}
}

// TestTheTextForEveryAssistantAppStartsThisProgram reads what a person pastes the
// way the app would, with a path that has everything in it a path can have.
func TestTheTextForEveryAssistantAppStartsThisProgram(t *testing.T) {
	const windows = `C:\Program Files\it's "here"\tfg.exe`
	const unix = "/opt/it's \"here\"/\x7f tfg"
	apps := assistants.Apps()
	if len(apps) < 9 {
		t.Fatalf("only %d apps", len(apps))
	}
	for _, app := range apps {
		for goos, exe := range map[string]string{"windows": windows, "darwin": unix, "linux": unix} {
			text := app.Setup(assistants.Program(exe, goos), goos)
			var command string
			var args []string
			switch {
			case app.Way() != assistants.AddToFile:
				if !strings.HasSuffix(text, " mcp") {
					t.Errorf("%s: %q does not end with the word that starts the server", app.ID, text)
				}
				continue
			case strings.HasSuffix(app.File, ".toml"):
				m := regexp.MustCompile(`(?s)^\[mcp_servers\.testing-files-generator\]\ncommand = (".*")\nargs = (\[.*\])$`).FindStringSubmatch(text)
				if m == nil || strings.Contains(text, "\x7f") {
					t.Fatalf("%s: not the table Codex reads, or a character TOML forbids: %q", app.ID, text)
				}
				// A TOML basic string of these characters is a JSON string.
				if err := json.Unmarshal([]byte(m[1]), &command); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(m[2]), &args); err != nil {
					t.Fatal(err)
				}
			default:
				var file struct {
					Servers map[string]struct {
						Command string
						Args    []string
					} `json:"mcpServers"`
				}
				if err := json.Unmarshal([]byte(text), &file); err != nil {
					t.Fatalf("%s: %v: %s", app.ID, err, text)
				}
				command, args = file.Servers["testing-files-generator"].Command, file.Servers["testing-files-generator"].Args
			}
			if command != exe || !slices.Equal(args, []string{"mcp"}) {
				t.Errorf("%s on %s starts %q %q, want %q mcp", app.ID, goos, command, args, exe)
			}
		}
	}
	for exe, want := range map[string][]string{
		"/home/a/.npm/_npx/3f2a/node_modules/x/tfg":                       {"npx", "-y", "testing-files-generator"},
		"/home/a/.cache/uv/archive-v0/9c/bin/tfg":                         {"uvx", "--from", "testing-files-generator", "tfg"},
		"/usr/local/lib/node_modules/testing-files-generator/bin/tfg":     {"/usr/local/lib/node_modules/testing-files-generator/bin/tfg"},
		`C:\Users\a\AppData\Local\npm-cache\_npx\3f\node_modules\tfg.exe`: {"cmd", "/c", "npx", "-y", "testing-files-generator"},
	} {
		goos := "linux"
		if strings.Contains(exe, `\`) {
			goos = "windows"
		}
		if got := assistants.Program(exe, goos); !slices.Equal(got, want) {
			t.Errorf("%s is started as %q, want %q", exe, got, want)
		}
	}
}

// TestTheServerCommandSaysWhatItIsToAPersonWhoTypesIt covers the one command that
// waits for another program: started with nobody on the other end it explains
// itself instead of standing there.
func TestTheServerCommandSaysWhatItIsToAPersonWhoTypesIt(t *testing.T) {
	setHome(t, t.TempDir())
	nobody, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	was := os.Stdin
	os.Stdin = nobody
	t.Cleanup(func() { os.Stdin = was; _ = nobody.Close() })
	code, out, errOut := run(t, "mcp")
	if code != cli.ExitUsage || out != "" || !strings.Contains(errOut, "tfg mcp config") {
		t.Errorf("exit %d, out %q, err %q", code, out, errOut)
	}
}
