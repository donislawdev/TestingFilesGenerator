package duplicates

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// NotAFolderError is a file given where a folder goes.
type NotAFolderError struct {
	Path string
}

// AboutSetting is the input this is about, so a form marks its box.
func (e *NotAFolderError) AboutSetting() string { return InputFolders }

// Said is the whole refusal, for a window that says it in its own language.
func (e *NotAFolderError) Said() core.Said {
	return tool.Said(
		core.Says("duplicates.IsAFile", "%s is a file and this looks through folders", core.A("Path", e.Path)),
		core.Says("duplicates.ComparesWhatIsInFolders", "it compares the files in the folders it is given with each other"),
		core.Says("duplicates.NameTheFolder", "name the folder the file is in"),
	)
}

func (e *NotAFolderError) Error() string { return e.Said().String() }

// Class says this is a mistake in the request.
func (e *NotAFolderError) Class() tool.Class { return tool.Asked }

// changedError is a file that was not the same from the listing to the end of
// the read, so its content is the content of no version of it. It ends no run:
// the file is named and the rest goes on.
type changedError struct{}

// Said is why, for the line that names the file.
func (e *changedError) Said() core.Said {
	return core.Says("duplicates.Changed", "it changed while it was being read, so run the tool again once nothing writes to it")
}

func (e *changedError) Error() string { return e.Said().String() }
