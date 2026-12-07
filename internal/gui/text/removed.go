package text

// What stands where a batch was removed, until the next change to the list -
// parts.UndoLine. Apart from screens.go, which stood at the longest a file here
// may be.

// BatchRemoved says which batch went, in the words its folded head said:
// "Batch removed: files · png · 10 files · 1mb". Plain when the head said
// nothing.
//
// The head's words and not its number, because the number moved: the batch
// that stood under the one removed carries it now, one line below.
func BatchRemoved(summary string) string {
	if summary == "" {
		return say("BatchRemoved", "Batch removed")
	}
	return sayf("BatchRemovedSaying", "Batch removed: {{.Summary}}", map[string]any{"Summary": summary})
}

// ButtonUndo puts back what the last change to the list replaced - a batch
// removed, or the form a recipe was opened over - as it was.
func ButtonUndo() string { return say("ButtonUndo", "Undo") }
