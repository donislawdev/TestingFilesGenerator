package mcp

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/donislawdev/TestingFilesGenerator/internal/mcp/protocol"
)

// longestBlank is the longest thing a person can fill a blank with. A path or an
// address is of no use shortened, so a longer one is refused.
const longestBlank = 1000

// conversation is a prompt with the text it stands for. A blank is {name}, and a
// line holding one that was left empty is dropped.
type conversation struct {
	protocol.Prompt
	lines []string
}

func conversations() []conversation {
	blank := func(name, description string, required bool) protocol.PromptArgument {
		return protocol.PromptArgument{Name: name, Description: description, Required: required}
	}
	return []conversation{
		{protocol.Prompt{
			Name: "test_an_upload_form", Title: "Test an upload form",
			Description: "Makes a set of files around the size limit and the types your form takes, with what the form should do with each.",
			Arguments: []protocol.PromptArgument{
				blank("limit", "The size limit of the form, such as 10mb", true),
				blank("types", "The types it takes, such as jpg, png, pdf", false),
			},
		}, []string{
			"I want to test an upload form with a size limit of {limit}.",
			"It takes these types: {types}.",
			"Use the preset upload-validation of Testing Files Generator. Look at its parameters with describe, plan the set and show me what it holds before you make it.",
			"Then make the files and list which of them the form should take and which it should turn away.",
		}},
		{protocol.Prompt{
			Name: "test_an_api", Title: "Test an API with files",
			Description: "Makes files for an endpoint that takes uploads, and the requests that send them.",
			Arguments: []protocol.PromptArgument{
				blank("address", "The whole address the files are sent to, with http or https at the start", true),
				blank("client", "What sends them: curl, postman, bruno, k6 or jmeter", false),
			},
		}, []string{
			"I want to test an endpoint that takes files, at {address}.",
			"I send requests with {client}.",
			"Ask me what it should take and what its limits are. Then plan a set with Testing Files Generator, show me the plan, make the files, and write the requests with the tool api-requests.",
			"Tell me how to run them and how to check the answers.",
		}},
		{protocol.Prompt{
			Name: "why_was_it_rejected", Title: "Why was this file rejected?",
			Description: "Looks a file up in the manifest it came with and says what was tested with it.",
			Arguments: []protocol.PromptArgument{
				blank("file", "The name of the file", true),
				blank("manifest", "The path of the manifest beside it", true),
			},
		}, []string{
			"My system turned away the file {file}.",
			"Read the manifest {manifest} with Testing Files Generator and find it.",
			"Tell me what is unusual about the file, what a correct system should do with it and why, and whether my system was right.",
		}},
		{protocol.Prompt{
			Name: "files_for_ci", Title: "Put test files into CI",
			Description: "Turns the files you need into a recipe that makes the same ones in every build.",
			Arguments: []protocol.PromptArgument{
				blank("purpose", "What the files are for", true),
			},
		}, []string{
			"I need test files in CI for this: {purpose}.",
			"Plan them with Testing Files Generator and show me the plan. When I agree, save the recipe into the repository.",
			"Then show me the build step that runs tfg generate with it before the tests, and how the tests can read the expected reactions from the manifest.",
		}},
	}
}

func prompts() []protocol.Prompt {
	all := conversations()
	out := make([]protocol.Prompt, len(all))
	for i, c := range all {
		out[i] = c.Prompt
	}
	return out
}

// say is a prompt with its blanks filled in.
func say(name string, given map[string]string) (string, error) {
	all := conversations()
	c := all[slices.IndexFunc(all, func(c conversation) bool { return c.Name == name })]
	known := map[string]string{}
	for _, a := range c.Arguments {
		if n := utf8.RuneCountInString(given[a.Name]); n > longestBlank {
			return "", fmt.Errorf("%s is %d characters long and the prompt %s takes at most %d. Give a shorter one", a.Name, n, name, longestBlank)
		}
		value := protocol.Clean(strings.TrimSpace(given[a.Name]), longestBlank)
		if value == "" && a.Required {
			return "", fmt.Errorf("the prompt %s needs %s: %s", name, a.Name, a.Description)
		}
		known[a.Name] = value
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if _, ok := known[name]; !ok {
			return "", fmt.Errorf("the prompt has no blank called %q", protocol.Clean(name, 60))
		}
	}
	var out []string
	for _, line := range c.lines {
		if filled, whole := fillIn(line, known); whole {
			out = append(out, filled)
		}
	}
	return strings.Join(out, "\n"), nil
}

// fillIn puts the values into a line, and says whether every blank of it had
// one. In one pass, so a value holding {something} stays the text it is.
func fillIn(line string, values map[string]string) (string, bool) {
	whole := true
	pairs := make([]string, 0, 2*len(values))
	for name, value := range values {
		if value == "" && strings.Contains(line, "{"+name+"}") {
			whole = false
		}
		pairs = append(pairs, "{"+name+"}", value)
	}
	return strings.NewReplacer(pairs...).Replace(line), whole
}
