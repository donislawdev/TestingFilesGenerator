package guard

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/command"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/toolrun"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// jobOf is a tool with something to work on. put makes that in a folder and says what goes
// into which box, and ends is the code the command line ends with.
type jobOf struct {
	put  func(t *testing.T, in string) map[string]string
	ends int
}

// jobsOfTools has one for every tool, each with an answer that says something.
var jobsOfTools = map[string]jobOf{
	"archive-scan": {ends: cli.ExitVerify, put: func(t *testing.T, in string) map[string]string {
		var all bytes.Buffer
		z := zip.NewWriter(&all)
		for i := range 30 {
			name := fmt.Sprintf("../out/%02d.txt", i)
			f, err := z.Create(name)
			if err == nil {
				_, err = f.Write([]byte(name))
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		writeOrFail(t, filepath.Join(in, "outside.zip"), all.Bytes())
		return map[string]string{"archive": filepath.Join(in, "outside.zip"), "unpacked_limit": "1 MB"}
	}},
	"checksum": {put: func(t *testing.T, in string) map[string]string {
		writeOrFail(t, filepath.Join(in, "one file.txt"), []byte("abc"))
		return map[string]string{"file": filepath.Join(in, "one file.txt"), "algorithm": "all"}
	}},
	"checksum-write": {put: func(t *testing.T, in string) map[string]string {
		copiesIn(t, in, 3)
		return map[string]string{"folder": in, "algorithm": "sha512"}
	}},
	"checksum-check": {ends: cli.ExitVerify, put: func(t *testing.T, in string) map[string]string {
		var sums strings.Builder
		for i := range 25 {
			fmt.Fprintf(&sums, "%s  missing-%02d.txt\n", abcSHA256, i)
		}
		writeOrFail(t, filepath.Join(in, "SHA256SUMS"), []byte(sums.String()))
		return map[string]string{"checksum_file": filepath.Join(in, "SHA256SUMS")}
	}},
	"duplicates": {put: func(t *testing.T, in string) map[string]string {
		copiesIn(t, in, 60)
		return map[string]string{"folders": filepath.Join(in, "a") + "\n" + filepath.Join(in, "b"), "at_least": "2B"}
	}},
	"photo-fit": {ends: cli.ExitPartial, put: func(t *testing.T, in string) map[string]string {
		if err := os.CopyFS(in, os.DirFS(photosIn(t))); err != nil {
			t.Fatal(err)
		}
		writeOrFail(t, filepath.Join(in, "empty.jpg"), nil)
		return map[string]string{"photos": in, "limit": "9 KB"}
	}},
	"api-requests": {put: func(t *testing.T, in string) map[string]string {
		if err := os.Mkdir(filepath.Join(in, "to send"), 0o755); err != nil {
			t.Fatal(err)
		}
		return map[string]string{"manifest": twoAnswers(t, in), "url": "http://127.0.0.1:8080/upload", "target": "k6", "output": filepath.Join(in, "to send")}
	}},
	"api-judge": {ends: cli.ExitVerify, put: func(t *testing.T, in string) map[string]string {
		writeOrFail(t, filepath.Join(in, "results.txt"), []byte("tfg\t"+apiID(0)+"\t201\ntfg\t"+apiID(1)+"\t201\n"))
		return map[string]string{"manifest": twoAnswers(t, in), "results": filepath.Join(in, "results.txt")}
	}},
}

// writeInto writes a file and the folders on the way to it.
func writeInto(t *testing.T, folder, name, content string) {
	t.Helper()
	path := filepath.Join(folder, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	writeOrFail(t, path, []byte(content))
}

// copiesIn makes this many files in two folders each, so every one has a copy.
func copiesIn(t *testing.T, in string, many int) {
	t.Helper()
	for i := range many {
		for _, where := range []string{"a", "b"} {
			writeInto(t, in, fmt.Sprintf("%s/report %03d.txt", where, i), strings.Repeat("x", i+2))
		}
	}
}

// twoAnswers is a manifest of a file to be taken and one to be refused.
func twoAnswers(t *testing.T, in string) string {
	t.Helper()
	m := manifest.New("tfg", "guard", "tools", "", 1, "windows", "amd64")
	for i, outcome := range []string{manifest.OutcomeAccept, manifest.OutcomeReject} {
		name := fmt.Sprintf("%s.txt", apiID(i))
		writeOrFail(t, filepath.Join(in, name), []byte(apiContent(i)))
		m.Add(manifest.File{ID: apiID(i), Path: name, Name: name, Materialized: true, Bytes: int64(len(apiContent(i))), Format: "txt", Expected: manifest.Expected{Outcome: outcome}})
	}
	path := filepath.Join(in, "manifest.json")
	if err := m.Save(path); err != nil {
		t.Fatal(err)
	}
	return path
}

// filled is the toolbox with a tool taken out of it and its boxes filled in.
func filled(id string, boxes map[string]string) *state.Toolbox {
	box := state.NewToolbox()
	box.Choose(id)
	for at, value := range boxes {
		box.Put(at, value)
	}
	return box
}

// answerOf runs what a toolbox holds, as the window does.
func answerOf(t *testing.T, box *state.Toolbox) *toolrun.Answer {
	t.Helper()
	out, ok := toolrun.Make(box.Tool(), box.Request())(t.Context(), func(jobs.Progress) {}).(*toolrun.Answer)
	if !ok {
		t.Fatalf("%s came to nothing", box.ID())
	}
	return out
}

// TestEveryToolIsOnTheShelfWithAllItsFields asks for the row of every tool, for a box for
// everything a command can tell it, and for the words a person chooses it by.
func TestEveryToolIsOnTheShelfWithAllItsFields(t *testing.T) {
	ids := tool.Names()
	if len(ids) < 8 {
		t.Fatalf("only %d tools are registered", len(ids))
	}
	if wrong := offShelf(catalog.Tools(), ids); len(wrong) > 0 {
		t.Error(wrong)
	}
	titles := map[string]bool{}
	for _, d := range tool.All() {
		if titles[d.Title] || words.ToolSays(d.ID, d.Detail) == "" {
			t.Errorf("%s is called %q like another tool, or nothing says what it does", d.ID, d.Title)
		}
		titles[d.Title] = true
		var wanted []string
		for _, in := range d.Inputs {
			wanted = append(wanted, in.Name)
		}
		if missing := withoutABox(filled(d.ID, nil), append(wanted, d.SettingNames()...)); len(missing) > 0 {
			t.Errorf("%s: %v", d.ID, missing)
		}
	}
	// The canary: a setting that no form has is noticed.
	if missing := withoutABox(filled("checksum", nil), []string{"file", "planted"}); len(missing) != 1 {
		t.Fatalf("one box is missing, and there is said %v", missing)
	}
}

// withoutABox is what cannot be told in a form, or not in words a person knows.
func withoutABox(box *state.Toolbox, wanted []string) (wrong []string) {
	boxes := map[string]page.Field{}
	for _, f := range page.Fields(box.Form(state.Wrong{})) {
		boxes[f.At] = f
	}
	for _, name := range wanted {
		f, there := boxes[name]
		switch {
		case !there:
			wrong = append(wrong, "no box for "+name)
		case f.Name == "" || f.Help == "" || strings.ContainsAny(f.Name, "-_"):
			wrong = append(wrong, fmt.Sprintf("the box for %s is called %q and explained as %q", name, f.Name, f.Help))
		case len(f.Options) > 0 && !slices.ContainsFunc(f.Options, func(o page.Option) bool { return o.Value == f.Value }):
			wrong = append(wrong, fmt.Sprintf("the box for %s holds %q, which is none of its values", name, f.Value))
		}
	}
	return wrong
}

// TestAToolOfTheWindowAnswersAsTheCommandLineDoes runs every tool twice, in two folders with
// the same things in them: from the boxes of the window, and with the command that the
// window copies. What the command prints has to be in what the window puts on the clipboard.
func TestAToolOfTheWindowAnswersAsTheCommandLineDoes(t *testing.T) {
	for _, id := range tool.Names() {
		one, there := jobsOfTools[id]
		if !there {
			t.Errorf("%s has nothing to work on here", id)
			continue
		}
		window, terminal := t.TempDir(), t.TempDir()
		a := answerOf(t, filled(id, one.put(t, window)))
		if a.Err != nil {
			t.Errorf("%s in the window: %v", id, a.Err)
			continue
		}
		box := filled(id, one.put(t, terminal))
		c, err := command.OfTool(box.Tool(), box.Request())
		if err != nil {
			t.Fatal(err)
		}
		code, said := tfg(argumentsOf(t, c)...)
		if code != one.ends || a.Failed != (code == cli.ExitVerify) || a.Partial != (code == cli.ExitPartial) {
			t.Errorf("%s ends with %d and not %d, and in the window failed is %v and partial %v:\n%s", id, code, one.ends, a.Failed, a.Partial, said)
		}
		if wrong := outOfOrder(a, one.ends != cli.ExitOK); wrong != "" {
			t.Errorf("%s: %s", id, wrong)
		}
		copied := strings.ReplaceAll(a.Text(), window, "HERE")
		printed := strings.ReplaceAll(said, terminal, "HERE")
		if d := box.Tool(); !d.Tabled() && len(a.Facts) > 0 {
			// A name with its value beside it needs no headings.
			copied += "\n" + strings.Join(d.Headings(), " ")
		}
		if left := notIn(copied, printed); len(left) > 0 {
			t.Errorf("%s: the command prints %q and Copy all leaves it out:\n%s", id, left, copied)
		}
	}
	// The canaries: a word that is left out is noticed, and another case is not. A check
	// that fails without a reason, and one that says it last, are noticed too.
	if left := notIn("Size of one: 3 B", "SIZE OF ONE 3 B in all"); !slices.Equal(left, []string{"in", "all"}) {
		t.Fatalf("two words are left out, and there is said %q", left)
	}
	check, err := tool.Get("checksum-check")
	if err != nil {
		t.Fatal(err)
	}
	late := &toolrun.Answer{Of: check, Lists: []toolrun.List{{Name: "one"}, {Name: "other", Finding: true}}}
	if outOfOrder(late, true) == "" || outOfOrder(&toolrun.Answer{Of: check}, true) == "" || outOfOrder(late, false) == "" {
		t.Fatal("an answer that does not say why it failed is taken for one that does")
	}
}

// TestAnAnswerGivenTwiceIsWhyTheCheckFails checks results that name every file twice. No
// other thing is wrong with them, so that has to stand with the reasons.
func TestAnAnswerGivenTwiceIsWhyTheCheckFails(t *testing.T) {
	boxes := jobsOfTools["api-judge"].put(t, t.TempDir())
	writeOrFail(t, boxes["results"], []byte("tfg\t"+apiID(0)+"\t201\ntfg\t"+apiID(1)+"\t415\n"))
	if a := answerOf(t, filled("api-judge", boxes)); a.Err != nil || a.Failed {
		t.Fatalf("the same answers given once fail the check, so given twice they prove nothing: %v", a.Err)
	}
	writeOrFail(t, boxes["results"], bytes.Repeat(mustRead(t, boxes["results"]), 2))
	a := answerOf(t, filled("api-judge", boxes))
	if wrong := outOfOrder(a, true); !a.Failed || wrong != "" {
		t.Errorf("two answers for every file: the check fails: %v, and %s", a.Failed, wrong)
	}
}

// TestACopiedPathLeadsToTheSameFile writes paths the way a person may. The file behind the
// path in the copied command has to be the one the window reads, also above a link.
func TestACopiedPathLeadsToTheSameFile(t *testing.T) {
	in := t.TempDir()
	for _, name := range []string{"one.txt", "real/one.txt", "real/sub/one.txt"} {
		writeInto(t, in, name, name)
	}
	plantLink(t, filepath.Join(in, "real", "sub"), filepath.Join(in, "link"))
	t.Chdir(in)
	read := map[string]bool{}
	for _, path := range []string{"one.txt", "./real/one.txt", "real/../one.txt", "link/one.txt", "link/../one.txt", filepath.ToSlash(in) + "/link/../one.txt"} {
		copied := command.Absolute(path)
		if !filepath.IsAbs(copied) || string(mustRead(t, copied)) != string(mustRead(t, path)) {
			t.Errorf("%q is copied as %q", path, copied)
		}
		read[string(mustRead(t, path))] = true
	}
	if len(read) != 3 {
		t.Errorf("the paths lead to %v, and there are three files", read)
	}
}

// outOfOrder is what is wrong with the reasons of an answer: one that is not all right says
// them before anything else, and one that is has none. A tool that compares one thing with
// another has its reason in that sentence.
func outOfOrder(a *toolrun.Answer, fails bool) string {
	if !slices.ContainsFunc(a.Of.Notes, func(n tool.Note) bool { return n.Finding }) {
		return ""
	}
	first := len(a.Lists) > 0 && a.Lists[0].Finding
	holds := slices.ContainsFunc(a.Lists, func(l toolrun.List) bool { return l.Finding })
	switch {
	case fails && !first:
		return "it fails, and the first thing it says is not why"
	case !fails && holds:
		return "it holds something against a thing that is fine"
	}
	return ""
}

// TestAToolSaysWhereItsNewFilesAre runs every one that writes, and asks the answer for a
// folder with something new in it. Photos that need no copy leave nothing to look for.
func TestAToolSaysWhereItsNewFilesAre(t *testing.T) {
	wrote := 0
	for _, d := range tool.All() {
		in := t.TempDir()
		box := filled(d.ID, jobsOfTools[d.ID].put(t, in))
		before := filesUnder(t, in)
		a := answerOf(t, box)
		if a.Err != nil {
			t.Fatalf("%s: %v", d.ID, a.Err)
		}
		if a.Wrote() != (d.Effect == tool.Writes) {
			t.Errorf("%s says %v about new files, and its folder is %q", d.ID, a.Wrote(), a.Folder)
		}
		if !a.Wrote() {
			continue
		}
		wrote++
		if fresh := newUnder(a.Folder, before, filesUnder(t, in)); len(fresh) == 0 {
			t.Errorf("%s says its new files are in %s, and there is none", d.ID, a.Folder)
		}
	}
	if wrote < 3 {
		t.Fatalf("only %d tools wrote something", wrote)
	}
	box := filled("photo-fit", jobsOfTools["photo-fit"].put(t, t.TempDir()))
	box.Put("limit", "900 MB")
	if a := answerOf(t, box); a.Err != nil || a.Wrote() || a.Table.Len() > 0 {
		t.Errorf("photos that are small enough come to %d rows in %q (%v)", a.Table.Len(), a.Folder, a.Err)
	}
	// The canary: a folder with old files only is noticed.
	if fresh := newUnder(filepath.Join("here", "a"), []string{filepath.Join("here", "a", "old")}, []string{filepath.Join("here", "a", "old"), filepath.Join("here", "b", "new")}); len(fresh) > 0 {
		t.Fatalf("the new file is in another folder, and there is said %q", fresh)
	}
}

// newUnder is the files under a folder that were not there before.
func newUnder(folder string, before, after []string) []string {
	return slices.DeleteFunc(slices.Clone(after), func(path string) bool {
		return slices.Contains(before, path) || !strings.HasPrefix(path, folder+string(filepath.Separator))
	})
}

// TestAStoppedToolSaysWhereItsFilesAre stops the shrinking of photos once there is a new
// one. What is finished stays, so the person has to be told where.
func TestAStoppedToolSaysWhereItsFilesAre(t *testing.T) {
	in := t.TempDir()
	box := filled("photo-fit", jobsOfTools["photo-fit"].put(t, in))
	one := filesUnder(t, in)[0]
	for i := range 200 {
		data, err := os.ReadFile(one)
		if err != nil {
			t.Fatal(err)
		}
		writeOrFail(t, filepath.Join(in, fmt.Sprintf("more %03d%s", i, filepath.Ext(one))), data)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	a, ok := toolrun.Make(box.Tool(), box.Request())(ctx, func(p jobs.Progress) {
		if p.Read > p.ToRead/20 && p.ToRead > 0 {
			stop()
		}
	}).(*toolrun.Answer)
	if !ok || !a.Stopped || a.Folder == "" {
		t.Fatalf("a run that was stopped came to %+v", a)
	}
	if left, err := os.ReadDir(a.Folder); err != nil || len(left) == 0 {
		t.Fatalf("the files that were finished are said to be in %s, and there is %v (%v)", a.Folder, left, err)
	}
}

// TestACopiedPathLeadsThere copies the name of a file with a space that is not the usual
// one, as macOS puts into the names of pictures of the screen. The screen spells it out. An
// end of a line would start a command in a terminal, so that is spelled out on both.
func TestACopiedPathLeadsThere(t *testing.T) {
	odd := string(rune(0x202F))
	in := filepath.Join(t.TempDir(), "at 9"+odd+"PM")
	if err := os.Mkdir(in, 0o755); err != nil {
		t.Fatal(err)
	}
	a := answerOf(t, filled("checksum-write", jobsOfTools["checksum-write"].put(t, in)))
	at := slices.IndexFunc(a.Facts, func(f toolrun.Fact) bool { return strings.Contains(f.Value, "SUMS") })
	if a.Err != nil || at < 0 {
		t.Fatalf("the answer has no path: %+v", a)
	}
	if f := a.Facts[at]; !strings.Contains(f.Copied, odd) || strings.Contains(f.Value, odd) || !strings.Contains(a.Text(), f.Copied) {
		t.Errorf("the screen says %q and the clipboard gets %q", f.Value, f.Copied)
	}
	if _, err := os.Stat(a.Facts[at].Copied); err != nil {
		t.Errorf("the path that was copied leads nowhere: %v", err)
	}
	hostile := tool.Descriptor{ID: "planted", Effect: tool.Reads, Notes: []tool.Note{{ID: "n", Says: "Names:"}},
		Run: func(context.Context, tool.Request, tool.Progress) (tool.Result, error) {
			return tool.Result{Notes: []tool.Noted{{ID: "n", Items: []string{"=one", "two" + string(rune(10)) + "three"}}}}, nil
		}}
	planted, _ := toolrun.Make(hostile, tool.Request{})(t.Context(), func(jobs.Progress) {}).(*toolrun.Answer)
	lines := strings.Split(planted.Text(), string(rune(10)))
	if len(lines) != 3 || slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "=") || l == "three" }) {
		t.Errorf("names somebody else chose reach the clipboard as %q", lines)
	}
}

// TestAGroupOfRowsHasAnEdge reads where the groups of identical files begin.
func TestAGroupOfRowsHasAnEdge(t *testing.T) {
	in := t.TempDir()
	boxes := jobsOfTools["duplicates"].put(t, in)
	writeInto(t, in, "b/only here.txt", "nothing like it")
	table := answerOf(t, filled("duplicates", boxes)).Table
	if table.Begins(0) || table.Begins(1) || !table.Begins(2) || table.Begins(3) {
		t.Error("the second pair of files is not told from the first one")
	}
	photos := answerOf(t, filled("photo-fit", jobsOfTools["photo-fit"].put(t, t.TempDir()))).Table
	for i := range photos.Len() {
		if photos.Begins(i) {
			t.Errorf("row %d of a table without groups begins one", i)
		}
	}
}

// notIn is the words of a text that another one does not have, whatever their case.
func notIn(whole, text string) []string {
	have := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(whole)) {
		have[strings.Trim(w, ":")] = true
	}
	return slices.DeleteFunc(strings.Fields(strings.ToLower(text)), func(w string) bool { return have[strings.Trim(w, ":")] })
}

// TestTheTableOfAnAnswerLosesNothing looks at the rows on the screen, which are written from
// the folder they are all in, and at the same rows on the clipboard.
func TestTheTableOfAnAnswerLosesNothing(t *testing.T) {
	in := t.TempDir()
	boxes := jobsOfTools["duplicates"].put(t, in)
	// Two folders that are the same in everything would be one row each.
	writeInto(t, in, "b/only here.txt", "nothing like it")
	a := answerOf(t, filled("duplicates", boxes))
	if a.Table.Len() != 120 || a.Table.Folder != in {
		t.Fatalf("60 files with a copy each come to %d rows under %q", a.Table.Len(), a.Table.Folder)
	}
	lines := strings.Split(a.Text(), "\n")
	for i := range a.Table.Len() {
		row, full := a.Table.Row(i), a.Table.Full(i)
		if filepath.IsAbs(row[0]) || filepath.Join(in, row[0]) != full[0].Path {
			t.Fatalf("row %d says %q and leads to %q", i, row[0], full[0].Path)
		}
		if _, err := os.Stat(full[0].Path); err != nil {
			t.Fatalf("row %d leads nowhere: %v", i, err)
		}
		// Under the headings.
		if cells := strings.Split(lines[i+1], "\t"); cells[0] != full[0].Path || !slices.Equal(cells[1:], row[1:]) {
			t.Fatalf("row %d is %q on the clipboard and %q on the screen", i, cells, row)
		}
	}
}

// TestARefusalOfAToolStandsAtItsBox gives every box for a path one with nothing at it, and
// one with the wrong kind of thing at it.
func TestARefusalOfAToolStandsAtItsBox(t *testing.T) {
	asked := 0
	for _, d := range tool.All() {
		for _, in := range d.Inputs {
			here := t.TempDir()
			boxes := jobsOfTools[d.ID].put(t, here)
			wrong := []string{filepath.Join(here, "nothing is here")}
			if in.Kind == tool.File {
				wrong = append(wrong, here)
			}
			for _, path := range wrong {
				given := maps.Clone(boxes)
				given[in.Name] = path
				box := filled(d.ID, given)
				a := answerOf(t, box)
				if a.Err == nil {
					t.Errorf("%s takes %s for its %s", d.ID, path, in.Name)
					continue
				}
				asked++
				if placed := box.Place(a.Err); !placed.At(in.Name) || placed.Says() == "" {
					t.Errorf("%s: %v is said at %+v and not at %s", d.ID, a.Err, placed, in.Name)
				}
			}
		}
	}
	if asked < 12 {
		t.Fatalf("only %d refusals were looked at", asked)
	}
	// The canary: what is about another file is said about the tool as a whole.
	box := filled("checksum", map[string]string{"file": "one"})
	if placed := box.Place(&os.PathError{Op: "open", Path: "two", Err: os.ErrNotExist}); placed.At("file") || !placed.Any() {
		t.Fatalf("a refusal about another file is placed as %+v", placed)
	}
}

// TestAStoppedToolSaysSo stops one before it has read anything.
func TestAStoppedToolSaysSo(t *testing.T) {
	box := filled("duplicates", jobsOfTools["duplicates"].put(t, t.TempDir()))
	ctx, stop := context.WithCancel(t.Context())
	stop()
	a, ok := toolrun.Make(box.Tool(), box.Request())(ctx, func(jobs.Progress) {}).(*toolrun.Answer)
	if !ok || !a.Stopped || a.Headline() == words.ToolFinished || a.Headline() == "" {
		t.Fatalf("a stopped tool came to %+v", a)
	}
}

// TestAListOfPathsGrows chooses files one after another, as the buttons under such a box do,
// and a second time the one that is there already.
func TestAListOfPathsGrows(t *testing.T) {
	box := filled("photo-fit", nil)
	for _, path := range []string{"C:/one two.jpg", "C:/a;b,c.jpg", "C:/one two.jpg"} {
		box.Take("photos", path)
	}
	if got := box.Paths("photos"); !slices.Equal(got, []string{"C:/one two.jpg", "C:/a;b,c.jpg"}) {
		t.Errorf("the list holds %q", got)
	}
	box = filled("checksum", map[string]string{"file": "C:/first.txt"})
	box.Take("file", "C:/second.txt")
	if got := box.Paths("file"); !slices.Equal(got, []string{"C:/second.txt"}) {
		t.Errorf("a box for one file holds %q", got)
	}
	// File Explorer copies a path with quotes round it.
	box.Put("file", ` "C:/with space.txt" `)
	if got := box.Paths("file"); !slices.Equal(got, []string{"C:/with space.txt"}) {
		t.Errorf("a pasted path is read as %q", got)
	}
}

// FuzzBoxesOfATool types anything into any box. No tool is run, because a path that somebody
// makes up may lead to another computer. What a tool would refuse is said at a box in words,
// and what it takes comes back whole from the command that the window copies.
func FuzzBoxesOfATool(f *testing.F) {
	for i, value := range []string{"", "a.zip", `"C:/a b.zip"`, "one\ntwo", "a;b", "-", "--", "10mb", "\x00", "http://x/?a=1&b='", "200,201", "\u202e", "%PATH%", `\\`, "$(x)"} {
		f.Add(uint8(i), uint8(i), value)
	}
	f.Fuzz(func(t *testing.T, which, at uint8, value string) {
		ids := tool.Names()
		box := filled(ids[int(which)%len(ids)], nil)
		d := box.Tool()
		for _, in := range d.Inputs {
			box.Put(in.Name, "something")
		}
		boxes := page.Fields(box.Form(state.Wrong{}))
		one := boxes[int(at)%len(boxes)]
		box.Put(one.At, value)
		asked := box.Request()
		err := errors.Join(d.CheckEach(asked)...)
		wrong := box.Place(err)
		if wrong.Any() != (err != nil) || (err != nil && (wrong.Says() == "" || !wrong.At(one.At))) {
			t.Fatalf("%s with %q in %s: %v is placed as %+v", d.ID, value, one.At, err, wrong)
		}
		ready, failed := command.ForTool(d, asked)
		if err != nil || failed != nil || ready.Text == "" {
			return
		}
		comesBack(t, d, asked, value)
	})
}

// comesBack reads the command of a tool the way a shell does, and looks for what was typed.
func comesBack(t *testing.T, d tool.Descriptor, asked tool.Request, typed string) {
	t.Helper()
	c, err := command.OfTool(d, asked)
	if err != nil {
		t.Fatal(err)
	}
	line := argumentsOf(t, c)
	for _, word := range line {
		// A value that begins with a hyphen stands behind an equals sign.
		if _, value, joined := strings.Cut(word, "="); joined && strings.HasPrefix(word, "--") {
			line = append(line, value)
		}
	}
	for name, value := range asked.Values {
		if i := slices.Index(d.SettingNames(), name); d.Settings[i].Default == value {
			continue
		}
		if !slices.ContainsFunc(line, func(word string) bool {
			return word == value || word == command.Absolute(value) || sameSize(word, value)
		}) {
			t.Fatalf("%s: %q was typed, %s is %q, and the command is %q", d.ID, typed, name, value, line)
		}
	}
	for _, in := range d.Inputs {
		for _, path := range asked.Paths(in) {
			if !slices.Contains(line, command.Absolute(path)) && !slices.Contains(line, core.Shown(path)) {
				t.Fatalf("%s: %q was typed and the command is %q", d.ID, typed, line)
			}
		}
	}
}
