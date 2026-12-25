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

	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/shellquote"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/apitest"
)

// writeKit writes a kit through the registry, where the notes and a refusal
// keep their shape, into a folder of its own.
func writeKit(t *testing.T, manifestPath string, values map[string]string) (tool.Result, string, error) {
	t.Helper()
	d, err := tool.Get(apitest.RequestsID)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	all := map[string]string{"url": "http://127.0.0.1:8080/upload", "output": out}
	for k, v := range values {
		all[k] = v
	}
	r, err := d.Start(t.Context(), tool.Request{Inputs: map[string]string{apitest.InputManifest: manifestPath}, Values: all}, nil)
	return r, out, err
}

// The judge takes its statuses from its own settings: it cannot read them
// from what the requests print, where a line could come from the server as
// well. So a kit written with statuses of its own says which, beside the line
// that judges it and at the head of the kit, and a kit with the ones the
// judge takes by itself says nothing.
func TestAKitWithStatusesOfItsOwnSaysThemForTheJudge(t *testing.T) {
	manifestPath := apiSet(t, []apiFile{{disk: "a.txt", outcome: manifest.OutcomeReject}})
	r, _, err := writeKit(t, manifestPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The canary: the line that judges is there, so an absence below is
	// the absence of the statuses and not of every note about judging.
	if noteItems(r, "judge") == nil {
		t.Fatalf("a curl kit says no line that judges it, so nothing below is about that line: %+v", r.Notes)
	}
	if items := noteItems(r, "statuses"); items != nil {
		t.Errorf("a kit with the statuses the judge takes by itself names them anyway: %v", items)
	}
	r, out, err := writeKit(t, manifestPath, map[string]string{"reject": "400,409"})
	if err != nil {
		t.Fatal(err)
	}
	// In quotes where the terminal needs them: PowerShell takes a bare
	// 400,409 for two arguments.
	refused := "--reject " + shellquote.Quote("400,409", shellquote.For(runtime.GOOS))
	want := []string{"--accept 2xx", refused}
	if items := noteItems(r, "statuses"); !slices.Equal(items, want) {
		t.Errorf("a kit with 409 among its refusals names %v for the judge, want %v", items, want)
	}
	kit, err := os.ReadFile(filepath.Join(out, "manifest-api.curl"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(kit), " results.txt --accept 2xx "+refused+"\n") {
		t.Errorf("the head of the curl kit does not name its statuses for the judge:\n%s", kit)
	}
}

// k6 and Newman follow a redirect by default, and the page it leads to would
// then answer for the upload: a 302 to a page of 200 would take a refused file
// as accepted. Every kit takes the status of the upload itself. curl follows
// none unless asked, and JMeter's plan says so in its sampler.
func TestEveryKitTakesARedirectAsTheAnswer(t *testing.T) {
	manifestPath := apiSet(t, []apiFile{{disk: "a.txt", outcome: manifest.OutcomeAccept}})
	followsNone := func(collection []byte) bool {
		var c struct {
			Behavior map[string]any `json:"protocolProfileBehavior"`
		}
		return json.Unmarshal(collection, &c) == nil && c.Behavior["followRedirects"] == false
	}
	// The canary: a collection without the setting is not taken for one
	// that has it.
	if followsNone([]byte(`{"info":{},"item":[]}`)) {
		t.Fatal("a collection without protocolProfileBehavior reads as following no redirect, so the check below would pass anything")
	}
	_, out, err := writeKit(t, manifestPath, map[string]string{"target": "postman"})
	if err != nil {
		t.Fatal(err)
	}
	collection, err := os.ReadFile(filepath.Join(out, "manifest-api.postman_collection.json"))
	if err != nil || !followsNone(collection) {
		t.Errorf("the Postman collection lets Newman follow a redirect (%v)", err)
	}
	// The same for Bruno: a collection whose request has no settings is not
	// taken for one that follows none.
	planted := t.TempDir()
	writeCollection(t, planted, "info:\n  name: \"f_0001\"\n  seq: 1\n")
	if brunoFollowsNone(planted) == nil {
		t.Fatal("a Bruno request without settings reads as following no redirect, so the check below would pass anything")
	}
	_, out, err = writeKit(t, manifestPath, map[string]string{"target": "bruno"})
	if err != nil {
		t.Fatal(err)
	}
	if err := brunoFollowsNone(filepath.Join(out, "manifest-api-bruno")); err != nil {
		t.Errorf("the Bruno collection %v", err)
	}
	_, out, err = writeKit(t, manifestPath, map[string]string{"target": "k6"})
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(filepath.Join(out, "manifest-api.k6.js"))
	if err != nil || !strings.Contains(string(script), "export const options = {\n") || !strings.Contains(string(script), "\n  maxRedirects: 0,\n") {
		t.Errorf("the options of the k6 script let k6 follow a redirect (%v)", err)
	}
}

// What a kit tool cannot hold is looked for in the path as the kit holds it,
// from the kit's folder, so a folder on the way counts as much as the name.
// And when nothing is left to send, the refusal names the reason and the first
// file, since no kit is written whose notes would.
func TestAKitLooksAtThePathItHoldsAndARefusalNamesWhy(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "{{tfg_url}}")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	set := apiSet(t, []apiFile{{disk: "a.txt", outcome: manifest.OutcomeAccept}})
	for _, name := range []string{"a.txt", "manifest.json"} {
		if err := os.Rename(filepath.Join(filepath.Dir(set), name), filepath.Join(folder, name)); err != nil {
			t.Fatal(err)
		}
	}
	manifestPath := filepath.Join(folder, "manifest.json")

	// The canary: curl holds any path, so the same file goes into its kit.
	if r, _, err := writeKit(t, manifestPath, nil); err != nil {
		t.Fatalf("curl, which holds any path, refused the file: %v", err)
	} else if items := noteItems(r, "requests"); !slices.Equal(items, []string{"1"}) {
		t.Fatalf("the curl kit holds %v requests, want 1", items)
	}
	_, _, err := writeKit(t, manifestPath, map[string]string{"target": "postman"})
	var none *apitest.NothingToSendError
	if !errors.As(err, &none) {
		t.Fatalf("Postman, which puts a variable in place of {{tfg_url}} on the way to the file, wrote a kit: %v", err)
	}
	if none.Reason != "cannot_carry" || none.Count != 1 || none.First != "a.txt" ||
		!strings.Contains(err.Error(), "1 of them has a path or an id the file of this tool cannot hold as it is: a.txt") {
		t.Errorf("the refusal does not name the reason and the file: %+v\n%v", none, err)
	}
}

// A run line is pasted into a terminal, and the name of a manifest may hold
// what a shell reads as code. Every name outside a short list is quoted, by the
// rule of the window's Copy command (internal/shellquote).
func TestARunLineQuotesWhatAShellWouldRead(t *testing.T) {
	set := apiSet(t, []apiFile{{disk: "a.txt", outcome: manifest.OutcomeAccept}})
	program, quoted := "curl", `'it'\''s $HOME-api.curl'`
	if runtime.GOOS == "windows" {
		program, quoted = "curl.exe", `'it''s $HOME-api.curl'`
	}
	cases := []struct{ manifest, want string }{
		// The canary: a plain name stays as it is.
		{"manifest.json", program + " -K manifest-api.curl > results.txt"},
		{"it's $HOME.json", program + " -K " + quoted + " > results.txt"},
	}
	for _, c := range cases {
		manifestPath := filepath.Join(filepath.Dir(set), c.manifest)
		if err := os.Rename(set, manifestPath); err != nil {
			t.Fatal(err)
		}
		set = manifestPath
		r, _, err := writeKit(t, manifestPath, nil)
		if err != nil {
			t.Fatal(err)
		}
		if items := noteItems(r, "run"); !slices.Equal(items, []string{c.want}) {
			t.Errorf("the run line for %q is %v, want %q", c.manifest, items, c.want)
		}
	}
}
