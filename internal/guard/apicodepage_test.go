package guard

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/cli"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool/apitest"
)

// The curl.exe Git Bash finds on Windows opens files through the code page of
// the system, and with code page 1252, as on a GitHub runner, it stops with
// error 26 at a path holding a character outside it. The curl.exe of Windows
// opens them all. Measured 2026-12-16 by giving each its own code page in its
// manifest (tools/probes/codepage.py).
//
// So on Windows a curl kit counts the paths it holds past ASCII, its own name
// among them, and says where to run it. Elsewhere curl takes a path as the
// bytes it is, and the note would only alarm.
func TestTheCurlKitSaysWhereToRunItWhenAPathIsPastASCII(t *testing.T) {
	says := codePageNote(t)
	if got := countAfter("x\n"+says+" 3\ny", says); got != "3" {
		t.Fatalf("the reading of the note finds %q in a line saying 3, so the counts below are not read", got)
	}
	if got := countAfter("x\n"+says+"\ny", says); got != "" {
		t.Fatalf("the reading of the note finds %q where it is absent, so the absence below would not show", got)
	}

	files := []apiFile{
		{disk: "plain.txt", outcome: manifest.OutcomeAccept, status: 201},
		{disk: "wiadomo\xc5\x9b\xc4\x87.txt", outcome: manifest.OutcomeAccept, status: 201},
		{disk: "\xe6\x97\xa5\xe6\x9c\xac.txt", outcome: manifest.OutcomeAccept, status: 201},
	}
	plain := apiSet(t, files[:1])
	named := filepath.Join(filepath.Dir(apiSet(t, files)), "zesp\xc3\xb3\xc5\x82.json")
	if err := os.Rename(filepath.Join(filepath.Dir(named), "manifest.json"), named); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		what, manifest, target string
		windows                string
	}{
		{"curl, every path in ASCII", plain, "curl", ""},
		{"curl, two files and its own name past ASCII", named, "curl", "3"},
		{"k6, which opens every path", named, "k6", ""},
	}
	for _, c := range cases {
		code, out, errOut := runTool(t, apitest.RequestsID, c.manifest,
			"--url", "http://127.0.0.1:8080/upload", "--target", c.target, "--output", t.TempDir())
		if code != cli.ExitOK {
			t.Fatalf("%s: api-requests ended with %d:\n%s%s", c.what, code, out, errOut)
		}
		want := ""
		if runtime.GOOS == "windows" {
			want = c.windows
		}
		if got := countAfter(out, says); got != want {
			t.Errorf("%s on %s: the note of the code page counts %q, want %q:\n%s", c.what, runtime.GOOS, got, want, out)
		}
	}
}

// codePageNote is what api-requests says before the count of paths past ASCII.
func codePageNote(t *testing.T) string {
	t.Helper()
	d, err := tool.Get(apitest.RequestsID)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range d.Notes {
		if n.ID == "code_page" {
			return n.Says
		}
	}
	t.Fatal("api-requests has no note code_page, so nothing below is about it")
	return ""
}

// countAfter is the count on the line of the output that starts with the
// note, or empty when no line does.
func countAfter(out, says string) string {
	for _, line := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimRight(line, "\r"), says); ok {
			return strings.TrimSpace(rest)
		}
	}
	return ""
}
