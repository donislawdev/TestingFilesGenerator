//go:build !windows

package guard

import (
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// TestAnAssistantIsNotKeptWaitingByAPipe names a pipe in the open folder in
// every field that takes a path. Opening one to read waits until something
// writes to it, and an assistant has no Ctrl+C: the call never came back, for a
// manifest and for a recipe, until 2026-12-22 (tools/probes/mcp-boundary, on
// Linux and macOS).
//
// The client gives up on an answer that does not come, so a call that waits
// fails here and does not hang the run.
func TestAnAssistantIsNotKeptWaitingByAPipe(t *testing.T) {
	c := startMCP(t, true, true)
	c.makeOne("set")
	if err := syscall.Mkfifo(filepath.Join(c.folder, "pipe"), 0o600); err != nil {
		t.Fatalf("making a pipe to name: %v", err)
	}
	said := 0
	for field, call := range mcpPathCalls(c) {
		name, arguments := call("pipe")
		// A plan for a folder of that name is the one thing nothing is opened for.
		text, refused := c.call(name, arguments)
		if !refused && !strings.HasPrefix(field, "plan_files.") {
			t.Errorf("%s: a pipe was taken: %.200s", field, text)
		}
		if strings.Contains(text, "a pipe") {
			said++
		}
	}
	if said < 4 {
		t.Errorf("%d fields say it is a pipe, and those of a manifest, a recipe and a file to look at should", said)
	}
}
