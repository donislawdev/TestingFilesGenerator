package guard

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// longestMCPAnswer is the most one answer may weigh. The model pays for every
// byte of it, and apps cut a long one in the middle.
const longestMCPAnswer = 20 << 10

// TestAnAssistantIsToldOfEverythingThisBuildCanDo asks the server about every
// capability the parity guard knows, by the names it has there. A format, a
// setting, a preset, a damage or a tool added tomorrow has to be on the other
// end without anybody touching the server.
func TestAnAssistantIsToldOfEverythingThisBuildCanDo(t *testing.T) {
	c := startMCP(t, true, false)
	told := map[string]string{}
	read := func(name string, arguments map[string]any) string {
		text, refused := c.call(name, arguments)
		if refused {
			t.Fatalf("%s %v was refused: %s", name, arguments, text)
		}
		if len(text) > longestMCPAnswer {
			t.Errorf("%s %v answers %d bytes and the most is %d", name, arguments, len(text), longestMCPAnswer)
		}
		return text
	}
	catalog := read("list_catalog", nil)
	keys := read("list_catalog", map[string]any{"kind": "recipe_keys"})
	about := func(kind, id string) string {
		if !strings.Contains(catalog, `"id":"`+id+`"`) {
			t.Errorf("list_catalog does not name the %s %s", kind, id)
		}
		at := kind + " " + id
		if told[at] == "" {
			told[at] = read("describe", map[string]any{"kind": kind, "id": id})
		}
		return told[at]
	}
	// The parity guard asks for the damages in one of its own, so they are not
	// among its capabilities.
	all := capabilities()
	for _, d := range damage.All() {
		all = append(all, "damage:"+d.ID)
	}
	if len(damage.All()) < 5 {
		t.Fatalf("only %d damages, so the registry is not the one of the program", len(damage.All()))
	}
	asked := 0
	for _, capability := range all {
		kind, name, _ := strings.Cut(capability, ":")
		id, setting, has := strings.Cut(name, ".")
		asked++
		var answer, want string
		switch kind {
		case "recipe":
			answer, want = keys, name
		case "property":
			answer, want = about("format", id), setting
		default:
			answer, want = about(kind, id), id
			if has {
				want = setting
			}
		}
		if !strings.Contains(answer, `"`+want+`"`) {
			t.Errorf("%s: the answer of the server does not name it", capability)
		}
	}
	if asked < 300 {
		t.Fatalf("only %d capabilities were asked about, so this guard is no longer reading the registries", asked)
	}
	// The canary: a name no build has is missing from the same answers.
	if strings.Contains(catalog, `"id":"nosuchformat"`) || strings.Contains(keys, `"targets.nosuch"`) {
		t.Error("the answers hold a name that does not exist, so finding one in them proves nothing")
	}
}

// TestEveryRecipeKeyOfATargetIsAFieldAnAssistantCanFill compares the fields of
// plan_files with the keys the recipe reads.
func TestEveryRecipeKeyOfATargetIsAFieldAnAssistantCanFill(t *testing.T) {
	leftOut := map[string]string{
		"targets.label": "one switch for the whole request says it, label, because the recipe writer has no place for one of a target",
		"targets.fill":  "no build takes it yet: a recipe that says it is refused",
	}
	c := startMCP(t, true, false)
	listed, _ := c.ask("tools/list", nil)
	fields := map[string]bool{}
	for _, it := range listed["tools"].([]any) {
		if entry := it.(map[string]any); entry["name"] == "plan_files" {
			walkFields(entry["inputSchema"].(map[string]any)["properties"].(map[string]any)["files"].(map[string]any)["items"], "targets", fields)
		}
	}
	if len(fields) < 15 {
		t.Fatalf("plan_files takes %v, too little to be the fields of a target", fields)
	}
	for _, key := range recipe.Keys() {
		if strings.HasPrefix(key, "targets.") && !fields[key] && leftOut[key] == "" {
			t.Errorf("a recipe reads %s and an assistant cannot say it. Give fileSpec a field for it, or say in leftOut why not", key)
		}
	}
	known := recipe.Keys()
	for field := range fields {
		// A key inside another, such as the format of what an archive holds, is
		// not in the list the recipe gives.
		if strings.Count(field, ".") == 1 && !slices.Contains(known, field) {
			t.Errorf("plan_files takes %s and a recipe does not read it", field)
		}
	}
}

// walkFields collects the names of an object of a schema and of the objects
// inside it, as a recipe key spells them.
func walkFields(node any, at string, into map[string]bool) {
	object, ok := node.(map[string]any)
	if !ok {
		return
	}
	if items, ok := object["items"]; ok {
		walkFields(items, at, into)
	}
	properties, _ := object["properties"].(map[string]any)
	for name, value := range properties {
		into[at+"."+name] = true
		walkFields(value, at+"."+name, into)
	}
}

// commandsForAnAssistant is what stands for each command of the command line on
// the side of an assistant: a tool, or why there is none.
var commandsForAnAssistant = map[string]string{
	"generate": "plan_files, then generate_files",
	"validate": "plan_files, which refuses what validate refuses and gives the numbers besides",
	"verify":   "verify_files",
	"cleanup":  "clean_up_files, for the runs of the conversation and no others",
	"recipe":   "none: save_recipe writes the settled shape already",
	"preset":   "list_catalog and describe, and plan_files with preset. The recipe in its answer is what eject prints",
	"formats":  "list_catalog and describe",
	"damage":   "list_catalog and describe",
	"tool":     "inspect_files and run_writing_tool",
	"mcp":      "none: what an assistant may do is said by a person",
	"version":  "get_status",
	"license":  "none: it is a text for a person",
	"help":     "none: the instructions of the server are its help",
}

// TestEveryCommandHasItsPlaceOnTheSideOfAnAssistant is parity for the third
// surface: a new command has to be given a tool or a reason.
func TestEveryCommandHasItsPlaceOnTheSideOfAnAssistant(t *testing.T) {
	left := maps.Clone(commandsForAnAssistant)
	for _, c := range cli.Commands() {
		if left[c.Verb] == "" {
			t.Errorf("tfg %s is on nobody's list. Say in commandsForAnAssistant which tool stands for it, or why none does", c.Verb)
		}
		delete(left, c.Verb)
	}
	for verb := range left {
		t.Errorf("commandsForAnAssistant names %s and there is no such command", verb)
	}
}

// mcpWords is the digest of every word the server puts in front of a model
// before anybody asks it anything.
const mcpWords = "8febeabbb528ec1f"

// TestTheWordsAModelReadsChangeOnlyOnPurpose holds a digest of the instructions,
// the tools, the prompts and the fields. These words decide what a model does on
// somebody's computer, so a change of them is a line in a review, never
// something that came along with another one.
//
// The names and the arguments are a contract as well: people write prompts and
// scripts around them.
func TestTheWordsAModelReadsChangeOnlyOnPurpose(t *testing.T) {
	c := startMCP(t, true, true)
	var all []any
	for _, method := range []string{"server/discover", "tools/list", "prompts/list"} {
		result, bad := c.ask(method, nil)
		if bad != nil {
			t.Fatal(bad)
		}
		delete(result, "_meta")
		all = append(all, result)
	}
	for _, p := range all[2].(map[string]any)["prompts"].([]any) {
		prompt := p.(map[string]any)
		blanks := map[string]any{}
		for _, a := range prompt["arguments"].([]any) {
			name := a.(map[string]any)["name"].(string)
			blanks[name] = "<" + name + ">"
		}
		result, bad := c.ask("prompts/get", map[string]any{"name": prompt["name"], "arguments": blanks})
		if bad != nil {
			t.Fatal(bad)
		}
		delete(result, "_meta")
		all = append(all, result)
	}
	text, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	// A model has no terminal of its own and no page to turn to, so a word that
	// sends it there sends it nowhere, or to a shell it was not given.
	for _, elsewhere := range []string{"`tfg ", "The page of"} {
		if strings.Contains(string(text), elsewhere) {
			t.Errorf("a model is told to look at %q. Say which of the tools here answers that", elsewhere)
		}
	}
	if len(text) > 24<<10 {
		t.Errorf("everything a model is told before it starts weighs %d bytes, and it is paid for in every conversation", len(text))
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(text))[:16]; got != mcpWords {
		t.Errorf("the words a model reads changed. When that was the point, read them once more as somebody who "+
			"would misuse them, then set mcpWords to %q", got)
	}
}
