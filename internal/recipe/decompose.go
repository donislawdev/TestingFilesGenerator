package recipe

import (
	"maps"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Reading a recipe back into the text a screen holds - Compose run backwards.
//
// The window opens a recipe file into its form, and the form holds text: a
// size is the "2mb" somebody wrote, not the bytes it comes to. So this hands
// back a Document, every value read by the same readers Parse reads it with,
// and the form shows exactly what Parse judged.
//
// It judges nothing a Document can carry. Whether a recipe describes a run is
// Parse's question - preset.ReadRecipe's for one that builds on a preset - and
// the caller asks it first, so a recipe this is handed has already passed. The
// readers below would add their problems again for one that had not, which is
// why every one of them reports into the same list rather than being trusted.
//
// What it does refuse is what a Document has no place for, because dropping it
// would hand the screen a different recipe than the file: a target that sets
// its own label, where the document has one for every target.

// Decompose reads a recipe document into the text a screen holds.
func Decompose(src []byte, name string) (Document, error) {
	raw, err := decode(src, name)
	if err != nil {
		return Document{}, err
	}
	p := &problems{name: name}
	d := Document{}

	if raw.Seed != nil {
		d.Seed, _ = oneValue(p, KeySeed, KeySeed, "seed: 7", raw.Seed)
	}
	if raw.Defaults != nil && raw.Defaults.Label != nil {
		if on, ok := oneFlag(p, KeyDefaultsLabel, KeyDefaultsLabel, raw.Defaults.Label); ok {
			d.Label = &on
		}
	}
	if raw.Output != nil {
		d.OutDir, _ = oneValue(p, KeyOutputDir, KeyOutputDir, "dir: ./fixtures", raw.Output.Dir)
		d.Manifest, _ = oneValue(p, KeyOutputManifest, KeyOutputManifest, "manifest: manifest.json", raw.Output.Manifest)
	}
	if ext := raw.extension(p); ext != nil {
		d.Extends, d.With = ext.Preset, ext.With
	}
	for i, rt := range raw.Targets {
		d.Targets = append(d.Targets, rt.draft(p, i))
	}
	return d, p.err()
}

// draft is one target as the text it was written with.
func (rt rawTarget) draft(p *problems, index int) TargetDraft {
	where := targetSpot(index, "")
	text := func(key string, s *scalar) string {
		v, _ := oneValue(p, where.of(key), where.String()+" {setting}", key+": ...", s)
		return v
	}
	t := TargetDraft{
		ID:        text(KeyID, rt.ID),
		Format:    text(KeyFormat, rt.Format),
		Count:     text(KeyCount, rt.Count),
		Size:      text(KeySize, rt.Size),
		SizeRange: text(KeySizeRange, rt.SizeRange),
		Boundary:  text(KeyBoundary, rt.Boundary),
		Name:      text(KeyName, rt.Name),
		Group:     text(KeyGroup, rt.Group),
		Purpose:   text(KeyPurpose, rt.Purpose),
		SendAs:    rt.sendAs(p, where),
	}
	if t.ID != "" {
		where = targetSpot(index, t.ID)
	}
	if rt.Label != nil {
		p.add(where.of(KeyLabel),
			core.Says("recipe.SetsItsOwnLabel", "%s sets its own label", core.A("Where", where)),
			core.Says("recipe.AScreenHasOneLabelSwitch", "the Several batches screen has one Label switch for every batch, so a batch that differs from the others cannot be shown"),
			core.Says("recipe.MoveTheLabelToDefaults", "move the setting to defaults: label, or run the recipe with tfg generate"))
	}
	t.Expected, t.ExpectedReason = expectation(p, where, rt.Expected)
	t.Properties = propertiesDraft(rt.Properties)
	// contains: [] is an archive holding nothing, which is not the same
	// statement as no contains at all - the reader keeps the two apart
	// (contentGroups), and so does this.
	if rt.Contains != nil {
		t.Contains = make([]ContentDraft, 0, len(rt.Contains))
	}
	for _, item := range rt.Contains {
		t.Contains = append(t.Contains, contentDraft(item))
	}
	for _, entry := range rt.Damage {
		t.Damage = append(t.Damage, damageDraft(entry))
	}
	return t
}

// propertiesDraft is a target's format settings as the text they were written
// with, or nil when it states none.
func propertiesDraft(raw map[string]scalar) map[string]string {
	if len(raw) == 0 {
		return nil
	}
	out := make(map[string]string, len(raw))
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		s := raw[key]
		if v, ok := s.value(); ok {
			out[key] = v
		}
	}
	return out
}

// contentDraft is one entry of a contains list as the text it was written
// with. A key it does not know is left for Parse, which refuses it.
func contentDraft(item map[string]scalar) ContentDraft {
	c := ContentDraft{}
	for key, s := range item {
		v, _ := s.value()
		switch key {
		case KeyFormat:
			c.Format = v
		case KeyCount:
			c.Count = v
		case KeySize:
			c.Size = v
		}
	}
	return c
}

// damageDraft is one entry of a damage list, in either of the two forms
// damages reads. An entry that is neither is left for Parse, which refuses
// it, and comes back here as the empty name it is.
func damageDraft(entry any) DamageDraft {
	switch x := entry.(type) {
	case string:
		return DamageDraft{Type: x}
	case map[string]any:
		return damageMapDraft(x)
	}
	return DamageDraft{}
}

// damageMapDraft is an entry written as a mapping: its type, and every other
// key a setting of the damage.
func damageMapDraft(x map[string]any) DamageDraft {
	d := DamageDraft{}
	for _, key := range slices.Sorted(maps.Keys(x)) {
		v, _ := scalarText(x[key])
		if key == KeyDamageType {
			d.Type = v
			continue
		}
		if d.Values == nil {
			d.Values = map[string]string{}
		}
		d.Values[key] = v
	}
	return d
}
