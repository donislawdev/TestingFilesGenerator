package guard

import (
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// commandsOfAScript is every command a PowerShell script made here may hold.
// None of them opens a file, reaches the network or starts a program, and a
// command added to this list has to be one a person can run without a thought.
var commandsOfAScript = []string{"ConvertFrom-Csv", "Get-Total", "Measure-Object", "Read-Host", "Start-Sleep",
	"Write-Error", "Write-Host", "Write-Information", "Write-Output", "Write-Verbose", "Write-Warning"}

var (
	// The orders are text between two marks, and a comment and a text in single
	// quotes run nothing either. A text in double quotes can, so it stays.
	scriptText = regexp.MustCompile(`(?s)@'\n.*\n'@|'[^'\n]*'`)
	scriptNote = regexp.MustCompile(`(?m)^#.*$`)
	// A name with a dash in the middle is a command wherever it stands, and a
	// name without one is a command at the start of a line, after a pipe or after
	// an opening bracket.
	scriptDashed = regexp.MustCompile(`(^|[^\w$-])([A-Za-z]+-[A-Za-z]\w*)`)
	scriptBare   = regexp.MustCompile(`(?m)(?:^|[|;{(&]) *([A-Za-z][\w.:/\\]*)`)
	// The parts of the language that reach further than a command: a type, a
	// static member, a call of a text, a file written with an arrow.
	scriptReach = regexp.MustCompile("::|\\[(?:string\\]|Parameter\\()?|&|`|>|https?:|\\\\")
)

// languageOfAScript is the words of PowerShell itself a script here uses.
var languageOfAScript = []string{"exit", "function", "if", "param", "throw", "Mandatory", "Get", "ConvertFrom", "Measure"}

// unexpectedIn is what a script holds beyond the commands on the list.
func unexpectedIn(script string) []string {
	script = scriptNote.ReplaceAllString(scriptText.ReplaceAllString(strings.ReplaceAll(script, "\r\n", "\n"), ""), "")
	var found []string
	for _, m := range scriptDashed.FindAllStringSubmatch(script, -1) {
		if !slices.Contains(commandsOfAScript, m[2]) {
			found = append(found, m[2])
		}
	}
	for _, m := range scriptBare.FindAllStringSubmatch(script, -1) {
		if !slices.Contains(languageOfAScript, m[1]) && !slices.ContainsFunc(commandsOfAScript, func(c string) bool { return strings.HasPrefix(c, m[1]+"-") }) {
			found = append(found, m[1])
		}
	}
	for _, m := range scriptReach.FindAllString(script, -1) {
		if m != "[string]" && m != "[Parameter(" {
			found = append(found, m)
		}
	}
	return found
}

// A script this program makes is one a person may run, so it holds nothing but
// commands that read its own text and print. It is asked of every setting on its
// own and of many together.
func TestAScriptHoldsNoCommandThatIsNotOnTheList(t *testing.T) {
	d, err := format.Get("ps1")
	if err != nil {
		t.Fatal(err)
	}
	plain := string(entryFile(t, d, smallestEntry(t, d, nil)+500, 1, nil, true))
	for _, planted := range []string{
		"Remove-Item C:/Data", "rm C:/Data", "del x", "Invoke-WebRequest example.com", "curl example.com", "iwr example.com",
		"Write-Output 'x' | Out-File y", "Write-Output 'x' > y", "[System.IO.File]::Delete('x')", "[IO.File]", "& 'x'", "iex 'x'",
		"Start-Process notepad", "cmd.exe /c x", "$x = New-Object Net.WebClient", "Write-Output \"$(Remove-Item x)\"", "if ($x) { rm y }",
	} {
		spoiled := strings.Replace(plain, "function Get-Total", planted+"\r\nfunction Get-Total", 1)
		if spoiled == plain || len(unexpectedIn(spoiled)) == 0 {
			t.Errorf("a script with %q in it passed for a harmless one", planted)
		}
	}
	rng := rand.New(rand.NewPCG(23, 12))
	cases := everyValue(d)
	for range 300 {
		cases = append(cases, drawnTogether(d, rng))
	}
	for i, props := range cases {
		props["encoding"], props["bom"] = "utf-8", "false"
		script := string(entryFile(t, d, smallestEntry(t, d, props)+300, uint64(i), props, i%2 == 0))
		found := unexpectedIn(script)
		if props["pitfall"] == "unknown-command" {
			// The one name that is no command at all, which is what it is for.
			found = slices.DeleteFunc(found, func(s string) bool { return s == "Get-OrderReportThatDoesNotExist" })
		}
		if len(found) > 0 {
			t.Errorf("a script with %v holds %q, which no script here may hold", props, found)
		}
	}
	t.Logf("%d scripts read", len(cases))
}
