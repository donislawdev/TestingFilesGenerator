package guard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/apitest"
)

// A file of the formats multipart and json-base64 is the whole body of a
// request, and its entry names the header it goes under - a form body's
// carries the boundary its bytes are cut at. Every kit sends it as it is under
// that header, with POST as well as PUT, while the other files of the same
// manifest still go in a form. An entry naming no header a line can carry,
// or one of spaces alone, is left out and named, never sent under one made up.
//
// curl is run against a server here. The other kits are read the way their
// tools read them, and all five were run against a server with
// tools/probes/uploadecho/realkits.py, with POST and with PUT - Bruno's on
// 2026-12-21, the others on 2026-12-16.

// bodyEntry is one file of the guard's manifest of request bodies.
type bodyEntry struct {
	disk, format, header, content string
}

const bodyHeader = "multipart/form-data; boundary=tfg-guard-7f3a"

func bodyEntries() []bodyEntry {
	return []bodyEntry{
		{disk: "body.multipart", format: "multipart", header: bodyHeader,
			content: "--tfg-guard-7f3a\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.png\"\r\n\r\nPNG\r\n--tfg-guard-7f3a--\r\n"},
		{disk: "plain.txt", format: "txt", content: "a plain file of the guard\n"},
		{disk: "upload.json", format: "json-base64", header: "application/json", content: `{"filename":"a.pdf","file":"JVBERi0x"}`},
		{disk: "bare.multipart", format: "multipart", content: "--x--\r\n"},
		{disk: "split.json", format: "json-base64", header: "application/json\r\nX-Injected: 1", content: `{"file":""}`},
		{disk: "blank.json", format: "json-base64", header: "  ", content: `{"file":""}`},
	}
}

// bodySet writes the files and their manifest.
func bodySet(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	m := manifest.New("tfg", "guard", "apibody", "", 1, runtime.GOOS, runtime.GOARCH)
	for i, e := range bodyEntries() {
		if err := os.WriteFile(filepath.Join(dir, e.disk), []byte(e.content), 0o644); err != nil {
			t.Fatal(err)
		}
		f := manifest.File{
			ID: apiID(i), Path: e.disk, Name: e.disk, Materialized: true, Bytes: int64(len(e.content)),
			Format: e.format, Expected: manifest.Expected{Outcome: manifest.OutcomeAccept},
		}
		if e.header != "" {
			f.Properties = map[string]any{"content_type": e.header}
		}
		m.Add(f)
	}
	path := filepath.Join(dir, "manifest.json")
	if err := m.Save(path); err != nil {
		t.Fatal(err)
	}
	return path
}

// bodyRequest is one request the guard's server got.
type bodyRequest struct {
	method, header string
	body           []byte
}

// asBody says whether a request carried want as its whole body under header.
func (a bodyRequest) asBody(want, header string) error {
	switch {
	case a.method != http.MethodPost:
		return fmt.Errorf("sent with %s", a.method)
	case a.header != header:
		return fmt.Errorf("sent under %q", a.header)
	case string(a.body) != want:
		return fmt.Errorf("sent as %d bytes that are not the file's %d", len(a.body), len(want))
	}
	return nil
}

func TestARequestBodyGoesAsItIsUnderItsOwnHeader(t *testing.T) {
	entries := bodyEntries()
	// The canary: a file sent inside a form is not taken for one sent as the
	// body, so the check below can fail.
	form := bodyRequest{method: http.MethodPost, header: "multipart/form-data; boundary=x", body: []byte("--x\r\n\r\n" + entries[1].content + "\r\n--x--\r\n")}
	if form.asBody(entries[1].content, entries[1].header) == nil {
		t.Fatal("a file sent in a form reads as one sent as the body, so the check below would pass a kit that wraps a body in a form")
	}
	manifestPath := bodySet(t)
	out := t.TempDir()
	for _, target := range []string{"postman", "bruno", "k6", "jmeter"} {
		k := kitJSON(t, manifestPath, "--url", "http://127.0.0.1:9/upload", "--target", target, "--output", out)
		if err := kitLeavesOutTheBodiesWithNoHeader(k); err != nil {
			t.Errorf("the %s kit %v", target, err)
		}
		if target == "bruno" {
			if err := brunoSendsBodies(k.Files[0]); err != nil {
				t.Errorf("the bruno kit %v", err)
			}
			continue
		}
		body, err := os.ReadFile(k.Files[0])
		if err != nil {
			t.Fatal(err)
		}
		switch target {
		case "postman":
			err = postmanSendsBodies(body)
		case "k6":
			err = k6SendsBodies(body)
			if err == nil {
				err = nodeChecks(t, body)
			}
		default:
			err = jmeterSendsBodies(body, k.Files[1])
		}
		if err != nil {
			t.Errorf("the %s kit %v", target, err)
		}
	}
	curlSendsBodies(t, manifestPath)
}

// kitLeavesOutTheBodiesWithNoHeader holds what a kit said to the three
// entries no header can be sent from: left out and named, and the other three
// in it.
func kitLeavesOutTheBodiesWithNoHeader(k apitest.Kit) error {
	want := []string{"bare.multipart", "split.json", "blank.json"}
	if k.Requests != 3 || !slices.Equal(k.LeftOut.NoHeader, want) {
		return fmt.Errorf("holds %d requests and leaves out %q for want of a header, want 3 and %q", k.Requests, k.LeftOut.NoHeader, want)
	}
	return nil
}

// postmanSendsBodies reads the collection the way Newman does: the two bodies
// as a file under their header with POST, the text file as the one file part
// of a form, under the field file.
func postmanSendsBodies(collection []byte) error {
	var c struct {
		Item []struct {
			Name    string `json:"name"`
			Request struct {
				Method string `json:"method"`
				Header []struct {
					Key, Value string
				} `json:"header"`
				Body struct {
					Mode string `json:"mode"`
					File *struct {
						Src string `json:"src"`
					} `json:"file"`
					FormData []struct {
						Key, Type, Src string
					} `json:"formdata"`
				} `json:"body"`
			} `json:"request"`
		} `json:"item"`
	}
	if err := json.Unmarshal(collection, &c); err != nil {
		return err
	}
	if len(c.Item) != 3 {
		return fmt.Errorf("holds %d requests, want 3", len(c.Item))
	}
	for i, e := range bodyEntries()[:3] {
		r := c.Item[i].Request
		header := ""
		for _, h := range r.Header {
			if h.Key == "Content-Type" {
				header = h.Value
			}
		}
		raw := r.Body.Mode == "file" && r.Body.File != nil && strings.HasSuffix(r.Body.File.Src, e.disk) && header == e.header
		form := r.Body.Mode == "formdata" && len(r.Body.FormData) == 1 && r.Body.FormData[0].Key == "file" &&
			r.Body.FormData[0].Type == "file" && strings.HasSuffix(r.Body.FormData[0].Src, e.disk)
		if r.Method != http.MethodPost || raw != (e.header != "") || form != (e.header == "") {
			return fmt.Errorf("sends %s with %s as %s under %q", e.disk, r.Method, r.Body.Mode, header)
		}
	}
	return nil
}

// k6SendsBodies reads the script: a case marked as a body for each of the two
// and not for the text file, and the branch that sends one as it is.
func k6SendsBodies(script []byte) error {
	s := string(script)
	if !strings.Contains(s, "  const res = body\n    ? http.post(url, files[at], { headers: Object.assign({ 'Content-Type': media }, auth)") {
		return errors.New("has no branch that sends a file as the whole body")
	}
	for i, e := range bodyEntries()[:3] {
		line := ""
		for _, l := range strings.Split(s, "\n") {
			if strings.HasPrefix(l, `["`+apiID(i)+`"`) {
				line = l
			}
		}
		marked := strings.HasSuffix(line, ", 1],")
		if line == "" || marked != (e.header != "") || (e.header != "" && !strings.Contains(line, `"`+e.header+`"`)) {
			return fmt.Errorf("lists %s as %q", e.disk, line)
		}
	}
	return nil
}

// jmeterSendsBodies reads the list and the plan: no form field for the two
// bodies and their header as the type, the field for the text file, and a
// sampler that makes a form only where its line names a field.
func jmeterSendsBodies(list []byte, planPath string) error {
	lines := strings.Split(strings.TrimSuffix(string(list), "\n"), "\n")
	if len(lines) != 3 {
		return fmt.Errorf("lists %d files, want 3", len(lines))
	}
	for i, e := range bodyEntries()[:3] {
		fields, err := tsvFields(lines[i])
		if err != nil {
			return err
		}
		want := []string{e.header, ""}
		if e.header == "" {
			want = []string{"text/plain", "file"}
		}
		if len(fields) != 5 || !strings.HasSuffix(fields[1], e.disk) || !slices.Equal([]string{fields[2], fields[4]}, want) {
			return fmt.Errorf("lists %s as %q", e.disk, fields)
		}
	}
	plan, err := os.ReadFile(planPath)
	if err != nil {
		return err
	}
	for _, part := range []string{`<boolProp name="HTTPSampler.DO_MULTIPART_POST">false</boolProp>`, `<stringProp name="File.paramname">${param}</stringProp>`, `label,path,media,expect,param`} {
		if !strings.Contains(string(plan), part) {
			return fmt.Errorf("plan lacks %s", part)
		}
	}
	return xmlReads(planPath)
}

// curlSendsBodies runs the curl kit against a server and holds each request
// to what its file is.
func curlSendsBodies(t *testing.T, manifestPath string) {
	curl := curlHere(t)
	var mu sync.Mutex
	var got []bodyRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("the guard's server could not read a request whole: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		mu.Lock()
		got = append(got, bodyRequest{method: r.Method, header: r.Header.Get("Content-Type"), body: raw})
		mu.Unlock()
	}))
	t.Cleanup(srv.Close)
	out := t.TempDir()
	k := kitJSON(t, manifestPath, "--url", srv.URL+"/upload", "--output", out)
	if err := kitLeavesOutTheBodiesWithNoHeader(k); err != nil {
		t.Errorf("the curl kit %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	run := exec.CommandContext(ctx, curl, "-K", filepath.Base(k.Files[0]))
	run.Dir = out
	if said, err := run.CombinedOutput(); err != nil {
		t.Fatalf("curl -K stopped: %v\n%s", err, said)
	}
	entries := bodyEntries()
	if len(got) != 3 {
		t.Fatalf("the server got %d requests, want 3", len(got))
	}
	for i, e := range entries[:3] {
		err := got[i].asBody(e.content, e.header)
		if e.header == "" && err == nil {
			t.Errorf("curl sent %s as the whole body, where it goes in a form", e.disk)
		}
		if e.header != "" && err != nil {
			t.Errorf("curl did not send %s as it is: %v", e.disk, err)
		}
	}
	if !strings.Contains(string(got[1].body), entries[1].content) || !strings.HasPrefix(got[1].header, "multipart/form-data; boundary=") {
		t.Errorf("curl did not send %s in a form: %q", entries[1].disk, got[1].header)
	}
}
