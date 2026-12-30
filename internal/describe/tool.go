package describe

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// Tool is what "tfg tool list --json" and "tfg tool show --json" return.
//
// The settings ride in the same Property a format, a preset and a damage
// use, because a tool setting IS a format.Property - a script that draws a
// field from one draws it from the others with no new code.
type Tool struct {
	ID string `json:"id"`
	// Title is what the window calls the tool, and Shows what a run of it can answer
	// with. Added on 2026-12-29, which widens this output.
	Title    string   `json:"title"`
	Question string   `json:"question"`
	Detail   string   `json:"detail"`
	Shows    []string `json:"shows"`
	// Effect is reads for a tool that changes nothing on the disk and writes
	// for one that adds a file or a folder. Added on 2026-12-22, which widens
	// this output and changes the meaning of no key in it.
	Effect   string      `json:"effect"`
	Inputs   []ToolInput `json:"inputs,omitempty"`
	Settings []Property  `json:"settings,omitempty"`
}

// ToolInput is one thing a tool works on.
type ToolInput struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	// Many is an input that takes several paths. In a request to the server for
	// assistants they are one value, each path in quotes with a space between.
	// Added on 2026-12-24, which widens this output.
	Many   bool   `json:"many,omitempty"`
	Detail string `json:"detail"`
}

// ToolOf is one tool as a script sees it.
func ToolOf(d tool.Descriptor) Tool {
	inputs := make([]ToolInput, 0, len(d.Inputs))
	for _, in := range d.Inputs {
		inputs = append(inputs, ToolInput{Name: in.Name, Kind: string(in.Kind), Many: in.Many, Detail: in.Detail})
	}
	return Tool{
		ID: d.ID, Title: d.Title, Question: d.Question, Detail: d.Detail, Shows: d.Shows, Effect: string(d.Effect),
		Inputs: inputs, Settings: PropertiesOf(d.Settings),
	}
}
