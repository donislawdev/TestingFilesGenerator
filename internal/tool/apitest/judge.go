package apitest

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// The notes of api-judge.
const (
	notePassed         = "passed"
	noteAcceptedWrong  = "accepted_wrongly"
	noteRefusedWrong   = "refused_wrongly"
	noteNoAnswer       = "no_answer"
	noteRedirect       = "redirect"
	noteWho            = "who"
	noteWhere          = "where"
	noteHowOften       = "how_often"
	noteBroke          = "broke"
	noteOther          = "other"
	noteNoResult       = "no_result"
	noteJudgeNotJudged = "not_judged"
	noteJudgeSanitized = "sanitized"
	noteUnknown        = "unknown"
	noteTwice          = "twice"
	noteUnreadable     = "unreadable"
)

// The conclusions of api-judge.
const (
	concludedExpected   = "expected"
	concludedUnexpected = "unexpected"
	concludedNothing    = "nothing_judged"
)

// causeNotes is the note each cause of an unrelated answer is said under.
var causeNotes = map[string]string{
	causeNoAnswer: noteNoAnswer,
	causeRedirect: noteRedirect,
	causeWho:      noteWho,
	causeWhere:    noteWhere,
	causeHowOften: noteHowOften,
	causeBroke:    noteBroke,
	causeOther:    noteOther,
}

func init() {
	tool.Register(tool.Descriptor{
		ID:       JudgeID,
		Effect:   tool.Reads,
		Follows:  RequestsID,
		Title:    "Check the API answers",
		Action:   "Check the answers",
		Question: "Did my API answer every file the way the manifest expects?",
		Detail: "Reads what the requests from tfg tool api-requests printed, with curl or k6, and says which files " +
			"did not get the answer the manifest expects, and why.",
		Shows: []string{
			"files your system accepted and should have rejected",
			"files your system rejected and should have accepted",
			"files with no answer, or with one about something else, such as too many requests",
		},
		Inputs: []tool.Input{
			{Name: InputManifest, Kind: tool.File, Detail: "The manifest the requests were written from. It is only read."},
			{Name: InputResults, Kind: tool.File, Detail: "What the requests printed: curl's output or k6's log. It is only read."},
		},
		Settings: []format.Property{acceptSetting(), rejectSetting()},
		Notes: []tool.Note{
			{ID: notePassed, Says: "Got the answer the manifest expects:"},
			{ID: noteAcceptedWrong, Says: "Accepted, though the manifest expects them turned away:", Finding: true},
			{ID: noteRefusedWrong, Says: "Turned away, though the manifest expects them accepted:", Finding: true},
			{ID: noteWho, Says: "Answered about who may send, not about the file:", Finding: true},
			{ID: noteWhere, Says: "Answered that the address or the method is wrong, so the file was never looked at:", Finding: true},
			{ID: noteHowOften, Says: "Answered that there were too many requests, so the file was never looked at:", Finding: true},
			{ID: noteBroke, Says: "Answered with a server error, which is not a refusal of the file:", Finding: true},
			{ID: noteRedirect, Says: "Answered with a redirect, which the requests do not follow:", Finding: true},
			{ID: noteOther, Says: "Answered with a status that is neither an acceptance nor a refusal in the settings:", Finding: true},
			{ID: noteNoAnswer, Says: "Got no answer at all, because the server was not reached or the connection broke:", Finding: true},
			{ID: noteNoResult, Says: "Have no line in the results. curl stops at the first file it cannot read, so look at what it printed before them:", Finding: true},
			{ID: noteJudgeNotJudged, Says: "Not judged, because the manifest leaves the answer to the policy of your application:"},
			{ID: noteJudgeSanitized, Says: "Accepted, though whether the name was cleaned up is not something a status shows:"},
			{ID: noteUnknown, Says: "In the results, but not files of this manifest:"},
			{ID: noteTwice, Says: "In the results more than once, so none of their answers is judged. Two runs kept in one file do this, " +
				"and so does an answer of the server that names a file:", Finding: true},
			{ID: noteUnreadable, Says: "Lines that start like a result and cannot be read:"},
		},
		Conclusions: []tool.Conclusion{
			{ID: concludedExpected, Says: "Every file judged got the answer the manifest expects."},
			{ID: concludedUnexpected, Says: "Some files did not get the answer the manifest expects.", Fails: true},
			{ID: concludedNothing, Says: "Nothing was judged, because the manifest leaves every answer to the policy of your application."},
		},
		Run: runJudge,
	})
}

// Answer is one file and the status it got, in --json.
type Answer struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status int    `json:"status"`
}

// Judged is what --json prints about a judgement. Every list is there, empty
// when nothing is in it.
type Judged struct {
	Manifest        string   `json:"manifest"`
	Results         string   `json:"results"`
	Passed          int      `json:"passed"`
	AcceptedWrongly []Answer `json:"accepted_wrongly"`
	RefusedWrongly  []Answer `json:"refused_wrongly"`
	// Unrelated are the answers that say nothing about the file, by cause.
	Unrelated  map[string][]Answer `json:"unrelated"`
	NoResult   []Answer            `json:"no_result"`
	NotJudged  []Answer            `json:"not_judged"`
	Sanitized  []Answer            `json:"sanitized"`
	Unknown    []string            `json:"unknown"`
	Twice      []string            `json:"twice"`
	Unreadable []int               `json:"unreadable"`
}

// expectation is one file of the manifest the judge waits for an answer
// about.
type expectation struct {
	name, path string
	outcome    string
	code       int
	answers    int
}

// runJudge reads a manifest and what its requests printed, and judges each
// answer.
//
// The manifest is read first, keeping of each file what the judgement needs,
// the way verify keeps its claims. The results are read after it, a line at a
// time.
func runJudge(ctx context.Context, in tool.Request, progress tool.Progress) (tool.Result, error) {
	accept, reject, err := codesOf(in.Values)
	if err != nil {
		return tool.Result{}, err
	}
	manifestPath, resultsPath := in.Inputs[InputManifest], in.Inputs[InputResults]
	mf, mInfo, err := openInput(ctx, manifestPath, InputManifest)
	if err != nil {
		return tool.Result{}, err
	}
	defer func() { _ = mf.Close() }()
	rf, rInfo, err := openInput(ctx, resultsPath, InputResults)
	if err != nil {
		return tool.Result{}, err
	}
	defer func() { _ = rf.Close() }()

	total := mInfo.Size() + rInfo.Size()
	read := &counted{ctx: ctx, r: mf, total: total, progress: progress}
	want, err := readExpected(ctx, read, manifestPath)
	if err != nil {
		return tool.Result{}, err
	}
	j := &Judged{Manifest: manifestPath, Results: resultsPath, Unrelated: map[string][]Answer{}}
	if err := want.answer(ctx, j, &counted{ctx: ctx, r: rf, done: read.done, total: total, progress: progress}); err != nil {
		return tool.Result{}, err
	}
	for _, id := range want.order {
		judgeOne(j, id, want.files[id], accept, reject)
	}
	return judgeResult(j), nil
}

// expected is every file of a manifest the judge waits for an answer about,
// and the order the manifest lists them in, which is the order they are said.
type expected struct {
	files map[string]*expectation
	order []string
}

// readExpected keeps of each file of a manifest what its judgement needs.
func readExpected(ctx context.Context, r io.Reader, manifestPath string) (*expected, error) {
	want := &expected{files: map[string]*expectation{}}
	var twice error
	_, err := manifest.EachIn(ctx, r, manifestPath, func(f manifest.File) {
		if twice != nil || !written(f) || !plainID(f.ID) {
			return
		}
		// A line of results names a file by its id, so of two files under
		// one id either could be the one answered. tfg gives every file an
		// id of its own, and this is a manifest put together by hand.
		if first, seen := want.files[f.ID]; seen {
			twice = &SameIDError{Manifest: manifestPath, ID: f.ID, First: first.path, Second: f.Path}
			return
		}
		want.order = append(want.order, f.ID)
		name, _ := nameOf(f)
		want.files[f.ID] = &expectation{name: name, path: f.Path, outcome: outcomeOf(f)}
	})
	if err == nil {
		err = twice
	}
	return want, err
}

// answer reads the results into the files they name, and refuses results
// with no line at all, or none naming a file of this manifest.
func (want *expected) answer(ctx context.Context, j *Judged, r io.Reader) error {
	lines, first := 0, 0
	err := eachResult(r, func(line int, got result, ok bool) bool {
		switch {
		case !ok:
			j.Unreadable = append(j.Unreadable, line)
		case want.take(j, got):
			lines++
			first++
		default:
			lines++
		}
		// Each of these is kept to be named, and only the manifest bounds
		// the lines that name its files.
		return len(j.Unreadable)+len(j.Unknown) <= mostStray
	})
	if err == nil {
		err = ctx.Err()
	}
	switch {
	case err != nil:
		return err
	case len(j.Unreadable)+len(j.Unknown) > mostStray:
		return &StrayLinesError{Path: j.Results, Most: mostStray}
	case lines == 0:
		return &NoResultsError{Path: j.Results, Unreadable: len(j.Unreadable)}
	case first == 0:
		return &OtherManifestError{Results: j.Results, Manifest: j.Manifest, Lines: lines}
	}
	return nil
}

// take gives one line of results to the file it names, and says whether it
// is the first answer that file got.
func (want *expected) take(j *Judged, got result) bool {
	e, ok := want.files[got.id]
	if !ok {
		j.Unknown = append(j.Unknown, got.id)
		return false
	}
	if e.answers == 1 {
		j.Twice = append(j.Twice, got.id)
	}
	e.answers++
	e.code = got.code
	return e.answers == 1
}

// judgeOne puts one file where its answer belongs.
func judgeOne(j *Judged, id string, e *expectation, accept, reject codeSet) {
	a := Answer{ID: id, Name: e.name, Status: e.code}
	switch {
	case e.answers == 0:
		a.Status = 0
		j.NoResult = append(j.NoResult, a)
	case e.answers > 1:
		// Named in Twice and a failure there. Which of its answers is the
		// file's own cannot be told: a later answer of the server may hold
		// a line naming it, and so may a second run written into the file.
	case e.outcome == manifest.OutcomeUnspecified:
		j.NotJudged = append(j.NotJudged, a)
	case accept.has(e.code) && e.outcome == manifest.OutcomeReject:
		j.AcceptedWrongly = append(j.AcceptedWrongly, a)
	case accept.has(e.code):
		j.Passed++
		if e.outcome == manifest.OutcomeSanitize {
			j.Sanitized = append(j.Sanitized, a)
		}
	case reject.has(e.code) && e.outcome == manifest.OutcomeReject:
		j.Passed++
	case reject.has(e.code):
		j.RefusedWrongly = append(j.RefusedWrongly, a)
	default:
		c := cause(e.code)
		j.Unrelated[c] = append(j.Unrelated[c], a)
	}
}

// failures is how many files did not get the answer the manifest expects.
func (j *Judged) failures() int {
	n := len(j.AcceptedWrongly) + len(j.RefusedWrongly) + len(j.NoResult) + len(j.Twice)
	for _, list := range j.Unrelated {
		n += len(list)
	}
	return n
}

// judgeResult is a judgement as notes, a conclusion and data.
func judgeResult(j *Judged) tool.Result {
	notes := []tool.Noted{{ID: notePassed, Items: []string{strconv.Itoa(j.Passed)}}}
	notes = tool.AppendNote(notes, noteAcceptedWrong, answered(j.AcceptedWrongly))
	notes = tool.AppendNote(notes, noteRefusedWrong, answered(j.RefusedWrongly))
	for _, c := range []string{causeWho, causeWhere, causeHowOften, causeBroke, causeRedirect, causeOther, causeNoAnswer} {
		notes = tool.AppendNote(notes, causeNotes[c], answered(j.Unrelated[c]))
	}
	noResult := make([]string, 0, len(j.NoResult))
	for _, a := range j.NoResult {
		noResult = append(noResult, a.ID+" "+a.Name)
	}
	notes = tool.AppendNote(notes, noteNoResult, noResult)
	notes = tool.AppendNote(notes, noteJudgeNotJudged, answered(j.NotJudged))
	notes = tool.AppendNote(notes, noteJudgeSanitized, answered(j.Sanitized))
	notes = tool.AppendNote(notes, noteUnknown, j.Unknown)
	notes = tool.AppendNote(notes, noteTwice, j.Twice)
	lines := make([]string, 0, len(j.Unreadable))
	for _, n := range j.Unreadable {
		lines = append(lines, strconv.Itoa(n))
	}
	notes = tool.AppendNote(notes, noteUnreadable, lines)

	concluded := concludedNothing
	switch {
	case j.failures() > 0:
		concluded = concludedUnexpected
	case j.Passed > 0:
		concluded = concludedExpected
	}
	j.fill()
	return tool.Result{Notes: notes, Concluded: concluded, Data: j}
}

// answered is each answer as an item of a note: the id, the name and the
// status, data in every language.
func answered(list []Answer) []string {
	out := make([]string, 0, len(list))
	for _, a := range list {
		status := strconv.Itoa(a.Status)
		if a.Status == 0 {
			status = "000"
		}
		out = append(out, fmt.Sprintf("%s %s (%s)", a.ID, a.Name, status))
	}
	return out
}

// fill makes every list of the data a list, so a script can count it without
// asking first whether it is there.
func (j *Judged) fill() {
	for _, l := range []*[]Answer{&j.AcceptedWrongly, &j.RefusedWrongly, &j.NoResult, &j.NotJudged, &j.Sanitized} {
		if *l == nil {
			*l = []Answer{}
		}
	}
	j.Unknown, j.Twice = tool.OrEmpty(j.Unknown), tool.OrEmpty(j.Twice)
	if j.Unreadable == nil {
		j.Unreadable = []int{}
	}
}
