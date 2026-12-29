package guard

import (
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/version"
)

// The licence notice points somewhere that is always there.
//
// It named two files and nothing else - the licence beside the source, and the
// third party notices. Somebody who downloaded only the window binary has
// neither of them next to it, so the one screen whose entire purpose is
// pointing somewhere was pointing at nothing (O108). Naming the canonical
// address as well costs a line and cannot go missing.
//
// It asks for an address rather than for particular words, because the wording
// is the sort of thing that gets improved and the property is that a reader who
// has only the binary can still get to the licence.
func TestTheLicenceNoticePointsSomewhereThatAlwaysExists(t *testing.T) {
	if !strings.Contains(version.LicenceNotice, "https://") {
		t.Errorf("the licence notice names no address:\n%s\n"+
			"Everything it points at is a file, and somebody who downloaded only the binary has "+
			"none of them - so the notice is a dead end for exactly the reader it is for.",
			version.LicenceNotice)
	}
}
