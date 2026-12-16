package window

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// What one batch of the Several batches screen asks to have broken: one
// damage, as the single batch screen offers - docs/OPEN-RECIPE-2026-12-07.md
// section 2. A recipe names a list, and a list in the form is a screen of its
// own nobody has asked for yet, so a recipe breaking one batch two ways is
// refused when it is opened rather than shown as half of itself.

// batchDamage is the menu and the parameters of the damage chosen in it.
type batchDamage struct {
	pick *parts.Chooser
	// props are the parameters of the chosen damage, replaced when the choice
	// changes and kept across a rebuild, for the reason batch.props are.
	props []parts.PropertyField
	// folded survives a rebuild for the reason batch.settingsFolded gives,
	// and starts true like the other sections inside a batch.
	folded bool
	fold   *parts.Folding
}

// damageMenu is the list of damages, with not damaged first - the one menu
// both screens offer. A menu cannot be empty, and not damaged is what a batch
// opens on: damage is the exception rather than the ordinary run. Every
// damage until a format is chosen, and then the ones it takes (see
// offerDamagesFor).
func damageMenu(changed func(string)) *parts.Chooser {
	pick := parts.NewChooser(damageOptions(""), nil)
	pick.SetSelected(text.DamageNone())
	pick.OnChanged = changed
	return pick
}

// damageOptions is not damaged and every damage a file of the format id can
// be given, asked of the registry: every one for no format or one this build
// does not know, which the format menu answers for on its own.
func damageOptions(formatID string) []string {
	options := []string{text.DamageNone()}
	f, err := format.Get(formatID)
	for _, d := range damage.All() {
		if err != nil || d.Fits(f) {
			options = append(options, d.ID)
		}
	}
	return options
}

// offerDamagesFor narrows a damage menu to the damages a file of the format
// id can be given.
//
// A damage chosen before that no longer fits stays chosen rather than being
// dropped. Dropped, the choice would go with no word said (untouchable rule
// 6). Kept, the run refuses it with the reason and what to do instead -
// damage.PlaceError, the refusal a recipe and the command line get as well.
func offerDamagesFor(pick *parts.Chooser, formatID string) {
	pick.Options = damageOptions(formatID)
	pick.Refresh()
}

// keepDamage puts the damage id on the menu of a batch making formatID files
// when that menu does not offer it: chosen through a menu that offers every
// damage, then narrowed again by offerDamagesFor, which keeps it chosen. That
// is the state of a batch whose format changed under its damage, so a copy of
// such a batch holds what the batch held and is refused for the same reason,
// rather than arriving undamaged with no word said (review of #288). A damage
// the menu offers, or one the registry does not know, is left to the caller.
func keepDamage(pick *parts.Chooser, formatID, id string) {
	if slices.Contains(pick.Options, id) {
		return
	}
	if _, err := damage.Get(id); err != nil {
		return
	}
	pick.Options = damageOptions("")
	pick.SetSelected(id)
	offerDamagesFor(pick, formatID)
}

// damageChosen is the damage a menu stands on, or nothing.
func damageChosen(pick *parts.Chooser) string {
	if id := pick.Selected; id != text.DamageNone() {
		return id
	}
	return ""
}

// damageFields are the controls a damage's parameters are drawn as, each
// with its declaration. Nothing for not damaged, and nothing for a name the
// registry does not know - the menu was filled from the registry, and a
// recipe naming one was refused before it was opened.
func damageFields(id string) []parts.PropertyField {
	d, err := damage.Get(id)
	if err != nil {
		return nil
	}
	fields := make([]parts.PropertyField, 0, len(d.Parameters))
	for _, p := range d.Parameters {
		fields = append(fields, parts.FromProperty(p))
	}
	return fields
}

// newBatchDamage builds the menu of one batch, without placing it.
func newBatchDamage(r *Recipe, b *batch) batchDamage {
	return batchDamage{folded: true, pick: damageMenu(func(id string) {
		b.damage.props = damageFields(id)
		r.rebuild()
	})}
}

// damageAddress is where a setting of a batch's damage lives: the first, and
// on this screen only, entry of its damage list.
func damageAddress(at func(string) string, setting string) string {
	return at(core.DamageAddress(1, setting))
}

// damageSettings draws the parameters of the damage chosen in one batch, in a
// section of their own like the format's, or nothing when the damage takes
// none.
func (b *batch) damageSettings(r *Recipe, at func(string) string) fyne.CanvasObject {
	id := damageChosen(b.damage.pick)
	if id == "" || len(b.damage.props) == 0 {
		b.damage.fold = nil
		return nil
	}
	rows := parts.DeclaredRows(text.DamageOwner(id), b.damage.props, r.fields, r.tips,
		func(name string) string { return damageAddress(at, name) })
	b.damage.fold = parts.NewInnerFolding(text.DamageSettingsFor(id), rows...)
	r.wire(b.damage.fold, &b.damage.folded, func() string { return parts.SettingsSaid(b.damage.props) })
	return b.damage.fold.Object()
}

// draft is the damage of one batch as the recipe writes it, or nothing.
func (d batchDamage) draft() []recipe.DamageDraft {
	id := damageChosen(d.pick)
	if id == "" {
		return nil
	}
	return []recipe.DamageDraft{{Type: id, Values: parts.StatedValues(d.props)}}
}

// readdressDamage puts a refusal naming which damage a batch asks for onto the
// batch's menu. The reader addresses an unknown name to the type inside the
// first entry, and the menu is the damage of the batch as a whole.
func readdressDamage(address string) string {
	if typed := "." + core.DamageAddress(1, recipe.KeyDamageType); strings.HasSuffix(address, typed) {
		return strings.TrimSuffix(address, typed) + "." + recipe.KeyDamage
	}
	return address
}
