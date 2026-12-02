package text

import "github.com/donislawdev/TestingFilesGenerator/internal/core"

// DetailSize is the explanation beside the size box on both batch screens:
// the units, what they count in, and what a plain number is. Apart from
// screens.go, which stood at the longest a file here may be.
//
// The units come from the table the parser reads (core.SizeUnits), so one
// added there is named here. Until 2026-12-02 the explanation gave only
// `10mb`, and the full list was in the refusal of a wrong unit - UX-GUI-008 in
// docs/UX-AUDIT-GUI-2026-12-01.md: somebody who did not know tb worked had
// nothing that said so.
func DetailSize() string {
	return sayf("DetailSize", "The units are {{.Units}}, and each counts in 1024s, so `10mb` is 10485760 bytes. A fraction such as `1.5gb` works when it comes to whole bytes. A plain number is a count of bytes.",
		map[string]any{"Units": Joined(sizeUnitsAsValues(), true)})
}

// sizeUnitsAsValues is every unit marked as a value a person types, the way
// `10mb` is marked beside it.
func sizeUnitsAsValues() []string {
	units := core.SizeUnits()
	for i, u := range units {
		units[i] = core.Backtick + u + core.Backtick
	}
	return units
}
