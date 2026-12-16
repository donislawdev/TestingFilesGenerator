package guard

import (
	"fmt"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
)

// The PDF preset takes no more pages than a PDF does.
//
// The range is written down for the reason the table preset's is (see
// TestTheTabularPresetTakesTheRangesTheSheetDeclares), and a written down
// number goes stale green. The floor is the preset's own - two, because one
// page is a file of the set already - so only that it stands inside the PDF's
// range is asked, and the ceiling has to be the PDF's.
func TestThePdfPresetTakesThePagesThePdfDeclares(t *testing.T) {
	pdf, err := format.Get("pdf")
	if err != nil {
		t.Fatalf("this build has no PDF, so the preset built on one cannot be checked: %v", err)
	}
	p, err := preset.Get("pdf-intake")
	if err != nil {
		t.Fatalf("this build has no pdf-intake preset: %v", err)
	}

	// The canary: a preset taking a page more than the PDF has to be refused,
	// or the comparison below passes against any number.
	declared, ok := settingNamed(pdf, "pages")
	if !ok {
		t.Fatal("the PDF declares no pages setting, so nothing says what the preset may take")
	}
	if pagesOutside(format.Property{Name: "pages", Min: declared.Min, Max: declared.Max + 1}, pdf) == "" {
		t.Fatal("canary: a preset taking a page more than the PDF passed - this guard would pass against any range")
	}

	checked := 0
	for _, param := range p.Parameters {
		if problem := pagesOutside(param, pdf); problem != "" {
			t.Error(problem)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("the preset has no parameter, so nothing was compared")
	}
	t.Logf("%d parameter(s) inside the pages the PDF takes, %d to %d", checked, declared.Min, declared.Max)
}

// pagesOutside says how a parameter of the PDF preset strays from the setting
// of the same name the PDF declares, or nothing when it does not.
func pagesOutside(param format.Property, pdf format.Descriptor) string {
	declared, ok := settingNamed(pdf, param.Name)
	switch {
	case !ok:
		return fmt.Sprintf("the preset declares a parameter called %q and the PDF has no such setting, "+
			"so nothing says what its range should be", param.Name)
	case param.Max != declared.Max:
		return fmt.Sprintf("the preset takes %s up to %d and the PDF up to %d - the field and the refusal are "+
			"built from the first and the run is judged by the second", param.Name, param.Max, declared.Max)
	case param.Min < declared.Min:
		return fmt.Sprintf("the preset takes %s from %d and the PDF from %d", param.Name, param.Min, declared.Min)
	}
	return ""
}
