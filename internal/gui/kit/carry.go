package kit

import "github.com/donislawdev/TestingFilesGenerator/internal/legal"

// packagePath is this package as the licence registry names it.
const packagePath = "github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"

// The icons under icons/ were drawn by others, so a binary that holds them says
// so when it is asked what it carries.
func init() {
	legal.Carrying(packagePath)
}
