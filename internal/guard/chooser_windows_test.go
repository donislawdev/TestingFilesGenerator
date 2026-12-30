//go:build windows

package guard

import (
	"os"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
)

// The dialog of File Explorer is asked through the table of methods each COM
// object carries, by place, and the places come from a header of the Windows
// SDK (internal/gui/chooser/dialog_windows.go). Nothing checks them while the
// program builds, and a wrong one calls another method of the dialog - one
// that may take the same arguments and answer success.
//
// So a real dialog is made, set up and read back without being shown, for
// pairs of questions that differ in one thing each, and the dialog must
// differ in exactly that thing. A setter or a getter at a wrong place leaves
// both questions reading the same, which is the failure this catches - the
// contrast is the test reaching the state it holds (CLAUDE.md, trap 1).
func TestTheDialogOfWindowsHoldsWhatItWasAskedFor(t *testing.T) {
	folder := t.TempDir()
	recipes := []chooser.Sort{{Name: "Recipes", Patterns: []string{"*.yaml", "*.yml"}}}

	file, ok := chooser.Inspect(chooser.Question{Kind: chooser.File, Title: "Choose a recipe",
		Sorts: recipes, Everything: "All files", In: folder})
	if !ok {
		t.Fatal("no dialog could be made or set up on this computer, so nothing was held. " +
			"The dialog of File Explorer is there on every Windows with a desktop, and a runner of CI has one.")
	}
	chosenFolder, ok := chooser.Inspect(chooser.Question{Kind: chooser.Folder, Title: "Choose a folder"})
	if !ok {
		t.Fatal("a dialog for a folder could not be set up, where one for a file could")
	}

	saved, ok := chooser.Inspect(chooser.Question{Kind: chooser.NewFile, Title: "Save the recipe",
		Sorts: recipes, Everything: "All files", In: folder, Name: "fixtures.yaml"})
	if !ok {
		t.Fatal("a dialog for a file to write could not be set up, where one for a file could")
	}

	// The class of the dialog that saves, and SetFileName: only that dialog asks before it
	// replaces a file, needs none to be there and holds the name it was given.
	if !saved.AsksToReplace || saved.FileMustExist || saved.PicksFolders || !saved.FileSystemOnly || file.AsksToReplace {
		t.Errorf("the dialog for a file to write is set up as %+v, and the one for a file to read as %+v", saved, file)
	}
	if saved.Name != "fixtures.yaml" || file.Name != "" {
		t.Errorf("the dialog offers the name %q for a file to write and %q for one to read, "+
			"so methodSetFileName or methodGetFileName points at another method", saved.Name, file.Name)
	}
	if !saved.KindsOffered || !sameFolder(t, saved.Folder, folder) {
		t.Errorf("the dialog for a file to write would open in %q with kinds of file: %v", saved.Folder, saved.KindsOffered)
	}

	// SetOptions and GetOptions: the folder question, and only it, picks
	// folders, and both stay on the file system.
	if file.PicksFolders || !chosenFolder.PicksFolders {
		t.Errorf("picks folders: %v for a file and %v for a folder - the options set are not the options read, "+
			"so methodSetOptions or methodGetOptions points at another method", file.PicksFolders, chosenFolder.PicksFolders)
	}
	if !file.FileSystemOnly || !chosenFolder.FileSystemOnly {
		t.Errorf("held to the file system: %v for a file and %v for a folder, and both were asked to be",
			file.FileSystemOnly, chosenFolder.FileSystemOnly)
	}
	if !file.FileMustExist {
		t.Error("the dialog for a file to read does not require the file to be there")
	}

	// SetFileTypes: the dialog takes one list of kinds and refuses a second,
	// so a dialog for a file offered kinds refuses the list Inspect offers
	// again, and one offered none takes it. Two questions for a file,
	// because a dialog for a folder refuses every list (measured
	// 2026-12-14). GetFileTypeIndex is no witness either: before the dialog
	// is shown it answers nought with kinds or without.
	anyFile, ok := chooser.Inspect(chooser.Question{Kind: chooser.File, Title: "Choose a file"})
	if !ok {
		t.Fatal("a dialog for a file offered no kinds could not be set up, where one offered kinds could")
	}
	if !file.KindsOffered || anyFile.KindsOffered {
		t.Errorf("holds kinds of file: %v when offered them and %v when not - want true and false, "+
			"so methodSetFileTypes points at another method", file.KindsOffered, anyFile.KindsOffered)
	}
	if chosenFolder.KindsOffered {
		t.Error("a dialog for a folder reads as holding kinds of file, and a folder is offered none")
	}

	// SetFolder, GetFolder and the item's GetDisplayName: the folder given
	// is the folder read, and none given reads as something else. Inspect
	// gives the folder above as the default after it, so SetDefaultFolder,
	// the place before SetFolder, reads as that folder instead - before the
	// dialog is shown the two are otherwise alike (one-time mutation,
	// 2026-12-14).
	if !sameFolder(t, file.Folder, folder) {
		t.Errorf("the dialog would open in %q, and it was given %q - methodSetFolder, methodGetFolder "+
			"or itemMethodGetDisplayName points at another method", file.Folder, folder)
	}
	if chosenFolder.Folder != "" && sameFolder(t, chosenFolder.Folder, folder) {
		t.Errorf("a dialog given no folder would open in %q too, so the folder read is not the one given", folder)
	}
}

// sameFolder is whether two paths name one folder on the disk, which a short
// name in TEMP and the long name the shell answers with both do.
func sameFolder(t *testing.T, a, b string) bool {
	t.Helper()
	if a == "" || b == "" {
		return false
	}
	first, err := os.Stat(a)
	if err != nil {
		return false
	}
	second, err := os.Stat(b)
	if err != nil {
		t.Fatalf("the folder given to the dialog is gone: %v", err)
	}
	return os.SameFile(first, second)
}
