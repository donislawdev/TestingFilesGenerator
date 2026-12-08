package guard

import (
	"errors"
	"strings"
	"testing"

	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// A recipe composed from what somebody typed survives anything they typed.
//
// This is the guard the size-boundaries preset needed and did not have. That
// preset writes its document with fmt.Fprintf, and the comment above it said
// every value was one the package built itself - so quoting was unnecessary.
// The comment was wrong: the id carried the caller's text, and "1\rB" reached
// the document raw and broke it, because a carriage return sits in the middle
// where a size parser trims only the ends. Found by fuzzing on 2026-08-05, not
// by reading.
//
// recipe.Compose takes EVERY value from somebody's typing, so that whole class
// is live rather than theoretical. The one that matters most is not exotic: the
// name template this tool tells people to use is {index:04}, which begins with a
// brace and holds a colon. Written into a document unquoted, YAML reads it as a
// flow mapping and the recipe either fails to parse or parses into something
// nobody asked for - and the second is worse, because it is silent.
//
// Two things are asserted and the first is the sharper one. A composed document
// must never be a SyntaxError: that would be this tool producing a broken file
// and then blaming the person who typed a quotation mark. And a value that is
// legal has to arrive as itself, byte for byte, because a value quietly altered
// on the way in is untouchable rule 6 - silence - with the tool doing the
// altering.
// A composed recipe looks like one a person would have written by hand.
//
// It matters because of what the header of an ejected recipe promises: "edit
// it, commit it, it is an ordinary recipe from here on". Somebody then pastes
// a target into it, copied from docs/RECIPE.md - and every example there is
// indented under its key and writes its numbers bare. A document composed with
// the marshaller's flat default took that paste and stopped parsing, with the
// error pointing at the line the person had just added. Caught on 2026-09-22 by
// TestARecipeBuildingOnAPresetGivesTheBytesOfTheEjectedOneWithItsTargetsAppended,
// which appends a target the way a person would.
//
// The last two cases are the ones that keep this honest rather than merely
// tidy. A name is text even when it is made of digits, so a file called 123
// must not become the number one hundred and twenty three.
//
// Both spellings are here for a measured reason. "007" alone looked like the
// same assertion and was not: bareNumber refuses a leading zero on its own
// account, so a mutation applying it to the name left "007" untouched and this
// guard stayed green - NOT CAUGHT on 2026-09-22, an entry that found its
// pattern, compiled, and proved nothing. "123" is the spelling that actually
// moves, and "007" stays beside it because the two failures are different: one
// is the tidying reaching a field it should not, the other is the tidying
// keeping a spelling it should not.
// TestAnArchiveHoldingNothingStaysAnArchiveHoldingNothing takes a recipe
// apart and writes it back, once with contains: [] and once with no contains,
// and asks that each comes back as it went in. The two are different files:
// the first is an archive holding nothing, the second one whose members the
// format chooses.
func TestAnArchiveHoldingNothingStaysAnArchiveHoldingNothing(t *testing.T) {
	for _, c := range []struct {
		name, more string
		stated     bool
	}{
		{"stated empty", "    contains: []\n", true},
		{"not stated", "    size: 64kb\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := "version: 1\ntargets:\n  - id: bundle\n    format: zip\n" + c.more
			doc, err := recipe.Decompose([]byte(src), "in.yaml")
			if err != nil {
				t.Fatal(err)
			}
			if got := doc.Targets[0].Contains; (got != nil) != c.stated || len(got) != 0 {
				t.Fatalf("taken apart, the contents are %#v", got)
			}
			out, err := recipe.Compose(doc)
			if err != nil {
				t.Fatal(err)
			}
			back, err := recipe.Decompose(out, "out.yaml")
			if err != nil {
				t.Fatalf("written back, the recipe does not read: %v\n%s", err, out)
			}
			if got := back.Targets[0].Contains; (got != nil) != c.stated {
				t.Errorf("written back, the contents are %#v where the recipe stated them: %v\n%s", got, c.stated, out)
			}
		})
	}
}

func TestAComposedRecipeIsWrittenTheWayAPersonWritesOne(t *testing.T) {
	source, err := recipe.Compose(recipe.Document{
		Targets: []recipe.TargetDraft{
			{ID: "first", Format: "txt", Count: "2", Size: "1024", Name: "007", Group: "g"},
			{ID: "second", Format: "txt", Count: "1", Size: "2mb", Name: "later.txt"},
			{ID: "third", Format: "txt", Count: "1", Size: "512", Name: "123"},
		},
	})
	if err != nil {
		t.Fatalf("composing refused a document with nothing wrong in it: %v", err)
	}
	got := string(source)

	for _, want := range []string{
		// Indented under its key, which is what every recipe in the documents
		// looks like and what a pasted target has to line up with.
		"targets:\n  - id: first\n",
		// Bare, because a person writing this by hand writes count: 2.
		"count: 2\n",
		"size: 1024\n",
		// Text, because it is text: a size may be written 2mb and a name may be
		// made of digits.
		"size: 2mb\n",
		`name: "007"`,
		`name: "123"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("a composed recipe does not hold %q.\nIt reads:\n%s", want, got)
		}
	}

	// And it still parses, which is the point of all of the above.
	if _, err := recipe.Parse(source, "composed.yaml"); err != nil {
		t.Errorf("a composed recipe does not read back: %v\n%s", err, got)
	}

	// The names survived the round trip as text rather than as numbers.
	back, err := recipe.Parse(source, "composed.yaml")
	if err != nil {
		return
	}
	for i, want := range []string{"007", "later.txt", "123"} {
		if i >= len(back.Targets) {
			t.Fatalf("the recipe came back with %d targets and three went in", len(back.Targets))
		}
		if got := back.Targets[i].Name; got != want {
			t.Errorf("a name came back as %q rather than %q - a number took a file's name", got, want)
		}
	}
}

func TestARecipeComposedFromTypedTextSurvivesAnythingTypedIntoIt(t *testing.T) {
	hostile := []struct {
		name string
		text string
	}{
		{"the name template this tool recommends", "{index:04}"},
		{"a flow mapping", "{a: b}"},
		{"a flow sequence", "[one, two]"},
		{"a colon and a space", "group: files"},
		{"a quotation mark", `say "when"`},
		{"a single quote", "it's here"},
		{"a hash", "files #1"},
		{"a carriage return in the middle", "one\rtwo"},
		{"a newline in the middle", "one\ntwo"},
		{"a tab", "one\ttwo"},
		{"a leading space", " leading"},
		{"a trailing space", "trailing "},
		{"a backslash", `back\slash`},
		{"an anchor", "&anchor"},
		{"an alias", "*alias"},
		{"a document marker", "---"},
		{"a comment opener alone", "#"},
		{"an empty looking word", "null"},
		{"a word YAML reads as false", "no"},
		{"a number as text", "0755"},
		{"characters from another script", "pliki_zażółć_日本語"},
		{"an emoji", "files \U0001F4C4"},
	}

	for _, h := range hostile {
		t.Run(h.name, func(t *testing.T) {
			// The hostile text goes in all three free text places at once. Each
			// is a different position in the document - a key's value, a value
			// inside a nested entry - and quoting that works in one and not
			// another would otherwise pass.
			src, err := recipe.Compose(recipe.Document{
				OutDir: h.text,
				Targets: []recipe.TargetDraft{{
					ID:     h.text,
					Format: "txt",
					Count:  "2",
					Size:   "1kb",
					Name:   h.text,
					Group:  h.text,
				}},
			})
			// A control character has to be refused, because neither of the
			// other two answers is acceptable: the library breaks the document
			// on a carriage return and drops a tab without a word.
			if control := strings.ContainsFunc(h.text, isControl); control {
				if err == nil {
					t.Fatalf("this text holds a control character and composing accepted it.\n"+
						"Text: %q\nDocument:\n%s", h.text, src)
				}
				var bad *recipe.ValidationError
				if !errors.As(err, &bad) {
					t.Fatalf("the refusal is not the addressed kind, so a window could not mark\n"+
						"the box it came from: %v", err)
				}
				for _, p := range bad.Problems {
					if p.At == "" {
						t.Errorf("a refusal about an unwritable character carries no address: %q", p.What)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("composing refused this text outright: %v\nText: %q", err, h.text)
			}

			rec, err := recipe.Parse(src, "composed")
			var syntax *recipe.SyntaxError
			if errors.As(err, &syntax) {
				t.Fatalf("the composed document is not readable as a recipe, which means this\n"+
					"tool wrote a broken file and would blame the person who typed the value.\n"+
					"Text: %q\nRefusal: %v\nDocument:\n%s", h.text, err, src)
			}
			if err != nil {
				// A validation refusal is a legitimate answer for some of these
				// - a name the file system will not take, for instance. What is
				// not legitimate is the document being unreadable, and that is
				// checked above.
				t.Logf("refused on its merits, which is allowed here: %v", err)
				return
			}

			if len(rec.Targets) != 1 {
				t.Fatalf("expected one target and got %d", len(rec.Targets))
			}
			got := rec.Targets[0]
			for _, pair := range []struct {
				field string
				value string
			}{
				{"id", got.ID},
				{"name", got.Name},
				{"group", got.Group},
			} {
				if pair.value != h.text {
					t.Errorf("the %s came back changed.\n  put in: %q\n  got out: %q\n"+
						"A value altered on the way through is this tool being silent about\n"+
						"editing somebody's input.", pair.field, h.text, pair.value)
				}
			}
			if rec.Output.Dir != h.text {
				t.Errorf("the output directory came back changed.\n  put in: %q\n  got out: %q",
					h.text, rec.Output.Dir)
			}
		})
	}
}

// The degenerate documents a screen really produces, which are not the same as
// bad ones.
//
// Every one of these is a state somebody can put a form into by doing nothing,
// and each has to end in a refusal that names something rather than in a crash
// or a syntax error. An empty screen is the one that would be met first by
// anybody opening the tool and pressing the button to see what happens.
func TestAnEmptyOrHalfFilledScreenComposesIntoARefusalThatNamesSomething(t *testing.T) {
	cases := []struct {
		name string
		doc  recipe.Document
		// wantAddressed is a setting the refusal has to name. Empty means the
		// document is expected to be accepted.
		wantAddressed string
	}{
		{
			name:          "nothing at all, which is what a screen holds before anybody adds a batch",
			doc:           recipe.Document{},
			wantAddressed: "targets",
		},
		{
			name:          "one batch with nothing typed into it",
			doc:           recipe.Document{Targets: []recipe.TargetDraft{{}}},
			wantAddressed: "targets[1].id",
		},
		{
			name: "a size box left empty",
			doc: recipe.Document{Targets: []recipe.TargetDraft{{
				ID: "a", Format: "txt",
			}}},
			wantAddressed: "targets[1].size",
		},
		{
			name: "two size boxes filled in, which three boxes invite",
			doc: recipe.Document{Targets: []recipe.TargetDraft{{
				ID: "a", Format: "txt", Size: "1kb", SizeRange: "1kb-2kb",
			}}},
			wantAddressed: "targets[1].size",
		},
		{
			name: "a reason with no outcome beside it",
			doc: recipe.Document{Targets: []recipe.TargetDraft{{
				ID: "a", Format: "txt", Size: "1kb", ExpectedReason: "size_limit",
			}}},
			wantAddressed: "targets[1].expected",
		},
		{
			name: "a container told to hold something with no size",
			doc: recipe.Document{Targets: []recipe.TargetDraft{{
				ID: "arch", Format: "zip",
				Contains: []recipe.ContentDraft{{Format: "pdf"}},
			}}},
			wantAddressed: "targets[1].contains[1].size",
		},
		{
			name: "two batches given the same name",
			doc: recipe.Document{Targets: []recipe.TargetDraft{
				{ID: "same", Format: "txt", Size: "1kb"},
				{ID: "same", Format: "txt", Size: "1kb"},
			}},
			wantAddressed: "targets[2].id",
		},
		{
			// The one that has to be accepted, so this test cannot pass by
			// everything being refused.
			name: "a batch filled in properly",
			doc: recipe.Document{
				Seed: "7", OutDir: "out", Manifest: "run.json",
				Targets: []recipe.TargetDraft{{
					ID: "a", Format: "txt", Count: "3", Size: "1kb",
					Name: "{index:04}", Group: "smoke", Expected: "accept",
				}},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src, err := recipe.Compose(c.doc)
			if err != nil {
				t.Fatalf("composing failed: %v", err)
			}

			var syntax *recipe.SyntaxError
			rec, err := recipe.Parse(src, "composed")
			if errors.As(err, &syntax) {
				t.Fatalf("a document a screen can produce is not readable at all:\n%v\n\n%s", err, src)
			}

			if c.wantAddressed == "" {
				if err != nil {
					t.Fatalf("this document was meant to be accepted and was refused:\n%v\n\n%s", err, src)
				}
				if len(rec.Targets) != len(c.doc.Targets) {
					t.Errorf("composed %d targets and read back %d", len(c.doc.Targets), len(rec.Targets))
				}
				return
			}

			var bad *recipe.ValidationError
			if !errors.As(err, &bad) {
				t.Fatalf("this document was meant to be refused and was accepted.\n\n%s", src)
			}
			var addresses []string
			for _, p := range bad.Problems {
				addresses = append(addresses, p.At)
			}
			for _, at := range addresses {
				if at == c.wantAddressed {
					return
				}
			}
			t.Errorf("nothing in the refusal is addressed to %q, so a screen would have no box\n"+
				"to mark and the message would go to the foot of the form.\n"+
				"  addressed: %s\n\n%s",
				c.wantAddressed, strings.Join(addresses, ", "), src)
		})
	}
}

// isControl is the class Compose refuses, restated here rather than imported.
//
// A guard that asked the code under test which characters it rejects would agree
// with it whatever it did. This is the second opinion.
func isControl(r rune) bool { return r < 0x20 || r == 0x7F }

// Every character, not the two dozen somebody thought of.
//
// The table above is a list of guesses, and a list of guesses is exactly how the
// carriage return survived in the size-boundaries preset until fuzzing found it.
// This sweeps every rune from nothing up through the C0 block, ASCII, Latin-1 and
// a few beyond, and demands one of two answers for each: refused, or carried
// through as itself. There is no third acceptable answer, and "quietly altered"
// is the one this is looking for.
//
// Cheap enough to run every time - it is a few hundred compose and parse pairs on
// a one target document.
func TestEveryCharacterIsEitherCarriedThroughAComposedRecipeOrRefused(t *testing.T) {
	var runes []rune
	for r := rune(0); r <= 0x100; r++ {
		runes = append(runes, r)
	}
	// A handful past Latin-1: a combining mark, a right to left mark, a zero
	// width space, an ideograph, something outside the basic plane, and the
	// replacement character itself.
	runes = append(runes, 0x0301, 0x200B, 0x200F, 0x3042, 0x1F4C4, 0xFFFD)

	for _, r := range runes {
		// Surrogates are not characters and cannot appear in a Go string as
		// themselves, so there is nothing here to ask about.
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}

		// Placed between two ordinary letters, because the ends of a value are
		// trimmed in several places and a character that only breaks in the
		// middle is the one that got through last time.
		value := "a" + string(r) + "b"

		src, err := recipe.Compose(recipe.Document{
			Targets: []recipe.TargetDraft{{
				ID: value, Format: "txt", Size: "1kb", Group: value,
			}},
		})

		if isControl(r) {
			if err == nil {
				t.Errorf("U+%04X is a control character and composing accepted it:\n%s", r, src)
			}
			continue
		}
		if err != nil {
			t.Errorf("U+%04X was refused by composing, and it is not a control character: %v", r, err)
			continue
		}

		rec, parseErr := recipe.Parse(src, "composed")
		var syntax *recipe.SyntaxError
		if errors.As(parseErr, &syntax) {
			t.Errorf("U+%04X composes into a document that cannot be read:\n%v\n%s", r, parseErr, src)
			continue
		}
		if parseErr != nil {
			// Refused on its merits is allowed. Unreadable is not, and that is
			// the case above.
			continue
		}
		if len(rec.Targets) != 1 {
			t.Errorf("U+%04X produced %d targets", r, len(rec.Targets))
			continue
		}
		if got := rec.Targets[0].ID; got != value {
			t.Errorf("U+%04X came back changed.\n  put in: %q\n  got out: %q", r, value, got)
		}
		if got := rec.Targets[0].Group; got != value {
			t.Errorf("U+%04X came back changed in the group.\n  put in: %q\n  got out: %q", r, value, got)
		}
	}
}
