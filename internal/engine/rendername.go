package engine

import (
	"fmt"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// indexToken is the one placeholder a name template understands.
const indexToken = "{index:04}"

// boundaryRoles names the three files of a boundary set in the order the sizes
// are built, which is one byte under the limit, the limit, one byte over.
//
// The words rather than the arithmetic, because the arithmetic form has a plus
// sign in it and these files exist to be dropped into upload forms, where a
// plus sign in a name is a well known way to lose an afternoon.
// Changed on 2026-08-18, decision of the owner. They used to be "under_limit"
// and "over_limit", which left out the number that matters: the file is one
// byte under, not merely under. The preset that builds a wider set has always
// named the distance - 10mb_under_1kb - so this is also two naming schemes
// becoming one, across a flag and a preset that answer the same question.
var boundaryRoles = [3]string{"under_1b", "at_limit", "over_1b"}

// renderName is the name of one file of t, which ends in ext unless the user
// wrote a template.
func renderName(t *Target, ext string, index int) (string, error) {
	tmpl := t.NameTmpl
	switch {
	case tmpl != "":
		// A template the user wrote wins. They asked for it by name.
	case t.BoundaryLimit > 0 && index < len(boundaryRoles):
		// A boundary set says which file is which. The role goes in as literal
		// text rather than as a token, so it still passes the same name checks
		// below - the id comes from the user and can hold anything.
		tmpl = t.ID + "_" + boundaryRoles[index] + ext
	default:
		tmpl = t.ID + "_" + indexToken + ext
	}
	name := strings.ReplaceAll(tmpl, indexToken, fmt.Sprintf("%04d", index+1))

	// Every token was just replaced, so a brace left over is a placeholder
	// that does not exist. Left alone it becomes part of the file name, and
	// somebody ends up with a file called invoice_{index}.pdf rather than the
	// numbering they asked for.
	if strings.Contains(name, "{") {
		return "", &RecipeError{Setting: SettingName,
			Detail: core.Says("engine.NameTemplateUnknown", "target %q has a name template this build does not understand: %q",
				core.A("Target", t.ID), core.A("Template", tmpl)),
			Remedy: core.Says("engine.NameTemplateFix", "The only placeholder is %s, so a name looks like invoice_%s.pdf",
				core.A("Placeholder", indexToken), core.A("Example", indexToken))}
	}

	if err := checkFileName(SettingName, core.Says("engine.Target", "target %q", core.A("Target", t.ID)), name); err != nil {
		return "", err
	}
	return name, nil
}
