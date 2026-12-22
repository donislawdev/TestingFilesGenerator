package tool

// AppendNote adds a note when it has something to say.
func AppendNote(notes []Noted, id string, items []string) []Noted {
	if len(items) == 0 {
		return notes
	}
	return append(notes, Noted{ID: id, Items: items})
}

// OrEmpty is a list, never nil, so a script reading the answer can count it
// without asking first whether it is there.
func OrEmpty(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}
