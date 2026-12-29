package guard

import (
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/onlysystem"
)

// The call can fail and says so with a zero, which nothing else would notice.
func TestWindowsAcceptsTheRuleAboutItsLibraries(t *testing.T) {
	if !onlysystem.Kept {
		t.Error("Windows refused to look for libraries in its own folder alone, so one put beside the program would be loaded")
	}
}
