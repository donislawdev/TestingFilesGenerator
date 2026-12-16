package apitest

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// mostPostman is the most requests a Postman collection is written with.
//
// Newman keeps every request of a run in its report, about 45 KB each:
// 8 000 requests held 470 MB and still growing, measured with Newman 6.1.3
// (docs/API-TESTING-2026-12-16.md section 10.8). Ten thousand is about half a
// gigabyte. A larger set goes to curl or k6, which keep the requests but not
// the run.
const mostPostman = 10000

// postmanSchema is the version of the collection format written.
const postmanSchema = "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"

// postmanWriter writes a Postman collection, version 2.1: one request a file,
// and one test the whole collection runs after each.
//
// One test rather than one in every request. Each request that is judged sets
// what it expects in a variable before it is sent, and the collection's test
// reads it - measured with Newman 6.1.3. A request the manifest does not judge
// sets nothing and is sent without a test (MF5).
type postmanWriter struct {
	w *bufio.Writer
	k kit
	n int
}

// The parts of a collection, as the format names them.
type (
	pmScript struct {
		Type string   `json:"type"`
		Exec []string `json:"exec"`
	}
	pmEvent struct {
		Listen string   `json:"listen"`
		Script pmScript `json:"script"`
	}
	pmHeader struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	pmFormPart struct {
		Key         string `json:"key"`
		Type        string `json:"type"`
		Src         string `json:"src"`
		ContentType string `json:"contentType"`
	}
	pmFile struct {
		Src string `json:"src"`
	}
	pmBody struct {
		Mode     string       `json:"mode"`
		FormData []pmFormPart `json:"formdata,omitempty"`
		File     *pmFile      `json:"file,omitempty"`
	}
	pmRequest struct {
		Method string     `json:"method"`
		Header []pmHeader `json:"header"`
		URL    string     `json:"url"`
		Body   pmBody     `json:"body"`
	}
	pmItem struct {
		Name    string    `json:"name"`
		Event   []pmEvent `json:"event,omitempty"`
		Request pmRequest `json:"request"`
	}
)

// urlVariable is the collection variable holding the address, so it is
// changed in one place.
const urlVariable = "tfg_url"

func (p *postmanWriter) begin() error {
	info := map[string]string{
		"name": "tfg " + p.k.manifest,
		"description": "Requests that send the files " + p.k.manifest + " lists, written by tfg tool api-requests. " +
			"Run them in the folder this file is in, where Newman looks for the files: newman run " + quotedArg(p.k.self) + "." +
			tokenHint(p.k, " Give the token with --env-var "+tokenVariable+"=<token>."),
		"schema": postmanSchema,
	}
	head, err := marshal(info)
	if err != nil {
		return err
	}
	vars, err := marshal([]map[string]string{{"key": urlVariable, "value": p.k.url}})
	if err != nil {
		return err
	}
	test, err := marshal([]pmEvent{{Listen: "test", Script: pmScript{Type: "text/javascript", Exec: lines(postmanTest(p.k))}}})
	if err != nil {
		return err
	}
	put(p.w, `{"info":`)
	put(p.w, string(head))
	put(p.w, ",\n\"variable\":")
	put(p.w, string(vars))
	put(p.w, ",\n\"event\":")
	put(p.w, string(test))
	// Newman follows a redirect by default, and the page it leads to would
	// then answer for the upload. Every request of the collection takes this
	// from it.
	put(p.w, ",\n\"protocolProfileBehavior\":{\"followRedirects\":false}")
	put(p.w, ",\n\"item\":[\n")
	return nil
}

func (p *postmanWriter) add(r request) error {
	if p.n == mostPostman {
		return &TooManyError{Target: targetPostman, Most: mostPostman}
	}
	item := pmItem{Name: r.id + " " + r.name, Request: pmRequest{URL: "{{" + urlVariable + "}}", Header: []pmHeader{}}}
	if r.outcome != manifest.OutcomeUnspecified {
		set := "pm.variables.set('tfg', " + jsString(r.id+" "+judgedAs(r.outcome)) + ");"
		item.Event = []pmEvent{{Listen: "prerequest", Script: pmScript{Type: "text/javascript", Exec: []string{set}}}}
	}
	if p.k.bearer {
		item.Request.Header = append(item.Request.Header, pmHeader{Key: "Authorization", Value: "Bearer {{" + tokenVariable + "}}"})
	}
	item.Request.Method = methodPut
	if p.k.post {
		item.Request.Method = methodPost
	}
	if p.k.post && !r.raw {
		item.Request.Body = pmBody{Mode: "formdata", FormData: []pmFormPart{{Key: p.k.field, Type: "file", Src: r.path, ContentType: r.media}}}
	} else {
		// The file as the whole body, under the header named here -
		// measured on Newman 6.1.3 for a request body under POST
		// (docs/API-TESTING-2026-12-16.md section 11.17).
		item.Request.Header = append(item.Request.Header, pmHeader{Key: "Content-Type", Value: r.media})
		item.Request.Body = pmBody{Mode: "file", File: &pmFile{Src: r.path}}
	}
	line, err := marshal(item)
	if err != nil {
		return err
	}
	if p.n > 0 {
		put(p.w, ",\n")
	}
	p.n++
	_, err = p.w.Write(line)
	return err
}

func (p *postmanWriter) end() error {
	_, err := p.w.WriteString("\n]}\n")
	return err
}

// postmanTest is the test the collection runs after each request.
func postmanTest(k kit) string {
	var b strings.Builder
	b.WriteString(jsWhy(k.accept, k.reject))
	b.WriteString("const tfg = pm.variables.get('tfg');\n")
	b.WriteString("pm.variables.unset('tfg');\n")
	b.WriteString("if (tfg) {\n")
	b.WriteString("  const [id, want] = tfg.split(' ');\n")
	b.WriteString("  const code = pm.response.code;\n")
	b.WriteString("  if (want === 'reject') {\n")
	b.WriteString("    pm.test(id + ' is refused', () => pm.expect(tfgWithin(code, " + jsRanges(k.reject) + "), tfgWhy(code)).to.be.true);\n")
	b.WriteString("  } else {\n")
	b.WriteString("    pm.test(id + ' is accepted', () => pm.expect(tfgWithin(code, " + jsRanges(k.accept) + "), tfgWhy(code)).to.be.true);\n")
	b.WriteString("  }\n")
	b.WriteString("}\n")
	return b.String()
}

// judgedAs is what a request is checked for: sanitize is checked as accept,
// because a status says the file was taken and nothing about whether its name
// was cleaned up - the tool's notes say so.
func judgedAs(outcome string) string {
	if outcome == manifest.OutcomeReject {
		return manifest.OutcomeReject
	}
	return manifest.OutcomeAccept
}

// tokenHint is a sentence said only in a kit that sends a token.
func tokenHint(k kit, s string) string {
	if k.bearer {
		return s
	}
	return ""
}

// marshal is JSON as a script reads it back: <, > and & as they are rather
// than escaped, so a name in a collection reads as the name it is. U+2028 and
// U+2029 are still escaped, which encoding/json does whatever it is asked, so
// the same text is safe in JavaScript too.
func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// jsString is a string as a JavaScript literal.
func jsString(s string) string {
	out, err := marshal(s)
	if err != nil {
		// A string always encodes. Invalid UTF-8 becomes U+FFFD rather
		// than an error, and a manifest is decoded JSON, which holds none.
		return `""`
	}
	return string(out)
}

// lines is a script as the lines a collection keeps it in.
func lines(script string) []string {
	return strings.Split(strings.TrimRight(script, "\n"), "\n")
}
