package guard

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/apitest"
)

// The judge of tfg tool api-judge, and the promise that a kit is written
// whole or not at all - docs/API-TESTING-2026-12-16.md section 10.

// resultsFile writes lines of results into a file of its own.
func resultsFile(t *testing.T, body []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "results.txt")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// unrelatedCodes is every status that says something other than whether the
// file was taken, with the cause the judge names for it.
var unrelatedCodes = []struct {
	code  int
	cause string
}{
	{0, "no_answer"}, {301, "redirect"}, {302, "redirect"}, {401, "who"}, {403, "who"}, {407, "who"},
	{404, "where"}, {405, "where"}, {429, "how_often"}, {500, "broke"}, {502, "broke"}, {503, "broke"},
	{100, "other"}, {418, "other"},
}

// TestTheJudgeNeverTakesAnAnswerAboutSomethingElseForOneAboutTheFile holds
// the strict map the owner chose: a status that is about the sender, the
// address, the rate or the server passes no file, whichever the manifest
// expects, and each is named by its cause.
func TestTheJudgeNeverTakesAnAnswerAboutSomethingElseForOneAboutTheFile(t *testing.T) {
	var files []apiFile
	var lines strings.Builder
	for i, u := range unrelatedCodes {
		for j, outcome := range []string{manifest.OutcomeAccept, manifest.OutcomeReject} {
			n := 2*i + j
			files = append(files, apiFile{disk: "f" + strconv.Itoa(n) + ".txt", outcome: outcome})
			status := strconv.Itoa(u.code)
			if u.code == 0 {
				status = "000"
			}
			lines.WriteString("tfg\t" + apiID(n) + "\t" + status + "\n")
		}
	}
	manifestPath := apiSet(t, files)
	results := resultsFile(t, []byte(lines.String()))

	code, j := judgedJSON(t, manifestPath, results)
	if code != cli.ExitVerify || j.Passed != 0 || len(j.AcceptedWrongly)+len(j.RefusedWrongly) != 0 {
		t.Errorf("exit %d, %d passed, %d accepted wrongly, %d refused wrongly - every one of these answers is about something else than the file",
			code, j.Passed, len(j.AcceptedWrongly), len(j.RefusedWrongly))
	}
	for i, u := range unrelatedCodes {
		for k := range 2 {
			id := apiID(2*i + k)
			if !slices.ContainsFunc(j.Unrelated[u.cause], func(a apitest.Answer) bool { return a.ID == id }) {
				t.Errorf("%s answered %d is not named under %s: %v", id, u.code, u.cause, j.Unrelated)
			}
		}
	}

	// The canary: the same answers with 401 taken as a refusal by the
	// person's own setting must pass the one expected refused, so the
	// count above is a count of what the settings say.
	_, canary := judgedJSON(t, manifestPath, results, "--reject", "400,401,413,415,422")
	if canary.Passed != 1 {
		t.Fatalf("with 401 among the refusals %d files passed, want 1 - the judge does not read its settings, so nothing above was measured", canary.Passed)
	}
	if code, _, _ := runTool(t, apitest.JudgeID, manifestPath, results, "--accept", "2xx,401", "--reject", "401"); code != cli.ExitUsage {
		t.Errorf("a status in both settings ended with %d, where it is refused as asked wrongly (%d)", code, cli.ExitUsage)
	}
}

// TestTheJudgeReadsResultsAsWindowsPowerShellWritesThem holds a file of
// results as the shells write it: UTF-16 with a mark from > in Windows
// PowerShell 5.1, a mark before UTF-8, a carriage return before each line
// feed - among what else curl printed, a line too long to be one, and a
// line naming a file twice.
func TestTheJudgeReadsResultsAsWindowsPowerShellWritesThem(t *testing.T) {
	files := []apiFile{
		{disk: "a.txt", outcome: manifest.OutcomeAccept}, {disk: "b.txt", outcome: manifest.OutcomeReject},
		{disk: "c.txt", outcome: manifest.OutcomeAccept},
	}
	manifestPath := apiSet(t, files)
	text := "<html>413</html>\r\ntfg\tf_0001\t201\r\nbody\r\ntfg\tf_0002\t413\r\n" +
		"tfg\tf_0003\t500\r\ntfg\tf_0003\t200\r\ntfg\tf_0003\t2000\r\ntfg\tnot_ours\t200\r\n" +
		"tfg\tf_0001\t" + strings.Repeat("9", 5000) + "\r\n"
	little := utf16Bytes(text, binary.LittleEndian)
	cases := map[string][]byte{
		"UTF-8":           []byte(text),
		"UTF-8 with mark": append([]byte{0xEF, 0xBB, 0xBF}, text...),
		"UTF-16 LE":       append([]byte{0xFF, 0xFE}, little...),
		"UTF-16 BE":       append([]byte{0xFE, 0xFF}, utf16Bytes(text, binary.BigEndian)...),
	}
	for name, body := range cases {
		code, j := judgedJSON(t, manifestPath, resultsFile(t, body))
		if code != cli.ExitVerify || j.Passed != 2 {
			t.Errorf("%s: exit %d, %d passed, want 2 and a failure - f_0003, named twice, is not judged", name, code, j.Passed)
		}
		if !slices.Equal(j.Twice, []string{"f_0003"}) || !slices.Equal(j.Unknown, []string{"not_ours"}) || !slices.Equal(j.Unreadable, []int{7, 9}) {
			t.Errorf("%s: twice %v, unknown %v, unreadable lines %v", name, j.Twice, j.Unknown, j.Unreadable)
		}
	}

	// The canary: the same UTF-16 without its mark holds no line the judge
	// can read, so the mark is what made it readable above.
	code, _, errOut := runTool(t, apitest.JudgeID, manifestPath, resultsFile(t, little))
	if code != cli.ExitIO || !strings.Contains(errOut, "holds no line of results") {
		t.Fatalf("UTF-16 without its mark ended with %d: %s", code, errOut)
	}
}

// utf16Bytes is text in UTF-16 of the given order, with no mark.
func utf16Bytes(text string, order binary.ByteOrder) []byte {
	var b bytes.Buffer
	for _, u := range utf16.Encode([]rune(text)) {
		_ = binary.Write(&b, order, u)
	}
	return b.Bytes()
}

// newIn is every name in a folder now that was not there before.
func newIn(t *testing.T, dir string, before []string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var added []string
	for _, e := range entries {
		if !slices.Contains(before, e.Name()) {
			added = append(added, e.Name())
		}
	}
	return added
}

// TestAKitIsWrittenWholeOrNotAtAll holds the three ways a kit can stop
// part of the way: a manifest found broken after its first files were
// written into the kit, a kit already there, and the second file of
// JMeter's kit already there. Each leaves the folder as it was.
func TestAKitIsWrittenWholeOrNotAtAll(t *testing.T) {
	// The canary: a file left behind must be seen.
	planted := t.TempDir()
	if err := os.WriteFile(filepath.Join(planted, "left.tfg-writing"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := newIn(t, planted, nil); len(got) != 1 {
		t.Fatalf("a file left behind is seen as %v", got)
	}

	files := []apiFile{{disk: "a.txt", outcome: manifest.OutcomeAccept}, {disk: "b.txt", outcome: manifest.OutcomeReject}}
	manifestPath := apiSet(t, files)
	whole, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(filepath.Dir(manifestPath), "broken.json")
	if err := os.WriteFile(broken, whole[:len(whole)-len(whole)/4], 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if code, _, errOut := runTool(t, apitest.RequestsID, broken, "--url", "http://127.0.0.1:9/u", "--output", out); code == cli.ExitOK {
		t.Errorf("a manifest cut short was written into a kit: %s", errOut)
	}
	if left := newIn(t, out, nil); len(left) > 0 {
		t.Errorf("a manifest cut short left %v behind", left)
	}
	// Bruno's kit is a folder, filled request by request before the
	// manifest is known to be sound: neither it nor the folder it was
	// filled under may stay.
	if code, _, errOut := runTool(t, apitest.RequestsID, broken, "--url", "http://127.0.0.1:9/u", "--target", "bruno", "--output", out); code == cli.ExitOK {
		t.Errorf("a manifest cut short was written into a Bruno kit: %s", errOut)
	}
	if left := newIn(t, out, nil); len(left) > 0 {
		t.Errorf("a manifest cut short left %v of a Bruno kit behind", left)
	}
	folder := filepath.Join(out, "manifest-api-bruno")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	beside := newIn(t, out, nil)
	if code, _, _ := runTool(t, apitest.RequestsID, manifestPath, "--url", "http://127.0.0.1:9/u", "--target", "bruno", "--output", out); code != cli.ExitIO {
		t.Errorf("a Bruno kit over an empty folder of its name ended with %d", code)
	}
	if inside, added := newIn(t, folder, nil), newIn(t, out, beside); len(inside) > 0 || len(added) > 0 {
		t.Errorf("a Bruno kit over a folder of its name wrote %v into it and %v beside it", inside, added)
	}
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}

	kit := kitJSON(t, manifestPath, "--url", "http://127.0.0.1:9/u", "--output", out).Files[0]
	first, _ := os.ReadFile(kit)
	before := newIn(t, out, nil)
	code, _, errOut := runTool(t, apitest.RequestsID, manifestPath, "--url", "http://127.0.0.1:9/other", "--output", out)
	if again, _ := os.ReadFile(kit); code != cli.ExitIO || !bytes.Equal(again, first) || len(newIn(t, out, before)) > 0 {
		t.Errorf("a second kit over the first ended with %d and changed it: %v\n%s", code, !bytes.Equal(again, first), errOut)
	}

	plan := filepath.Join(out, "manifest-api.jmx")
	if err := os.WriteFile(plan, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	before = newIn(t, out, nil)
	if code, _, _ := runTool(t, apitest.RequestsID, manifestPath, "--url", "http://127.0.0.1:9/u", "--target", "jmeter", "--output", out); code != cli.ExitIO {
		t.Errorf("a JMeter kit beside a plan already there ended with %d", code)
	}
	if added, mine := newIn(t, out, before), mustRead(t, plan); len(added) > 0 || string(mine) != "mine" {
		t.Errorf("a JMeter kit beside a plan already there left %v, and the plan reads %q", added, mine)
	}
}
