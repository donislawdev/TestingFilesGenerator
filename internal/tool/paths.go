package tool

import "github.com/donislawdev/TestingFilesGenerator/internal/core"

// Paths is every path an input was given: the one it holds, or each of
// several where the input takes many (core.JoinPaths).
func (r Request) Paths(in Input) []string {
	value := r.Inputs[in.Name]
	if in.Many {
		return core.SplitPaths(value)
	}
	if value == "" {
		return nil
	}
	return []string{value}
}
