package command

import (
	"errors"

	"github.com/donislawdev/TestingFilesGenerator/internal/commandline"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// OfTool is a tool with what it was given, as the command line takes it. Every path is
// written from the root.
func OfTool(d tool.Descriptor, asked tool.Request) (commandline.Command, error) {
	if err := errors.Join(d.CheckEach(asked)...); err != nil {
		return nil, err
	}
	line := commandline.New(commandline.Tool, d.ID)
	for _, in := range d.Inputs {
		for _, path := range asked.Paths(in) {
			line.Argument(Absolute(path), in.Name)
		}
	}
	for _, p := range d.Settings {
		value := asked.Values[p.Name]
		if p.Text == format.TextFolder {
			value = Absolute(value)
		}
		if value != p.Default {
			line.Flag(commandline.Named(p.Name), value, p.Name)
		}
	}
	return line, nil
}

// ForTool is Write for a tool.
func ForTool(d tool.Descriptor, asked tool.Request) (Ready, error) {
	line, err := OfTool(d, asked)
	if err != nil {
		return Ready{}, err
	}
	return Write(line)
}
