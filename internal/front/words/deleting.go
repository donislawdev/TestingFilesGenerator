package words

// What the window says about deleting the files of a run.

const (
	TipDelete     = "Deletes only the files this run created. You confirm it first."
	DeletingFiles = "Deleting files"
	CheckingFiles = "Checking that the files were not changed..."
	TipStopDelete = "Stops after the file that is being deleted. The files that are left stay."
	DeletedStayed = "A file that was changed after the run is never deleted. The manifest stays with the files that are left."
)

// What is left to do when the files of a run are gone and the system would not let go
// of its manifest. The run stays in the list for as long as the manifest is there.
const (
	RecordStays      = "The files of this run are deleted"
	RecordStaysBody  = "Its manifest is still in the folder, so the run stays in this list."
	DeleteRecord     = "Delete the manifest..."
	TipDeleteRecord  = "Deletes what this run saved beside its files. You confirm it first."
	DeleteRecordAsk  = "Delete the manifest of this run?"
	DeleteRecordBody = "There are no files of this run in the folder. The instructions beside the manifest are deleted too, unless somebody changed them."
	DeleteRecordYes  = "Delete the manifest"
	RecordGone       = "The manifest is deleted"
)

// DeleteFiles is the button that leads to that question. The number is of the whole
// run, also while the table shows a part of it, and it is of nothing else that lies
// in the folder.
func DeleteFiles(files int64) string {
	if files == 1 {
		return "Delete the created file..."
	}
	return "Delete the " + Grouped(files) + " created files..."
}

// DeleteAsk is the question before the files of a run are deleted.
func DeleteAsk(files int64) string { return "Delete " + Files(files) + "?" }

// DeleteBody says what stays and that it cannot be undone.
const DeleteBody = "A file that was changed after the run stays, and so does everything the run did not create. This cannot be undone."

// DeleteYes is the button that does it.
func DeleteYes(files int64) string { return "Delete " + Files(files) }

// Deleted is what was deleted, and how many files stayed.
func Deleted(gone, stayed int64) string {
	if stayed == 0 {
		return Files(gone) + " deleted."
	}
	return Files(gone) + " deleted, " + Grouped(stayed) + " stayed, either changed after the run or impossible to delete."
}

// InstructionsStayed is said when the files of a run are gone and what the run
// wrote about them is not.
func InstructionsStayed(path string) string {
	return "The instructions of this run were changed after it, so they are still there: " + path
}
