// Package protocol is the Model Context Protocol over standard input and
// output: JSON-RPC 2.0, one message a line, in the two generations of it an
// assistant app may speak.
//
//   - Modern (2026-07-28): no handshake. Every request carries the version it
//     speaks in params._meta and is answered on its own.
//   - Legacy (2025-11-25, 2025-06-18): an initialize request agrees on a version
//     and it holds until the process ends.
//
// A request with the modern metadata is served by the modern rules whatever
// came before it, and initialize puts the process into the legacy version it
// agreed on. Every version and every error code is in this package.
//
// It knows nothing about test files. What is served is a Host. The official Go
// library is not used: it links the network packages of the standard library,
// which the command line must not contain (docs/MCP-2026-12-22.md section 3).
package protocol

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"slices"
)

// The versions this server speaks, the newest first. An initialize asking for
// one it does not know is answered with the newest legacy one.
var (
	modern = []string{"2026-07-28"}
	legacy = []string{"2025-11-25", "2025-06-18"}
)

// nullIDVersion is the version whose schema wants "id": null on an error about
// a message whose id could not be read. Every later one leaves the id out.
const nullIDVersion = "2025-06-18"

// The error codes of JSON-RPC, the one MCP adds, and two of our own. The
// specification asks for new codes outside -32768 to -32000.
const (
	codeParse              = -32700
	codeInvalidRequest     = -32600
	codeUnknownMethod      = -32601
	codeInvalidParams      = -32602
	codeInternal           = -32603
	codeUnsupportedVersion = -32022

	// Ours, outside the range the specification keeps for itself.
	codeBusy = -31001
)

// The keys of params._meta.
const (
	metaVersion      = "io.modelcontextprotocol/protocolVersion"
	metaCapabilities = "io.modelcontextprotocol/clientCapabilities"
	metaClient       = "io.modelcontextprotocol/clientInfo"
	metaServer       = "io.modelcontextprotocol/serverInfo"
)

// How long a client may keep the lists. None changes while the process runs, so
// this only bounds how long a client that keeps them across restarts shows an
// old one after an update.
const (
	cacheMS    = 5 * 60 * 1000
	cacheScope = "private"
)

// deepest is the deepest nesting read. A request is a few levels deep, and the
// decoder of the standard library takes thousands.
const deepest = 64

// Error is an error answer.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitzero"`
}

func (e *Error) Error() string { return e.Message }

func errorf(code int, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// id is the id of a request as the JSON text it is echoed in: a string or a
// whole number. Empty when there is none.
type id string

// MarshalJSON writes the id the way it came.
func (i id) MarshalJSON() ([]byte, error) { return []byte(i), nil }

// kind is what a message is.
type kind int

const (
	request kind = iota + 1
	notification
	// response is a client answering a request. This server sends none.
	response
)

// message is one decoded line.
type message struct {
	kind   kind
	id     id
	method string
	params params
}

// params are the parameters of a message, each still as it was written.
type params map[string]jsontext.Value

// text is a parameter that has to be a string.
func (p params) text(name string) (string, bool) { return textOf(p[name]) }

// textOf is a value that has to be a string, with its escapes read.
func textOf(v jsontext.Value) (string, bool) {
	var s string
	if v.Kind() != '"' || json.Unmarshal(v, &s) != nil {
		return "", false
	}
	return s, true
}

// meta is params._meta, and whether there is an object there.
func (p params) meta() (params, bool) {
	var m params
	if p["_meta"].Kind() != '{' || json.Unmarshal(p["_meta"], &m) != nil {
		return nil, false
	}
	return m, true
}

// envelope is a message before anything about it is known.
type envelope struct {
	Version jsontext.Value `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Method  jsontext.Value `json:"method"`
	Params  jsontext.Value `json:"params"`
	Result  jsontext.Value `json:"result"`
	Error   jsontext.Value `json:"error"`
}

// decode reads one line. With an error, the message carries the id when one
// could still be read, so the answer reaches the request it belongs to.
//
// A key given twice, text that is not UTF-8 and nesting past the limit are
// refused, because a message two readers could take differently is not one to
// act on.
func decode(line []byte) (message, *Error) {
	e, bad := unwrap(line)
	if bad != nil {
		return message{}, bad
	}
	m := message{kind: request, id: readID(e.ID)}
	if version, _ := textOf(e.Version); version != "2.0" {
		return m, errorf(codeInvalidRequest, `a message must carry "jsonrpc": "2.0"`)
	}
	if e.Method == nil {
		if e.ID != nil && (e.Result != nil || e.Error != nil) {
			m.kind = response
			return m, nil
		}
		return m, errorf(codeInvalidRequest, "a message must carry a method")
	}
	var ok bool
	if m.method, ok = textOf(e.Method); !ok {
		return m, errorf(codeInvalidRequest, "the method must be a string")
	}
	switch {
	case e.ID == nil:
		m.kind = notification
	case m.id == "":
		return m, errorf(codeInvalidRequest, "a request id must be a string or a whole number, never null")
	}
	if e.Params == nil {
		return m, nil
	}
	if e.Params.Kind() != '{' || json.Unmarshal(e.Params, &m.params) != nil {
		return m, errorf(codeInvalidParams, "params must be a JSON object")
	}
	return m, nil
}

// unwrap is one line as the parts of a message.
func unwrap(line []byte) (envelope, *Error) {
	var e envelope
	if err := shallow(line); err != nil {
		return e, errorf(codeParse, "not a JSON message: %v", err)
	}
	if jsontext.Value(line).Kind() == '[' {
		return e, errorf(codeInvalidRequest, "a list of messages is not part of MCP: send one message per line")
	}
	if jsontext.Value(line).Kind() != '{' || json.Unmarshal(line, &e) != nil {
		return e, errorf(codeInvalidRequest, "a message must be a JSON object")
	}
	return e, nil
}

// shallow reads the whole line once, token by token, and says why it is not
// JSON this server reads.
func shallow(line []byte) error {
	d := jsontext.NewDecoder(bytes.NewReader(line))
	for {
		if _, err := d.ReadToken(); err != nil {
			return err
		}
		if d.StackDepth() > deepest {
			return fmt.Errorf("it is nested deeper than %d levels", deepest)
		}
		if d.StackDepth() == 0 {
			break
		}
	}
	if len(bytes.TrimSpace(line[d.InputOffset():])) > 0 {
		return fmt.Errorf("there is something after the end of the message")
	}
	return nil
}

// readID is an id in the one spelling it is compared in, or nothing for a value
// that is not one: null, true, a fraction.
func readID(v jsontext.Value) id {
	switch v.Kind() {
	case '"':
		s, ok := textOf(v)
		text, err := json.Marshal(s)
		if !ok || err != nil {
			return ""
		}
		return id(text)
	case '0':
		if len(v) <= 20 && !bytes.ContainsAny(v, ".eE") {
			return id(v)
		}
		return ""
	default:
		return ""
	}
}

// wantsModern is whether a request says itself which version it speaks.
func wantsModern(p params) bool {
	m, ok := p.meta()
	return ok && m[metaVersion] != nil
}

// modernVersion is the version a modern request speaks, once the metadata the
// specification requires is found in it. A request that is neither initialize
// nor modern comes here as well, so its answer says what was missing.
func modernVersion(p params) (string, *Error) {
	m, ok := p.meta()
	if !ok {
		return "", errorf(codeInvalidParams, "params._meta is missing: a request must carry %s and %s, or the connection must open with initialize",
			metaVersion, metaCapabilities)
	}
	version, ok := m.text(metaVersion)
	if !ok {
		return "", errorf(codeInvalidParams, "params._meta must carry %s as a string", metaVersion)
	}
	if !slices.Contains(modern, version) {
		e := errorf(codeUnsupportedVersion, "this protocol version is not supported: retry with one of the versions in error.data.supported")
		e.Data = map[string]any{"supported": supported(), "requested": Clean(version, 64)}
		return "", e
	}
	if m[metaCapabilities].Kind() != '{' {
		return "", errorf(codeInvalidParams, "params._meta must carry %s as an object", metaCapabilities)
	}
	return version, nil
}

// legacyVersion is the version initialize settles on: the client's, or our
// newest.
func legacyVersion(p params) (string, *Error) {
	asked, ok := p.text("protocolVersion")
	if !ok {
		return "", errorf(codeInvalidParams, "initialize must carry protocolVersion as a string")
	}
	if slices.Contains(legacy, asked) {
		return asked, nil
	}
	return legacy[0], nil
}

func supported() []string { return slices.Concat(modern, legacy) }

// object is a JSON object being put together.
type object = map[string]any

// complete is a result as its version wants it. A modern one names its type and
// the server it came from, and a list says how long it keeps. A legacy one goes
// out as it is, since those versions define none of these.
func complete(result object, version string, info object, keeps bool) object {
	if !slices.Contains(modern, version) {
		return result
	}
	result["resultType"] = "complete"
	if keeps {
		result["ttlMs"], result["cacheScope"] = cacheMS, cacheScope
	}
	result["_meta"] = object{metaServer: info}
	return result
}

// answer is a result on its way to the client.
func answer(to id, result object) object {
	return object{"jsonrpc": "2.0", "id": to, "result": result}
}

// refusal is an error on its way to the client. version decides what stands for
// an id that could not be read.
func refusal(to id, e *Error, version string) object {
	out := object{"jsonrpc": "2.0", "error": e}
	switch {
	case to != "":
		out["id"] = to
	case version == nullIDVersion:
		out["id"] = nil
	}
	return out
}
