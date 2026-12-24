package guard

import (
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// TestASizeUnderTheLeastASettingTakesIsRefused asks a setting that takes a size
// from one byte up, and the canary, one that takes any, for the same three. A
// limit of nothing is one no photo fits.
func TestASizeUnderTheLeastASettingTakesIsRefused(t *testing.T) {
	for _, c := range []struct {
		least int64
		raw   string
		fits  bool
	}{{1, "0b", false}, {1, "1b", true}, {0, "0b", true}, {2048, "1kb", false}, {2048, "2kb", true}} {
		p := format.Property{Name: "limit", Kind: format.PropertySize, Min: c.least}
		if bad := p.Allows(c.raw); (bad.String() == "") != c.fits {
			t.Errorf("from %d B: %s was answered with %q, and it fits: %v", c.least, c.raw, bad.String(), c.fits)
		}
	}
}
