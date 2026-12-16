package guard

import (
	"errors"
	"strconv"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
)

// gapPast is how many sizes past the end of a format's gap are asked for.
// The widest gap measured on 2026-12-16 is PNG's, 12 B.
const gapPast = 24

// Every format makes every size from the end of the gap above its floor.
//
// A format pads a file to its size with a structure of its own, and where the
// smallest one costs more than a byte the sizes just above the floor are out
// of reach: PNG, GIF, WAV and PDF leave such a gap (measured 2026-12-16). The
// server set shares a body among files it works out rather than plans, and
// keeps each at or above where the refusal of the floor plus a byte says
// every size is reachable again (everySizeFrom in serverform.go). That holds
// only while no format has a second gap past the first.
func TestEveryFormatMakesEverySizeAboveItsGap(t *testing.T) {
	gapped := 0
	for _, desc := range format.All() {
		floor := format.SmallestRemembered(desc, format.Request{Label: true})
		even, ok := gapEnd(desc, floor)
		if ok {
			gapped++
		}
		if size, err := firstRefusedFrom(desc, even); err != nil {
			t.Errorf("%s makes every size from %d B, its refusal of %d B says, and refuses %d B: %v", desc.ID, even, floor+1, size, err)
		}
	}
	// The state this is about: formats with a gap, or every walk above began
	// at a floor and asked about none.
	if gapped < 2 {
		t.Fatalf("%d formats refuse the size a byte above their floor, and four did on 2026-12-16 - no gap was asked about", gapped)
	}
}

// gapEnd is where a format makes every size again past the gap above its
// floor, from its refusal of the floor plus a byte, and false for a format
// that makes that size.
func gapEnd(desc format.Descriptor, floor int64) (int64, bool) {
	_, err := desc.Plan(format.Request{Bytes: floor + 1, Label: true})
	var below *format.BelowMinimumError
	if errors.As(err, &below) && below.Minimum > floor+1 {
		return below.Minimum, true
	}
	return floor, false
}

// firstRefusedFrom is the first size from even up that the format refuses,
// within gapPast of it.
func firstRefusedFrom(desc format.Descriptor, even int64) (int64, error) {
	for size := even; size <= even+gapPast; size++ {
		if _, err := desc.Plan(format.Request{Bytes: size, Label: true}); err != nil {
			return size, err
		}
	}
	return 0, nil
}

// A body whose files land in a gap of their format is refused by the preset,
// and one whose files land past it builds.
//
// The set works the files of a body out rather than planning them, so a file
// in a format's gap was refused by the run and not by the preset (review of
// #291: a WAV file of the floor plus a byte). Each body here is sized so the
// three files it is shared among are one size, swept from the floor to past
// the end of the gap. Every set has to build whole or be refused by the
// preset, and both have to happen, or the sweep never reached the gap.
func TestAServerBodyNearAGapInItsFormatBuildsOrIsRefused(t *testing.T) {
	form := formatNamed(t, "multipart")
	reached := 0
	for _, desc := range format.All() {
		floor := format.SmallestRemembered(desc, format.Request{Label: true})
		even, ok := gapEnd(desc, floor)
		if !ok {
			continue
		}
		around := formAround(t, form, desc.ID, floor, 3)
		built, refused := 0, 0
		for each := floor; each <= even+5; each++ {
			if buildsOrIsRefused(t, form, gapBody(desc.ID, around+3*each+4, even+6)) {
				built++
			} else {
				refused++
			}
		}
		if built == 0 || refused == 0 {
			t.Errorf("%s: %d bodies built and %d were refused, from files of %d B to %d B - a sweep across the gap ends %d B has both",
				desc.ID, built, refused, floor, even+5, even)
		}
		reached++
	}
	if reached < 2 {
		t.Fatalf("%d formats with a gap were swept, and four had one on 2026-12-16 - nothing near a gap was asked about", reached)
	}
}

// gapBody is a set of plain request bodies of one format, with no count and
// no JSON, at a body-limit and a file-limit. Spring sends every file in one
// field, the one formAround plans.
func gapBody(id string, body, file int64) preset.Args {
	return preset.Args{
		"stack": "spring", "format": id, "max-files": "0",
		"body-limit": strconv.FormatInt(body, 10), "file-limit": strconv.FormatInt(file, 10),
	}
}

// formAround is what a form of n files of this size adds around them, in the
// field a single stack sends.
func formAround(t *testing.T, form format.Descriptor, id string, each int64, n int) int64 {
	t.Helper()
	plan, err := form.Plan(format.Request{Label: true, SizeFromContents: true, Contains: []format.Content{{Format: id, Count: n, Bytes: each}}})
	if err != nil {
		t.Fatalf("a form of %d %s files of %d B did not plan: %v", n, id, each, err)
	}
	return plan.Bytes - int64(n)*each
}

// buildsOrIsRefused expands args and plans every body of the set whole. A set
// the preset accepts has to build, and one it cannot build has to be refused
// by the preset, beside a setting, rather than by a format during the run.
func buildsOrIsRefused(t *testing.T, form format.Descriptor, args preset.Args) bool {
	t.Helper()
	_, err := preset.Expand(serverLimits, args)
	var impossible *preset.ImpossibleError
	if errors.As(err, &impossible) {
		return false
	}
	if err != nil {
		t.Errorf("%v was refused by something other than the preset: %v", args, err)
		return false
	}
	bodiesBelowTheFileLimit(t, form, args)
	return true
}

// What a refusal of max-files offers builds the set.
//
// A form of a file more than max-files over the body-limit is refused, and
// the way out is fewer files or a larger body. Either can break the bodies
// that share the body-limit among files below the file-limit: fewer files
// leave fewer to share it among, and a larger body needs more of them. The
// first was offered, and refused by the share, before the review of #291.
func TestTheCountRefusalOffersOnlyWhatBuilds(t *testing.T) {
	cases := []preset.Args{
		// Neither change builds on its own, so the file-limit comes with one.
		{"stack": "spring", "format": "txt", "body-limit": "4096", "file-limit": "1100", "max-files": "5"},
		// No file-limit to share under, so both changes build.
		{"stack": "nginx", "format": "txt", "body-limit": "8kb", "max-files": "20"},
	}
	// The canary: fewer files alone, under the file-limit as it was, has to
	// be refused, or the first case offers nothing a share could refuse.
	if _, err := preset.Expand(serverLimits, withArgs(cases[0], "max-files", 2)); err == nil {
		t.Fatal("canary: two files under a file-limit of 1100 B carried a body of 4096 B - the first case asks nothing")
	}
	for _, args := range cases {
		followed := followCountOffers(t, args)
		if followed == 0 {
			t.Errorf("%v offers nothing to follow", args)
		}
	}
}

// followCountOffers expands every set the refusal of args tells the user to
// try, and says how many it tried. Where it offers a range of file limits, a
// file limit a byte under the range has to be refused, or the range does not
// start where it says.
func followCountOffers(t *testing.T, args preset.Args) int {
	t.Helper()
	_, err := preset.Expand(serverLimits, args)
	var impossible *preset.ImpossibleError
	if !errors.As(err, &impossible) || impossible.Setting != "max-files" {
		t.Fatalf("%v was not refused for its max-files: %v", args, err)
	}
	hint := impossible.Hint
	file, most := argNamed(hint, "File"), argNamed(hint, "Most")
	var offers []preset.Args
	if fits := argNamed(hint, "Fits"); fits > 0 {
		offers = append(offers, withArgs(args, "max-files", fits))
	}
	if least := argNamed(hint, "Least"); least > 0 {
		offers = append(offers, withArgs(args, "body-limit", least))
	}
	tried := 0
	for _, offer := range offers {
		tried += tryOffer(t, args, offer, file, most)
	}
	return tried
}

// tryOffer expands one offered set, at both ends of the file limits offered
// with it when there are any.
func tryOffer(t *testing.T, args, offer preset.Args, file, most int64) int {
	t.Helper()
	sets := []preset.Args{offer}
	if file > 0 {
		sets = []preset.Args{withFileLimit(offer, file), withFileLimit(offer, most)}
		if _, err := preset.Expand(serverLimits, withFileLimit(offer, file-1)); err == nil {
			t.Errorf("%v offers file limits from %d B, and %d B builds %v as well", args, file, file-1, offer)
		}
	}
	for _, set := range sets {
		if _, err := preset.Expand(serverLimits, set); err != nil {
			t.Errorf("%v offers %v, which is refused: %v", args, set, err)
		}
	}
	return len(sets)
}

// withArgs is args with one setting put to a number.
func withArgs(args preset.Args, name string, value int64) preset.Args {
	out := preset.Args{name: strconv.FormatInt(value, 10)}
	for k, v := range args {
		if k != name {
			out[k] = v
		}
	}
	return out
}
