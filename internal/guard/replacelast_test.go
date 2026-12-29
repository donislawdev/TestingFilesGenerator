package guard

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// A run in the place of the last one (engine.Options.ReplaceLast). It deletes
// files in a folder that belongs to somebody, so what these guards hold comes in
// this order: nothing goes that the last run did not write, nothing at all goes
// when one thing is in the way, and what did go is said.

// replacingOptions is what a run that takes the place of the last one is started
// with.
func replacingOptions(dir string) engine.Options {
	opt := numberingOptions(dir)
	opt.Seed, opt.ReplaceLast = 99, true
	return opt
}

// replaces plans and runs three files in the place of the last run, and saves
// what a surface would save.
func replaces(t *testing.T, ctx context.Context, opt engine.Options) (*engine.Result, error) {
	t.Helper()
	planned, err := engine.Plan([]engine.Target{txtTarget("files", 3, 2048)}, opt)
	if err != nil {
		t.Fatalf("planning: %v", err)
	}
	res, runErr := engine.Run(ctx, planned, opt)
	if res.Started && !opt.DryRun {
		if _, err := engine.SaveRecord(res, opt); err != nil {
			t.Fatalf("saving the record: %v", err)
		}
	}
	return res, runErr
}

// heldBy is every name in a folder, the manifest among them, in order.
func heldBy(t *testing.T, dir string) []string {
	t.Helper()
	return slices.Sorted(maps.Keys(contentsOf(t, dir)))
}

func saidBy(res *engine.Result) string {
	var said []string
	for _, n := range res.RunNotes {
		said = append(said, n.String())
	}
	return strings.Join(said, "\n")
}

func TestARunTakesThePlaceOfTheLastOne(t *testing.T) {
	dir := t.TempDir()
	seedDirectory(t, dir)
	writeOrFail(t, filepath.Join(dir, "notes.txt"), []byte("mine"))
	before := contentsOf(t, dir)

	res, err := replaces(t, context.Background(), replacingOptions(dir))
	if err != nil {
		t.Fatalf("the run was refused: %v", err)
	}
	after := contentsOf(t, dir)
	names := heldBy(t, dir)
	if want := []string{"files_0001.txt", "files_0002.txt", "files_0003.txt", "manifest.json", "notes.txt"}; !slices.Equal(names, want) {
		t.Errorf("the folder holds %v, want %v", names, want)
	}
	if after["notes.txt"] != before["notes.txt"] {
		t.Error("a file no run wrote is not what it was")
	}
	for _, name := range []string{"files_0001.txt", "files_0002.txt", "manifest.json"} {
		if after[name] == before[name] {
			t.Errorf("%s is still the one of the last run", name)
		}
	}
	if r := res.Replaced; r == nil || !r.Whole || !slices.Equal(r.Gone, []bool{true, true}) || r.Manifest != manifestOf(dir) {
		t.Errorf("the run says it replaced %+v", res.Replaced)
	}
	if said := saidBy(res); !strings.Contains(said, "2 files of the last run were deleted first") {
		t.Errorf("two files went and the run said %q (untouchable rule 6)", said)
	}
	if err := os.Remove(filepath.Join(dir, "notes.txt")); err != nil {
		t.Fatal(err)
	}
	if code, said := tfg("verify", manifestOf(dir)); code != cli.ExitOK {
		t.Errorf("the manifest does not describe the folder: %d, %s", code, said)
	}
}

// inTheWay is one reason why the last run cannot go: what somebody did in the
// folder after it, and a part of what they are told.
type inTheWay struct {
	name string
	// put does it, and may change what the run is started with.
	put  func(t *testing.T, dir string, opt *engine.Options)
	says string
}

func whatIsInTheWay() []inTheWay {
	write := func(name, holds string) func(*testing.T, string, *engine.Options) {
		return func(t *testing.T, dir string, _ *engine.Options) {
			writeOrFail(t, filepath.Join(dir, name), []byte(holds))
		}
	}
	return []inTheWay{
		{"a file somebody wrote into", write("files_0002.txt", "my own words"), "was changed after the last run"},
		{"a file changed and as long as before", func(t *testing.T, dir string, _ *engine.Options) {
			path := filepath.Join(dir, "files_0001.txt")
			body := mustRead(t, path)
			body[len(body)/2] ^= 1
			writeOrFail(t, path, body)
		}, "was changed after the last run"},
		{"two files changed", func(t *testing.T, dir string, opt *engine.Options) {
			write("files_0001.txt", "one")(t, dir, opt)
			write("files_0002.txt", "two")(t, dir, opt)
		}, "2 files of the last run were changed"},
		{"a folder in place of a file", func(t *testing.T, dir string, _ *engine.Options) {
			path := filepath.Join(dir, "files_0001.txt")
			if err := errors.Join(os.Remove(path), os.Mkdir(path, 0o755)); err != nil {
				t.Fatal(err)
			}
		}, "was changed after the last run"},
		{"somebody's file under a name the run needs", write("files_0003.txt", "mine"), "files_0003.txt already exists"},
		{"instructions somebody wrote into", func(t *testing.T, dir string, _ *engine.Options) {
			path := filepath.Join(dir, manifest.InstructionsName(engine.DefaultManifestName))
			writeOrFail(t, path, []byte("my notes"))
			// A copy of a folder has times of its own, so these look older than the run.
			earlier := time.Now().Add(-time.Hour)
			if err := os.Chtimes(path, earlier, earlier); err != nil {
				t.Fatal(err)
			}
		}, "may hold your own words"},
		{"a link to a file just like the one of the run", func(t *testing.T, dir string, _ *engine.Options) {
			path, theirs := filepath.Join(dir, "files_0002.txt"), filepath.Join(dir, "theirs.txt")
			if err := os.Rename(path, theirs); err != nil {
				t.Fatal(err)
			}
			plantLink(t, theirs, path)
		}, "was changed after the last run"},
		{"a manifest of another program", write(engine.DefaultManifestName, `{"name":"my extension","manifest_version":3}`), "what it made cannot be read"},
		{"a manifest cut short", func(t *testing.T, dir string, _ *engine.Options) {
			body := mustRead(t, manifestOf(dir))
			writeOrFail(t, manifestOf(dir), body[:len(body)/2])
		}, "what it made cannot be read"},
		{"a manifest that points out of the folder", func(t *testing.T, dir string, _ *engine.Options) {
			body := strings.ReplaceAll(string(mustRead(t, manifestOf(dir))), `"path": "files_0001.txt"`, `"path": "../files_0001.txt"`)
			writeOrFail(t, manifestOf(dir), []byte(body))
		}, "outside"},
		{"another run that is going on", func(t *testing.T, dir string, _ *engine.Options) {
			writeOrFail(t, engine.RunLockPath(dir), nil)
		}, ""},
	}
}

// Whatever is in the way is found before the first file goes: the run is refused,
// and the folder is to the byte what it was.
func TestWhateverIsInTheWayKeepsTheWholeLastRun(t *testing.T) {
	refused := func(t *testing.T, c inTheWay) (changed bool, err error) {
		dir := t.TempDir()
		explained := txtTarget("files", 2, 4096)
		explained.Purpose = "a file with a reason"
		runAndSave(t, []engine.Target{explained}, numberingOptions(dir))
		opt := replacingOptions(dir)
		c.put(t, dir, &opt)
		before := contentsOf(t, dir)
		res, err := replaces(t, context.Background(), opt)
		after := contentsOf(t, dir)
		if err != nil && (res.Started || res.Replaced != nil) {
			t.Errorf("the run was refused and says that it began (%v) or replaced %+v", res.Started, res.Replaced)
		}
		return len(changedFrom(before, after)) > 0 || len(before) != len(after), err
	}
	// The canary: with nothing in the way the same question sees a folder that
	// changed, and no refusal.
	if changed, err := refused(t, inTheWay{put: func(*testing.T, string, *engine.Options) {}}); !changed || err != nil {
		t.Fatalf("with nothing in the way the folder changed: %v, and the run ended with %v", changed, err)
	}
	for _, c := range whatIsInTheWay() {
		t.Run(c.name, func(t *testing.T) {
			changed, err := refused(t, c)
			if err == nil || !strings.Contains(err.Error(), c.says) {
				t.Errorf("the run ended with %v, want a refusal that says %q", err, c.says)
			}
			if changed {
				t.Error("the run was refused and the folder is not what it was")
			}
		})
	}
}

// A file another program holds open cannot be deleted on Windows. That is asked
// before the first one goes, so the ones that could go stay as well.
func TestAFileOpenElsewhereKeepsTheWholeLastRun(t *testing.T) {
	dir := t.TempDir()
	seedDirectory(t, dir)
	letGo := unremovable(t, filepath.Join(dir, "files_0002.txt"))
	before := contentsOf(t, dir)
	for _, dry := range []bool{true, false} {
		opt := replacingOptions(dir)
		opt.DryRun = dry
		_, err := replaces(t, context.Background(), opt)
		if err == nil || !strings.Contains(err.Error(), "Close the program that has it open") {
			t.Errorf("dry run %v: the run ended with %v", dry, err)
		}
		if changed := changedFrom(before, contentsOf(t, dir)); len(changed) > 0 {
			t.Fatalf("dry run %v: %v went or changed", dry, changed)
		}
	}
	letGo()
	if _, err := replaces(t, context.Background(), replacingOptions(dir)); err != nil {
		t.Errorf("the file was let go of and the run is still refused: %v", err)
	}
}

// Stopped while files go, the run leaves the list of the ones that are still
// there, and the next one finishes the work.
func TestAReplacementThatWasStoppedCanBeFinished(t *testing.T) {
	dir := t.TempDir()
	runAndSave(t, []engine.Target{txtTarget("files", 5, 4096)}, numberingOptions(dir))
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	opt := replacingOptions(dir)
	opt.OnReplacing = func(_, removed, _ int) {
		if removed == 2 {
			stop()
		}
	}
	res, err := replaces(t, ctx, opt)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("the run was stopped and ended with %v", err)
	}
	left := heldBy(t, dir)
	if want := []string{"files_0004.txt", "files_0005.txt", "manifest.json"}; !slices.Equal(left, want) {
		t.Fatalf("a run stopped while it deleted five files left %v", left)
	}
	if res.Started || res.Replaced == nil || res.Replaced.Whole || !strings.Contains(saidBy(res), "lists what is left of that run") {
		t.Errorf("the run began: %v, replaced %+v and said %q", res.Started, res.Replaced, saidBy(res))
	}
	if _, err := replaces(t, context.Background(), replacingOptions(dir)); err != nil {
		t.Fatalf("the run after it was refused: %v", err)
	}
	if names := heldBy(t, dir); len(names) != 4 {
		t.Errorf("three files and their manifest were to be left, and there is %v", names)
	}
}

// Somebody writes into a file while the ones before it go. The new run is lost at that
// moment, so what has not gone yet stays, and the next run says which file it was.
func TestAFileChangedWhileOthersGoKeepsTheRest(t *testing.T) {
	dir := t.TempDir()
	runAndSave(t, []engine.Target{txtTarget("files", 6, 4096)}, numberingOptions(dir))
	opt := replacingOptions(dir)
	opt.OnReplacing = func(_, removed, _ int) {
		if removed == 1 {
			writeOrFail(t, filepath.Join(dir, "files_0004.txt"), []byte("mine"))
		}
	}
	res, err := replaces(t, context.Background(), opt)
	if err == nil || !strings.Contains(err.Error(), "files_0004.txt could not be deleted") || res.Started || res.Replaced.Whole {
		t.Errorf("the run ended with %v, began: %v, and replaced %+v", err, res.Started, res.Replaced)
	}
	want := []string{"files_0004.txt", "files_0005.txt", "files_0006.txt", "manifest.json"}
	for range 2 {
		if left := heldBy(t, dir); !slices.Equal(left, want) {
			t.Fatalf("the folder holds %v, want %v", left, want)
		}
		_, err = replaces(t, context.Background(), replacingOptions(dir))
	}
	if err == nil || !strings.Contains(err.Error(), "files_0004.txt was changed") {
		t.Errorf("the run after it ended with %v", err)
	}
}

// Most systems keep names apart that others take for one. A file of somebody's own under
// such a name is no reason to leave the file of the run beside it.
func TestAFileUnderATwinNameHoldsNothingBack(t *testing.T) {
	capitals, small := "STRASSE", "Stra"+string(rune(0xDF))+"e"
	// Either name can be listed first.
	for ours, theirs := range map[string]string{capitals: small, small: capitals} {
		dir := t.TempDir()
		target := txtTarget("files", 1, 4096)
		target.NameTmpl = ours + "_{index:04}.txt"
		runAndSave(t, []engine.Target{target}, numberingOptions(dir))
		twin := filepath.Join(dir, theirs+"_0001.txt")
		writeOrFail(t, twin, []byte("mine"))
		if len(heldBy(t, dir)) != 3 {
			t.Skip("this folder takes the two names for one")
		}
		if code, said := tfg("cleanup", manifestOf(dir), "--yes"); code != cli.ExitOK {
			t.Errorf("%s: cleanup ended %d and said %s", ours, code, said)
		}
		if left := heldBy(t, dir); len(left) != 2 || string(mustRead(t, twin)) != "mine" {
			t.Errorf("%s: the folder holds %v, want the manifest and the file no run wrote", ours, left)
		}
	}
}

// A window asks for the last run after every change of a setting. A folder that is as it
// was is not read again, and one that is not always is.
func TestAFolderIsReadAgainOnlyWhenItChanged(t *testing.T) {
	dir := t.TempDir()
	runAndSave(t, []engine.Target{txtTarget("files", 1, 4096)}, numberingOptions(dir))
	ask := func(before engine.Seen) engine.Seen {
		return engine.LookAgain(context.Background(), numberingOptions(dir), before)
	}
	at := func(when time.Time) {
		t.Helper()
		if err := os.Chtimes(dir, when, when); err != nil {
			t.Fatal(err)
		}
	}
	// A number no run has comes back only when the folder was not read.
	const planted = 7
	remembered := func() engine.Seen {
		seen := ask(engine.Seen{})
		if seen.Last.Number != 1 {
			t.Fatalf("the last run is number %d, want 1", seen.Last.Number)
		}
		seen.Last.Number = planted
		return seen
	}
	at(time.Now().Add(-time.Hour))
	seen := remembered()
	if got := ask(seen).Last.Number; got != planted {
		t.Errorf("nothing changed, and the folder was read again: number %d", got)
	}
	record := time.Now().Add(-time.Minute)
	if err := os.Chtimes(manifestOf(dir), record, record); err != nil {
		t.Fatal(err)
	}
	if got := ask(seen).Last.Number; got != 1 {
		t.Errorf("the manifest was saved again, and the answer is number %d, want 1", got)
	}
	seen = remembered()
	at(time.Now().Add(-time.Minute))
	if got := ask(seen).Last.Number; got != 1 {
		t.Errorf("the folder changed, and the answer is number %d, want 1", got)
	}
	// Another change can hide in the same moment.
	at(time.Now())
	if seen = remembered(); ask(seen).Last.Number != 1 {
		t.Error("the folder changed just now, and it was not read again")
	}
}

// The last run is the one whose manifest was saved last, whatever number it has.
// What only looks like a manifest of ours is none.
func TestTheRunSavedLastIsTheOneReplaced(t *testing.T) {
	dir := t.TempDir()
	targets := []engine.Target{txtTarget("files", 1, 4096)}
	saved := time.Now().Add(-time.Hour).Truncate(time.Second)
	at := func(name string, when time.Time) {
		t.Helper()
		if err := os.Chtimes(filepath.Join(dir, name), when, when); err != nil {
			t.Fatal(err)
		}
	}
	for range 3 {
		runAndSave(t, targets, numberingOptions(dir))
	}
	for _, name := range []string{"manifest-02.json", "manifest-1.json", "manifest-x.json", "manifest-4.json.bak", "other.json"} {
		writeOrFail(t, filepath.Join(dir, name), []byte("{}"))
	}
	if err := os.Mkdir(filepath.Join(dir, "manifest-9.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what           string
		one, two, much time.Duration
		want           int
	}{
		{"the second was saved last", 0, 2, 1, 2},
		{"the first was saved last", 2, 1, 0, 1},
		{"two at the same moment", 0, 1, 1, 3},
	} {
		at("manifest.json", saved.Add(c.one*time.Minute))
		at("manifest-2.json", saved.Add(c.two*time.Minute))
		at("manifest-3.json", saved.Add(c.much*time.Minute))
		last, found := engine.FindLast(context.Background(), numberingOptions(dir))
		if !found || last.Number != c.want {
			t.Errorf("%s: the last run is number %d, want %d", c.what, last.Number, c.want)
		}
	}

	at("manifest-2.json", saved.Add(time.Hour))
	before := contentsOf(t, dir)
	res, err := replaces(t, context.Background(), replacingOptions(dir))
	if err != nil {
		t.Fatal(err)
	}
	changed := changedFrom(before, contentsOf(t, dir))
	if want := []string{"files-2_0001.txt", "manifest-2.json"}; res.Number != 2 || !slices.Equal(changed, want) {
		t.Errorf("the second run was the last, and number %d changed %v, want %v", res.Number, changed, want)
	}
}

// The command line deletes nothing unless it is told to, a dry run says what
// would go, and a refusal has the code of a folder that is in the way.
func TestTheCommandLineReplacesOnlyWhenTold(t *testing.T) {
	dir := t.TempDir()
	run := func(extra ...string) (int, string) {
		return tfg(append([]string{"generate", "--format", "txt", "--size", "4kb", "--seed", "3", "--out", dir}, extra...)...)
	}
	// There is nothing to replace yet, and that is no reason to refuse.
	if code, said := run("--replace-last-run"); code != cli.ExitOK {
		t.Fatalf("the first run ended %d: %s", code, said)
	}
	before := contentsOf(t, dir)
	if code, said := run("--seed", "4"); code != cli.ExitIO {
		t.Errorf("a second run without the flag ended %d: %s", code, said)
	}
	code, said := run("--seed", "4", "--replace-last-run", "--dry-run")
	if code != cli.ExitOK || !strings.Contains(said, "would delete 1 file of the last run first") {
		t.Errorf("the dry run ended %d and said %s", code, said)
	}
	if changed := changedFrom(before, contentsOf(t, dir)); len(changed) > 0 {
		t.Fatalf("%v changed, and nobody asked for the last run to go", changed)
	}
	if code, said := run("--seed", "4", "--replace-last-run"); code != cli.ExitOK || !strings.Contains(said, "1 file of the last run was deleted first") {
		t.Errorf("the run ended %d and said %s", code, said)
	}
	if names := heldBy(t, dir); len(names) != len(before) || len(changedFrom(before, contentsOf(t, dir))) != len(before) {
		t.Errorf("the folder holds %v, want new files under the names of the old ones", names)
	}
	writeOrFail(t, filepath.Join(dir, "files_0001.txt"), []byte("mine"))
	if code, said := run("--replace-last-run", "--number-if-taken"); code != cli.ExitIO || !strings.Contains(said, "Nothing was deleted and nothing was written") {
		t.Errorf("a run over a changed file ended %d and said %s", code, said)
	}
}

// goneFrom is every name of before that is gone or holds something else now, and
// that the manifest did not name together with what the file held.
func goneFrom(before, after map[string]string, record string) (wrongly []string) {
	for _, name := range changedFrom(before, after) {
		if name != engine.DefaultManifestName && (!strings.Contains(record, name) || !strings.Contains(record, before[name])) {
			wrongly = append(wrongly, name)
		}
	}
	return wrongly
}

// FuzzManifestOfTheLastRun puts any document in the place of the manifest of the
// last run. A manifest is a list of files to delete, and a folder can hold one that
// came with somebody else's archive.
//
// What has to hold: a refused run changes nothing, and what goes is what the
// document names together with the checksum of what is in it.
func FuzzManifestOfTheLastRun(f *testing.F) {
	const sum = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" // of "hello"
	entry := func(path string) string {
		return `{"path":"` + path + `","name":"` + path + `","materialized":true,"bytes":5,"hashes":{"sha256":"` + sum + `"}}`
	}
	head := `{"manifest_version":"` + manifest.Version + `","run":{"complete":true},"files":[`
	for _, record := range []string{
		head + entry("theirs.txt") + `]}`, head + entry("mine.txt") + `]}`, head + `]}`, head + entry("../theirs.txt") + `]}`,
		head + entry("theirs.txt") + `,` + entry("theirs.txt") + `,` + entry("mine.txt") + `]}`,
		head + entry("THEIRS.TXT") + `]}`, head + entry("manifest.json") + `]}`, "", "{}", "[", `{"manifest_version":3}`,
	} {
		f.Add(record)
	}
	f.Fuzz(func(t *testing.T, record string) {
		dir := t.TempDir()
		writeOrFail(t, filepath.Join(dir, "theirs.txt"), []byte("hello"))
		writeOrFail(t, filepath.Join(dir, "mine.txt"), []byte("hello, but mine"))
		writeOrFail(t, manifestOf(dir), []byte(record))
		before := contentsOf(t, dir)
		_, err := replaces(t, context.Background(), replacingOptions(dir))
		after := contentsOf(t, dir)
		if err != nil {
			if len(changedFrom(before, after)) > 0 || len(before) != len(after) {
				t.Fatalf("the run was refused with %v, and the folder went from %v to %v", err, before, after)
			}
			return
		}
		if wrongly := goneFrom(before, after, record); len(wrongly) > 0 {
			t.Fatalf("%v went, and the manifest did not name them with what they held", wrongly)
		}
	})
}

// FuzzRunsInOneFolder makes runs beside each other and in the place of each other,
// and between them edits, deletes and adds files as a person does.
//
// What has to hold after every step: a file of somebody's own is what it was, and a
// run that was refused changed nothing.
func FuzzRunsInOneFolder(f *testing.F) {
	for _, steps := range []string{"r", "krr", "kkrerdr", "kakr", "krekrdkr", "kkkddrr"} {
		f.Add([]byte(steps))
	}
	f.Fuzz(func(t *testing.T, steps []byte) {
		dir := t.TempDir()
		mine := map[string]string{}
		for i, step := range steps[:min(len(steps), 12)] {
			before := contentsOf(t, dir)
			made := heldBy(t, dir)
			switch {
			case step%5 < 2:
				opt := replacingOptions(dir)
				opt.Seed, opt.ReplaceLast = int64(i), step%5 == 0
				_, err := replaces(t, context.Background(), opt)
				if after := contentsOf(t, dir); err != nil && (len(changedFrom(before, after)) > 0 || len(before) != len(after)) {
					t.Fatalf("step %d of %q was refused with %v and changed the folder", i, steps, err)
				}
			case step%5 == 2:
				name := "own" + string(rune('a'+i)) + ".txt"
				writeOrFail(t, filepath.Join(dir, name), []byte("mine"))
				mine[name] = contentsOf(t, dir)[name]
			case len(made) > 0:
				name := made[int(step/5)%len(made)]
				if step%5 == 3 {
					writeOrFail(t, filepath.Join(dir, name), []byte("mine, edited"))
					mine[name] = contentsOf(t, dir)[name]
				} else if err := os.Remove(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				} else {
					delete(mine, name)
				}
			}
			if lost := changedFrom(mine, contentsOf(t, dir)); len(lost) > 0 {
				t.Fatalf("after step %d of %q somebody's own %v went or changed", i, steps, lost)
			}
		}
	})
}

// TestTheSpaceOfTheLastRunCounts makes runs on a disk that is almost full. One that
// fits in the place of the last run may start, one that does not is refused with
// nothing deleted, and a disk that does not give the space back is said to be one.
func TestTheSpaceOfTheLastRunCounts(t *testing.T) {
	dir := t.TempDir()
	runAndSave(t, []engine.Target{txtTarget("files", 4, 256<<10)}, numberingOptions(dir))
	before := contentsOf(t, dir)
	run := func(size int64, dry bool) (*engine.Result, error) {
		opt := replacingOptions(dir)
		opt.DryRun = dry
		opt.AvailableBytes = func(string) (int64, error) { return 16 << 10, nil }
		planned, err := engine.Plan([]engine.Target{txtTarget("files", 4, size)}, opt)
		if err != nil {
			t.Fatal(err)
		}
		return engine.Run(context.Background(), planned, opt)
	}
	if _, err := run(256<<10, true); err != nil {
		t.Errorf("a run as large as the one it replaces is refused: %v", err)
	}
	var space *engine.SpaceError
	if _, err := run(512<<10, false); !errors.As(err, &space) || !strings.Contains(err.Error(), "nothing was deleted") {
		t.Errorf("a run twice as large on a full disk ended with %v", err)
	}
	if changed := changedFrom(before, contentsOf(t, dir)); len(changed) > 0 {
		t.Fatalf("%v went, and there was no room for the new files", changed)
	}
	res, err := run(256<<10, false)
	if !errors.As(err, &space) || strings.Contains(err.Error(), "nothing was deleted") || !strings.Contains(saidBy(res), "4 files of the last run were deleted first") {
		t.Errorf("a disk that keeps what was deleted ended the run with %v, which said %q", err, saidBy(res))
	}
}
