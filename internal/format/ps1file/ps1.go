// Package ps1file generates PowerShell scripts.
//
// Such a script is safe to run: it reads the text it carries itself, counts it
// and prints the result. It never names a file, the network, another program or
// a type of .NET, and the structural check holds every line of it to a list, so
// a command that does any of those cannot arrive unnoticed.
//
// What Windows PowerShell 5.1 and PowerShell 7 do with each setting was
// measured on 2026-12-23 with tools/probes/powershell-scripts.py.
package ps1file

import (
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

const id = "ps1"

// Setting names. Public names, so each is spelled once.
const (
	Interaction = "interaction"
	ExitCode    = "exit_code"
	RunSeconds  = "run_seconds"
	Streams     = "streams"
	Requires    = "requires"
)

// none is the value of interaction and of requires that asks for nothing.
const none = "none"

// The values of streams.
const (
	onlyOutput = "output"
	allStreams = "all"
)

// The most a script waits, and the highest code Linux keeps of one it ends
// with.
const (
	longestRun  = 3600
	highestExit = 255
)

func init() {
	entryfile.Register(format.Descriptor{
		ID:         id,
		Name:       "PowerShell script",
		Extension:  ".ps1",
		MediaType:  "text/plain", // nothing is registered for it, and it is plain text
		Padding:    format.PaddingChannel{Name: "the note of the last order"},
		Label:      format.LabelInternal,
		Oracle:     "powershell",
		Properties: properties(),
	}, layout)
}

func properties() []format.Property {
	return append([]format.Property{
		{
			Name: Interaction, Kind: format.PropertyChoice,
			Choices: []string{none, "enter", "text", "choice", "parameter"}, Default: none,
			Detail: "What the script waits for before it goes on: the Enter key, a name to be typed, or an answer, yes or no. " +
				"A parameter has to be given when the script is started. With nobody to answer, as in CI with -NonInteractive, all of these end with an error and exit code 1.",
		},
		{
			Name: ExitCode, Kind: format.PropertyInt, Min: 0, Max: highestExit, Default: "0",
			Detail: "The exit code the script ends with when it gets to its end. Most tools that run scripts take anything but 0 for a failure.",
		},
		{
			Name: RunSeconds, Kind: format.PropertyInt, Min: 0, Max: longestRun, Default: "0", Unit: "seconds",
			Detail: "How long the script waits before it prints its report. Use it to see what your tool does with a script that takes too long.",
		},
		{
			Name: Streams, Kind: format.PropertyChoice,
			Choices: []string{onlyOutput, allStreams}, Default: onlyOutput,
			Detail: "Where the script writes. With output only it prints ordinary lines. Every stream adds an error, a warning, a verbose line, an information line and a line for the screen, " +
				"so you can see which of them your tool keeps. The error does not stop the script.",
		},
		{
			Name: Requires, Kind: format.PropertyChoice,
			Choices: []string{none, "powershell-7", "administrator", "newer-version"}, Default: none,
			Detail: "What the script asks for in its #Requires line. PowerShell does not start a script that asks for something this computer does not have. PowerShell 7 keeps Windows PowerShell 5.1 out, " +
				"administrator rights are checked on Windows only, and nothing starts a script that asks for PowerShell 99, which does not exist.",
		},
		entryfile.LettersSetting("the customers and cities"),
		entryfile.LineEndingSetting(entryfile.CRLF, "PowerShell reads both on every system. Choose lf for a script saved on Linux or macOS."),
	}, append(textenc.Axes(textenc.Setting, textenc.SettingBOM), entryfile.PitfallSetting(
		"One thing that makes a script fail or that a scanner may miss. The script stays harmless. An unclosed brace stops PowerShell before the first line. "+
			"An unknown command and an error that is thrown stop it halfway with exit code 1. "+
			"A long dash in UTF-8 without a byte order mark breaks the script in Windows PowerShell 5.1 and not in PowerShell 7. "+
			"A broken signature matters where only signed scripts may run.",
		pitfalls))...)
}

// pitfall is what one of them adds: a few lines in front of the report, or
// after everything else.
type pitfall struct{ before, after string }

var pitfalls = map[string]pitfall{
	// The marks turn the direction the comment is shown in, so it reads
	// otherwise than it is written. This one says only what it is.
	"bidi-comment": {before: "# \u202eThis comment is shown from right to left\u202c\n"},
	"broken-signature": {after: "# SIG # Begin signature block\n" +
		"# MIIFnwYJKoZIhvcNAQcCoIIFkDCCBYwCAQExDzANBglghkgBZQMEAgEFADB5Bgor\n" +
		"# SIG # End signature block\n"},
	"long-dash":       {before: "Write-Output \"Orders of 2025 \u2013 2026\"\n"},
	"nul-byte":        {before: "# A zero byte stands between these brackets: [\x00]\n"},
	"throws":          {before: "throw 'The report stopped here.'\n"},
	"unclosed-brace":  {before: "if ($true) {\n"},
	"unknown-command": {before: "Get-OrderReportThatDoesNotExist\n"},
}

// required is the #Requires line, by the value of requires.
var required = map[string]string{
	"powershell-7":  "#Requires -Version 7.0\n",
	"administrator": "#Requires -RunAsAdministrator\n",
	"newer-version": "#Requires -Version 99.0\n",
}

// question is how a script waits for a person: the parameter in front of
// everything, and the lines that ask.
type question struct{ parameter, asks string }

func questionOf(interaction, exit string) question {
	const forWhom = "Write-Output \"Report for $Name\"\n"
	return map[string]question{
		"enter": {asks: "$null = Read-Host -Prompt 'Press Enter to make the report'\n"},
		"text":  {asks: "$Name = Read-Host -Prompt 'Your name'\n" + forWhom},
		"choice": {asks: "$answer = $Host.UI.PromptForChoice('Order report', 'Make the report now?', @('&Yes', '&No'), 0)\n" +
			"if ($answer -ne 0) {\n    Write-Output 'No report was made.'\n    exit " + exit + "\n}\n"},
		"parameter": {parameter: "param(\n    [Parameter(Mandatory = $true)]\n    [string] $Name\n)\n", asks: forWhom},
	}[interaction]
}

// spoken is a line in every stream but the output and the debug one, which stops
// Windows PowerShell 5.1 to ask whether to go on.
const spoken = "Write-Error 'One order has no date.' -ErrorAction Continue\n" +
	"Write-Warning 'Two orders have the same city.'\n" +
	"Write-Verbose 'The orders came from the text of this script.' -Verbose\n" +
	"Write-Information 'The report is ready.' -InformationAction Continue\n" +
	"Write-Host 'Done.'\n"

// opening is everything in front of the orders. An error ends the script,
// because without that line a question nobody answers is passed over and the
// script ends with code 0.
func opening(v entryfile.Values, label string) string {
	ask := questionOf(v.Of(Interaction), v.Of(ExitCode))
	var b strings.Builder
	if label != "" {
		b.WriteString("# " + label + "\n")
	}
	b.WriteString("# A report of orders. It reads the text below, counts it and prints the result.\n")
	b.WriteString(required[v.Of(Requires)])
	b.WriteString(ask.parameter)
	b.WriteString("\n$ErrorActionPreference = 'Stop'\n\n")
	b.WriteString("function Get-Total {\n    param($Rows)\n    ($Rows | Measure-Object -Property Amount -Sum).Sum\n}\n\n")
	b.WriteString(pitfalls[v.Of(entryfile.Pitfall)].before)
	b.WriteString(ask.asks)
	if n := v.Number(RunSeconds); n > 0 {
		b.WriteString("Start-Sleep -Seconds " + strconv.Itoa(n) + "\n")
	}
	// The orders are one piece of text and not an array: ten thousand objects
	// take five seconds to start and the same text less than one, and Windows
	// PowerShell 5.1 holds no more than 4096 functions.
	b.WriteString("$orders = @'\nId,Customer,City,Amount,Note\n")
	return b.String()
}

// closing is everything after them.
func closing(v entryfile.Values) string {
	text := "'@ | ConvertFrom-Csv\n\n" +
		"Write-Output \"Orders: $(@($orders).Count)\"\n" +
		"Write-Output \"Total: $(Get-Total -Rows $orders)\"\n"
	if v.Of(Streams) == allStreams {
		text += spoken
	}
	return text + "exit " + v.Of(ExitCode) + "\n" + pitfalls[v.Of(entryfile.Pitfall)].after
}

func layout(v entryfile.Values, r format.Request) (entryfile.Layout, error) {
	codec, err := textenc.Parse(id, r.Properties)
	if err != nil {
		return entryfile.Layout{}, err
	}
	written := func(text string) string { return strings.ReplaceAll(text, "\n", v.EOL()) }
	return entryfile.Layout{
		ID: id, Name: "PowerShell", Codec: codec,
		Head:       func(label string) string { return written(opening(v, label)) },
		Tail:       written(closing(v)),
		Entry:      func(string) entryfile.Entry { return order(v) },
		Why:        core.Says("ps1file.HoldsAWholeScript", "a script holds all its lines and at least one order, and they need that much"),
		Properties: v.Facts(),
		Notes:      unread(codec),
	}, nil
}

// unread is the note of a script in UTF-16 without a mark. Both PowerShells
// take every line of one for a command they do not know, so whoever ordered it
// has to hear that before they look for the fault in their own program.
func unread(codec textenc.Codec) []format.Note {
	if codec.Name() == textenc.UTF8 || codec.HasBOM() {
		return nil
	}
	return []format.Note{{
		Code: "script_not_readable",
		Detail: core.Says("ps1file.NoPowerShellReadsIt",
			"PowerShell cannot read a script in UTF-16 without a byte order mark, so this one does not run. Turn the %s setting on for one that does.",
			core.A("SettingBOM", textenc.SettingBOM)),
	}}
}

// order is one line of the text the script reads.
func order(v entryfile.Values) entryfile.Entry {
	letters, comma := v.Of(entryfile.Letters), entryfile.Text(",")
	return entryfile.Entry{
		Before: []entryfile.Piece{
			entryfile.Number(), comma, entryfile.OneOf(entryfile.People(letters)...), comma,
			entryfile.OneOf(entryfile.Towns(letters)...), comma, entryfile.Between(10, 9999), comma,
		},
		After: []entryfile.Piece{entryfile.Text(v.EOL())},
	}
}
