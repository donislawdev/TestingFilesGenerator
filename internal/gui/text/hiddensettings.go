package text

import "strings"

// The line where settings that change nothing now would stand on a form: what
// they are and the change that brings them back - parts.hiddenLine. Apart
// from screens.go, which stood at the longest a file here may be.

// HiddenSettingsAvailableWhen is the quiet line where settings that change
// nothing now would stand: the change that brings them back, then their names
// - "Available when Signal is traces: Depth and Status mix." Without it the
// settings of another signal, or the password of an archive with no lock,
// were simply not on the screen, and nothing said they were there to be had.
//
// The names come last so nothing in the sentence agrees with them: a setting
// is often named by a plural noun, and "Directory entries appears" read wrong
// in both languages the window speaks.
func HiddenSettingsAvailableWhen(names []string, when string) string {
	return sayf("HiddenSettingsAvailableWhen", "Available when {{.When}}: {{.Names}}.",
		map[string]any{"Names": Joined(names, true), "When": when})
}

// HiddenSettingsAvailableWithOther is the same line for settings no one change
// brings back, which names the settings that hide them instead.
func HiddenSettingsAvailableWithOther(names, on []string) string {
	return sayf("HiddenSettingsAvailableWithOther", "Available with other values of {{.On}}: {{.Names}}.",
		map[string]any{"Names": Joined(names, true), "On": Joined(on, true)})
}

// SettingIs is a setting at one of some values, as the line about hidden
// settings says it: "Signal is logs or traces".
func SettingIs(label string, values []string) string {
	return sayf("SettingIs", "{{.Setting}} is {{.Values}}", map[string]any{"Setting": label, "Values": Joined(values, false)})
}

// SettingAtLeast is a number at a floor or above: "Depth is 1 or more".
func SettingAtLeast(label string, floor int64) string {
	return sayf("SettingAtLeast", "{{.Setting}} is {{.Floor}} or more", map[string]any{"Setting": label, "Floor": floor})
}

// SettingFilledIn is a text with anything in it: "Password is filled in".
func SettingFilledIn(label string) string {
	return sayf("SettingFilledIn", "{{.Setting}} is filled in", map[string]any{"Setting": label})
}

// EitherOf is changes any one of which would do, each already a clause of its
// own - so they are set apart more than the values inside one: "Signal is logs
// or traces, or Exemplars is on".
func EitherOf(clauses []string) string {
	if len(clauses) < 2 {
		return strings.Join(clauses, "")
	}
	return sayf("ClausesJoinedOr", "{{.Head}}, or {{.Last}}",
		map[string]any{"Head": strings.Join(clauses[:len(clauses)-1], listSeparator), "Last": clauses[len(clauses)-1]})
}
