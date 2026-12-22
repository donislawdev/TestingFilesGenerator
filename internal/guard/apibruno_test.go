package guard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/goccy/go-yaml"

	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// The Bruno kit of tfg tool api-requests, docs/API-TESTING-2026-12-16.md
// section 12: a folder holding opencollection.yml and a YAML file a request.
// The guards read it with a YAML parser of their own rather than the Bruno
// CLI, which no runner has. What the CLI does with these files was measured
// with tools/probes/uploadecho/bruno.py and realkits.py.

// brunoRequest is the parts of one request file the guards ask about.
type brunoRequest struct {
	Info struct {
		Name string `yaml:"name"`
		Seq  int    `yaml:"seq"`
	} `yaml:"info"`
	HTTP struct {
		Method string `yaml:"method"`
		URL    string `yaml:"url"`
		Body   struct {
			Type string      `yaml:"type"`
			Data []brunoItem `yaml:"data"`
		} `yaml:"body"`
	} `yaml:"http"`
	Runtime struct {
		Assertions []struct {
			Operator string `yaml:"operator"`
			Value    string `yaml:"value"`
		} `yaml:"assertions"`
	} `yaml:"runtime"`
	Settings struct {
		FollowRedirects *bool `yaml:"followRedirects"`
		MaxRedirects    *int  `yaml:"maxRedirects"`
	} `yaml:"settings"`
}

// brunoItem is one part of a body: a field of a form, or the file sent as the
// whole body.
type brunoItem struct {
	Name        string   `yaml:"name"`
	Type        string   `yaml:"type"`
	Value       []string `yaml:"value"`
	FilePath    string   `yaml:"filePath"`
	ContentType string   `yaml:"contentType"`
}

// formFile is the path of the file a form field sends, and whether it sends
// one. A field that does not say it is a file sends the path as text.
func (d brunoItem) formFile() (string, bool) {
	if d.Type != "file" || len(d.Value) != 1 {
		return "", false
	}
	return d.Value[0], true
}

// brunoKit reads a collection the way the Bruno CLI finds one: its
// opencollection.yml, and every other .yml in the folder as a request, which
// it runs in the order of their seq. The names sort in that order too, so a
// person reading the folder sees the order of the run.
func brunoKit(dir string) ([]brunoRequest, error) {
	var collection map[string]any
	if err := yaml.Unmarshal(mustReadErr(filepath.Join(dir, "opencollection.yml")), &collection); err != nil {
		return nil, fmt.Errorf("opencollection.yml: %w", err)
	}
	if collection["opencollection"] == nil {
		return nil, errors.New("opencollection.yml does not say which version of the format it is")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var requests []brunoRequest
	for _, e := range entries {
		if e.Name() == "opencollection.yml" || !strings.HasSuffix(e.Name(), ".yml") {
			continue
		}
		raw := mustReadErr(filepath.Join(dir, e.Name()))
		if err := onlyPlainYAML(raw); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		var r brunoRequest
		if err := yaml.Unmarshal(raw, &r); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		if r.Info.Seq != len(requests)+1 {
			return nil, fmt.Errorf("%s is request %d of the run, and comes %d by its name", e.Name(), r.Info.Seq, len(requests)+1)
		}
		requests = append(requests, r)
	}
	return requests, nil
}

// onlyPlainYAML refuses a file holding, as it is, a character the kit writes
// only escaped: any control character but the line feed, DEL, C1, U+FEFF,
// U+FFFE, U+FFFF and the two line separators. Asked of the bytes rather than
// left to the parser, because the parser here takes C1 as it is and reads it
// back unchanged - so without this a kit that stopped escaping it would pass,
// while YAML 1.1 reads U+0085 as a line break and the YAML 1.2 stream does
// not hold the others at all.
func onlyPlainYAML(raw []byte) error {
	s := string(raw)
	if !utf8.ValidString(s) {
		return errors.New("is not UTF-8")
	}
	for i, r := range s {
		switch {
		case r == '\n', r >= 0x20 && r <= 0x7e:
		case r >= 0xa0 && r != 0x2028 && r != 0x2029 && r != 0xfeff && r != 0xfffe && r != 0xffff:
		default:
			return fmt.Errorf("holds U+%04X as it is at byte %d", r, i)
		}
	}
	return nil
}

// mustReadErr is a file's bytes, or none, which no reader takes for a
// collection.
func mustReadErr(path string) []byte {
	raw, err := os.ReadFile(path)
	if err != nil {
		return []byte("\x00")
	}
	return raw
}

// brunoSources is the path of every file a collection sends, from its folder.
func brunoSources(dir string) ([]string, error) {
	requests, err := brunoKit(dir)
	if err != nil {
		return nil, err
	}
	var src []string
	for _, r := range requests {
		if len(r.HTTP.Body.Data) != 1 {
			return nil, fmt.Errorf("%s sends %d files", r.Info.Name, len(r.HTTP.Body.Data))
		}
		d := r.HTTP.Body.Data[0]
		file, sent := d.formFile()
		switch {
		case r.HTTP.Body.Type == "multipart-form" && sent:
			src = append(src, file)
		case r.HTTP.Body.Type == "file":
			src = append(src, d.FilePath)
		default:
			return nil, fmt.Errorf("%s has a body of %q", r.Info.Name, r.HTTP.Body.Type)
		}
	}
	return src, nil
}

// brunoNames hold each character YAML takes in a stream only
// escaped - C0, DEL, C1, U+FEFF, U+FFFE, U+FFFF - and the two line separators
// of JavaScript, the quote and the backslash. Spelled as bytes, so no editor
// on the way turns an escape into the character.
var brunoNames = []string{
	"a\x01b\tc\nd\re", "del\x7f", "c1\xc2\x85\xc2\x9b", "bom\xef\xbb\xbf", "non\xef\xbf\xbe\xef\xbf\xbf",
	"sep\xe2\x80\xa8\xe2\x80\xa9", `q"uote`, `back\slash\`, "wiadomo\xc5\x9b\xc4\x87 \xe6\x97\xa5\xe6\x9c\xac", "{{tfg_url}}",
}

// The name of a file and the path it is read from are two things in a
// manifest, and the name is what a Bruno request is called. So every text a
// collection holds - a name the manifest gives, which no disk has to store -
// reads back through a YAML parser as exactly what was given, while the
// files themselves have plain names every system stores.
func TestABrunoKitHoldsEveryTextAsItWasGiven(t *testing.T) {
	// The canaries: a quote left unescaped breaks the file, and an escape
	// written twice reads back as other text.
	planted := t.TempDir()
	writeCollection(t, planted, "info:\n  name: \"f_0001 q\"uote\"\n  seq: 1\n")
	if _, err := brunoKit(planted); err == nil {
		t.Fatal("a request whose quote is not escaped reads as YAML, so a broken kit would pass the check below")
	}
	writeCollection(t, planted, "info:\n  name: \"a\xc2\x85b\"\n  seq: 1\n")
	if _, err := brunoKit(planted); err == nil {
		t.Fatal("a request holding U+0085 as it is reads as a plain one, so a kit that stopped escaping it would pass")
	}
	writeCollection(t, planted, "info:\n  name: \"a\\\\"+"u0085b\"\n  seq: 1\n")
	if got, err := brunoKit(planted); err != nil || len(got) != 1 || got[0].Info.Name == "a\xc2\x85b" {
		t.Fatalf("an escape written twice reads back as the character it stands for (%v), so the comparison below proves nothing", err)
	}

	dir := t.TempDir()
	m := manifest.New("tfg", "guard", "apibruno", "", 1, runtime.GOOS, runtime.GOARCH)
	for i, name := range brunoNames {
		disk := fmt.Sprintf("n%d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, disk), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
		m.Add(manifest.File{
			ID: apiID(i), Path: disk, Name: name, Materialized: true, Bytes: int64(len(name)), Format: "txt",
			Expected: manifest.Expected{Outcome: manifest.OutcomeAccept},
		})
	}
	manifestPath := filepath.Join(dir, "manifest.json")
	if err := m.Save(manifestPath); err != nil {
		t.Fatal(err)
	}
	k := kitJSON(t, manifestPath, "--url", "http://127.0.0.1:9/upload?a=b/c", "--target", "bruno", "--output", t.TempDir())
	requests, err := brunoKit(k.Files[0])
	if err != nil {
		t.Fatalf("the Bruno kit does not read as YAML: %v", err)
	}
	var got, want []string
	for _, r := range requests {
		got = append(got, r.Info.Name)
	}
	for i, name := range brunoNames {
		want = append(want, apiID(i)+" "+name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the requests are called\n  %q\nwhere the manifest names them\n  %q", got, want)
	}
}

// brunoSendsBodies reads the collection of the guard's request bodies: the
// two bodies as a file under their header with POST, the text file as the one
// file of a form, under the field file.
func brunoSendsBodies(dir string) error {
	// The canary: a field that names the path and not that it is a file is
	// a field of text, and the server would get the path rather than the file.
	if _, sent := (brunoItem{Name: "file", Value: []string{"a.txt"}}).formFile(); sent {
		return errors.New("a form field that does not say it is a file is read as one")
	}
	requests, err := brunoKit(dir)
	if err != nil {
		return err
	}
	if len(requests) != 3 {
		return fmt.Errorf("holds %d requests, want 3", len(requests))
	}
	for i, e := range bodyEntries()[:3] {
		r := requests[i].HTTP
		if len(r.Body.Data) != 1 {
			return fmt.Errorf("sends %d files for %s", len(r.Body.Data), e.disk)
		}
		d := r.Body.Data[0]
		raw := r.Body.Type == "file" && strings.HasSuffix(d.FilePath, "/"+e.disk) && d.ContentType == e.header
		file, sent := d.formFile()
		form := r.Body.Type == "multipart-form" && d.Name == "file" && sent && strings.HasSuffix(file, "/"+e.disk)
		if r.Method != "POST" || raw != (e.header != "") || form != (e.header == "") {
			return fmt.Errorf("sends %s with %s as %s under %q", e.disk, r.Method, r.Body.Type, d.ContentType)
		}
	}
	return nil
}

// brunoFollowsNone says whether every request of a collection takes a
// redirect as the answer.
func brunoFollowsNone(dir string) error {
	requests, err := brunoKit(dir)
	if err != nil {
		return err
	}
	if len(requests) == 0 {
		return errors.New("holds no request")
	}
	for _, r := range requests {
		s := r.Settings
		if s.FollowRedirects == nil || *s.FollowRedirects || s.MaxRedirects == nil || *s.MaxRedirects != 0 {
			return fmt.Errorf("%s lets the Bruno CLI follow a redirect", r.Info.Name)
		}
	}
	return nil
}

// writeCollection makes dir a collection of one request file holding body.
func writeCollection(t *testing.T, dir, body string) {
	t.Helper()
	for name, content := range map[string]string{"opencollection.yml": "opencollection: 1.0.0\n", "00001 f_0001.yml": body} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
