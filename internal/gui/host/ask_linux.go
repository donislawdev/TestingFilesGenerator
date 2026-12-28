package host

import (
	"context"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
)

// askTheSystem asks the portal of the desktop. The question stands until the
// person answers it: there is nothing in the window that would stop it.
func askTheSystem(q chooser.Question) chooser.Answer { return chooser.Ask(context.Background(), q) }
