package logfile

import (
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// When each setting of a log changes it, declared once beside the setting.
// The format package refuses a setting asked for where it changes nothing and
// a window hides it there, both from these.
//
// Until 2026-12-01 each rule was a refusal written into the reading of its
// setting (options.go), which no window could read - tools/probes/
// pairconflicts measured 14 values here that a window offered and the run
// then refused (docs/USTAWIENIA-WARUNKOWE-2026-12-01.md). The rule those
// refusals learned on 2026-08-31, that a value at its default was not asked
// for, is the format package's now, for every format.

var (
	onlyAdvancing = format.When("timestamps", "advancing").
			For(core.Says("log.ARateSaysHowFast", "a rate says how fast entries arrive"))
	onlyWeb = format.When("entry_format", shapesWhere(func(s *shape) bool { return s.web })...).
		For(core.Says("log.OnlyARequestHasAMethod", "only a web server shape carries a request method"))
	onlyWebAddress = format.When("entry_format", shapesWhere(func(s *shape) bool { return s.web })...).
			For(core.Says("log.OnlyARequestHasAnAddress", "only a web server shape carries a client address"))
	// JSON lines carry a status of their own, so a status mix applies there
	// too - it is the address and the method that have no place outside a
	// web shape.
	onlyWithAStatus = format.When("entry_format", shapesWhere(func(s *shape) bool { return s.web || s.id == "json-lines" })...).
			For(core.Says("log.OnlySomeShapesHaveACode", "only a web server shape and JSON Lines carry a response code"))
	onlyLevelled = format.When("entry_format", shapesWhere(func(s *shape) bool { return s.levelled })...).
			For(core.Says("log.OnlySomeShapesHaveALevel", "only the plain and JSON Lines shapes carry a severity"))
)

// shapesWhere is every entry format whose shape answers yes, read from the
// table of shapes rather than kept as a second list beside it.
func shapesWhere(yes func(*shape) bool) []string {
	var out []string
	for id, s := range shapes {
		if yes(s) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}
