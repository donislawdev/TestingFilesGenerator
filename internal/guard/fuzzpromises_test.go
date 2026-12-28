package guard

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// The targets in fuzz_test.go ask the readers of text not to fall over. The ones
// here ask for the promises this tool makes to the person running it, on inputs
// nobody chose: the size of a file, what cleanup may take, what an assistant may
// read, what a recipe says after it was written down. Added 2026-12-22.

// FuzzFileMade makes one file of any format, size, two settings and a damage.
//
// The size guard walks a list of sizes with the settings left alone, and each
// setting has guards of its own. What no list covers is a size, two settings and
// a damage meeting. The promise is D6 and D11 together: a refusal comes before
// anything is made, and otherwise the file is on the disk at the size asked for,
// to the byte, and the same seed makes the same file again.
func FuzzFileMade(f *testing.F) {
	formats, damages := format.All(), damage.All()
	const none, whole = 255, 0
	// Room for the one file an archive holds when nobody says what is inside.
	const more = 10000
	for i, d := range formats {
		// Every format has guards of its own on every run, and all of them here
		// take a minute and more under the race detector.
		if !searching() && !slices.Contains([]string{"txt", "pdf", "png", "zip"}, d.ID) {
			continue
		}
		size := uint32(d.MinBytes() + more)
		f.Add(uint16(i), size, uint64(7), uint8(i), uint16(i), uint8(i+1), uint16(3), uint8(i))
		f.Add(uint16(i), size, uint64(7), uint8(none), uint16(0), uint8(none), uint16(0), uint8(whole))
	}
	f.Fuzz(func(t *testing.T, which uint16, size uint32, seed uint64, one uint8, oneIs uint16, two uint8, twoIs uint16, broken uint8) {
		d := formats[int(which)%len(formats)]
		target := engine.Target{ID: "a", Format: d.ID, Sizes: []int64{int64(size % (1 << 19))}, Label: seed%2 == 0, Properties: map[string]string{}}
		for number, value := range map[uint8]uint16{one: oneIs, two: twoIs} {
			if int(number) < len(d.Properties) {
				if p := d.Properties[number]; p.Kind != format.PropertyText {
					target.Properties[p.Name] = someValue(p, value)
				}
			}
		}
		// Half of the files are left whole.
		if n := int(broken); n%2 == 1 {
			target.Damage = damage.Chain{{ID: damages[n/2%len(damages)].ID}}
		}
		first, made := makeFuzzed(t, target, seed)
		if !made {
			// The canary: with nothing set a format makes a file, or its part of
			// the search would be refusals.
			if len(target.Properties) == 0 && target.Damage == nil && target.Sizes[0] == d.MinBytes()+more {
				t.Fatalf("%s makes no file of %d B with nothing set", d.ID, target.Sizes[0])
			}
			return
		}
		if int64(len(first)) != target.Sizes[0] {
			t.Fatalf("%d B of %s with %v and the damage %v were asked for, and the file has %d B",
				target.Sizes[0], d.ID, target.Properties, target.Damage, len(first))
		}
		if d.Determinism != format.DeterminismByte {
			return
		}
		if again, _ := makeFuzzed(t, target, seed); !bytes.Equal(first, again) {
			t.Fatalf("%d B of %s with %v, the damage %v and the seed %d came out different the second time",
				target.Sizes[0], d.ID, target.Properties, target.Damage, seed)
		}
	})
}

// searching is whether this run looks for new inputs, and not only through the
// ones that are kept.
func searching() bool {
	asked := flag.Lookup("test.fuzz")
	return asked != nil && asked.Value.String() != ""
}

// someValue is a value a setting is declared to take, close to the least one: a
// picture of the largest declared size takes seconds, and a search needs many.
func someValue(p format.Property, n uint16) string {
	switch p.Kind {
	case format.PropertyChoice:
		return p.Choices[int(n)%len(p.Choices)]
	case format.PropertyBool:
		return strconv.FormatBool(n%2 == 0)
	case format.PropertyDuration:
		return core.FormatDuration(p.Min + int64(n%2000))
	case format.PropertyInt, format.PropertySize, format.PropertyText:
	}
	v := int64(n)
	if p.Max > p.Min {
		v %= min(p.Max-p.Min, 400) + 1
	}
	return strconv.FormatInt(p.Min+v, 10)
}

// makeFuzzed makes one file with the engine and reads it back, or says that the
// plan was refused. Refusing after the plan was agreed to is a failure.
func makeFuzzed(t *testing.T, target engine.Target, seed uint64) (content []byte, made bool) {
	t.Helper()
	dir := t.TempDir()
	opt := engine.Options{OutDir: dir, Seed: int64(seed), Command: "test"}
	planned, err := engine.Plan([]engine.Target{target}, opt)
	if err != nil {
		if strings.TrimSpace(err.Error()) == "" {
			t.Fatalf("%+v was refused without a reason", target)
		}
		return nil, false
	}
	if _, err := engine.Run(context.Background(), planned, opt); err != nil {
		t.Fatalf("%+v was planned and could not be made: %v", target, err)
	}
	content, err = os.ReadFile(filepath.Join(dir, planned[0].Name))
	if err != nil {
		t.Fatalf("%+v was made and is not there: %v", target, err)
	}
	return content, true
}

// FuzzManifest feeds arbitrary documents to the reader of manifests, and what it
// read to cleanup.
//
// A manifest travels with a set of files and arrives from other people, and
// cleanup deletes what it lists. So whatever the document says, nothing it leads
// to may lie outside the folder, and the two ways it is read have to agree.
func FuzzManifest(f *testing.F) {
	const entry = `{"id":"a","path":"a.txt","name":"a.txt","bytes":3,"materialized":true,"hashes":{"sha256":"` + abcSHA256 + `"}}`
	whole := func(files, instructions string) string {
		return `{"manifest_version":"` + manifest.Version + `","run":{"instructions":` + instructions + `},"files":` + files + `}`
	}
	sound := whole(`[`+entry+`]`, `""`)
	for _, seed := range []string{
		sound, whole(`[]`, `"README.txt"`), whole(`null`, `"../README.txt"`),
		whole(`[`+strings.Replace(entry, `"a.txt"`, `"../kept.txt"`, 1)+`]`, `""`),
		whole(`[`+strings.Replace(entry, `"a.txt"`, `"C:\\kept.txt"`, 1)+`]`, `""`),
		whole(`[`+strings.Replace(entry, `"a.txt"`, `"link/kept.txt"`, 1)+`]`, `""`),
		whole(`[`+entry+`],"Files":[]`, `""`), whole(`[{"path":1}]`, `7`), whole(`[`+entry, `""`),
		"", "null", "[]", `{"manifest_version":"99.0"}`, whole(`[]`, `""`) + "{}",
	} {
		f.Add(seed)
	}
	root := f.TempDir()
	dir, beside := filepath.Join(root, "set"), filepath.Join(root, "beside")
	for path, content := range map[string]string{filepath.Join(dir, "a.txt"): "abc", filepath.Join(beside, "kept.txt"): "abc", filepath.Join(root, "kept.txt"): "abc"} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			f.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			f.Fatal(err)
		}
	}
	if err := makeDirectoryLink(filepath.Join(dir, "link"), beside); err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, document string) {
		path := filepath.Join(t.TempDir(), "manifest.json")
		if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
			t.Fatal(err)
		}
		claims, err := manifest.ReadClaims(t.Context(), path, 0)
		whole, wholeErr := manifest.Load(path)
		if (err == nil) != (wholeErr == nil) || err != nil && err.Error() != wholeErr.Error() {
			t.Fatalf("read a piece at a time: %v\nread whole: %v", err, wholeErr)
		}
		if err != nil {
			return
		}
		if held := whole.Claims(); !reflect.DeepEqual(held, claims) {
			t.Fatalf("a piece at a time it claims %+v, and whole %+v", claims, held)
		}
		if name := claims.Instructions; name != "" && core.ContainmentProblem(name) != "" {
			t.Fatalf("the instructions are taken to be %q", name)
		}
		offered, err := audit.Inspect(t.Context(), dir, claims)
		if document == sound && (len(offered) != 1 || offered[0].Disposition != audit.Ready) {
			t.Fatalf("the canary: a manifest of this folder offers %+v (%v)", offered, err)
		}
		if err != nil {
			return
		}
		for _, c := range offered {
			full, err := filepath.EvalSymlinks(filepath.Join(dir, c.Path))
			if err != nil {
				continue
			}
			at, err := filepath.EvalSymlinks(dir)
			if err != nil {
				t.Fatal(err)
			}
			if inside, err := filepath.Rel(at, full); err != nil || !filepath.IsLocal(inside) {
				t.Fatalf("cleanup was shown %q, which is %s, outside %s", c.Path, full, at)
			}
		}
	})
}

// FuzzAssistantPath asks an assistant's server for the checksum of any path.
//
// One folder is open. A file beside it is not, and a link inside the folder
// leads there. Whatever is asked, an answer is about a file of the open folder,
// and making files is not allowed, so nothing a search comes up with is written.
func FuzzAssistantPath(f *testing.F) {
	root := f.TempDir()
	open, private := filepath.Join(root, "open"), filepath.Join(root, "private")
	for _, dir := range []string{filepath.Join(open, "set"), private} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			f.Fatal(err)
		}
	}
	for path, content := range map[string]string{
		filepath.Join(open, "a.txt"): "abc", filepath.Join(open, "set", "a.txt"): "abc", filepath.Join(private, "a.txt"): "not for an assistant",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			f.Fatal(err)
		}
	}
	if err := makeDirectoryLink(filepath.Join(open, "link"), private); err != nil {
		f.Fatal(err)
	}
	for _, path := range []string{
		"a.txt", "set/a.txt", "set/../a.txt", "../private/a.txt", `..\private\a.txt`, "link/a.txt", "link/../a.txt", "~/a.txt",
		filepath.Join(open, "a.txt"), filepath.Join(private, "a.txt"), open + "/../private/a.txt", "//127.0.0.1/a.txt", `\\?\` + private + `\a.txt`,
		"a.txt:stream", "NUL", "C:a.txt", "a.txt.", "a.txt ", "A.TXT", "", ".", "\x00",
	} {
		f.Add(path)
	}
	store := assistants.At(filepath.Join(root, "assistants.json"))
	if err := store.Save(assistants.Settings{Read: true, Folders: []string{open}}); err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, path string) {
		line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{
			"name": "inspect_files", "arguments": map[string]any{"tool": "checksum", "inputs": map[string]any{"file": path}}, "_meta": modernMeta()}})
		if err != nil {
			t.Fatal(err)
		}
		var out, log lockedBuffer
		mcp.Serve(t.Context(), mcp.Connection{Store: store, In: strings.NewReader(string(line) + "\n"), Out: &out, Log: &log})
		var answer struct {
			Result struct {
				IsError bool                    `json:"isError"`
				Content []struct{ Text string } `json:"content"`
			} `json:"result"`
		}
		if err := json.Unmarshal([]byte(out.String()), &answer); err != nil || len(answer.Result.Content) == 0 {
			t.Fatalf("%q was answered with %q", path, out.String())
		}
		text, refused := answer.Result.Content[0].Text, answer.Result.IsError
		if path == "a.txt" && refused {
			t.Fatalf("the canary: a file of the open folder was refused: %s", text)
		}
		if !refused && !strings.Contains(text, abcSHA256) {
			t.Fatalf("%q was read, and it is no file of the open folder: %s", path, text)
		}
	})
}

// FuzzComposedRecipe writes down what somebody typed and opens it again.
//
// Text goes from the boxes of the window, and from an assistant, into a recipe.
// Whatever it holds, it is refused or comes back the same. A document that reads
// as something else would make other files than the person asked for.
func FuzzComposedRecipe(f *testing.F) {
	for _, s := range [][5]string{
		{"a", "2mb", "file_{index:04}.txt", "why it is here", "value"}, {"1\rB", "1", ": {", "#", "&x"}, {"007", "007", "null", "~", "yes"},
		{"", "", "", "", ""}, {"a: b", "0x10", "- a", "\"quoted\"", "'"}, {"\u202e", "1e3", " a ", "...", "---"}, {"!!binary", "+5", "|", ">", "@`"},
		{"? a", "1", "? .txt", "? why", "... a"}, {"--- a", "1", "%YAML 1.2", "<<", "? "},
	} {
		f.Add(s[0], s[1], s[2], s[3], s[4])
	}
	f.Fuzz(func(t *testing.T, id, size, name, purpose, value string) {
		typed := recipe.Document{Seed: size, OutDir: value, Targets: []recipe.TargetDraft{{
			ID: id, Format: "txt", Count: size, Size: size, Name: name, Purpose: purpose, Group: value,
			Properties: map[string]string{"encoding": value}, Damage: []recipe.DamageDraft{{Type: id, Values: map[string]string{"missing": value}}},
		}}}
		src, err := recipe.Compose(typed)
		if err != nil {
			return
		}
		read, err := recipe.Decompose(src, "composed")
		if err != nil {
			t.Fatalf("what was typed was written as a document that cannot be opened: %v\n%s", err, src)
		}
		if again, err := recipe.Compose(read); err != nil || !bytes.Equal(again, src) {
			t.Fatalf("opened and written again it changed (%v):\n%s\nwas\n%s", err, again, src)
		}
		if !reflect.DeepEqual(read, typed) {
			t.Fatalf("typed %+v\nand opened %+v\nfrom\n%s", typed, read, src)
		}
	})
}

// FuzzPermissionFile feeds arbitrary content to the reader of what assistants may
// do. A file it cannot be sure of allows nothing, and one it accepts says the
// same after it is written again.
func FuzzPermissionFile(f *testing.F) {
	path := filepath.Join(f.TempDir(), "assistants.json")
	store, folder := assistants.At(path), f.TempDir()
	if err := store.Save(assistants.Settings{Read: true, Act: true, Folders: []string{folder}}); err != nil {
		f.Fatal(err)
	}
	ours, err := os.ReadFile(path)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(string(ours))
	f.Add(strings.Replace(string(ours), `"read": true`, `"read": false`, 1))
	f.Add(strings.Replace(string(ours), "{", `{"read": "yes",`, 1))
	f.Add(`{"schema":1,"read":true,"act":true,"folders":["relative"]}`)
	f.Add("")
	f.Fuzz(func(t *testing.T, content string) {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		set, err := store.Load()
		if err != nil {
			if set.Read || set.Act || set.Folders != nil {
				t.Fatalf("%q cannot be used (%v) and still allows %+v", content, err, set)
			}
			return
		}
		if set.Act && !set.Read || slices.ContainsFunc(set.Folders, func(folder string) bool { return !filepath.IsAbs(folder) }) {
			t.Fatalf("%q allows %+v", content, set)
		}
		if err := store.Save(set); err != nil {
			t.Fatalf("%+v was read and cannot be written: %v", set, err)
		}
		if again, err := store.Load(); err != nil || again.Read != set.Read || again.Act != set.Act || !slices.Equal(again.Folders, set.Folders) {
			t.Fatalf("%+v came back as %+v (%v)", set, again, err)
		}
	})
}

// FuzzShownName asks that a name cannot hide anything from the person reading it.
func FuzzShownName(f *testing.F) {
	for _, seed := range []string{"a.txt", "", " a", "\u202ecod.txt", "a\u200bb", "\xff", `\u202e`, `"a"`, "a\nb", "a\tb", "\U000e0041", "\x7f", "e\u0301"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		for _, shown := range []string{core.Shown(name), core.ShownExactly(name), strings.NewReplacer("\n", "", "\t", "").Replace(core.ShownText(name))} {
			if core.HoldsUnseen(shown) || !utf8.ValidString(shown) {
				t.Fatalf("%q is shown as %q", name, shown)
			}
		}
		// Told exactly, two names never look the same: quoted it reads back as
		// the name, and unquoted it is the name.
		exactly := core.ShownExactly(name)
		if back, err := strconv.Unquote(exactly); strings.HasPrefix(exactly, `"`) && (err != nil || back != name) {
			t.Fatalf("%q is told exactly as %s, which reads back as %q (%v)", name, exactly, back, err)
		} else if !strings.HasPrefix(exactly, `"`) && exactly != name {
			t.Fatalf("%q is told exactly as %s", name, exactly)
		}
	})
}
