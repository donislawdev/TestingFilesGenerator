package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// The address the button carries is the one in the sponsor file GitHub reads.
//
// Two places name where the money goes: this program and .github/FUNDING.yml.
// They are read by different people at different times and nothing links them,
// so the day one moves the other keeps pointing at the old page - and the failure
// is somebody arriving somewhere that no longer takes payments, which nobody here
// would ever see.
func TestTheSponsorFileAndTheWindowAgreeWhereTheMoneyGoes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "FUNDING.yml"))
	if err != nil {
		// A fresh clone of a source archive has no .github directory, and this
		// guard reads a document rather than the code - so it says so and stops
		// rather than failing for a reason that is not a defect.
		t.Skipf("no sponsor file to compare against: %v", err)
	}
	if !strings.Contains(string(raw), text.SupportURL) {
		t.Errorf(".github/FUNDING.yml does not name %q, so the button in the window and\n"+
			"the sponsor button on the repository lead to different places.\nThe file says:\n%s",
			text.SupportURL, raw)
	}
}
