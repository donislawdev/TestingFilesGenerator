// Part of package cli. See cli.go.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/donislawdev/TestingFilesGenerator/internal/audit"
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/damage"
	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// describeError renders an error for a person, in English, whatever language
// the operating system speaks.
//
// Every message this tool prints is English. A wrapped operating system error
// breaks that with nothing noticing, because the system formats its messages in
// the language of the machine - "Incorrect function." reaches somebody on a
// Polish install as a Polish sentence. The guard that scans this binary for non
// English text cannot see it, since that text is not in the binary at all. It
// arrives at run time.
//
// So the system's sentence is swapped for ours and every layer of our own
// context above it is kept. The number it carried stays, because a number means
// the same thing in every language and it is what somebody puts into a search.
//
// And a character nobody can see is shown rather than left to act, in every
// message at once (O241). A system error wrapped under our own sentence
// repeats the path it failed on in its own words, raw, after our sentence had
// shown it escaped - found in a review on 2026-09-25. One funnel covers every
// command, including the ones that print a message nobody wrote with a name
// in mind.
func describeError(err error) string {
	return core.ShownText(inOurWords(err))
}

// inOurWords is describeError before anything is escaped.
func inOurWords(err error) string {
	if err == nil {
		return ""
	}

	// The two ways a run is stopped from outside get our own sentence, because
	// theirs is "context canceled" - six characters of Go runtime vocabulary
	// printed to somebody who asked the tool to stop and now wants to know what
	// is on their disk. Written up as O175 on 2026-09-02 and left open, with
	// the note that the four part shape of a refusal (D6) does not apply here:
	// a stop is not a fault to correct, it is the answer to what was asked for.
	//
	// ONE SENTENCE FOR CANCELLATION RATHER THAN TWO, and that is a decision
	// rather than an omission. Ctrl+C and SIGTERM both arrive here as
	// context.Canceled - the signal itself is known only in cmd/tfg/main.go,
	// deliberately, because signal.NotifyContext does not say which signal
	// arrived and the exit code table tells them apart. Telling them apart in
	// the WORDS as well would mean plumbing the signal into cli.Run, whose
	// signature the whole guard suite is written against. The exit code already
	// carries the distinction - 130 against 143 - and that is the channel a
	// script reads. A person who pressed Ctrl+C does not need to be told so.
	//
	// A deadline is different and costs nothing, because the error itself says
	// so. Nothing on the command line sets one today, so this is reachable only
	// through a caller that does.
	if errors.Is(err, context.Canceled) {
		return "stopped before it finished."
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "stopped before it finished, because the time allowed for it ran out."
	}

	// A recipe Windows PowerShell 5.1 saved with ">" (O245). The recipe
	// package says what the file is and why. The way round it is a flag, and a
	// flag is this surface's to name - the packages under both surfaces never
	// spell one (O79).
	var syntax *recipe.SyntaxError
	if errors.As(err, &syntax) && syntax.UTF16 {
		return err.Error() + ". Have tfg write the file itself with tfg preset eject <preset> -o my.yaml, or redirect in PowerShell 7, cmd or bash, which keep the bytes as they are"
	}

	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return err.Error()
	}

	// Replace it wherever it sits rather than only at the end. A message built
	// by wrapping prints the innermost error last, but nothing guarantees that,
	// and a leak of one sentence is the whole defect.
	full := err.Error()
	if osText := errno.Error(); osText != "" && strings.Contains(full, osText) {
		return strings.ReplaceAll(full, osText, systemReason(errno))
	}
	return full
}

// systemReason is our own English sentence for a system error, with the number
// beside it. The number is the part that survives translation.
func systemReason(errno syscall.Errno) string {
	var reason string
	switch core.SystemKindOf(errno) {
	case core.SystemNothingThere:
		reason = "there is nothing at that path"
	case core.SystemNoPermission:
		reason = "the system refused permission"
	case core.SystemAlreadyThere:
		reason = "something is already there"
	default:
		reason = "the system refused it"
	}
	return fmt.Sprintf("%s (system error %d)", reason, uintptr(errno))
}

// mustBeFile turns the two likeliest mistakes into a sentence of ours.
//
// Every command below takes a file and the neighbouring ones take directories,
// so pointing one at a directory is the mistake somebody actually makes. Left
// alone it surfaces as whatever the system says about reading a directory,
// which on Windows is "Incorrect function." and says nothing to anybody. The
// other is a pattern no shell turned into file names - see patternGiven.
func mustBeFile(path, kind, command string) error {
	info, err := os.Stat(path)
	if err != nil {
		// Anything but a pattern is left to the read that follows, so one
		// fault gives one message.
		return patternGiven(path, command, "reads one file", "Run it once for each file, for example: tfg "+command+" "+kind)
	}
	if !info.IsDir() {
		return nil
	}
	return fmt.Errorf("%s is a directory and %s reads a file. Name the one inside it, for example: tfg %s %s",
		path, command, command, filepath.Join(path, kind))
}

// patternGiven is the refusal for a path from the command line that holds a *
// or ? and names nothing, nil for any other path (O375).
//
// PowerShell and cmd hand a pattern to a program as it was typed, and a Go
// program on Windows does not turn it into names the way a C program's start
// up code can - so "tfg tool checksum *.txt" arrived as the one name "*.txt".
// Windows allows neither character in a name, and what came back was the
// system's "refused it (system error 123)" with the code of a failed read,
// while the same line in bash, which turns the pattern into names, got the
// sentence about how many files the command takes and the usage code. bash
// passes a pattern on as typed too when no file matches it, so this is not
// about Windows alone.
//
// Asked only of a path that is not there, because on Linux and macOS a name
// may hold * and ?, and a file called that is read like any other. Not there
// is what the system says in two ways, measured on Windows on 2026-12-01:
// *.txt gets "the syntax is incorrect" (nameNotAllowed) and C:\a\*.txt, with
// no C:\a, gets "the path was not found". Any other refusal is left to the
// read, permission above all: on Linux a folder that cannot be searched
// answers EACCES for a name that may well be in it, and "the system refused
// permission" is true there and is what to fix (the review of #274). And only
// after the volume, because \\?\C:\ is how Windows writes a long path, and its
// ? is no pattern.
//
// takes is what the command does with its path, said as a verb - "reads one
// file", "works on one folder" - and instead what to type in its place.
func patternGiven(path, command, takes, instead string) error {
	if !strings.ContainsAny(path[len(filepath.VolumeName(path)):], "*?") {
		return nil
	}
	if _, err := os.Lstat(path); err == nil || !errors.Is(err, os.ErrNotExist) && !nameNotAllowed(err) {
		return nil
	}
	return fmt.Errorf("%s is a pattern, and %s %s. PowerShell and cmd hand a * or ? to tfg as typed, "+
		"and bash does the same when no file matches it. %s", core.Shown(path), command, takes, instead)
}

// refused says why a command stops, and gives the code it ends with.
func refused(errOut io.Writer, err error) int {
	fmt.Fprintf(errOut, "tfg: %s\n", describeError(err))
	return classify(err)
}

// classify turns an error into an exit code.
//
// The mapping lives here and nowhere else, and it works on error types rather
// than on message text. Anything unrecognised becomes a runtime error, which
// is the honest answer for a failure the tool did not anticipate.
//
// The kinds that carry nothing but their type are the table below, and the rest
// are asked here.
func classify(err error) int {
	if code, ok := classifyTool(err); ok {
		return code
	}
	for _, kind := range refusalCodes {
		if kind.is(err) {
			return kind.code
		}
	}
	if errors.Is(err, context.Canceled) {
		return ExitInterrupted
	}
	// A deadline running out is the same ending as a signal that says time is
	// up, and the frozen table tells that apart from somebody cancelling.
	// Nothing in the command line sets a deadline today - it is reachable only
	// through a caller that does, which the window will be - so this is here
	// before it is needed rather than after it has been reported as the tool
	// crashing. Without it the ending falls through to RUNTIME.
	if errors.Is(err, context.DeadlineExceeded) {
		return ExitTerminated
	}
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return ExitIO
	}
	return ExitRuntime
}

// classifyTool covers the refusals of a tool, which say what kind they are
// (tool.Classified) - so a tool added tomorrow ends with the right code and
// nothing here names it.
func classifyTool(err error) (int, bool) {
	var refusal tool.Classified
	if !errors.As(err, &refusal) {
		return 0, false
	}
	switch refusal.Class() {
	case tool.Asked:
		return ExitUsage, true
	case tool.Reading:
		return ExitIO, true
	case tool.Room:
		return ExitSpace, true
	}
	return 0, false
}

// is says whether err is a T or wraps one.
func is[T error](err error) bool {
	var target T
	return errors.As(err, &target)
}

// refusalCodes is the exit code of every kind of refusal, asked from the top,
// so an error that wraps another is filed by the first of the two standing here.
var refusalCodes = []struct {
	is   func(error) bool
	code int
}{
	// What was asked for. A recipe that says something wrong, or that cannot be
	// read as one: too large, and nested far enough to exhaust this machine -
	// in either style, since 2026-09-06, because block lists reach the same
	// depth in two bytes a level and carry no bracket. The command looks at the
	// size on the directory entry and answers that itself, so the error arrives
	// here only for a file that grew between the look and the read. Each is a
	// fact about the document, and RUNTIME would tell CI to file a report
	// against this tool for a file somebody handed it.
	{is[*engine.RecipeError], ExitRecipe},
	{is[*recipe.ValidationError], ExitRecipe},
	{is[*recipe.SyntaxError], ExitRecipe},
	{is[*recipe.TooLargeError], ExitRecipe},
	{is[*recipe.TooDeepError], ExitRecipe},
	// Two parts of one recipe saying different things about the same archive
	// is a recipe problem, like a boundary stated beside a size.
	{is[*format.ContentsConflictError], ExitRecipe},
	{is[*format.UnknownPropertyError], ExitUsage},
	// A preset id nobody registered is a typo in the invocation, which is what
	// USAGE means. Deliberately not the code an unknown format gets: a format
	// can arrive from inside a recipe, where it describes a request rather than
	// something somebody just typed, and a preset id only ever comes from the
	// command line.
	{is[*preset.UnknownPresetError], ExitUsage},

	// What was asked to be broken. A damage this build does not know is a typo
	// in the invocation, the same class as an unknown preset - a recipe naming
	// one is refused while the recipe is read, so anything reaching here came
	// off the command line.
	{is[*damage.UnknownError], ExitUsage},
	// A file smaller than the damage it was given is the same class as a size
	// below a format's minimum: the request is well formed and nothing here can
	// deliver it. It gets the same code for that reason rather than by
	// resemblance.
	{is[*damage.TooSmallError], ExitFormat},
	// Damaging a file and declaring it will be accepted is two flags that
	// cancel each other, which is a fault in the invocation rather than a
	// request no format can meet - the same conflict stands for all of them.
	// A script reading ExitFormat goes looking for another format or another
	// size, and neither of those is the fix. Owner's call on 2026-09-09.
	//
	// Anything arriving here came off the command line: a recipe declaring the
	// same pair is refused while the recipe is read, with the address of the
	// target and code 3 beside its other problems. O199.
	{is[*damage.ExpectationConflictError], ExitUsage},
	// The same class, for the same reason: a list of damages that cuts away
	// what it added or writes over it, and a damage that changes the length of
	// an archive sized by what it holds, are wrong whatever format or size is
	// asked for. The fix is in the invocation - the order of the flags, or a
	// size.
	{is[*damage.EatenError], ExitUsage},
	{is[*damage.NeedsSizeError], ExitUsage},
	{is[*damage.OverwrittenError], ExitUsage},
	// A damage made for the structure of other formats is well formed, and
	// this format has nothing it could break - the class of a size below the
	// minimum. A script walking formats and damages reads it as a pair to
	// skip.
	{is[*damage.PlaceError], ExitFormat},
	// A setting a damage does not take, or a value it does not allow, is wrong
	// for every format and size. It stands above the formats on purpose,
	// because the refusal it wraps is the one a format setting out of range
	// ends with FORMAT for - and that one is a fact about the format, which
	// this is not.
	{is[*damage.SettingError], ExitUsage},

	// What the frozen table gives its own code: the request is well formed and
	// no format here can deliver it. A size too small or too large, a format
	// that holds nothing asked to hold something, a container asked to nest,
	// and a file inside that its own format cannot make - which ended with
	// RUNTIME, a fault of this program, until 2026-12-15 (O378).
	{is[*format.BelowMinimumError], ExitFormat},
	{is[*format.AboveMaximumError], ExitFormat},
	{is[*format.UnknownFormatError], ExitFormat},
	{is[*format.NotAContainerError], ExitFormat},
	{is[*format.NestingUnsupportedError], ExitFormat},
	{is[*format.MemberRefusedError], ExitFormat},
	// A setting the format cannot carry is the same class again: the request
	// is well formed and this file format has nowhere to put it. Deliberately
	// not the code a misspelt key gets - that one is a typo in what somebody
	// typed, and this one is true of the format itself.
	{is[*format.UnsupportedSettingError], ExitFormat},
	// A value outside what the format declares. It used to fall through to
	// RUNTIME, so "--set width=abc" told CI this program had a bug rather than
	// that the value was wrong.
	{is[*format.PropertyValueError], ExitFormat},
	// A set the build cannot complete is usually literally a size below the
	// minimum, since it is the floor of a format that puts the smallest step
	// out of reach. Refusing the whole set rather than the part that fits is
	// PR7: the files nearest the limit are the ones the run was about.
	{is[*preset.ImpossibleError], ExitFormat},

	// The disk, and what came off it.
	{is[*engine.SpaceError], ExitSpace},
	// A name that is taken, a directory somebody else's run is holding, and a
	// directory whose earlier run gives this one a number too long for one of
	// its names are one kind of answer - the disk would not have this run - and
	// the frozen table has one row for that. What differs is the sentence, and
	// that lives on the error.
	{is[*engine.CollisionError], ExitIO},
	{is[*engine.RunInProgressError], ExitIO},
	{is[*engine.NumberTooLongError], ExitIO},
	// A manifest we cannot read is a file we will not take, not a bug in the
	// tool: one of another shape, one too large, one value past what is read at
	// once, and more files than the memory setting lets a command check.
	{is[*manifest.SchemaError], ExitIO},
	{is[*manifest.TooLargeError], ExitIO},
	{is[*manifest.ValueTooLargeError], ExitIO},
	{is[*manifest.TooMuchToHoldError], ExitIO},
	// And the same class one step later: a manifest whose entries leave the
	// directory once the links are followed. The text of the path passed, the
	// filesystem did not.
	{is[*audit.EscapeError], ExitIO},
}
