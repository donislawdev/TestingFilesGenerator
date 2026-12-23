package guard

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp"
)

// TestTheServerSpeaksBothErasOfTheProtocol walks the two ways an app opens a
// conversation: naming the version in every request, or agreeing on one first.
func TestTheServerSpeaksBothErasOfTheProtocol(t *testing.T) {
	modern := startMCP(t, true, false)
	found, bad := modern.ask("server/discover", nil)
	if bad != nil || !slices.Contains(found["supportedVersions"].([]any), any(mcpModern)) {
		t.Fatalf("server/discover: %v %v", found, bad)
	}
	if found["resultType"] != "complete" || found["_meta"] == nil {
		t.Errorf("an answer of %s carries a result type and the name of the server: %v", mcpModern, found)
	}
	if modern.must("get_status", nil)["version"] == "" {
		t.Error("no version")
	}

	legacy := startMCP(t, true, false)
	legacy.legacy = true
	if _, bad := legacy.ask("tools/list", nil); bad == nil || !strings.Contains(bad["message"].(string), "initialize") {
		t.Errorf("a request before the handshake has to be told of it: %v", bad)
	}
	for asked, want := range map[string]string{"2025-06-18": "2025-06-18", mcpLegacy: mcpLegacy, "2024-11-05": mcpLegacy, "2099-01-01": mcpLegacy} {
		agreed, bad := legacy.ask("initialize", map[string]any{"protocolVersion": asked, "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "guard"}})
		if bad != nil || agreed["protocolVersion"] != want {
			t.Errorf("initialize with %s: %v %v, want %s", asked, agreed["protocolVersion"], bad, want)
		}
	}
	legacy.sendRaw(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if legacy.must("get_status", nil)["version"] == "" {
		t.Error("no version")
	}
	if _, bad := legacy.ask("ping", nil); bad != nil {
		t.Error(bad)
	}
	if _, bad := modern.ask("tools/list", map[string]any{"_meta": map[string]any{
		"io.modelcontextprotocol/protocolVersion": "2099-01-01", "io.modelcontextprotocol/clientCapabilities": map[string]any{}}}); bad == nil {
		t.Error("a version this server does not know was served")
	}
}

// TestABrokenMessageIsAnsweredAndTheServerGoesOn sends what a broken or a hostile
// client would. Each line gets an answer that says what is wrong, and the next
// one is served as if nothing had happened.
func TestABrokenMessageIsAnsweredAndTheServerGoesOn(t *testing.T) {
	c := startMCP(t, true, false)
	meta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"` + mcpModern + `","io.modelcontextprotocol/clientCapabilities":{}}`
	for what, line := range map[string]string{
		"not JSON":              `{"jsonrpc":`,
		"a list of requests":    `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`,
		"a bare number":         `7`,
		"no method":             `{"jsonrpc":"2.0","id":1}`,
		"another version":       `{"jsonrpc":"1.0","id":1,"method":"ping"}`,
		"a version as a number": `{"jsonrpc":2.0,"id":1,"method":"ping"}`,
		"a key twice":           `{"jsonrpc":"2.0","id":1,"id":2,"method":"ping"}`,
		"an id that is a list":  `{"jsonrpc":"2.0","id":[1],"method":"ping"}`,
		"params as a list":      `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":[1]}`,
		"no such method":        `{"jsonrpc":"2.0","id":1,"method":"files/delete","params":{` + meta + `}}`,
		"no such tool":          `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"run_shell",` + meta + `}}`,
		"no such prompt":        `{"jsonrpc":"2.0","id":1,"method":"prompts/get","params":{"name":"x",` + meta + `}}`,
		"text that is not text": "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"\xff\xfe\"}",
		"nested without end":    `{"jsonrpc":"2.0","id":1,"method":"ping","params":` + strings.Repeat(`{"a":`, 5000) + "1" + strings.Repeat("}", 5000) + "}",
		"longer than any call":  `{"jsonrpc":"2.0","id":1,"method":"` + strings.Repeat("a", 5<<20) + `"}`,
	} {
		c.sendRaw(line)
		m := c.next()
		bad, _ := m["error"].(map[string]any)
		if bad == nil || bad["message"] == "" {
			t.Errorf("%s: answered with %.200v and not with what is wrong", what, m)
		}
		if _, bad := c.ask("ping", nil); bad != nil {
			t.Fatalf("%s: the next request was not served: %v", what, bad)
		}
		time.Sleep(100 * time.Millisecond) // under the limit of requests a second
	}
	// The canary for the version: the same text spelled with an escape is the
	// same text, so this one is served.
	c.sendRaw(`{"jsonrpc":"2` + "\\" + `u002e0","id":"escaped","method":"ping","params":{` + meta + `}}`)
	if m := c.next(); m["id"] != "escaped" || m["error"] != nil {
		t.Errorf("a version written with an escape: %v", m)
	}
}

// TestACallThatDoesNotFitItsToolSaysWhatFits reads the refusals a model puts its
// next call right with.
func TestACallThatDoesNotFitItsToolSaysWhatFits(t *testing.T) {
	c := startMCP(t, true, false)
	file := func(more map[string]any) map[string]any {
		f := map[string]any{"id": "a", "format": "txt", "size": 300}
		for k, v := range more {
			f[k] = v
		}
		return map[string]any{"files": []any{f}}
	}
	for says, arguments := range map[string]map[string]any{
		"files[0] has no field \"colour\"": file(map[string]any{"colour": "red"}),
		"files must be a list":             {"files": "a"},
		"files[0].format is missing":       {"files": []any{map[string]any{"id": "a"}}},
		"files[0].count must be text or":   file(map[string]any{"count": []any{1}}),
		"nothing says what to make":        {},
		"only one of the three":            {"files": file(nil)["files"], "recipe": "version: 1"},
		"with holds the parameters":        {"files": file(nil)["files"], "with": map[string]any{"limit": "1mb"}},
		"negative":                         file(map[string]any{"size": "-1"}),
		"this build does not have":         {"preset": "nope"},
		"unknown format \"nope\"":          {"files": []any{map[string]any{"id": "a", "format": "nope", "size": 1}}},
	} {
		if text := c.refusal("plan_files", arguments); !strings.Contains(text, says) {
			t.Errorf("%v: the refusal is %q and has to say %q", arguments, text, says)
		}
	}
	for says, arguments := range map[string]map[string]any{
		"takes one of: format, preset, damage, tool": {"kind": "colour", "id": "a"},
		"id is missing": {"kind": "format"},
	} {
		if text := c.refusal("describe", arguments); !strings.Contains(text, says) {
			t.Errorf("%v: the refusal is %q and has to say %q", arguments, text, says)
		}
	}
	// The shapes a model writes instead of the ones a schema names: a number
	// for a text and a text for a number.
	c.must("plan_files", file(map[string]any{"count": "2", "expected": "reject", "damage": []any{"truncate"}}))
	c.must("plan_files", file(map[string]any{"count": 2.0, "expected": map[string]any{"outcome": "accept"}}))
	for number, bytes := range map[string]float64{"300": 300, "300.0": 300, "3e2": 300, "3.0E+2": 300, "30000e-2": 300} {
		if plan := c.must("plan_files", file(map[string]any{"size": json.Number(number)})); plan["total_bytes"] != bytes {
			t.Errorf("a size of %s came to %v bytes", number, plan["total_bytes"])
		}
	}
	// None of these is a whole number, and a float in between makes one of each.
	for _, number := range []string{"0.99999999999999999", "1.00000000000000000001", "1e-4000", "1e400", "1e99999999999999999999", "9e18"} {
		if text := c.refusal("plan_files", file(map[string]any{"count": json.Number(number)})); strings.Contains(text, "failed inside") {
			t.Errorf("a count of %s: %s", number, text)
		}
	}
}

// TestALongValueInAPromptIsRefusedAndNeverCut fills a blank with the longest value
// there is and with one a character longer. A path or an address cut in the
// middle would lead somewhere else.
func TestALongValueInAPromptIsRefusedAndNeverCut(t *testing.T) {
	c := startMCP(t, true, false)
	address := "http://127.0.0.1/"
	address += strings.Repeat("a", 1000-len(address))
	ask := func(address string) (map[string]any, map[string]any) {
		return c.ask("prompts/get", map[string]any{"name": "test_an_api", "arguments": map[string]any{"address": address}})
	}
	whole, bad := ask(address)
	if text, _ := json.Marshal(whole); bad != nil || !strings.Contains(string(text), address) {
		t.Errorf("a value of 1000 characters is not in the prompt as it was given: %v", bad)
	}
	if _, bad := ask(address + "a"); bad == nil || !strings.Contains(bad["message"].(string), "at most 1000") {
		t.Errorf("a value of 1001 characters has to be refused with the limit: %v", bad)
	}
}

// TestAnAppThatStopsReadingDoesNotHoldTheServer gives the server an output nobody
// reads. It has to go on hearing what the app sends - the end of the
// connection above all - and has to end by itself once too many answers wait.
func TestAnAppThatStopsReadingDoesNotHoldTheServer(t *testing.T) {
	serve := func(send func(in io.Writer) error) (log string, took time.Duration) {
		in, toServer := io.Pipe()
		fromServer, out := io.Pipe()
		defer func() { _ = fromServer.Close() }()
		store := assistants.At(filepath.Join(t.TempDir(), "assistants.json"))
		var said lockedBuffer
		ended := make(chan struct{})
		began := time.Now()
		go func() {
			defer close(ended)
			mcp.Serve(context.Background(), mcp.Connection{Store: store, In: in, Out: out, Log: &said})
			_ = in.Close()
		}()
		// An error is the server closing its end, which one of the two waits for.
		_ = send(toServer)
		select {
		case <-ended:
		case <-time.After(30 * time.Second):
			t.Fatalf("the server is still there. Its log:\n%s", said.String())
		}
		return said.String(), time.Since(began)
	}
	line := []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n")
	log, took := serve(func(in io.Writer) error {
		for range 20 {
			if _, err := in.Write(line); err != nil {
				return err
			}
		}
		return in.(io.Closer).Close()
	})
	if !strings.Contains(log, "connection closed") || took > 10*time.Second {
		t.Errorf("after the input closed the server took %v:\n%s", took, log)
	}
	log, _ = serve(func(in io.Writer) error {
		for {
			if _, err := in.Write(line); err != nil {
				return err
			}
			time.Sleep(time.Millisecond)
		}
	})
	if !strings.Contains(log, "stopped reading the answers") {
		t.Errorf("the log does not say why the connection ended:\n%s", log)
	}
}

// TestWhatIsHiddenInANameReachesAModelInTheOpen names a file with characters no
// screen shows. A person reading the folder sees nothing, and a model given them
// as they are would read a sentence.
func TestWhatIsHiddenInANameReachesAModelInTheOpen(t *testing.T) {
	c := startMCP(t, true, true)
	hidden := []string{"\u202e", "\u200b", "\U000E0049\U000E0067"}
	made := c.makeOne("set")
	content, err := os.ReadFile(made["manifest"].(string))
	if err != nil {
		t.Fatal(err)
	}
	planted := strings.Replace(string(content), `"purpose": "`, `"purpose": "`+strings.Join(hidden, ""), 1)
	if planted == string(content) {
		planted = strings.Replace(string(content), `"target_id": "a"`, `"target_id": "a", "purpose": "`+strings.Join(hidden, "")+`"`, 1)
	}
	if planted == string(content) {
		t.Fatal("nothing was planted, so this guard would pass over any server")
	}
	if err := os.WriteFile(filepath.Join(c.folder, "planted.json"), []byte(planted), 0o600); err != nil {
		t.Fatal(err)
	}
	text, refused := c.call("read_manifest", map[string]any{"manifest": "planted.json"})
	if refused {
		t.Fatal(text)
	}
	for _, h := range hidden {
		if strings.Contains(text, h) {
			t.Errorf("%+q reaches the model as it is", h)
		}
	}
	if !strings.Contains(text, `\u202e`) || !strings.Contains(text, `\udb40\udc49`) {
		t.Errorf("the hidden characters have to be there as escapes: %.600s", text)
	}
}

// TestALongManifestIsReadAPageAtATime reads a run larger than one answer and has
// to meet every file once.
func TestALongManifestIsReadAPageAtATime(t *testing.T) {
	c := startMCP(t, true, true)
	plan := c.must("plan_files", map[string]any{"files": []any{map[string]any{"id": "a", "format": "txt", "size": 300, "count": 150, "purpose": strings.Repeat("long ", 60)}}})
	if plan["next_from"] == nil {
		t.Fatal("150 files fit one answer, so there is no second page to read")
	}
	c.must("generate_files", map[string]any{"plan": plan["plan"]})
	seen, from := map[string]bool{}, 0.0
	for pages := 0; ; pages++ {
		text, refused := c.call("read_manifest", map[string]any{"manifest": "manifest.json", "from": from})
		if refused || len(text) > longestMCPAnswer {
			t.Fatalf("a page of %d bytes, refused %v", len(text), refused)
		}
		page := c.must("read_manifest", map[string]any{"manifest": "manifest.json", "from": from})
		for _, f := range page["files"].([]any) {
			path := f.(map[string]any)["path"].(string)
			if seen[path] {
				t.Errorf("%s is on two pages", path)
			}
			seen[path] = true
		}
		next, more := page["next_from"].(float64)
		if !more {
			break
		}
		if next <= from || pages > 150 {
			t.Fatalf("the page after %v starts at %v", from, next)
		}
		from = next
	}
	if len(seen) != 150 {
		t.Errorf("the pages hold %d files of 150", len(seen))
	}
}

// TestTheServerGivesBackWhatItTook starts and ends a few servers and counts what
// is still running. Fewer than one a server may stay: the runtime and the test
// itself start one now and then.
func TestTheServerGivesBackWhatItTook(t *testing.T) {
	const servers = 10
	before := settledGoroutines(t)
	stays := func(within time.Duration) int {
		deadline := time.Now().Add(within)
		for runtime.NumGoroutine() >= before+servers && time.Now().Before(deadline) {
			time.Sleep(50 * time.Millisecond)
		}
		return runtime.NumGoroutine() - before
	}
	for range servers {
		c := startMCP(t, true, true)
		c.makeOne("set")
		c.close()
	}
	if left := stays(10 * time.Second); left >= servers {
		t.Errorf("%d goroutines are left after %d servers ended", left, servers)
	}
	// The canary: one left behind by each server is seen. Counted anew, because
	// one that was ending when the test began is gone by now, and nine were
	// seen of ten (macOS, 2026-12-23).
	before = settledGoroutines(t)
	held := make(chan struct{})
	defer close(held)
	for range servers {
		go func() { <-held }()
	}
	if left := stays(100 * time.Millisecond); left < servers {
		t.Errorf("%d goroutines were left on purpose and %d are seen", servers, left)
	}
}

// settledGoroutines waits until as many are running as a moment ago, five
// times in a row, and says how many. What the tests before left behind ends in
// that time.
func settledGoroutines(t *testing.T) int {
	t.Helper()
	last, same := runtime.NumGoroutine(), 0
	for deadline := time.Now().Add(10 * time.Second); same < 5; {
		if time.Now().After(deadline) {
			t.Fatalf("the number of goroutines does not stand still, %d the last time", last)
		}
		time.Sleep(20 * time.Millisecond)
		now := runtime.NumGoroutine()
		if now == last {
			same++
		} else {
			last, same = now, 0
		}
	}
	return last
}

// FuzzAssistantMessage sends one line of anything and then asks a plain
// question. Whatever the line was, the server answers the question, and every
// line it writes is a message of the protocol in plain ASCII.
//
// Reading is allowed and making files is not, so nothing a search comes up with
// is written to the disk. A line with a count in it is left out: a plan of a
// billion files is one a person may ask for, and it takes the memory of one.
func FuzzAssistantMessage(f *testing.F) {
	const meta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"` + mcpModern + `","io.modelcontextprotocol/clientCapabilities":{}}`
	for _, line := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"a","version":"1"}}}`,
		`{"jsonrpc":"2.0","id":"x","method":"tools/list","params":{` + meta + `}}`,
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`,
		`{"jsonrpc":"2.0","id":1,"method":"prompts/get","params":{"name":"upload_test_files","arguments":{"limit":"5 MB"},` + meta + `}}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"plan_files","arguments":{"files":[{"id":"a","format":"txt","size":"1kb","expected":"reject"}],"folder":"set"},` + meta + `}}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_manifest","arguments":{"manifest":"../x.json","from":3},` + meta + `}}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"inspect_files","arguments":{"tool":"checksum","inputs":{"file":"a.txt"}},` + meta + `}}`,
		"{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"\xff\"}", "[]", "\x00", "{", `{"id":null}`,
	} {
		f.Add(line)
	}
	folder := f.TempDir()
	store := assistants.At(filepath.Join(f.TempDir(), "assistants.json"))
	if err := store.Save(assistants.Settings{Read: true, Folders: []string{folder}}); err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, line string) {
		line = strings.ReplaceAll(line, "\n", " ")
		if strings.Contains(line, "count") || strings.Contains(line, "the question") || len(line) > 1<<20 {
			t.Skip()
		}
		const question = `{"jsonrpc":"2.0","id":"the question","method":"ping","params":{` + meta + `}}`
		var out, log lockedBuffer
		mcp.Serve(context.Background(), mcp.Connection{Store: store, In: strings.NewReader(line + "\n" + question + "\n"), Out: &out, Log: &log})
		answered := false
		for said := range strings.Lines(out.String()) {
			var m map[string]any
			if err := json.Unmarshal([]byte(said), &m); err != nil || m["jsonrpc"] != "2.0" {
				t.Fatalf("not a message: %q", said)
			}
			if strings.ContainsFunc(said, func(r rune) bool { return r > '~' || r < ' ' && r != '\n' }) {
				t.Fatalf("a character that has to be an escape: %q", said)
			}
			answered = answered || m["id"] == "the question" && m["result"] != nil
		}
		if !answered {
			t.Fatalf("after %q the question got no answer. The log:\n%s", line, log.String())
		}
	})
}
