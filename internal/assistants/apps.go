package assistants

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/shellquote"
)

// ServerName is what this program is called in the settings of every assistant
// app, the same everywhere, so a person finds it in any of them.
const ServerName = "testing-files-generator"

// Command is the word after the program that starts the server.
const Command = "mcp"

// Way is what a person does with the text of a setup.
type Way int

// The three ways an assistant app takes a server.
const (
	// RunIt is a line to run in a terminal.
	RunIt Way = iota + 1
	// AddToFile is text to add to a settings file of the app.
	AddToFile
	// FillIn is a command and its arguments for the fields of a form.
	FillIn
)

// App is an assistant app that starts a server on this computer.
type App struct {
	// ID is the name of the app in a command.
	ID string
	// Name is the product name, the same in every language. Empty for Other.
	Name string
	// File is the settings file the text goes into, from the home folder and
	// with slashes. Empty where there is none, or where the app opens it itself.
	File string

	shape func(program []string, goos string) string
}

// Other is the id of the entry for an app this program has no text for.
const Other = "other"

// Apps are the assistant apps, in the order they are offered. Each one's place
// for a server that starts as a command was read from its own documentation on
// 2026-12-07, for Bean Network Tester. Only apps that start the server on this
// computer are here: one whose servers are reached by an address from its
// maker's cloud cannot use a program that listens to nothing.
//
// Grok Build has the file of Cursor on purpose. Its own documentation names
// ~/.cursor/mcp.json as the one for every project, read by its window and by its
// terminal alike (docs.x.ai/build/agents-window/mcp, read on 2026-12-24). The
// ~/.grok/config.toml it also has is described for the terminal alone.
func Apps() []App {
	return []App{
		{ID: "claude-desktop", Name: "Claude Desktop", shape: sharedJSON},
		{ID: "claude-code", Name: "Claude Code", shape: claudeCodeLine},
		{ID: "vs-code", Name: "VS Code", File: ".copilot/mcp-config.json", shape: copilotJSON},
		{ID: "codex", Name: "Codex / ChatGPT", File: ".codex/config.toml", shape: codexTOML},
		{ID: "gemini-cli", Name: "Gemini CLI", File: ".gemini/settings.json", shape: sharedJSON},
		{ID: "grok-build", Name: "Grok Build", File: ".cursor/mcp.json", shape: sharedJSON},
		{ID: "kimi-code", Name: "Kimi Code", File: ".kimi-code/mcp.json", shape: sharedJSON},
		{ID: "qwen-code", Name: "Qwen Code", File: ".qwen/settings.json", shape: sharedJSON},
		{ID: Other, shape: fields},
	}
}

// AppByID is one app of the list.
func AppByID(id string) (App, bool) {
	all := Apps()
	i := slices.IndexFunc(all, func(a App) bool { return a.ID == id })
	if i < 0 {
		return App{}, false
	}
	return all[i], true
}

// Way is what a person does with this app's text.
func (a App) Way() Way {
	switch a.ID {
	case "claude-code":
		return RunIt
	case Other:
		return FillIn
	}
	return AddToFile
}

// Setup is the text that adds this program to the app. program is the command
// that starts tfg, its full path first: an app starts its servers in a folder of
// its own choosing and, on macOS, without the PATH of a terminal.
func (a App) Setup(program []string, goos string) string {
	return a.shape(append(slices.Clone(program), Command), goos)
}

// server is one entry of the file shape most apps share.
type server struct {
	Type    string   `json:"type,omitempty"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Tools   []string `json:"tools,omitempty"`
}

// serversFile is that shape: every server of the app by its name.
type serversFile struct {
	Servers map[string]server `json:"mcpServers"`
}

func (s server) file() string {
	// A server is strings and lists of strings, which always encode.
	text, _ := json.MarshalIndent(serversFile{Servers: map[string]server{ServerName: s}}, "", "  ")
	return string(text)
}

func sharedJSON(words []string, _ string) string {
	return server{Command: words[0], Args: words[1:]}.file()
}

// copilotJSON is the shape of Copilot in VS Code. Its tools say which tools of
// the server the assistant may use, and * is all of them.
func copilotJSON(words []string, _ string) string {
	return server{Type: "stdio", Command: words[0], Args: words[1:], Tools: []string{"*"}}.file()
}

func codexTOML(words []string, _ string) string {
	args := make([]string, 0, len(words)-1)
	for _, w := range words[1:] {
		args = append(args, tomlString(w))
	}
	return fmt.Sprintf("[mcp_servers.%s]\ncommand = %s\nargs = [%s]", ServerName, tomlString(words[0]), strings.Join(args, ", "))
}

// tomlString is text as a TOML basic string. A JSON string is one already, the
// two sharing the quotes and every escape the encoder writes, except for DEL,
// which JSON leaves as it is and TOML does not allow.
func tomlString(text string) string {
	quoted, _ := json.Marshal(text)
	return strings.ReplaceAll(string(quoted), "\x7f", `\u007F`)
}

// claudeCodeLine is the line that adds the server for every project of the
// person.
//
// The two dashes are quoted for PowerShell, which takes a bare pair as its own
// mark on the way into a script: through the claude.ps1 that npm installs they
// never reached claude, which then refused the word after them (measured in
// Bean Network Tester on 2026-12-08, PowerShell 7.7 and 5.1).
func claudeCodeLine(words []string, goos string) string {
	shell := shellquote.For(goos)
	end := "--"
	if shell == shellquote.PowerShell {
		end = `"--"`
	}
	return "claude mcp add --transport stdio --scope user " + ServerName + " " + end + " " + line(words, shell)
}

func fields(words []string, goos string) string {
	return "command: " + words[0] + "\narguments: " + line(words[1:], shellquote.For(goos))
}

func line(words []string, shell shellquote.Shell) string {
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = shellquote.Quote(w, shell)
	}
	return strings.Join(quoted, " ")
}
