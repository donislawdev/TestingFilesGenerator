package guard

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// What this defends. A note a file inside a container carries reaches the
// container's entry in the manifest, under a code of its own - inside_ and
// the file's code - so nothing reads it as the container's own note.
//
// Why it matters to somebody using the tool. Measured on 2026-12-15 (O377): a
// zip holding two PNGs of 200 B and an empty text file, every one of them too
// small for its label, said nothing of it, while the same files made on
// their own each carried label_omitted. A suite comparing labels found three
// files without one and a manifest that claimed nothing was left out
// (untouchable rule 6).
//
// How. Every container in the registry and every format that shows pictures
// inside, asked through their own settings for two PNGs of 200 B with labels
// on, which a PNG made alone says label_omitted for. The plan of each has to
// carry one inside_label_omitted note counting both. One zip goes through the
// command line to the manifest written on disk.
func TestTheNotesOfTheFilesInsideAContainerReachItsEntry(t *testing.T) {
	png, err := format.Get("png")
	if err != nil {
		t.Fatal(err)
	}
	alone, err := png.Generator.Plan(format.Request{Bytes: 200, Seed: 7, Label: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(alone.Notes) != 1 || alone.Notes[0].Code != "label_omitted" {
		t.Fatalf("a PNG of 200 B made alone carries the notes %v and not label_omitted, so the files inside would say nothing to pass on", alone.Notes)
	}
	own := alone.Notes[0].Detail.String()

	cases := memberCases("2", "200")
	if len(cases) < 7 {
		t.Fatalf("found %d cases, and zip, targz, eml twice, pdf, html and rtf are seven", len(cases))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, err := format.Get(c.format)
			if err != nil {
				t.Fatal(err)
			}
			p, err := format.PlanWith(context.Background(), d.Generator,
				format.Request{Bytes: 64 * 1024, Seed: 7, Label: true, Properties: c.set})
			if err != nil {
				t.Fatal(err)
			}
			for _, problem := range insideNoteProblems(p.Notes, 2, own) {
				t.Error(problem)
			}
		})
	}

	// What every container did until 2026-12-15, and the shape the owner
	// turned down: the file's own code on the container.
	if got := insideNoteProblems(nil, 2, own); len(got) == 0 {
		t.Error("canary: a container saying nothing of the files inside passed")
	}
	if got := insideNoteProblems([]format.Note{{Code: "label_omitted", Detail: alone.Notes[0].Detail}}, 2, own); len(got) == 0 {
		t.Error("canary: the file's own code on the container passed")
	}

	t.Run("zip to the manifest", func(t *testing.T) {
		dir := t.TempDir()
		var out, errOut bytes.Buffer
		args := []string{"generate", "--out", dir, "--format", "zip", "--size", "64kb",
			"--set", "entries=2", "--set", "entry_format=png", "--set", "entry_size=200"}
		if code := cli.Run(context.Background(), args, &out, &errOut); code != cli.ExitOK {
			t.Fatalf("the run ended with %d: %s", code, errOut.String())
		}
		codes := manifestNoteCodes(t, filepath.Join(dir, "manifest.json"))
		if len(codes) != 1 || len(codes[0]) != 1 || codes[0][0] != "inside_label_omitted" {
			t.Errorf("the manifest gives the zip the note codes %v, and one inside_label_omitted was wanted", codes)
		}
		if !strings.Contains(errOut.String(), "2 files inside carry the note label_omitted") {
			t.Errorf("the run did not say what the files inside left out: %s", errOut.String())
		}
	})
}

// insideNoteProblems is what is wrong with the notes of a container holding
// files PNGs of 200 B, each of which says own of itself.
func insideNoteProblems(notes []format.Note, files int, own string) []string {
	var inside []format.Note
	var problems []string
	for _, n := range notes {
		switch {
		case n.Code == "inside_label_omitted":
			inside = append(inside, n)
		case n.Code == "label_omitted" && strings.Contains(n.Detail.String(), own):
			problems = append(problems, fmt.Sprintf("the file's own note is on the container under the file's own code: %q", n.Detail.String()))
		}
	}
	if len(inside) != 1 {
		return append(problems, fmt.Sprintf("%d inside_label_omitted notes among %v, and one was wanted", len(inside), notes))
	}
	detail := inside[0].Detail.String()
	if !strings.HasPrefix(detail, fmt.Sprintf("%d files inside carry the note label_omitted: ", files)) || !strings.HasSuffix(detail, ": "+own) {
		problems = append(problems, fmt.Sprintf("the note does not count %d files and end with what the first says of itself: %q", files, detail))
	}
	return problems
}

// manifestNoteCodes is the codes of the notes of every file a manifest lists.
func manifestNoteCodes(t *testing.T, path string) [][]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Files []struct {
			Notes []struct {
				Code string `json:"code"`
			} `json:"notes"`
		} `json:"files"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, f := range m.Files {
		var codes []string
		for _, n := range f.Notes {
			codes = append(codes, n.Code)
		}
		out = append(out, codes)
	}
	return out
}

// What this defends. The notes of the files inside a container stay a handful
// whatever it holds, and a container inside a container passes its notes up
// with their counts, under the one prefix.
//
// Why it matters. A container holds up to 10 000 files, each note of a file
// with its own sizes in the sentence, so one note a file would be ten thousand
// lines no grouping folds. And inside_inside_label_omitted would be a code no
// reader knows.
//
// How. NotesInside itself, on plans made up here: 10 000 files with a
// sentence each and one of another code, and a message holding five files
// inside a container that holds one more.
func TestTheNotesOfTheFilesInsideStayOneACodeAtAnyDepth(t *testing.T) {
	said := func(code string, i int) format.Plan {
		return format.Plan{Notes: []format.Note{{Code: code, Detail: core.Says("guard.Leaf", "leaf %d", core.A("Place", i))}}}
	}
	named := func(prefix string) func(int, format.Plan) (string, format.Plan) {
		return func(i int, p format.Plan) (string, format.Plan) { return fmt.Sprintf("%s_%d.png", prefix, i+1), p }
	}

	many := make([]format.Plan, 0, 10_001)
	for i := range 10_000 {
		many = append(many, said("label_omitted", i+1))
	}
	many = append(many, said("clock_omitted", 0))
	got := format.NotesInside(many, named("a"))
	if len(got) != 2 || got[0].Code != "inside_label_omitted" || got[1].Code != "inside_clock_omitted" ||
		got[0].Detail.String() != "10000 files inside carry the note label_omitted: a_1.png, a_2.png, a_3.png and 9997 more. The first, a_1.png: leaf 1" {
		t.Errorf("10 000 notes of one code and one of another gave %d notes: %v", len(got), got)
	}

	inner := format.NotesInside([]format.Plan{said("label_omitted", 1), said("label_omitted", 2),
		said("label_omitted", 3), said("label_omitted", 4), said("label_omitted", 5)}, named("a"))
	outer := []struct {
		name string
		plan format.Plan
	}{{"eml_0001.eml", format.Plan{Notes: inner}}, {"png_0001.png", said("label_omitted", 9)}}
	nested := format.NotesInside(outer, func(_ int, f struct {
		name string
		plan format.Plan
	}) (string, format.Plan) {
		return f.name, f.plan
	})
	want := "6 files inside carry the note label_omitted: eml_0001.eml/a_1.png, eml_0001.eml/a_2.png, eml_0001.eml/a_3.png and 3 more. " +
		"The first, eml_0001.eml/a_1.png: leaf 1"
	if len(nested) != 1 || nested[0].Code != "inside_label_omitted" || nested[0].Detail.String() != want {
		t.Errorf("a message of five files inside a container with one more gave %v, and one note was wanted:\n%s", nested, want)
	}

	one := format.NotesInside([]format.Plan{said("label_omitted", 1)}, named("a"))
	if len(one) != 1 || one[0].Detail.String() != "One file inside, a_1.png, carries the note label_omitted: leaf 1" {
		t.Errorf("one file gave %v", one)
	}
}
