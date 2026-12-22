package guard

import (
	"html"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/site"
)

// assistantAnswers are read once per process, for the reason docsAnswers are.
var assistantAnswers struct {
	once  sync.Once
	facts site.AssistantFacts
}

// exampleRequest is the first thing the page about AI assistants says a person
// can ask for - five PDF invoices of 300 KB and one PNG just over a limit of
// 10 MB - the way an assistant hands it to plan_files.
var exampleRequest = map[string]any{"files": []any{
	map[string]any{"id": "invoices", "format": "pdf", "count": 5, "size": "300kb", "expected": "accept"},
	map[string]any{"id": "too_big", "format": "png", "size": 10<<20 + 1,
		"expected": map[string]any{"outcome": "reject", "reason": "size_limit"}},
}}

// assistantFacts asks a running server what it offers, the way an app does, so
// the pages list its tools and not a copy of them.
func assistantFacts(t *testing.T) site.AssistantFacts {
	t.Helper()
	assistantAnswers.once.Do(func() {
		facts := &assistantAnswers.facts
		for _, app := range assistants.Apps() {
			facts.Apps = append(facts.Apps, site.AssistantApp{ID: app.ID, Name: app.Name, HowTo: app.HowTo().String(),
				Setup: app.Setup([]string{"/usr/local/bin/tfg"}, "linux")})
		}
		c := startMCP(t, true, false)
		tools, _ := c.ask("tools/list", nil)
		for _, one := range tools["tools"].([]any) {
			tool := one.(map[string]any)
			hints := tool["annotations"].(map[string]any)
			facts.Tools = append(facts.Tools, site.AssistantTool{
				Name: tool["name"].(string), Title: tool["title"].(string), Text: tool["description"].(string),
				Writes: hints["readOnlyHint"] != true, Takes: fieldsOfSchema("", tool["inputSchema"].(map[string]any)),
			})
		}
		prompts, _ := c.ask("prompts/list", nil)
		for _, one := range prompts["prompts"].([]any) {
			prompt := one.(map[string]any)
			said := site.AssistantPrompt{Name: prompt["name"].(string), Title: prompt["title"].(string), Text: prompt["description"].(string)}
			for _, a := range prompt["arguments"].([]any) {
				blank := a.(map[string]any)
				said.Takes = append(said.Takes, site.AssistantField{Name: blank["name"].(string),
					Text: blank["description"].(string), Required: blank["required"] == true})
			}
			facts.Prompts = append(facts.Prompts, said)
		}
		facts.Recipe, _ = c.must("plan_files", exampleRequest)["recipe"].(string)
	})
	if len(assistantAnswers.facts.Tools) == 0 || assistantAnswers.facts.Recipe == "" {
		t.Fatal("the server was asked what it offers and the answer is not here")
	}
	return assistantAnswers.facts
}

// fieldsOfSchema is every property a schema describes, with the ones inside it
// after it, each by the way to it: files, files[].id, files[].damage[].type.
// Those that have to be given come first, as in the schema's own list of them.
func fieldsOfSchema(at string, schema map[string]any) []site.AssistantField {
	inside, _ := schema["properties"].(map[string]any)
	required, _ := schema["required"].([]any)
	names := slices.SortedFunc(maps.Keys(inside), func(a, b string) int {
		if ra, rb := slices.Contains(required, any(a)), slices.Contains(required, any(b)); ra != rb {
			if ra {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})
	var out []site.AssistantField
	for _, name := range names {
		property := inside[name].(map[string]any)
		field := site.AssistantField{Name: at + name, Required: slices.Contains(required, any(name))}
		field.Kind, _ = property["type"].(string)
		field.Text, _ = property["description"].(string)
		if values, ok := property["enum"].([]any); ok {
			field.Text += " One of: " + strings.Join(backticked(values), ", ") + "."
		}
		out = append(out, field)
		out = append(out, fieldsOfSchema(field.Name+".", property)...)
		if items, ok := property["items"].(map[string]any); ok {
			out = append(out, fieldsOfSchema(field.Name+"[].", items)...)
		}
	}
	return out
}

func backticked(values []any) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = "`" + v.(string) + "`"
	}
	return out
}

// TestTheAssistantPagesShowWhatTheServerOffers reads the published pages: the
// reference has every tool with everything it takes and the setup of every app,
// and the page a visitor lands on shows, in every language, the recipe the
// server really answers with.
func TestTheAssistantPagesShowWhatTheServerOffers(t *testing.T) {
	facts, public := assistantFacts(t), filepath.Join(repoRoot(t), "web", "public")
	path := filepath.Join(public, "docs", "mcp", "index.html")
	reference := plainText(t, path)
	page, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{}
	for _, tool := range facts.Tools {
		wanted[tool.Name] = true
		if missing := notInItsOwnPart(string(page), tool); len(missing) > 0 {
			t.Errorf("the part of the reference about %s does not show that it takes %v", tool.Name, missing)
		}
	}
	// The canary: several tools take a manifest, and none of them is this one.
	other := site.AssistantTool{Name: "list_catalog", Takes: []site.AssistantField{{Name: "manifest"}}}
	if missing := notInItsOwnPart(string(page), other); len(missing) != 1 {
		t.Fatal("what one tool takes is found in the part about another")
	}
	for _, app := range facts.Apps {
		wanted["tfg mcp config "+app.ID], wanted[app.Setup] = true, true
	}
	for _, prompt := range facts.Prompts {
		wanted[prompt.Name] = true
	}
	if len(wanted) < 30 || strings.Contains(reference, "make_coffee") {
		t.Fatalf("the canary: %d things looked for, and one the server does not have is on the page", len(wanted))
	}
	for text := range wanted {
		if !strings.Contains(reference, text) {
			t.Errorf("the reference does not show %q", text)
		}
	}
	pages := 0
	languages := languagesOnDisk(t)
	for _, language := range languages {
		for _, page := range language.Pages {
			if page.Key != "mcp" {
				continue
			}
			pages++
			shown := plainText(t, filepath.Join(public, language.Dir, filepath.FromSlash(page.Slug), "index.html"))
			if !strings.Contains(shown, strings.TrimSpace(facts.Recipe)) {
				t.Errorf("the %s page does not show the recipe the server answers with", language.Code)
			}
		}
	}
	if pages != len(languages) {
		t.Errorf("the page about AI assistants is there in %d of %d languages", pages, len(languages))
	}
}

// notInItsOwnPart is what a tool takes and no row of its own part of the reference
// shows. Tools share the names of what they take, so a name found somewhere on
// the page says nothing about the tool it is missing from.
func notInItsOwnPart(page string, tool site.AssistantTool) (missing []string) {
	_, part, _ := strings.Cut(page, `id="`+tool.Anchor()+`">`)
	part, _, _ = strings.Cut(part, "</section>")
	for _, field := range tool.Takes {
		if !strings.Contains(part, "<tr><td><code>"+field.Name+"</code></td>") {
			missing = append(missing, field.Name)
		}
	}
	return missing
}

// plainText is a published page the way a reader has it: no tags, and every
// character written as itself.
func plainText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return html.UnescapeString(string(htmlAnyTag.ReplaceAll(b, nil)))
}
