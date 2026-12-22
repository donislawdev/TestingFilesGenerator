package site

import (
	"html/template"
	"strings"
)

// AssistantFacts is what the pages about AI assistants list, read from the
// program: the apps tfg mcp config has a text for, and the tools and prompts
// the server answers with when an app asks what it has.
type AssistantFacts struct {
	Apps    []AssistantApp
	Tools   []AssistantTool
	Prompts []AssistantPrompt
	// Recipe is the recipe the server answers with when it is asked for the
	// files the page describes in words, so the page cannot show another one.
	Recipe string
}

// AssistantApp is one app, with the text that adds the server to it and what to
// do with that text. Name is empty for the entry that stands for any other app.
type AssistantApp struct {
	ID, Name, HowTo, Setup string
}

// AssistantTool is one tool an assistant can call. Writes is whether it needs
// the second permission, the one to make files.
type AssistantTool struct {
	Name, Title, Text string
	Writes            bool
	Takes             []AssistantField
}

// Anchor is the id of the tool's section on the page.
func (a AssistantTool) Anchor() string { return "tool-" + strings.ReplaceAll(a.Name, "_", "-") }

// AssistantField is one thing a tool or a prompt takes. The name of a field
// inside another one carries the way to it, such as files[].id.
type AssistantField struct {
	Name, Kind, Text string
	Required         bool
}

// Says is the text with the words a reader would type as code.
func (f AssistantField) Says() template.HTML { return entities(withCode(f.Text)) }

// AssistantPrompt is a conversation the server offers to start.
type AssistantPrompt struct {
	Name, Title, Text string
	Takes             []AssistantField
}
