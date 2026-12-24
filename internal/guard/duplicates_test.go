package guard

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/duplicates"
)

// The tool that finds files somebody has more than once. What it says is what
// somebody deletes files by, so a pair that is not one is the worst it can do.

// duplicatesIn runs the tool the way a script does and reads its JSON.
func duplicatesIn(t *testing.T, args ...string) duplicates.Found {
	t.Helper()
	code, out, errOut := runTool(t, append(append([]string{duplicates.ID}, args...), "--json")...)
	if code != cli.ExitOK {
		t.Fatalf("duplicates %q ended with %d: %s", args, code, errOut)
	}
	var got duplicates.Found
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("duplicates did not print JSON: %v\n%s", err, out)
	}
	return got
}

// sameInside is every set of files with one content under a folder, found by
// reading all of them whole: slow, and too simple to be wrong.
func sameInside(t *testing.T, dir string) (sets []string, free int64) {
	t.Helper()
	by := map[string][]string{}
	for _, path := range filesUnder(t, dir) {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		by[string(body)] = append(by[string(body)], path)
	}
	for body, paths := range by {
		if len(paths) > 1 {
			sets = append(sets, setOf(paths))
			free += int64(len(body)) * int64(len(paths)-1)
		}
	}
	slices.Sort(sets)
	return sets, free
}

// filesUnder is every file under a folder that has something in it. An empty
// one takes no space and is no copy, also in a folder there twice.
func filesUnder(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err == nil && info.Size() > 0 {
			out = append(out, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func setOf(paths []string) string {
	slices.Sort(paths)
	return strings.Join(slices.Compact(paths), "\n")
}

// setsOf is what the tool said, as sets of files: a folder there more than once
// says that every file in it is, and a file can be in a group of its own and
// inside a folder that is one.
func setsOf(t *testing.T, found duplicates.Found) []string {
	t.Helper()
	with := map[string]string{}
	var root func(string) string
	root = func(p string) string {
		if up, ok := with[p]; ok && up != p {
			return root(up)
		}
		return p
	}
	join := func(paths []string) {
		for _, p := range paths {
			if _, ok := with[p]; !ok {
				with[p] = p
			}
			with[root(p)] = root(paths[0])
		}
	}
	for _, g := range found.Groups {
		if g.Kind == "file" {
			var paths []string
			for _, c := range g.Copies {
				paths = append(paths, filepath.Clean(c.Path))
			}
			join(paths)
			continue
		}
		first := filesUnder(t, g.Copies[0].Path)
		for _, path := range first {
			rel, err := filepath.Rel(g.Copies[0].Path, path)
			if err != nil {
				t.Fatal(err)
			}
			var paths []string
			for _, c := range g.Copies {
				paths = append(paths, filepath.Join(c.Path, rel))
			}
			join(paths)
		}
	}
	by := map[string][]string{}
	for p := range with {
		by[root(p)] = append(by[root(p)], p)
	}
	var out []string
	for _, paths := range by {
		out = append(out, setOf(paths))
	}
	slices.Sort(out)
	return out
}

// randomTree is files in folders in folders, with contents that repeat, contents
// of one length that differ only in the middle, and folders copied whole.
func randomTree(t *testing.T, r *rand.Rand) string {
	t.Helper()
	long := strings.Repeat("the same beginning and the same end ", 9000)
	middle := len(long) / 2
	contents := []string{"", "a", "b", "one text", "two text", long, long[:middle] + "X" + long[middle+1:], long[:middle] + "Y" + long[middle+1:]}
	files := map[string]string{}
	folders := []string{"", "one/", "one/deep/", "two/", "two/deep/", "three/"}
	for i := range 24 {
		files[fmt.Sprintf("%sf%02d", folders[r.IntN(len(folders))], i)] = contents[r.IntN(len(contents))]
	}
	for range 2 {
		from, to := folders[1+r.IntN(len(folders)-1)], fmt.Sprintf("%scopy%d/", folders[r.IntN(len(folders))], r.IntN(9))
		for name, body := range files {
			if strings.HasPrefix(name, from) && !strings.HasPrefix(to, from) {
				files[to+strings.TrimPrefix(name, from)] = body
			}
		}
	}
	return folderOf(t, files)
}

// TestDuplicatesFindsWhatReadingEveryFileFinds holds the tool to a search too
// simple to be wrong, over folders made at random: the same sets of files, and
// the same bytes to free. The canary is that answer with a group taken out, and
// with a file in it that has no copy.
func TestDuplicatesFindsWhatReadingEveryFileFinds(t *testing.T) {
	folders := 0
	for seed := range uint64(12) {
		dir := randomTree(t, rand.New(rand.NewPCG(seed, 7)))
		found := duplicatesIn(t, dir)
		want, free := sameInside(t, dir)
		if got := setsOf(t, found); !slices.Equal(got, want) {
			t.Errorf("folder %d: the tool found\n%s\nand reading every file finds\n%s", seed, strings.Join(got, "\n--\n"), strings.Join(want, "\n--\n"))
		}
		if found.ToFreeBytes != free {
			t.Errorf("folder %d: the tool says %d bytes can be freed, and the copies take %d", seed, found.ToFreeBytes, free)
		}
		for _, g := range found.Groups {
			if g.Kind == "folder" {
				folders++
			}
		}
		if seed > 0 {
			continue
		}
		short, wrong := found, found
		short.Groups = found.Groups[1:]
		wrong.Groups = append(slices.Clone(found.Groups), duplicates.Group{Kind: "file", Copies: []duplicates.Copy{{Path: "x"}, {Path: "y"}}})
		if slices.Equal(setsOf(t, short), want) || slices.Equal(setsOf(t, wrong), want) {
			t.Fatal("an answer with a group too few or too many passes for the right one, so this comparison sees nothing")
		}
	}
	if folders == 0 {
		t.Error("no folder came out as a copy of another, so whole folders were never asked about")
	}
}

// TestDuplicatesSaysWhatItLeftOut gives the tool one of each thing it does not
// count as a copy, and holds it to a number for every one: a file left out in
// silence is a copy somebody goes on believing is not there.
func TestDuplicatesSaysWhatItLeftOut(t *testing.T) {
	dir := folderOf(t, map[string]string{
		"a.txt": "twice", "b.txt": "twice", "empty 1": "", "empty 2": "", ".hidden": "twice", ".git/x": "twice", "sub/c.jpg": "twice", "alone": "once",
		"desktop.ini": "twice",
	})
	if err := os.Link(filepath.Join(dir, "a.txt"), filepath.Join(dir, "sub", "another name")); err != nil {
		t.Skipf("NOT DONE: this disk makes no hard links: %v", err)
	}
	before := treeOf(t, dir)
	left := duplicatesIn(t, dir, filepath.Join(dir, "sub"), dir).LeftOut
	if left.Empty != 2 || left.Hidden != 2 || left.OtherNames != 1 || left.SystemFiles != 1 || len(left.GivenTwice) != 2 {
		t.Errorf("left out: %+v, and there are 2 empty, 2 hidden, 1 other name, 1 file of the system, and 2 folders given twice", left)
	}
	if got := duplicatesIn(t, dir, "--hidden", "include"); got.LeftOut.Hidden != 0 || got.Groups[0].Files != 1 || len(got.Groups[0].Copies) != 5 {
		t.Errorf("with hidden files there are five copies of one text, and the tool says %+v", got.Groups)
	}
	if got := duplicatesIn(t, dir, "--kind", "pictures"); got.LookedAt != 1 || len(got.Groups) != 0 {
		t.Errorf("one file here is a picture by its name, and the tool looked at %d", got.LookedAt)
	}
	if got := duplicatesIn(t, dir, "--at_least", "6b"); got.LeftOut.Small != 3 || len(got.Groups) != 0 || got.ToFreeBytes != 0 {
		t.Errorf("three copies of five bytes are under six, and the tool says %+v", got)
	}
	if treeOf(t, dir) != before {
		t.Error("something changed in the folder of a tool that only reads")
	}
}

// TestACopyWithAnotherNameElsewhereFreesNothing gives one of two copies a second
// name outside the folder looked through. Removing that copy leaves the file on
// the disk under the other name, so no room is promised for it, and the answer
// says why. The canary is the same two files before the second name.
func TestACopyWithAnotherNameElsewhereFreesNothing(t *testing.T) {
	const text = "twice"
	dir := folderOf(t, map[string]string{"in/a": text, "in/b": text, "out/x": ""})
	in, second := filepath.Join(dir, "in"), filepath.Join(dir, "in", "b")
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(in, "a"), old, old); err != nil {
		t.Fatal(err)
	}
	if got := duplicatesIn(t, in); got.ToFreeBytes != int64(len(text)) {
		t.Fatalf("two files of %d bytes free %d", len(text), got.ToFreeBytes)
	}
	if err := os.Link(second, filepath.Join(dir, "out", "another name")); err != nil {
		t.Skipf("NOT DONE: this disk makes no hard links: %v", err)
	}
	got := duplicatesIn(t, in)
	if len(got.Groups) != 1 || got.ToFreeBytes != 0 || got.Groups[0].ToFreeBytes != 0 {
		t.Errorf("removing a copy that has another name frees nothing, and the tool says %+v", got)
	}
	if _, out, _ := runTool(t, duplicates.ID, in); !strings.Contains(out, "have another name on the disk") {
		t.Errorf("nothing is said of why no room is counted:\n%s", out)
	}
}

// TestAFileNobodyCouldReadIsNotCalledDifferent takes the right to read one of
// two files away. A copy may be hiding behind it, so the answer says which file
// it was and why, is not the one for a folder that was read whole, and ends with
// the code of a run that did some of the work.
func TestAFileNobodyCouldReadIsNotCalledDifferent(t *testing.T) {
	refused := tool.ProblemOf("b", &os.PathError{Op: "open", Path: "b", Err: syscall.EACCES})
	if refused.Error != fmt.Sprintf("the system refused permission (system error %d)", uintptr(syscall.EACCES)) {
		t.Errorf("a refusal of the system is told as %q", refused.Error)
	}
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("NOT DONE: here a file cannot be closed to its owner by its mode, so CI asks this on Linux and macOS")
	}
	dir := folderOf(t, map[string]string{"a": "one", "b": "two"})
	if err := os.Chmod(filepath.Join(dir, "b"), 0); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runTool(t, duplicates.ID, dir)
	if code != cli.ExitPartial || !strings.Contains(out, "b - "+refused.Error) || !strings.Contains(out, "that could be read are the same") {
		t.Errorf("one of two files was not read, and the run ended with %d and said %q%q", code, out, errOut)
	}
}

// TestDuplicatesConcludesOnlyWhatItLookedAt asks three folders whose answer is no
// copy, each for another reason, for the sentence that is true of it. Saying that
// no two files are the same over copies that were left out would be a lie
// somebody acts on.
func TestDuplicatesConcludesOnlyWhatItLookedAt(t *testing.T) {
	d, err := tool.Get(duplicates.ID)
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]bool{}
	for _, c := range []struct {
		files map[string]string
		args  []string
		is    string
	}{
		{map[string]string{"a": "one", "b": "two"}, nil, "none"},
		{map[string]string{"a": "one", "b": "one"}, []string{"--at_least", "1kb"}, "only_small"},
		{map[string]string{"a": ""}, nil, "nothing"},
	} {
		code, out, errOut := runTool(t, append([]string{duplicates.ID, folderOf(t, c.files)}, c.args...)...)
		want, known := d.Conclusion(c.is)
		if code != cli.ExitOK || !strings.Contains(out, want.Says) || !known {
			t.Errorf("%v %v ended with %d and said %q%q, which is not %q", c.files, c.args, code, out, errOut, want.Says)
		}
		said[want.Says] = true
	}
	if len(said) != 3 {
		t.Errorf("three reasons for an empty answer are told apart by %d sentences", len(said))
	}
	if code, _, errOut := runTool(t, duplicates.ID, filepath.Join(t.TempDir(), "gone")); code == cli.ExitOK || !strings.Contains(errOut, "gone") {
		t.Errorf("a folder that is not there ended with %d and %q", code, errOut)
	}
}
