package describe

import (
	"context"
	"errors"
	"strings"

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
		return stopped(err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "stopped before it finished, because the time allowed for it ran out."
	}

	return core.InEnglish(err)
}

// stopped is what is said about a run somebody stopped. One that had finished
// something says what stays on the disk in a sentence of its own, as long as
// that sentence does not quote the runtime.
func stopped(err error) string {
	var own interface{ Said() core.Said }
	if errors.As(err, &own) && !strings.Contains(own.Said().String(), context.Canceled.Error()) {
		return own.Said().String() + "."
	}
	return "stopped before it finished."
}
