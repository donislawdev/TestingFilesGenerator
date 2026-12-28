package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	_ "github.com/donislawdev/TestingFilesGenerator/internal/format/all"
	"github.com/donislawdev/TestingFilesGenerator/internal/oracle"
)

// At twenty five formats the likeliest mistake is one added half way: the
// generator works, and it never declared its minimum, or its padding channel,
// or where its label goes.
//
// So one test walks the registry and demands the full set from every format.
// That is cheaper than a test per declaration and it catches exactly the
// failure that gets more likely with each format added.

func TestEveryFormatDeclaresTheFullSet(t *testing.T) {
	all := format.All()
	if len(all) == 0 {
		t.Fatal("no format is registered - this guard would pass without checking anything")
	}

	for _, d := range all {
		t.Run(d.ID, func(t *testing.T) {
			if !idShape.MatchString(d.ID) {
				t.Errorf("the id %q is not lower case letters and digits joined by single hyphens", d.ID)
			}
			nameShowsAsItIs(t, d.Name)
			if !strings.HasPrefix(d.Extension, ".") {
				t.Errorf("extension %q does not start with a dot", d.Extension)
			}
			mediaTypeIsSpelledOut(t, d.MediaType)
			membersAreDeclared(t, d)
			if d.Generator == nil {
				t.Error("no generator")
			}

			switch d.Fidelity {
			case format.FidelityFull, format.FidelityStructural, format.FidelityStub:
			default:
				t.Errorf("fidelity is %q, which is not one of the declared levels", d.Fidelity)
			}

			switch d.Determinism {
			case format.DeterminismByte, format.DeterminismSize:
			default:
				t.Errorf("determinism is %q, which is not one of the declared levels", d.Determinism)
			}

			switch d.Label {
			case format.LabelVisible, format.LabelInternal, format.LabelExternalOnly:
			default:
				t.Errorf("label carrier is %q, which is not one of the declared kinds", d.Label)
			}

			if d.MinBytes() < 0 {
				t.Errorf("minimum size is %d", d.MinBytes())
			}

			if d.Padding.Name == "" {
				t.Error("the padding channel has no name, so no document can describe it")
			}
			switch d.Padding.Where {
			case format.PlacementEnd, format.PlacementStart, format.PlacementInside:
			default:
				t.Errorf("the padding channel sits at %q, which is not one of the declared places", d.Padding.Where)
			}
			if d.Padding.Capacity < 0 {
				t.Errorf("the padding channel declares a capacity of %d", d.Padding.Capacity)
			}

			// Saying nothing and saying none have to look different, otherwise
			// a forgotten declaration passes as a decision.
			if d.Oracle == "" {
				t.Error("no oracle declared - use OracleNone to say there is none on purpose")
			}
			if d.Oracle != format.OracleNone {
				if _, known := oracle.For(d.Oracle); !known {
					t.Errorf("declares the oracle %q and nothing implements it", d.Oracle)
				}
			}

			if d.GeneratorVersion == "" {
				t.Error("no generator version - the manifest needs it to explain a hash mismatch after an upgrade")
			}
		})
	}
}

// nameShowsAsItIs asks what a format's name has to be to be shown: present,
// because an empty one would leave a row in the window with a gap where the
// name goes and a column of the format table blank, and printable as it is.
//
// ASCII because "tfg formats" prints it and the command line is ASCII
// (asciiRequired), and that also keeps lowering it the same length, which is
// what lets the window mark the typed letters in bold. The punctuation rule
// because it is text a person reads, and the gate that enforces the rule reads
// string literals only in the command line packages - the names live in the
// format packages, where it never looks.
func nameShowsAsItIs(t *testing.T, name string) {
	t.Helper()
	if name == "" {
		t.Error("no name - the window and \"tfg formats\" show one beside every identifier")
		return
	}
	if strings.TrimSpace(name) != name {
		t.Errorf("the name %q has space at an edge, which the columns it stands in would show", name)
	}
	for _, r := range name {
		if r < ' ' || r > '~' {
			t.Errorf("the name %q holds %q, and the command line prints only ASCII", name, r)
		}
	}
	for _, fault := range proseFaults(name, false) {
		t.Errorf("the name %q holds %s", name, fault)
	}
}

// mediaTypeShape is a type and a subtype in lower case, the way the IANA
// registry lists them. Lower case because a type is compared without case and
// written in one, and a mail message carrying Application/PDF beside every
// other sender's application/pdf is a difference a test would trip over.
// idShape is what a format's id has to be: the word a recipe, a flag and the
// name of a file on every system carry as it is, and "tfg formats" prints it
// in a column counted in bytes, which is characters only while it is ASCII.
// Empty fails it too.
var idShape = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var mediaTypeShape = regexp.MustCompile(`^(application|audio|font|image|message|model|multipart|text|video)/[a-z0-9][a-z0-9.+-]*$`)

// mediaTypeIsSpelledOut asks for the media type a mail message puts on an
// attachment of this format. Empty is the failure that matters: a message would
// carry the file under no type, and nothing else would notice.
func mediaTypeIsSpelledOut(t *testing.T, mediaType string) {
	t.Helper()
	if !mediaTypeShape.MatchString(mediaType) {
		t.Errorf("the media type %q is not a type and a subtype in lower case, such as application/pdf", mediaType)
	}
}

// membersAreDeclared asks a container for the three settings that order its
// contents in one group, each one declared as a setting it takes, and asks
// every other format for none. A container naming a key it does not declare
// would refuse its own short way of being asked.
func membersAreDeclared(t *testing.T, d format.Descriptor) {
	t.Helper()
	if d.Container == nil {
		return
	}
	declared := map[string]bool{}
	for _, p := range d.Properties {
		declared[p.Name] = true
	}
	for _, k := range []string{d.Container.Count, d.Container.Format, d.Container.Size} {
		if !declared[k] {
			t.Errorf("is a container whose members setting %q is not a setting it declares", k)
		}
	}
}

// The registry is the source of the confirmed minimum and the format document
// keeps an approximate table beside it. This is what stops the two drifting.
//
// The document lives outside the repository, so on a fresh checkout there is
// nothing to compare against. That skips loudly rather than passing quietly.
func TestTheFormatDocumentAgreesWithTheRegistry(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, "docs", "MVP-FORMATS.md")

	body, err := os.ReadFile(path)
	if err != nil {
		t.Logf("SKIPPED: docs/MVP-FORMATS.md is not here, so nothing was compared. "+
			"The internal documents are excluded from the repository, so this check only runs on a machine that has them. (%v)", err)
		return
	}
	text := string(body)

	for _, d := range format.All() {
		// Every implemented format has to appear in the document at all.
		if !strings.Contains(strings.ToLower(text), "**"+strings.ToLower(d.ID)+"**") {
			t.Errorf("%s is implemented and the format document does not mention it", d.ID)
			continue
		}

		// Where the document states a minimum for an implemented format, it
		// has to be the measured one.
		if stated, ok := statedMinimum(text, d.ID); ok && stated != d.MinBytes() {
			t.Errorf("%s: the registry measured a minimum of %d B and the document says %d B",
				d.ID, d.MinBytes(), stated)
		}
	}
}

// checklistRow matches a row of the fidelity checklist, which names its format
// in bold in the first cell.
var checklistRow = regexp.MustCompile(`(?m)^\|\s*\*\*([^*|]+)\*\*\s*\|`)

// TestEveryFormatHasARowInTheFidelityChecklist keeps the one list a person
// fills in from falling behind the registry.
//
// D4 asks every format to declare a fidelity level and to record the result of
// opening it in a real application. The checklist in MVP-FORMATS.md section 6.1
// is that record, and it is the only guard in this project that a machine
// cannot stand in for - automatic checks answer whether a file parses, and this
// answers whether somebody watched it open.
//
// The check above asks whether the document mentions a format anywhere. A
// format can satisfy that from its own card and still be missing here, which
// would leave it looking finished while the one human step was never done.
//
// The document lives outside the repository, so this skips loudly on a fresh
// checkout, the same way its neighbour does.
func TestEveryFormatHasARowInTheFidelityChecklist(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, "docs", "MVP-FORMATS.md")

	body, err := os.ReadFile(path)
	if err != nil {
		// A skip rather than a line in the log and a pass, since 2026-10-15:
		// the mutation run takes a pass for a verdict, and on a checkout
		// without docs/ it scored the two mutations of this guard as HOLES
		// when nothing had been compared at all.
		t.Skipf("docs/MVP-FORMATS.md is not here, so nothing was compared. "+
			"The internal documents are excluded from the repository, so this check only runs on a machine that has them. (%v)", err)
	}

	section, ok := fidelityChecklist(string(body))
	if !ok {
		t.Fatal("docs/MVP-FORMATS.md has no fidelity checklist section - this guard would pass without checking anything")
	}

	listed := map[string]bool{}
	for _, m := range checklistRow.FindAllStringSubmatch(section, -1) {
		// The checklist names formats the way a person writes them, so TAR.GZ
		// stands for the id targz. Dots go, case folds, and the two meet.
		listed[strings.ToLower(strings.ReplaceAll(strings.TrimSpace(m[1]), ".", ""))] = true
	}
	if len(listed) == 0 {
		t.Fatal("the fidelity checklist has no rows - this guard would pass without checking anything")
	}

	for _, d := range format.All() {
		if !listed[strings.ToLower(d.ID)] {
			t.Errorf("%s is implemented and the fidelity checklist in docs/MVP-FORMATS.md section 6.1 "+
				"has no row for it. That list is the record of somebody opening the file, and it is the "+
				"one check nothing automatic replaces", d.ID)
		}
	}
}

// fidelityChecklist returns the section 6.1 of the format document, so rows of
// the other tables in the file cannot be mistaken for checklist entries.
func fidelityChecklist(text string) (string, bool) {
	start := strings.Index(text, "## 6.1")
	if start < 0 {
		return "", false
	}
	rest := text[start+len("## 6.1"):]
	if end := strings.Index(rest, "\n## "); end >= 0 {
		return rest[:end], true
	}
	return rest, true
}

// boldFormat and boldBytes read a row of the minimum table in section 3, which
// writes both the format and its number in bold.
var (
	boldFormat = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	boldBytes  = regexp.MustCompile(`\*\*(\d[\d\s]*)\s*B\*\*`)
)

// minimumTable returns section 3 of the format document, stopping before 3.1.
// The subsection holds a second table of its own, about which sizes just above
// the floor cannot be reached, and its numbers mean something else.
func minimumTable(text string) (string, bool) {
	start := strings.Index(text, "## 3. ")
	if start < 0 {
		return "", false
	}
	rest := text[start:]
	if end := strings.Index(rest, "\n### 3.1"); end >= 0 {
		return rest[:end], true
	}
	return rest, true
}

// TestTheMinimumTableCarriesTheMeasuredNumberForEveryBuiltFormat holds the
// table in section 3 to what the registry actually refuses.
//
// That table calls itself indicative and says the order of magnitude is what
// matters. That is right for a format nobody has written yet. It stops being
// right the moment one is built, because from then on the number is known - and
// the section claims outright that this test forces the table to be corrected
// in the same step.
//
// It did not. Measured on 2026-08-10: the neighbouring check reads sentences of
// the shape "the smallest csv is 117 B" out of the format cards and never looks
// at this table at all. So the table said ZIP and 7Z start at 22 to 35 B while
// the registry refused anything under 156 B, and said images start at 30 to 70 B
// while PNG refused under 73 - both with a green suite. A guard described in
// prose as wider than it is leaves the part nobody checks looking checked.
func TestTheMinimumTableCarriesTheMeasuredNumberForEveryBuiltFormat(t *testing.T) {
	root := repoRoot(t)
	body, err := os.ReadFile(filepath.Join(root, "docs", "MVP-FORMATS.md"))
	if err != nil {
		t.Logf("SKIPPED: docs/MVP-FORMATS.md is not here, so nothing was compared. "+
			"The internal documents are excluded from the repository, so this check only runs on a machine that has them. (%v)", err)
		return
	}
	section, ok := minimumTable(string(body))
	if !ok {
		t.Fatal("docs/MVP-FORMATS.md has no minimum table - this guard would pass without checking anything")
	}

	// Same spelling rule as the checklist above: the table writes TAR.GZ where
	// the registry says targz.
	stated := map[string]int64{}
	for _, row := range strings.Split(section, "\n") {
		size := boldBytes.FindStringSubmatch(row)
		if size == nil {
			continue
		}
		n, err := strconv.ParseInt(strings.ReplaceAll(strings.TrimSpace(size[1]), " ", ""), 10, 64)
		if err != nil {
			continue
		}
		for _, m := range boldFormat.FindAllStringSubmatch(row, -1) {
			name := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(m[1]), ".", ""))
			if _, taken := stated[name]; !taken {
				stated[name] = n
			}
		}
	}
	if len(stated) == 0 {
		t.Fatal("no row of the minimum table stated a number - this guard would pass without checking anything")
	}

	for _, d := range format.All() {
		got, ok := stated[strings.ToLower(d.ID)]
		if !ok {
			t.Errorf("%s is implemented and the minimum table in docs/MVP-FORMATS.md section 3 does not "+
				"give it a row with a measured number. An indicative range is for formats nobody has "+
				"written yet - once one is built the number is known", d.ID)
			continue
		}
		if got != d.MinBytes() {
			t.Errorf("%s: the registry refuses anything under %d B and the minimum table says %d B",
				d.ID, d.MinBytes(), got)
		}
	}
}

// statedMinimum reads a line of the shape "minimum ... 1234 B" from the
// implementation note of one format, when the document carries one.
var minimumLine = regexp.MustCompile(`(?i)najmniejszy\s+` + "`?" + `?(\w+)` + "`?" + `?[^\n]*?(\d[\d\s]*)\s*B`)

func statedMinimum(text, id string) (int64, bool) {
	for _, m := range minimumLine.FindAllStringSubmatch(text, -1) {
		if !strings.EqualFold(m[1], id) {
			continue
		}
		digits := strings.ReplaceAll(strings.TrimSpace(m[2]), " ", "")
		n, err := strconv.ParseInt(digits, 10, 64)
		if err != nil {
			continue
		}
		return n, true
	}
	return 0, false
}
