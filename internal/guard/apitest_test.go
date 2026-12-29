package guard

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/apitest"
)

// The request kits of tfg tool api-requests, docs/API-TESTING-2026-12-16.md
// section 10. What matters most is said by somebody else: curl sends every
// file of a kit to a server of the guard's own, and the server says what
// arrived. The server listens on this machine only, in this test only - the
// program itself opens no connection (D16), which clinetwork_test.go holds.

// apiFile is one file of a manifest the kits are written from: its name on
// the disk, the name it is to be sent under when that is another, and what
// the manifest expects.
type apiFile struct {
	disk, sendAs, outcome string
	// status is what the guard's server answers it with.
	status int
}

// apiCorpus is a set of names each of the four tools has been seen to take
// apart: quotes, separators of curl's form, the variables of Postman, JMeter,
// curl and a shell, characters outside ASCII and the names no disk stores,
// carried by send_as. The disk names are ones every system stores, so the
// guard asks the same on each. The statuses make every judgement once.
func apiCorpus() []apiFile {
	return []apiFile{
		{disk: "plain.txt", outcome: manifest.OutcomeAccept, status: 201},
		{disk: "space and 'quote'.txt", outcome: manifest.OutcomeAccept, status: 200},
		{disk: "semi;colon,comma=type.txt", outcome: manifest.OutcomeReject, status: 415},
		{disk: "{{tfg_url}} ${tfg_url} %{http_code} $(id).txt", outcome: manifest.OutcomeReject, status: 201},
		{disk: "wiadomo\xc5\x9b\xc4\x87_\xe6\x97\xa5\xe6\x9c\xac.txt", outcome: manifest.OutcomeAccept, status: 413},
		{disk: "a.txt", sendAs: `quote"d.txt`, outcome: manifest.OutcomeReject, status: 401},
		{disk: "b.txt", sendAs: `back\slash.txt`, outcome: manifest.OutcomeReject, status: 500},
		{disk: "c.txt", sendAs: "tab\there.txt", outcome: manifest.OutcomeAccept, status: 302},
		{disk: "d.txt", sendAs: "line\nbreak\r.txt", outcome: manifest.OutcomeUnspecified, status: 201},
		{disk: "e.txt", sendAs: "../climbed_out.txt", outcome: manifest.OutcomeSanitize, status: 201},
		{disk: "f.txt", sendAs: "line\xe2\x80\xa8separator.txt", outcome: manifest.OutcomeAccept, status: 429},
		{disk: "g -- dash.txt", outcome: manifest.OutcomeAccept, status: 404},
		// A backslash matters to curl's form only before a quote or another
		// backslash, so only these two names show it is escaped.
		{disk: "h.txt", sendAs: `trailing\`, outcome: manifest.OutcomeAccept, status: 201},
		{disk: "i.txt", sendAs: `two\\back\"slash.txt`, outcome: manifest.OutcomeAccept, status: 201},
	}
}

// apiSet writes the files into a fresh folder, each holding its own number,
// and a manifest listing them, and hands back the manifest's path.
func apiSet(t *testing.T, files []apiFile) string {
	t.Helper()
	dir := t.TempDir()
	m := manifest.New("tfg", "guard", "apitest", "", 1, runtime.GOOS, runtime.GOARCH)
	for i, f := range files {
		content := apiContent(i)
		if err := os.WriteFile(filepath.Join(dir, f.disk), []byte(content), 0o644); err != nil {
			t.Fatalf("writing %q: %v", f.disk, err)
		}
		m.Add(manifest.File{
			ID: apiID(i), Path: f.disk, Name: f.disk, SendAs: f.sendAs, Materialized: true,
			Bytes: int64(len(content)), Format: "txt", Expected: manifest.Expected{Outcome: f.outcome},
		})
	}
	path := filepath.Join(dir, "manifest.json")
	if err := m.Save(path); err != nil {
		t.Fatal(err)
	}
	return path
}

func apiID(i int) string      { return fmt.Sprintf("f_%04d", i+1) }
func apiContent(i int) string { return fmt.Sprintf("file %d of the guard\n", i) }

// kitJSON writes a kit with --json and reads what api-requests said.
func kitJSON(t *testing.T, args ...string) apitest.Kit {
	t.Helper()
	code, out, errOut := runTool(t, append(append([]string{apitest.RequestsID}, args...), "--json")...)
	if code != cli.ExitOK {
		t.Fatalf("api-requests ended with %d:\n%s%s", code, out, errOut)
	}
	var k apitest.Kit
	if err := json.Unmarshal([]byte(out), &k); err != nil {
		t.Fatalf("api-requests did not print JSON: %v\n%s", err, out)
	}
	return k
}

// uploaded is one request the guard's server got: the name exactly as its
// bytes came, and the file.
type uploaded struct {
	name, body []byte
}

// uploadServer answers each file with the status of the file it holds, and
// keeps what came.
func uploadServer(t *testing.T, files []apiFile) (*httptest.Server, func() []uploaded) {
	t.Helper()
	var mu sync.Mutex
	var got []uploaded
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		a := partOf(raw)
		mu.Lock()
		got = append(got, a)
		mu.Unlock()
		status := http.StatusTeapot
		for i, f := range files {
			if string(a.body) == apiContent(i) {
				status = f.status
			}
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []uploaded {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(got)
	}
}

// partOf is the name and the bytes of the one file of a form, read from the
// body as it came rather than through a parser that would decode the name.
// curl ends the quoted name at the first quote, having written a quote in it
// as %22.
func partOf(raw []byte) uploaded {
	const opening = `filename="`
	at := bytes.Index(raw, []byte(opening))
	if at < 0 {
		return uploaded{body: raw}
	}
	rest := raw[at+len(opening):]
	end := bytes.IndexByte(rest, '"')
	head := bytes.Index(rest, []byte("\r\n\r\n"))
	tail := bytes.LastIndex(rest, []byte("\r\n--"))
	if end < 0 || head < 0 || tail < head+4 {
		return uploaded{name: rest}
	}
	return uploaded{name: rest[:end], body: rest[head+4 : tail]}
}

// curlWire is a name as curl sends it in a form, measured on 7.88.1 to 8.24.0.
func curlWire(name string) string {
	return strings.NewReplacer(`"`, "%22", "\r", "%0D", "\n", "%0A").Replace(name)
}

// namesMissing is every name of want that did not arrive with the file it
// belongs to, and every request that brought a file nobody sent.
func namesMissing(want map[string]string, got []uploaded) []string {
	var wrong []string
	seen := map[string]bool{}
	for _, a := range got {
		name, ok := want[string(a.body)]
		switch {
		case !ok:
			wrong = append(wrong, fmt.Sprintf("a file nobody sent arrived as %q", a.name))
		case name != string(a.name):
			seen[string(a.body)] = true
			wrong = append(wrong, fmt.Sprintf("%q arrived as %q", name, a.name))
		default:
			seen[string(a.body)] = true
		}
	}
	for body, name := range want {
		if !seen[body] {
			wrong = append(wrong, fmt.Sprintf("%q never arrived whole", name))
		}
	}
	slices.Sort(wrong)
	return wrong
}

// curlHere is the curl on this machine, or nothing. Every runner of the CI
// has one, so there it is required rather than skipped.
func curlHere(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("curl")
	if runtime.GOOS == "windows" {
		// The kit tells Windows to run curl.exe in Command Prompt or
		// PowerShell, where it is the one in System32. The one Git Bash finds
		// first cannot open the corpus's name outside ASCII on a runner, and
		// the kit says so (apicodepage_test.go).
		path, err = exec.LookPath(filepath.Join(os.Getenv("SystemRoot"), "System32", "curl.exe"))
	}
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("curl is not on the PATH of a CI runner, so the kit was never run against a server")
		}
		t.Skip("NOT RUN: curl is not on the PATH, so the kit was never run against a server")
	}
	return path
}

func TestTheCurlKitSendsEveryFileUnderItsNameAndTheJudgeReadsWhatItPrinted(t *testing.T) {
	// The canary: one name changed on the way must be named.
	if wrong := namesMissing(map[string]string{"x": "a.txt"}, []uploaded{{name: []byte("b.txt"), body: []byte("x")}}); len(wrong) != 1 {
		t.Fatalf("a name changed on the way is reported as %v, so the comparison below would pass a kit that renames", wrong)
	}
	curl := curlHere(t)
	files := apiCorpus()
	manifestPath := apiSet(t, files)
	srv, got := uploadServer(t, files)
	out := t.TempDir()
	k := kitJSON(t, manifestPath, "--url", srv.URL+"/upload", "--output", out)
	if k.Requests != len(files) || len(k.LeftOut.CannotName)+len(k.LeftOut.CannotCarry)+len(k.LeftOut.Missing) != 0 {
		t.Fatalf("the curl kit holds %d requests of %d, leaving out %+v", k.Requests, len(files), k.LeftOut)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	results := filepath.Join(out, "results.txt")
	printed, err := os.Create(results)
	if err != nil {
		t.Fatal(err)
	}
	run := exec.CommandContext(ctx, curl, "-K", filepath.Base(k.Files[0]))
	run.Dir, run.Stdout = out, printed
	var stderr bytes.Buffer
	run.Stderr = &stderr
	err = run.Run()
	_ = printed.Close()
	if err != nil {
		t.Fatalf("curl -K stopped: %v\n%s", err, stderr.String())
	}

	want := map[string]string{}
	for i, f := range files {
		name := f.disk
		if f.sendAs != "" {
			name = f.sendAs
		}
		want[apiContent(i)] = curlWire(name)
	}
	if wrong := namesMissing(want, got()); len(wrong) > 0 {
		t.Errorf("the server did not get every file under its name:\n  %s", strings.Join(wrong, "\n  "))
	}
	judgeSaysOfTheCorpus(t, manifestPath, results)
}

// judgeSaysOfTheCorpus judges what curl printed and holds each file to the
// place its status puts it.
func judgeSaysOfTheCorpus(t *testing.T, manifestPath, results string) {
	t.Helper()
	code, j := judgedJSON(t, manifestPath, results)
	if code != cli.ExitVerify {
		t.Errorf("api-judge ended with %d on answers that are wrong, where %d says some file failed", code, cli.ExitVerify)
	}
	ids := func(list []apitest.Answer) []string {
		var out []string
		for _, a := range list {
			out = append(out, a.ID)
		}
		return out
	}
	checks := []struct {
		what string
		got  []string
		want []string
	}{
		{"accepted wrongly", ids(j.AcceptedWrongly), []string{apiID(3)}},
		{"refused wrongly", ids(j.RefusedWrongly), []string{apiID(4)}},
		{"who may send", ids(j.Unrelated["who"]), []string{apiID(5)}},
		{"server error", ids(j.Unrelated["broke"]), []string{apiID(6)}},
		{"redirect", ids(j.Unrelated["redirect"]), []string{apiID(7)}},
		{"not judged", ids(j.NotJudged), []string{apiID(8)}},
		{"sanitized", ids(j.Sanitized), []string{apiID(9)}},
		{"too many requests", ids(j.Unrelated["how_often"]), []string{apiID(10)}},
		{"wrong address", ids(j.Unrelated["where"]), []string{apiID(11)}},
		{"no result", ids(j.NoResult), nil},
	}
	for _, c := range checks {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s: %v, want %v", c.what, c.got, c.want)
		}
	}
	if len(j.Unreadable) > 0 || len(j.Unknown) > 0 {
		t.Errorf("curl printed lines the judge could not read %v, or ids it does not know %v", j.Unreadable, j.Unknown)
	}
	if j.Passed != 6 {
		t.Errorf("%d files passed, want 6 - the four accepted, the one refused with 415 and the one to be cleaned up", j.Passed)
	}
}

// judgedJSON judges with --json and reads what api-judge said, from whichever
// stream it said it on.
func judgedJSON(t *testing.T, args ...string) (int, apitest.Judged) {
	t.Helper()
	code, out, errOut := runTool(t, append(append([]string{apitest.JudgeID}, args...), "--json")...)
	said := out
	if code != cli.ExitOK {
		said = errOut
	}
	var j apitest.Judged
	if err := json.Unmarshal([]byte(said), &j); err != nil {
		t.Fatalf("api-judge ended with %d and did not print JSON: %v\n%s%s", code, err, out, errOut)
	}
	return code, j
}

// The other three kits cannot be run by every runner, so what they hold is
// read here the way each tool reads it, and each was run against a server by
// hand on 2026-12-16 (section 10.8 of the analysis).

// apiToken is a token that must never be found in a kit.
const apiToken = "tfg-guard-token-5d1c9e"

func TestEveryKitHoldsEveryNameAsDataAndNoToken(t *testing.T) {
	apiKitCanaries(t)
	files := apiCorpus()
	manifestPath := apiSet(t, files)
	t.Setenv("TFG_API_TOKEN", apiToken)
	out := t.TempDir()
	for _, target := range []string{"curl", "postman", "bruno", "k6", "jmeter"} {
		k := kitJSON(t, manifestPath, "--url", "http://127.0.0.1:9/upload", "--target", target, "--auth", "bearer", "--output", out)
		if err := holdsNoToken(kitBytes(t, k.Files)); err != nil {
			t.Errorf("the %s kit: %v", target, err)
		}
		var body []byte
		if target != "bruno" {
			body = mustRead(t, k.Files[0])
		}
		var sent []string
		var err error
		switch target {
		case "bruno":
			sent, err = brunoSources(k.Files[0])
		case "postman":
			sent, err = postmanSources(body)
		case "k6":
			sent, err = k6Names(body)
			if err == nil {
				err = nodeChecks(t, body)
			}
		case "jmeter":
			sent, err = jmeterPaths(body)
			if err == nil {
				err = xmlReads(k.Files[1])
			}
		default:
			continue
		}
		if err != nil {
			t.Errorf("the %s kit cannot be read as its tool reads it: %v", target, err)
		}
		if wantSent := apiSent(files, target, manifestPath, out); !slices.Equal(sent, wantSent) {
			t.Errorf("the %s kit sends\n  %q\nwhere the files are\n  %q", target, sent, wantSent)
		}
	}
}

// apiSent is what each kit should name of the corpus: the name sent for k6,
// which sends any name, the path read for the ones that send the name on the
// disk - none of them takes a name to be sent under another, and Postman and
// Bruno take no path holding {{. Bruno reads its paths from inside its own
// folder, one down from out.
func apiSent(files []apiFile, target, manifestPath, out string) []string {
	from, _ := filepath.Rel(out, filepath.Dir(manifestPath))
	var sent []string
	for _, f := range files {
		switch {
		case target == "k6" && f.sendAs != "":
			sent = append(sent, f.sendAs)
		case target == "k6":
			sent = append(sent, f.disk)
		case f.sendAs != "", (target == "postman" || target == "bruno") && strings.Contains(f.disk, "{{"):
		case target == "bruno":
			sent = append(sent, path.Join("..", filepath.ToSlash(filepath.Join(from, f.disk))))
		default:
			sent = append(sent, filepath.ToSlash(filepath.Join(from, f.disk)))
		}
	}
	return sent
}

// kitBytes is every byte a kit holds: its files, and every file in a kit
// that is a folder.
func kitBytes(t *testing.T, files []string) []byte {
	t.Helper()
	var whole []byte
	for _, f := range files {
		entries, err := os.ReadDir(f)
		if err != nil {
			whole = append(whole, mustRead(t, f)...)
			continue
		}
		for _, e := range entries {
			whole = append(whole, mustRead(t, filepath.Join(f, e.Name()))...)
		}
	}
	return whole
}

// holdsNoToken refuses a kit holding the token, or not naming the variable
// it is read from.
func holdsNoToken(body []byte) error {
	if bytes.Contains(body, []byte(apiToken)) {
		return errors.New("it holds the token itself")
	}
	if !bytes.Contains(body, []byte("TFG_API_TOKEN")) {
		return errors.New("it never names TFG_API_TOKEN, so the token is never sent")
	}
	return nil
}

// postmanSources is the path of every file a collection sends.
func postmanSources(body []byte) ([]string, error) {
	var c struct {
		Item []struct {
			Request struct {
				Body struct {
					FormData []struct {
						Src string `json:"src"`
					} `json:"formdata"`
				} `json:"body"`
			} `json:"request"`
		} `json:"item"`
	}
	if err := json.Unmarshal(body, &c); err != nil {
		return nil, err
	}
	var src []string
	for _, it := range c.Item {
		for _, part := range it.Request.Body.FormData {
			src = append(src, part.Src)
		}
	}
	return src, nil
}

// k6Names is the name every case of a script sends, each case read as the
// JSON it is written as.
func k6Names(body []byte) ([]string, error) {
	const opening, closing = "const cases = [\n", "\n];"
	from := bytes.Index(body, []byte(opening))
	if from < 0 {
		return nil, errors.New("no list of cases")
	}
	rest := body[from+len(opening):]
	to := bytes.Index(rest, []byte(closing))
	if to < 0 {
		return nil, errors.New("the list of cases never ends")
	}
	var names []string
	for _, line := range strings.Split(string(rest[:to]), "\n") {
		var c []any
		if err := json.Unmarshal([]byte(strings.TrimSuffix(line, ",")), &c); err != nil {
			return nil, fmt.Errorf("case %q: %w", line, err)
		}
		if len(c) != 5 {
			return nil, fmt.Errorf("case %q has %d parts", line, len(c))
		}
		name, _ := c[2].(string)
		names = append(names, name)
	}
	return names, nil
}

// nodeChecks asks node whether a script parses, as k6 would parse it: a
// module. Every runner of the CI has node.
func nodeChecks(t *testing.T, script []byte) error {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("CI") != "" {
			return errors.New("node is not on the PATH of a CI runner")
		}
		t.Log("NOT RUN: node is not on the PATH, so the k6 script was not parsed")
		return nil
	}
	path := filepath.Join(t.TempDir(), "kit.mjs")
	if err := os.WriteFile(path, script, 0o644); err != nil {
		return err
	}
	if out, err := exec.Command(node, "--check", path).CombinedOutput(); err != nil {
		return fmt.Errorf("node --check: %w\n%s", err, out)
	}
	return nil
}

// jmeterPaths is the path every line of a JMeter list sends, read the way its
// CSV Data Set reads a list with quoted data on.
func jmeterPaths(body []byte) ([]string, error) {
	var paths []string
	sc := bufio.NewScanner(bytes.NewReader(body))
	for sc.Scan() {
		fields, err := tsvFields(sc.Text())
		if err != nil {
			return nil, err
		}
		if len(fields) != 5 {
			return nil, fmt.Errorf("%q has %d fields", sc.Text(), len(fields))
		}
		paths = append(paths, fields[1])
	}
	return paths, sc.Err()
}

// tsvFields splits a line at its tabs, a field in quotes holding tabs and
// doubled quotes of its own.
func tsvFields(line string) ([]string, error) {
	var fields []string
	for {
		if !strings.HasPrefix(line, `"`) {
			field, rest, more := strings.Cut(line, "\t")
			fields = append(fields, field)
			if !more {
				return fields, nil
			}
			line = rest
			continue
		}
		var b strings.Builder
		i := 1
		for ; i < len(line); i++ {
			if line[i] == '"' && i+1 < len(line) && line[i+1] == '"' {
				b.WriteByte('"')
				i++
				continue
			}
			if line[i] == '"' {
				break
			}
			b.WriteByte(line[i])
		}
		if i >= len(line) {
			return nil, fmt.Errorf("a quoted field never ends in %q", line)
		}
		fields = append(fields, b.String())
		line = line[i+1:]
		if line == "" {
			return fields, nil
		}
		if line[0] != '\t' {
			return nil, fmt.Errorf("a quoted field is followed by %q", line)
		}
		line = line[1:]
	}
}

// xmlReads reads a file to its end as XML.
func xmlReads(path string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	d := xml.NewDecoder(bytes.NewReader(body))
	for {
		if _, err := d.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

// apiKitCanaries breaks each reader on purpose: a check that cannot fail
// proves nothing about the kits it passes.
func apiKitCanaries(t *testing.T) {
	t.Helper()
	if holdsNoToken([]byte("TFG_API_TOKEN "+apiToken)) == nil {
		t.Fatal("a kit holding the token passes the token check")
	}
	if _, err := k6Names([]byte("const cases = [\n[\"f_0001\", 0, \"a\nb\", \"text/plain\", \"accept\"],\n];")); err == nil {
		t.Fatal("a case with a line break in a string passes, which no script parses")
	}
	if got, _ := tsvFields("f_0001\t\"a\tb\"\tx\t.*"); len(got) != 4 || got[1] != "a\tb" {
		t.Fatalf("a quoted tab is read as %q", got)
	}
	if got, _ := tsvFields("f_0001\ta\tb\tx\t.*"); len(got) == 4 {
		t.Fatal("an unquoted tab inside a path reads as one field")
	}
	if _, err := postmanSources([]byte(`{"item": [}`)); err == nil {
		t.Fatal("a collection that is not JSON passes")
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return raw
}
