package engine

import (
	"fmt"
	"maps"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

func (res *Result) entryFor(f PlannedFile, w wrote, materialized bool, failure error) manifest.File {
	var notes []manifest.Note
	for _, n := range f.Plan.Notes {
		notes = append(notes, res.note(n.Code, n.Detail))
	}

	label, _ := f.Plan.Properties[format.PropertyLabelEmbedded].(bool)
	props := f.Plan.Properties
	if label && f.Damaged() {
		// The generator wrote the label and a damage came after it. Where the
		// label sits differs by format - the first line of a text, pixels in
		// a picture, a part inside a package - so whether a damage reached it
		// cannot be said once for all of them. Measured 2026-11-09: zero-head
		// on txt overwrote the label it sat beside, and the manifest still
		// claimed it. So a damaged file never claims its label, and the note
		// says why (docs/DAMAGE-ETAP-2-2026-11-09.md section 4.7).
		label = false
		props = maps.Clone(props)
		props[format.PropertyLabelEmbedded] = false
		notes = append(notes, res.note("label_not_guaranteed",
			core.Says("engine.LabelNotGuaranteed", "The label was written before the file was damaged, so the damage may have overwritten it.")))
	}
	notes = res.withCutNote(notes, w.cut)

	e := manifest.File{
		ID:            f.ID,
		Path:          filepath.ToSlash(f.Name),
		Name:          f.Name,
		SendAs:        f.Target.SendAs,
		Materialized:  materialized,
		Bytes:         f.Plan.Bytes,
		Format:        f.Desc.ID,
		Fidelity:      string(f.Desc.Fidelity),
		Hashes:        manifest.Hashes{SHA256: w.sha},
		Seed:          core.SeedLabel(f.Seed),
		Generator:     manifest.GeneratorRef{Name: f.Desc.ID, Version: f.Desc.GeneratorVersion},
		Determinism:   string(f.Plan.Determinism),
		Properties:    props,
		LabelEmbedded: label,
		Damage:        damageFor(f, w.cut),
		Notes:         notes,
		Expected:      expectationFor(f),
		Group:         f.Target.Group,
		Purpose:       f.Target.Purpose,
		TargetID:      f.Target.ID,
	}

	if failure != nil {
		e.Failed = true
		e.Error = failure.Error()
		e.Materialized = false
		e.Notes = append(e.Notes, res.note("generation_failed",
			core.Says("engine.NotProduced", "This file was not produced. The run carried on and ended with the partial exit code.")))
	}
	return e
}

// Expected is what a system should do with f, as the manifest of the run will
// say it. For a screen that lists files before they are made.
func (f PlannedFile) Expected() manifest.Expected { return expectationFor(f) }

// NothingDeclared is what a manifest says of a file nobody stated an answer for.
const NothingDeclared = "No expectation was declared for this file."

func expectationFor(f PlannedFile) manifest.Expected {
	switch f.Target.Expected {
	case "":
		// Only where nothing was declared. A recipe that states an expectation
		// reaches the manifest unchanged, and the one statement that cannot be
		// true beside damage that breaks a format's rules - accept - is
		// refused while reading the recipe rather than quietly replaced here.
		if f.Damaged() {
			return damagedExpectation(f)
		}
		return manifest.Expected{
			Outcome:    manifest.OutcomeUnspecified,
			Detail:     NothingDeclared,
			Confidence: "policy_dependent",
		}
	case manifest.OutcomeAccept, manifest.OutcomeReject,
		manifest.OutcomeSanitize, manifest.OutcomeUnspecified:
		return manifest.Expected{
			Outcome:    f.Target.Expected,
			Reason:     f.Target.ExpectedReason,
			Confidence: "certain",
		}
	default:
		return manifest.Expected{
			Outcome:    manifest.OutcomeUnspecified,
			Detail:     fmt.Sprintf("Unrecognised expectation %q was declared.", f.Target.Expected),
			Confidence: "policy_dependent",
		}
	}
}
