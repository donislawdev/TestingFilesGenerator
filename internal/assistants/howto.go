package assistants

import (
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// HowTo is what a person does with the text of Setup, the same sentence on the
// command line and in the window.
func (a App) HowTo() core.Said {
	switch {
	case a.Way() == RunIt:
		return core.Says("assistants.RunTheLine",
			"Run this command in a terminal. It adds this program to %s for all your projects.", core.A("App", a.Name))
	case a.Way() == FillIn:
		return core.Says("assistants.FillInTheCommand",
			"Give the app the command and its argument where it asks for them. The app has to run on this computer.")
	case a.File == "":
		return core.Says("assistants.AddFromItsSettings",
			"In %s, open Settings, Developer, Edit Config and add the text to the file it shows. If the file already lists servers, add only the %s part to them. Then quit the app and open it again.",
			core.A("App", a.Name), core.A("Server", ServerName))
	case strings.HasSuffix(a.File, ".toml"):
		return core.Says("assistants.AddAtTheEnd",
			"Add the text at the end of the file %s in your home folder. Then start a new session of %s.",
			core.A("File", a.File), core.A("App", a.Name))
	}
	return core.Says("assistants.AddToTheFile",
		"Add the text to the file %s in your home folder. If the file already lists servers, add only the %s part to them. Then start %s again.",
		core.A("File", a.File), core.A("Server", ServerName), core.A("App", a.Name))
}
