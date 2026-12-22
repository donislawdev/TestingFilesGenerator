package guard

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/mcp"
)

// What the guards of the server for AI assistants share: a client that talks to
// the real server over two pipes, the way an assistant app does. Nothing in it
// knows how the server is built, so a guard sees what a model would.

// mcpModern is the version of the protocol a request names in itself, and
// mcpLegacy the newest one agreed on by a handshake.
const (
	mcpModern = "2026-07-28"
	mcpLegacy = "2025-11-25"
)

type mcpClient struct {
	t     *testing.T
	store assistants.Store
	// folder is open to the assistant and outside is a folder beside it that is
	// not.
	folder, outside string

	in     io.WriteCloser
	lines  chan []byte
	log    *lockedBuffer
	ended  chan struct{}
	legacy bool
	count  int
	// notices are the messages that answered nothing.
	notices []map[string]any
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// startMCP starts a server that allows what is asked, with one folder open.
func startMCP(t *testing.T, read, act bool) *mcpClient {
	t.Helper()
	root := t.TempDir()
	c := &mcpClient{
		t: t, store: assistants.At(filepath.Join(root, "settings", "assistants.json")),
		folder: filepath.Join(root, "open"), outside: filepath.Join(root, "private"),
		lines: make(chan []byte, 100), log: &lockedBuffer{}, ended: make(chan struct{}),
	}
	for _, dir := range []string{c.folder, c.outside} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	c.allow(read, act)
	in, toServer := io.Pipe()
	fromServer, out := io.Pipe()
	c.in = toServer
	go func() {
		defer close(c.ended)
		mcp.Serve(context.Background(), mcp.Connection{Store: c.store, In: in, Out: out, Log: c.log})
		_ = out.Close()
	}()
	go func() {
		defer close(c.lines)
		r := bufio.NewReader(fromServer)
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			c.lines <- line
		}
	}()
	t.Cleanup(c.close)
	return c
}

func (c *mcpClient) allow(read, act bool) {
	c.t.Helper()
	if err := c.store.Save(assistants.Settings{Read: read, Act: act, Folders: []string{c.folder}}); err != nil {
		c.t.Fatal(err)
	}
}

// close ends the input, which is how an app says goodbye, and waits for the
// server.
func (c *mcpClient) close() {
	_ = c.in.Close()
	for {
		select {
		case <-c.ended:
			return
		case <-c.lines:
		case <-time.After(30 * time.Second):
			c.t.Fatalf("the server did not end after its input closed. Its log:\n%s", c.log)
		}
	}
}

func (c *mcpClient) sendRaw(line string) {
	c.t.Helper()
	if _, err := io.WriteString(c.in, line+"\n"); err != nil {
		c.t.Fatal(err)
	}
}

// next is the next message of the server.
func (c *mcpClient) next() map[string]any {
	c.t.Helper()
	select {
	case line, ok := <-c.lines:
		if !ok {
			c.t.Fatalf("the server closed its end. Its log:\n%s", c.log)
		}
		for _, b := range line {
			if b >= 0x80 || b < 0x20 && b != '\n' {
				c.t.Fatalf("a message holds byte %#x as it is, and it has to be an escape: %.200q", b, line)
			}
		}
		var m map[string]any
		if err := json.Unmarshal(line, &m); err != nil {
			c.t.Fatalf("not JSON: %v: %.200q", err, line)
		}
		return m
	case <-time.After(60 * time.Second):
		c.t.Fatalf("no answer within a minute. The log:\n%s", c.log)
	}
	return nil
}

func modernMeta() map[string]any {
	return map[string]any{
		"io.modelcontextprotocol/protocolVersion":    mcpModern,
		"io.modelcontextprotocol/clientCapabilities": map[string]any{},
	}
}

// ask sends a request and gives its answer: the result, or the error.
func (c *mcpClient) ask(method string, params map[string]any) (result, bad map[string]any) {
	c.t.Helper()
	c.count++
	sent := map[string]any{}
	for k, v := range params {
		sent[k] = v
	}
	if _, has := sent["_meta"]; !has && !c.legacy {
		sent["_meta"] = modernMeta()
	}
	line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.count, "method": method, "params": sent})
	if err != nil {
		c.t.Fatal(err)
	}
	c.sendRaw(string(line))
	for {
		m := c.next()
		if id, ok := m["id"].(float64); !ok || int(id) != c.count {
			c.notices = append(c.notices, m)
			continue
		}
		result, _ = m["result"].(map[string]any)
		bad, _ = m["error"].(map[string]any)
		if bad != nil && strings.HasPrefix(bad["message"].(string), "too many requests") {
			// A guard asks faster than a model. It waits, as the answer says to.
			time.Sleep(500 * time.Millisecond)
			return c.ask(method, params)
		}
		return result, bad
	}
}

// call uses a tool and gives the text a model would read, and whether it was
// refused.
func (c *mcpClient) call(tool string, arguments map[string]any) (text string, refused bool) {
	c.t.Helper()
	result, bad := c.ask("tools/call", map[string]any{"name": tool, "arguments": arguments})
	if bad != nil {
		c.t.Fatalf("%s: an error of the protocol instead of an answer: %v", tool, bad)
	}
	content := result["content"].([]any)[0].(map[string]any)
	refused, _ = result["isError"].(bool)
	return content["text"].(string), refused
}

// must is call for one that has to be done, as an object.
func (c *mcpClient) must(tool string, arguments map[string]any) map[string]any {
	c.t.Helper()
	text, refused := c.call(tool, arguments)
	if refused {
		c.t.Fatalf("%s %v was refused: %s", tool, arguments, text)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		c.t.Fatalf("%s: not JSON: %v", tool, err)
	}
	return m
}

// refusal is call for one that has to be refused.
func (c *mcpClient) refusal(tool string, arguments map[string]any) string {
	c.t.Helper()
	text, refused := c.call(tool, arguments)
	if !refused {
		c.t.Errorf("%s %v was not refused: %.300s", tool, arguments, text)
	}
	return text
}

// makeOne plans and makes one small file, and gives the answer.
func (c *mcpClient) makeOne(folder string) map[string]any {
	c.t.Helper()
	plan := c.must("plan_files", map[string]any{"folder": folder,
		"files": []any{map[string]any{"id": "a", "format": "txt", "size": 300, "count": 3}}})
	return c.must("generate_files", map[string]any{"plan": plan["plan"]})
}

// treeOf is every file and folder under a folder with the content of each, to
// compare before and after.
func treeOf(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		b.WriteString(path)
		if d.Type().IsRegular() {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			b.WriteString("=" + string(content))
		}
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}
