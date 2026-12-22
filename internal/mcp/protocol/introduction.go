package protocol

import (
	"encoding/json/v2"
	"slices"
)

// simple is the answer to a request that needs no work, and whether a client may
// keep it.
//
// All of it is text of the program itself and nothing of this computer, so it
// does not depend on what the person allows - that is asked at every tool call
// (Host.Call). A client refused this early gives up without a word: Claude Code
// 2.1.354 showed "failed" and nothing else (2026-12-22), and nobody learned what
// to turn on.
func (s *Server) simple(m message, version string) (result object, keeps bool, bad *Error) {
	switch m.method {
	case "initialize":
		s.legacy = version
		return object{"protocolVersion": version, "capabilities": capabilities(), "serverInfo": s.info(), "instructions": s.host.Instructions}, false, nil
	case "server/discover":
		return object{"supportedVersions": supported(), "capabilities": capabilities(), "instructions": s.host.Instructions}, true, nil
	case "tools/list", "prompts/list":
		if v := m.params["cursor"]; v != nil && v.Kind() != 'n' {
			return nil, false, errorf(codeInvalidParams, "this server sends the whole list in one answer, so there is no cursor to continue from")
		}
		if m.method == "tools/list" {
			return object{"tools": s.host.Tools}, true, nil
		}
		return object{"prompts": s.host.Prompts}, true, nil
	case "prompts/get":
		result, bad = s.prompt(m.params)
		return result, false, bad
	}
	return nil, false, errorf(codeUnknownMethod, "this server has no method %q", Clean(m.method, 60))
}

func capabilities() object {
	fixed := object{"listChanged": false}
	return object{"tools": fixed, "prompts": fixed}
}

func (s *Server) info() object {
	return object{"name": s.host.Name, "title": s.host.Title, "version": s.host.Version}
}

// prompt is prompts/get: the conversation with its blanks filled in.
func (s *Server) prompt(p params) (object, *Error) {
	name, _ := p.text("name")
	at := slices.IndexFunc(s.host.Prompts, func(q Prompt) bool { return q.Name == name })
	if at < 0 {
		return nil, errorf(codeInvalidParams, "there is no prompt %q: prompts/list names every prompt", Clean(name, 60))
	}
	given := map[string]string{}
	if a := p["arguments"]; a != nil && a.Kind() != 'n' && json.Unmarshal(a, &given) != nil {
		return nil, errorf(codeInvalidParams, "the arguments of a prompt must be an object of strings")
	}
	text, err := s.host.Say(name, given)
	if err != nil {
		return nil, errorf(codeInvalidParams, "%s", err)
	}
	said := object{"role": "user", "content": object{"type": "text", "text": text}}
	return object{"description": s.host.Prompts[at].Description, "messages": []object{said}}, nil
}
