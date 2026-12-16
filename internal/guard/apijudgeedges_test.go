package guard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/apitest"
)

// A line of results names a file by its id, so a manifest that lists two
// files under one id leaves an answer belonging to either. tfg gives each file
// an id of its own, and such a manifest is put together by hand.
func TestTheJudgeRefusesAManifestWithTwoFilesUnderOneID(t *testing.T) {
	dir := t.TempDir()
	manifestOf := func(ids ...string) string {
		m := manifest.New("tfg", "guard", "apitest", "", 1, runtime.GOOS, runtime.GOARCH)
		for i, outcome := range []string{manifest.OutcomeAccept, manifest.OutcomeReject} {
			name := fmt.Sprintf("%c.txt", 'a'+i)
			if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			m.Add(manifest.File{ID: ids[i], Path: name, Name: name, Materialized: true, Bytes: 1, Format: "txt",
				Expected: manifest.Expected{Outcome: outcome}})
		}
		path := filepath.Join(dir, strings.Join(ids, "-")+".json")
		if err := m.Save(path); err != nil {
			t.Fatal(err)
		}
		return path
	}
	results := resultsFile(t, []byte("tfg\tf_0001\t500\ntfg\tf_0002\t400\n"))

	// The canary: the same two files under ids of their own are judged, and
	// the 500 fails, so the refusal below is about the id alone.
	if code, j := judgedJSON(t, manifestOf("f_0001", "f_0002"), results); code != cli.ExitVerify || j.Passed != 1 {
		t.Fatalf("two files with ids of their own ended with %d and %d passed, want %d and 1", code, j.Passed, cli.ExitVerify)
	}
	code, out, errOut := runTool(t, apitest.JudgeID, manifestOf("f_0001", "f_0001"), results)
	if code != cli.ExitIO || !strings.Contains(errOut, "two files under the id f_0001: a.txt and b.txt") {
		t.Errorf("two files under one id ended with %d, want the refusal naming both (%d):\n%s%s", code, cli.ExitIO, out, errOut)
	}
}

// A file named more than once in the results is not judged on any of its
// lines: a later answer of the server may hold a line naming it, and a second
// run kept in the same file does the same.
func TestAFileNamedTwiceInTheResultsIsAFailureAndNotJudged(t *testing.T) {
	files := []apiFile{{disk: "a.txt", outcome: manifest.OutcomeAccept}, {disk: "b.txt", outcome: manifest.OutcomeAccept}}
	manifestPath := apiSet(t, files)
	// f_0001 got 500, and the body of the answer about f_0002 holds a line
	// that says it got 201.
	forged := "tfg\tf_0001\t500\n<p>\ntfg\tf_0001\t201\n</p>\ntfg\tf_0002\t201\n"

	// The canary: without the forged line f_0001 fails on its own 500, so
	// what the line changes below is the only difference.
	plain := strings.Replace(forged, "tfg\tf_0001\t201\n", "", 1)
	if code, j := judgedJSON(t, manifestPath, resultsFile(t, []byte(plain))); code != cli.ExitVerify || j.Passed != 1 || len(j.Twice) != 0 {
		t.Fatalf("without the forged line: exit %d, %d passed, twice %v - want %d, 1 and none", code, j.Passed, j.Twice, cli.ExitVerify)
	}
	code, j := judgedJSON(t, manifestPath, resultsFile(t, []byte(forged)))
	if code != cli.ExitVerify || j.Passed != 1 || !slices.Equal(j.Twice, []string{"f_0001"}) {
		t.Errorf("a line in an answer naming f_0001 again: exit %d, %d passed, twice %v - want %d, 1 and f_0001 alone", code, j.Passed, j.Twice, cli.ExitVerify)
	}
	for _, list := range [][]apitest.Answer{j.AcceptedWrongly, j.RefusedWrongly, j.NotJudged} {
		if slices.ContainsFunc(list, func(a apitest.Answer) bool { return a.ID == "f_0001" }) {
			t.Errorf("f_0001 is named twice and judged on one of its answers as well: %+v", j)
		}
	}
}

// Each line that starts like a result and is not an answer about a file of the
// manifest is kept to be named, and only the manifest bounds the others. A
// file of them is refused past a ceiling rather than held whole.
func TestTheJudgeRefusesResultsWithMoreStrayLinesThanItKeeps(t *testing.T) {
	manifestPath := apiSet(t, []apiFile{{disk: "a.txt", outcome: manifest.OutcomeAccept}})
	stray := func(n int) string {
		var b strings.Builder
		b.WriteString("tfg\tf_0001\t201\n")
		for i := range n {
			fmt.Fprintf(&b, "tfg\tnot_ours_%d\t200\n", i)
		}
		return resultsFile(t, []byte(b.String()))
	}
	err := judgeError(t, manifestPath, stray(100000))
	var tooMany *apitest.StrayLinesError
	if !errors.As(err, &tooMany) || tooMany.Most < 1 {
		t.Fatalf("a hundred thousand stray lines came back as %v, not the refusal of stray lines", err)
	}
	// The canary and the edge: as many as the ceiling are named, one more is
	// refused.
	if err := judgeError(t, manifestPath, stray(tooMany.Most)); err != nil {
		t.Errorf("%d stray lines, the ceiling, were refused: %v", tooMany.Most, err)
	}
	if err := judgeError(t, manifestPath, stray(tooMany.Most+1)); !errors.As(err, &tooMany) {
		t.Errorf("%d stray lines, one past the ceiling, came back as %v", tooMany.Most+1, err)
	}
}

// judgeError judges through the registry, where a refusal keeps its type.
func judgeError(t *testing.T, manifestPath, results string) error {
	t.Helper()
	d, err := tool.Get(apitest.JudgeID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.Start(t.Context(), tool.Request{Inputs: map[string]string{apitest.InputManifest: manifestPath, apitest.InputResults: results}}, nil)
	return err
}
