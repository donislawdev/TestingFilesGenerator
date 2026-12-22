package describe

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"syscall"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Error renders an error for a person, in English, whatever language the
// operating system speaks. The command line prints it, and an AI assistant
// reads it.
//
// Every message this tool prints is English. A wrapped operating system error
// breaks that with nothing noticing, because the system formats its messages in
// the language of the machine - "Incorrect function." reaches somebody on a
// Polish install as a Polish sentence. The guard that scans the binary for non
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
func Error(err error) string {
	return core.ShownText(inOurWords(err))
}

// inOurWords is Error before anything is escaped.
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
