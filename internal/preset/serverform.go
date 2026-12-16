package preset

import (
	"errors"
	"math"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// formCost is what a form adds around the files it carries: one for a form
// of a single file, and per for each file after it.
//
// The sizes of the set's larger forms are worked out from it rather than
// planned whole, because planning a form plans every file in it and a picture
// is encoded to be planned. Measured on 2026-12-16: a form of 2 000 JPEGs
// plans in 13.6 s and this preset with max-files 9999 expanded in 67 s - and
// the window expands a preset on its own thread whenever a value changes
// (O274). Every part costs the same bytes while the files are numbered in
// four digits, which mostFiles keeps them to.
// TestAFormOfManyFilesIsTheSizeTheServerSetWorksOut plans the largest whole.
type formCost struct{ one, per int64 }

func (c formCost) around(n int64) int64 { return c.one + (n-1)*c.per }

// size is a form of n files of each bytes.
func (c formCost) size(n, each int64) int64 { return c.around(n) + n*each }

// costOf measures a form around files of this format, at the format's floor.
func costOf(form, desc format.Descriptor, floor int64, field string) (formCost, error) {
	one, err := inForm(form, desc, floor, 1, field).planned()
	if err != nil {
		return formCost{}, err
	}
	two, err := inForm(form, desc, floor, 2, field).planned()
	if err != nil {
		return formCost{}, err
	}
	return formCost{one: one - floor, per: two - one - floor}, nil
}

// costs is what a form adds around one file and around several: the same
// unless the stack sends several files under a field of its own.
func (s serverSet) costs(floor int64) (single, many formCost, err error) {
	if single, err = costOf(s.form, s.desc, floor, ""); err != nil || s.stack.manyField == "" {
		return single, single, err
	}
	many, err = costOf(s.form, s.desc, floor, s.stack.manyField)
	return single, many, err
}

// inForm is a form carrying count files of one size, sized by its contents,
// in field - or in the field the form format names when field is empty. The
// name is in every part, so formCost has to be worked out in the same one.
func inForm(form, desc format.Descriptor, each int64, count int, field string) setFile {
	f := setFile{desc: form, contains: []format.Content{{Format: desc.ID, Count: count, Bytes: each}}}
	if field != "" {
		f.props = map[string]string{bodyField: field}
	}
	return f
}

// roomAbove refuses a body limit with no room for the step a byte over it.
// Asked of each body format before anything adds that byte, so a limit of the
// largest number there is cannot wrap round.
func (s serverSet) roomAbove(body format.Descriptor) error {
	most := largestOf(body)
	if s.body < most {
		return nil
	}
	return &ImpossibleError{
		Preset: serverLimitsID, Setting: bodyLimitParam,
		Detail: core.Says("preset.NoRoomAboveTheLimit", "a body-limit of %d B leaves no room for a body a byte over it. The largest %s this build makes is %d B",
			core.A("Limit", s.body), core.A("Format", strings.ToUpper(body.ID)), core.A("Most", most)),
		Hint:  core.Says("preset.UseASettingOfAtMost", "Use a {setting} of %d B or less.", core.A("Most", most-1)),
		Cause: core.ErrBoundaryTooLarge,
	}
}

// largestOf is the largest file this format makes, as its own refusal of the
// largest number there is says, or that number when it refuses nothing.
func largestOf(desc format.Descriptor) int64 {
	_, err := desc.Plan(format.Request{Bytes: math.MaxInt64, Label: true})
	var above *format.AboveMaximumError
	if errors.As(err, &above) {
		return above.Maximum
	}
	return math.MaxInt64
}

// fileFits refuses a file limit whose form, a byte over it, is over the body
// limit too. The body limit would then answer first, and the file group would
// be measuring the request.
func (s serverSet) fileFits(cost formCost) error {
	if s.file <= s.body-cost.one-1 {
		return nil
	}
	form := int64(math.MaxInt64)
	if s.file < math.MaxInt64-cost.one-1 {
		form = s.file + 1 + cost.one
	}
	return &ImpossibleError{
		Preset: serverLimitsID, Setting: fileLimitParam,
		Detail: core.Says("preset.FileOverTheBody",
			"file_over_1b would be a form of %d B and over the body-limit of %d B, so your server would turn it away for the request before it looked at the file",
			core.A("Form", form), core.A("Body", s.body)),
		Hint: core.Says("preset.UseAFileLimitOfAtMost", "Use a {setting} of %d B or less, or raise the body-limit.",
			core.A("Most", s.body-cost.one-1)),
	}
}

// most is how many files a form of this set may carry: what max-files lets
// through, or what keeps the files numbered in four digits.
func (s serverSet) most() int64 {
	if s.files > 0 {
		return int64(s.files)
	}
	return mostFiles + 1
}

// spread is how many files a body at the limit carries, and how big each but
// the last is, when the file limit is below the body limit. Every file has to
// stay below the file limit in all three bodies, or a body would be turned
// away for a file and not for its size. ceil(body / file) files could each be
// the file limit exactly, so the spread starts one above that.
func (s serverSet) spread(cost formCost, floor int64) (int64, int64, error) {
	n := ceilDiv(s.body, s.file) + 1
	if each, ok := spreadAt(cost, floor, s.body, n, s.file, s.most()); ok {
		return n, each, nil
	}
	detail := s.noSpread(cost, floor, n)
	if least, ok := s.leastFileLimit(cost, floor); ok {
		return 0, 0, &ImpossibleError{
			Preset: serverLimitsID, Setting: fileLimitParam, Detail: detail,
			Hint: core.Says("preset.UseAFileLimitFromTo", "Use a {setting} from %d B to %d B.",
				core.A("Least", least), core.A("Most", s.body-cost.one-1)),
		}
	}
	if _, ok := spreadAt(cost, floor, s.body, n, s.file, mostFiles+1); ok && n > s.most() {
		// The file limit is fine and only the count is short of it.
		return 0, 0, &ImpossibleError{
			Preset: serverLimitsID, Setting: maxFilesParam, Detail: detail,
			Hint: core.Says("preset.RaiseTheSettingToFiles", "Raise the {setting} to %d or more.", core.A("Need", n)),
		}
	}
	if s.most() < 3 {
		// A body over the file limit takes three files at the least, so no
		// body limit or file limit helps until the count does.
		return 0, 0, &ImpossibleError{
			Preset: serverLimitsID, Setting: maxFilesParam, Detail: detail,
			Hint: core.Says("preset.RaiseTheSettingToFiles", "Raise the {setting} to %d or more.", core.A("Need", 3)),
		}
	}
	return 0, 0, &ImpossibleError{
		Preset: serverLimitsID, Setting: bodyLimitParam, Detail: detail,
		Hint: core.Says("preset.RaiseTheBodyLimitWithHalf", "Raise the {setting} to %d B or more, with a file-limit of at least half of it.",
			core.A("Least", leastBodyToSpread(cost, floor))),
	}
}

// noSpread says why a body at the limit cannot be shared among files below
// the file limit, with the one reason that holds: too few files allowed in a
// form, or files that cannot be small enough once the form around them is
// counted.
func (s serverSet) noSpread(cost formCost, floor, n int64) core.Said {
	switch {
	case n > s.most() && s.files > 0:
		return core.Says("preset.NoSpreadWithinMaxFiles",
			"a form of %d B cannot be shared among files that each stay below the file-limit of %d B. That takes %d files or more, and max-files allows %d in one form",
			core.A("Body", s.body), core.A("File", s.file), core.A("Need", n), core.A("Most", s.files))
	case n > s.most():
		return core.Says("preset.NoSpreadWithinTheSet",
			"a form of %d B cannot be shared among files that each stay below the file-limit of %d B. That takes %d files or more, and this set puts at most %d in one form",
			core.A("Body", s.body), core.A("File", s.file), core.A("Need", n), core.A("Most", s.most()))
	}
	return core.Says("preset.NoSpreadBelowTheFileLimit",
		"a form of %d B cannot be shared among files that each stay below the file-limit of %d B. That takes %d files or more, each at least %d B, the smallest %s this build makes, and the form around them adds %d B",
		core.A("Body", s.body), core.A("File", s.file), core.A("Need", n), core.A("Floor", floor),
		core.A("Format", strings.ToUpper(s.desc.ID)), core.A("Form", cost.around(n)))
}

// spreadAt is the size of every file but the last when n files carry the
// bodies at a limit of body, and whether they all stay below file and at or
// above the floor. The last file of a body takes what the others leave, so it
// is smallest in the body a byte under the limit and largest in the body a
// byte over: each is held where the first stays at or above the floor and the
// second below the file limit, and as even as that allows.
//
// The first n - 1 files are one size, so the totals they make step by n - 1
// and the last file can fall between two steps. A file limit at least n + 1
// above the floor leaves the last file room for n - 1 sizes in a row, so one
// step always lands - and that holds for every larger file limit too, which
// is what lets leastFileLimit say "from X to Y" rather than name one number
// that happens to work. Measured on 2026-12-16 without it: 742 B worked and
// 743 B did not.
func spreadAt(cost formCost, floor, body, n, file, most int64) (int64, bool) {
	if n < 2 || n > most || file < floor+n+1 {
		return 0, false
	}
	inside := body - cost.around(n)
	lo := max(floor, ceilDiv(inside+2-file, n-1))
	hi := min(file-1, (inside-1-floor)/(n-1))
	if lo > hi {
		return 0, false
	}
	return min(max((inside-1)/n, lo), hi), true
}

// leastFileLimit is the smallest file limit above the one given that the
// body spreads under. A file limit makes n files when ceil(body / file) is
// n - 1, so each n owns a range of file limits. Within a range only the
// distance from the floor depends on the limit, and it only grows, so the
// least of a range is its start or floor + n + 1. Fewer files own larger
// limits, so the first n from the top that works has the smallest - and every
// limit above it works too, up to the one fileFits allows.
func (s serverSet) leastFileLimit(cost formCost, floor int64) (int64, bool) {
	for n := min(ceilDiv(s.body, s.file)+1, s.most()); n >= 3; n-- {
		least := max(ceilDiv(s.body, n-1), floor+n+1, s.file+1)
		if least > (s.body-1)/(n-2) || least > s.body-cost.one-1 {
			continue
		}
		if _, ok := spreadAt(cost, floor, s.body, n, least, s.most()); ok {
			return least, true
		}
	}
	return 0, false
}

// leastBodyToSpread is the smallest body limit three files spread under,
// given a file limit of at least half of it: three files of the floor in the
// body a byte under, and room for the form of a file a byte over the half.
func leastBodyToSpread(cost formCost, floor int64) int64 {
	return max(3*floor+cost.around(3)+1, 2*cost.one+2)
}

// ceilDiv is a divided by b, rounded up, for a b above nought. Nothing below
// nought rounds up to more than nought.
func ceilDiv(a, b int64) int64 {
	if a <= 0 {
		return 0
	}
	return (a-1)/b + 1
}

// refusal is the format's refusal of this file as the set's (PR7), beside
// the parameter the file's size came from. A size below the format's floor
// names the limit that would reach it, and a size past its ceiling the limit
// that keeps the whole set under it - the step a byte over is the largest.
func (f serverFile) refusal(err error) error {
	// Only a refusal about this file's own size can be answered with a limit.
	// A form of several files can be refused for one of them, and the floor
	// of a file inside says nothing about the limit the form was sized by.
	own := f.size
	if len(f.contains) == 1 {
		own = f.contains[0].Bytes
	}
	var below *format.BelowMinimumError
	if errors.As(err, &below) && !below.AtLeast && below.Requested == own {
		return &ImpossibleError{
			Preset: serverLimitsID, Setting: f.setting,
			Detail: core.Says("preset.StepBelowFloor", "%s would be %d B and the smallest %s this build makes is %d B",
				core.A("Step", f.id), core.A("Size", below.Requested), core.A("Format", strings.ToUpper(below.Format)), core.A("Floor", below.Minimum)),
			Hint: core.Says("preset.RaiseTheSettingToAtLeast", "Raise the {setting} to %d B or more.", core.A("Least", below.Minimum-f.delta)),
		}
	}
	var above *format.AboveMaximumError
	if errors.As(err, &above) && above.Requested == own {
		return &ImpossibleError{
			Preset: serverLimitsID, Setting: f.setting,
			Detail: core.Says("preset.StepAboveCeiling", "%s would be %d B and the largest %s this build makes is %d B",
				core.A("Step", f.id), core.A("Size", above.Requested), core.A("Format", strings.ToUpper(above.Format)), core.A("Ceiling", above.Maximum)),
			Hint: core.Says("preset.UseASettingOfAtMost", "Use a {setting} of %d B or less.", core.A("Most", above.Maximum-1)),
		}
	}
	return &ImpossibleError{Preset: serverLimitsID, Setting: f.setting, Detail: withoutFormat(err, f.desc.ID)}
}
