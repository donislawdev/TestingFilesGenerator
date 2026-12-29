package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Concurrency is the one defect class in this tree that no other guard here can
// see. A data race does not change the size of a file, does not change its
// bytes on a run that happens to interleave the safe way, and does not fail a
// determinism check that got lucky twice. It shows up as a file that is wrong
// once a month on somebody else's machine.
//
// Measured on 2026-08-02: the whole tree starts exactly one goroutine and holds
// exactly one lock. That is a surface small enough to name, so it is named -
// and anything that widens it has to be a decision rather than a habit.
//
// This is not a ban. It is a gate: adding concurrency somewhere new means
// adding the file here, which means somebody looked at it.
var mayBeConcurrent = map[string]string{
	// What a build knows by id - formats, damages, presets, tools. Written
	// once when the program starts, and read by planning, by the recipe reader,
	// by both surfaces and by every generator, on whichever goroutine they run.
	"internal/core/registry.go": "a registry is written at init and read by everything after",
	// Two answers worked out once and kept beside the formats they are about:
	// the smallest size of a request, and the type a name is sent under.
	// Planning asks for both, and plans are made beside each other.
	"internal/format/registry.go": "the smallest size of a request is worked out once and kept, while plans are made beside each other",
	"internal/format/nametype.go": "the types of names are worked out once and kept, while request bodies are written beside each other",
	// The picture a PDF page shows is made the first time a document asks
	// for one rather than at startup, where it cost every run of the program
	// 4 to 5 ms (internal/format/pdf/image.go). Documents are planned beside
	// each other, and the once hands the first two the same picture.
	"internal/format/pdf/image.go": "the picture of a PDF page is made once, when the first document asks for it, and documents are planned beside each other",
	// The same reason for three tables that made every command pay 3.3 MB before
	// main (2026-12-28): the framing of a gzip stream, the pieces of an HTML page
	// and the letters of a placeholder picture.
	"internal/format/targz/framing.go":             "the framing of a gzip stream is measured once, when the first archive asks, and archives are planned beside each other",
	"internal/format/htmlfile/markup.go":           "the pieces of a page are spelled once, when the first page asks, and pages are planned beside each other",
	"internal/format/htmlfile/indent.go":           "the pieces of an indented page are laid out once, when the first one asks, and pages are planned beside each other",
	"internal/format/placeholder/glyphs/glyphs.go": "the letters of a picture are read once, when the first picture asks, and pictures are drawn beside each other",
	// The same reason for what a compressed page shows: every variant of a
	// layout is made and compressed once, when the first page laid out that
	// way asks, and two documents planned beside each other can ask at once
	// (docs/PDF-PR2-2026-12-15.md section 10.3).
	"internal/format/pdf/compress.go": "the variants of a compressed PDF page are made once a layout, when the first page asks, and documents are planned beside each other",
	"internal/format/pdf/scanband.go": "the lines of a scanned PDF page are made once a width and level, white bands once a height, and the writers that compress them are shared, while documents are planned and written beside each other",
	// A tool reads a file of any size, and a window that waits for it is a
	// window the desktop calls not responding - the reason the run of the
	// engine happens beside the window, one file over. Closing the window
	// cancels it and waits for it the same way (G7). Added 2026-09-29 with the
	// Tools tab (docs/NARZEDZIA-SUMY-2026-09-29.md section 12.3).
	"internal/gui/window/tools.go": "a tool reads beside the window, and closing the window waits for it",
	// Asking the disk what a dropped path is took 21.0 s for a network path
	// nobody answers for (measured 2026-11-14, docs/DRAG-DROP-2026-11-14.md
	// section 12.1), and the window would stand still for all of it. An
	// os.Stat of each on a worker, the answer back through fyne.Do, nothing shared but
	// a count read on the interface thread.
	"internal/gui/window/dropping.go": "what a dropped path is gets asked beside the window, so a network path that does not answer cannot freeze it",
	// The same reason for the same kind of question: Copy command asks every
	// folder on PATH whether tfg is in it, and one on a network host that does
	// not answer took 21.0 s on 2026-11-26. The newest press wins, counted on
	// the interface thread, and a guard waits on the group.
	"internal/gui/window/copycommand.go": "where tfg is gets asked beside the window, so a folder on PATH that does not answer cannot freeze it",
	// The same search behind Copy setup, and the changes of what assistants may
	// do, both added 2026-12-22 (docs/MCP-2026-12-22.md section 14.5). A change
	// waits its turn behind another program changing the same file, three
	// seconds behind one that was killed. Presses wait in a list under a lock,
	// and closing the window waits for the list to be written.
	"internal/gui/window/prefassistantssetup.go": "where tfg is gets asked beside the window for the setup of an assistant app, as Copy command asks it",
	"internal/gui/window/prefassistantswrite.go": "what assistants may do is written beside the window, one press after another, so waiting for a turn cannot freeze it",
	// The same kind of wait again: Open recipe reads a file the person chose,
	// which may sit on a network host, and judging a recipe at the size limit
	// takes about a second (docs/OPEN-RECIPE-2026-12-07.md). The answer comes
	// back through fyne.Do, and a guard waits on the group.
	"internal/gui/window/recipeopen.go": "a recipe file is read and judged beside the window, so a slow disk or a large recipe cannot freeze it",
	// The server for AI assistants, added 2026-12-22 (docs/MCP-2026-12-22.md).
	// It hears the app while it works: a cancel, a question about a run in hand
	// and the end of the connection all arrive during a call. So the reading,
	// each call, each piece of heavy work and the writing to the app and to
	// the log are goroutines of their own, and what they share is behind the
	// locks of the files below.
	"internal/mcp/protocol/server.go": "requests are read beside the calls they start, so a cancel is heard while one runs",
	"internal/mcp/protocol/calls.go":  "each call runs on its own, and the list of the running ones is behind a lock",
	"internal/mcp/protocol/wire.go":   "answers are written on a goroutine of their own, so an app that stops reading cannot stop the server from hearing it",
	"internal/mcp/protocol/log.go":    "calls that run beside each other count the log lines nobody read",
	"internal/mcp/session.go":         "the end of a connection waits for its jobs, for a time and not for good",
	"internal/mcp/jobs.go":            "heavy work goes on after the call that asked for it, one piece at a time",
	"internal/mcp/plan.go":            "plans are kept for calls that run beside each other",
	"internal/mcp/tidy.go":            "the runs of a conversation are kept for calls that run beside each other",
	// Signals arrive on a channel by definition, and the handler has to run
	// beside the work it interrupts.
	"cmd/tfg/main.go": "the interrupt handler has to run beside the work it stops",
	// A window that waits for engine.Run is a window the desktop reports as not
	// responding, so the run happens beside it. The channel is the other half:
	// closing the window has to wait for that goroutine to wind down, because
	// cancelling and exiting at once would end the process inside a file - the
	// invariant G7 exists to hold. Added 2026-08-05 with the first generate
	// window, and the owner was told.
	// The queue of the new window and the question that changes while somebody
	// types. A worker touches nothing of theirs: what it says goes through the
	// thread of the surface, so there is no lock to forget. Added 2026-12-28 with
	// the new window the owner accepted that day.
	"internal/front/jobs/queue.go":  "a run happens beside the screen, one at a time, and closing waits for it. Small questions that end by themselves go through here too, so one that falls over is told to the person",
	"internal/front/jobs/latest.go": "what the settings would make is worked out beside the typing, one question at a time",
	// The new window, since 2026-12-28. Each hands its answer back through the
	// thread of the surface, and what they share is a flag that is read whole.
	"internal/gui/host/desk.go":       "a browser, a file manager, the clipboard and a chooser of the system are asked beside the window, so one that does not answer cannot freeze it",
	"internal/gui/host/host.go":       "what the system asks before it closes the window is answered on the system's thread, from a flag the screen sets",
	"internal/gui/host/look.go":       "the window is made larger or smaller beside its own thread, which the system asks again while it does it",
	"internal/gui/screens/app.go":     "closing the window waits for the work beside the window, and memory is given back once it has been left alone",
	"internal/gui/screens/gallery.go": "the smallest file of every format is worked out once, beside the window, because trial files are made for it",
	"internal/gui/kit/surface.go":     "work beside the window hands over what it has through here, also before there is a window",
	"internal/gui/window/run.go":      "the run happens beside the window, and closing the window waits for it",
	// The handle on one piece of work beside the window, out of run.go and
	// tools.go on 2026-11-03 when Cancel stopped waiting (O262, the owner's
	// decision that day). It holds the first lock in the window, and the lock
	// is for the test driver: there fyne.Do runs the worker's progress on the
	// worker, so a press of Cancel and a line of progress are two goroutines
	// writing one status line. In the shipped program both are on the
	// interface thread and the lock is never contended.
	"internal/gui/window/work.go": "Cancel and the worker's news say things to one screen, ordered by one lock",
	// Closing the window during work waits for it on a goroutine of its own,
	// so the window goes on drawing while the disk finishes the write in hand
	// - the owner's decision of 2026-11-03 (O262). Waiting on the interface
	// thread was a window Windows offers to end, in the middle of a file.
	"internal/gui/window/closing.go": "closing the window waits for the work beside the window, not on its thread",
	// The window's clock. time.AfterFunc calls back on a goroutine of its
	// own, which is how a delayed piece of work - the busy face, the wait for
	// quiet - waits without holding the window, and the callback hands its
	// work straight to the toolkit's thread. Declared 2026-09-24, when the scan
	// learned to see a timer's callback: it had been here since the busy face
	// got its delay, unlisted.
	"internal/gui/run_cgo.go": "the window's clock calls back on a timer's goroutine and hands the work to the toolkit's thread",
	// Giving memory back beside the window rather than on its thread: one of
	// ten FreeOSMemory calls measured on the window's thread took 2491 ms.
	// The goroutine touches nothing of ours. Added 2026-09-24, and THE OWNER
	// DECIDED IT - docs/GUI-MEMORY-2026-09-23.md section 4j.
	"internal/gui/window/tidy.go": "memory is given back beside the window, so the window never waits on it",
	// The chooser of the system, added 2026-12-14 (docs/SYSTEM-CHOOSER-
	// 2026-12-14.md). The window asks it beside its thread, because the folder
	// to start in may be a share that does not answer for seconds and the
	// chooser waits for a person. Its answer is handed to the toolkit's
	// thread, and the flag that refuses a second press is read and written
	// there only.
	"internal/gui/choosing.go": "a chooser is asked beside the window, so a share that does not answer and a person choosing cannot freeze it",
	// Linux: the cover goes on and comes off on the toolkit's thread, and
	// the goroutine asking the portal waits for it to be on before it takes
	// it off.
	// Windows: COM keeps an object to the thread that made it, and the
	// dialog to a thread that waits in its message loop, so every question
	// is asked on a thread of its own, locked to its goroutine.
	"internal/gui/chooser/dialog_windows.go":  "the dialog of File Explorer is asked on a thread of its own, which COM requires",
	"internal/gui/chooser/inspect_windows.go": "a guard reads a dialog back on a thread of its own, as the program asks one",
	// Linux: the portal answers with a signal, read beside the call that
	// asked, and a person stopping choosing in the window ends the wait.
	"internal/gui/chooser/portal_linux.go": "the portal's answer is a signal, waited for beside a stop from the window",
	// Hashing the files a manifest claims is the work verify and cleanup are
	// made of, and it is embarrassingly parallel. Added 2026-09-05 and the
	// owner decided it: O116 turned the same idea down on 2026-08-20 on a
	// measurement of 3000 files of 1 kB, where the whole of verify is about a
	// second. Measured again on the corpora this tool exists to produce -
	// 6.1 GB in files of 64 MB - tfg verify goes from 4.28-4.30 s to
	// 0.54-0.56 s, the hashing itself is 9.33x at sixteen workers, and 1.58x
	// even when the corpus is larger than memory and the disk is the limit.
	// Numbers and the two instrument mistakes made getting them:
	// docs/PERFORMANCE-REVIEW-2026-09-05.md.
	//
	// Kept to one file on purpose. Everything that could refuse a whole pass
	// is settled before the goroutines start, so a worker answers about one
	// file and cannot fail - which is what makes the order of the answers, and
	// the file a refusal names, the same on every run.
	"internal/tool/photofit/work.go": "the photos worked on beside each other count the copies they have written, and the count is what a stopped run says. They also share the folder made for the copies, which is made once, and which places took none",
	"internal/tool/photofit/room.go": "photos are worked on beside each other, and wait for one another when together they would not fit in memory",
	"internal/audit/parallel.go":     "hashing runs beside itself - the files a manifest claims and the files of a checksum tool - and nothing else in the package does",
	// Writing the files IS the run. Measured 2026-09-06, after P7 stopped
	// planning from encoding the picture twice: planning 300 PNGs is 51 ms and
	// writing them is 2741 ms, so the write loop is 98% of it and the plan is
	// 2%. Over goroutines in one process, png 200 kB x240 goes 2.05x at two,
	// 3.03x at four, 4.19x at eight and 5.51x at sixteen, and zip 2 MB x80
	// reaches 3.87x at eight - measured with tools/probes/writeparallel, which
	// also answered the question that had to come first: a shared heap costs
	// nothing, 563.0 MB at one goroutine against 562.8 MB at sixteen.
	//
	// Added 2026-09-06 and THE OWNER DECIDED IT, with two things put to them
	// rather than assumed. Where the pool lives: here rather than shared with
	// internal/audit, because the two need opposite behaviour when a run is
	// stopped - audit a contiguous prefix, this every file that finished - and
	// a shared helper would carry a flag switching the one property each of
	// them rests on. And what a stopped run records: every finished file, hole
	// or no hole, because a finished file with no manifest entry is a file
	// untouchable rule 7 leaves nothing able to remove.
	//
	// Numbers, the instrument, and the two mistakes made getting them:
	// docs/PERFORMANCE-REVIEW-2026-09-05.md section 14.
	"internal/engine/parallel.go": "the planned files are written beside each other, the files of a stretch of the plan are planned beside each other, and nothing else in the package does either",
	// A film is its pictures, each a whole picture through gav1d on one
	// goroutine: the owner's thirty minute 1920x1080 film was 611.7 s on one
	// core of sixteen, and the window's estimate from the bytes said three
	// hours. The pictures are independent, so several goroutines code them and
	// the writer takes them in order - 7.60x at sixteen threads, 5.12x at
	// eight, every picture the same size at every width (tools/probes/
	// videoparallel). Helpers come from one count for the whole process,
	// because the engine above already writes a file per thread.
	//
	// Added 2026-10-06 and THE OWNER DECIDED IT:
	// docs/WEBM-WYDAJNOSC-2026-10-06.md sections 4 and 5.
	"internal/format/video/ahead.go": "the pictures of one film are coded beside each other, from one count of helpers for the process",
}

// Waiting on cancellation is not the same thing as running in parallel. Every
// long loop in this tree checks ctx.Done(), and calling that concurrency would
// make the rule meaningless on the day it was written.
func isCancellation(n ast.Node) bool {
	sel, ok := n.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return sel.Sel.Name == "Done"
}

func TestConcurrencyStaysWhereItWasPutOnPurpose(t *testing.T) {
	var found, idle []string

	for _, p := range packages(t) {
		for _, path := range p.files {
			rel, err := filepath.Rel(repoRoot(t), path)
			if err != nil {
				rel = path
			}
			rel = filepath.ToSlash(rel)

			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatalf("parsing %s: %v", path, err)
			}
			here := concurrencyIn(fset, file)
			if _, allowed := mayBeConcurrent[rel]; allowed {
				if len(here) == 0 {
					idle = append(idle, rel)
				}
				continue
			}
			for _, one := range here {
				found = append(found, rel+":"+one)
			}
		}
	}

	// The other direction, since 2026-09-24. A file declared here that runs
	// nothing beside anything is a declaration nobody can check - and it is
	// how a decision gets undone quietly: the window gives memory back on a
	// goroutine BECAUSE a call on its own thread took 2491 ms once, and taking
	// the go statement away would leave the file declared and every guard
	// green. A file the build leaves out on this machine is not asked. A file
	// that is gone is, because the walk above never reaches it and a deleted
	// file would otherwise keep its declaration and its place on the race
	// detector's list - an outside review of the pull request named it.
	idle = append(idle, declaredWithoutAFile(repoRoot(t), mayBeConcurrent)...)
	if len(idle) > 0 {
		sort.Strings(idle)
		t.Errorf("declared as concurrent and running nothing beside anything:\n  %s\n\n"+
			"Either the concurrency moved and the declaration should go with it, or it was taken out and\n"+
			"the reason it was put there - written beside the declaration - no longer holds.",
			strings.Join(idle, "\n  "))
	}

	if len(found) > 0 {
		sort.Strings(found)
		t.Errorf("concurrency turned up in %d place(s) outside the files that declare it:\n  %s\n\n"+
			"Adding it somewhere new is a decision, not a detail - a race changes nothing this suite can\n"+
			"otherwise see. Put the file in mayBeConcurrent with the reason, and say so to the owner.",
			len(found), strings.Join(found, "\n  "))
	}
}

// declaredWithoutAFile is every declared path with no file under root, each
// with what the system said about it.
func declaredWithoutAFile(root string, declared map[string]string) []string {
	var gone []string
	for rel := range declared {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			gone = append(gone, rel+" ("+err.Error()+")")
		}
	}
	return gone
}

// A declaration whose file is gone is reported, and one whose file is there
// is not - asked of a folder made here, because every file the tree declares
// exists and a check that stopped looking would stay green on it.
func TestADeclarationWhoseFileIsGoneIsReported(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a", "here.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := declaredWithoutAFile(root, map[string]string{"a/here.go": "", "a/gone.go": ""})
	if len(got) != 1 || !strings.HasPrefix(got[0], "a/gone.go ") {
		t.Errorf("declared a/here.go, which exists, and a/gone.go, which does not - reported %q, expected a/gone.go alone", got)
	}
}

// concurrencyIn is every place in one file that runs something beside the
// code around it, as "line what".
//
// A timer's callback since 2026-09-24. time.AfterFunc runs the function it is
// handed on a goroutine of its own, and this scan saw only the go statement -
// so the window's clock, which has handed every delayed piece of work to such
// a goroutine since the busy face got a delay, stood outside the list without
// a word. Found while the window was taught to give memory back
// (docs/GUI-MEMORY-2026-09-23.md section 4j), decided by the owner that day.
func concurrencyIn(fset *token.FileSet, file *ast.File) []string {
	var found []string
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		what := ""
		switch node := n.(type) {
		case *ast.GoStmt:
			what = "starts a goroutine"
		case *ast.ChanType:
			what = "declares a channel"
		case *ast.SendStmt:
			what = "sends on a channel"
		case *ast.SelectStmt:
			// A select waiting only on cancellation is how every long
			// loop here notices Ctrl+C.
			if onlyCancellation(node) {
				return true
			}
			what = "selects over channels"
		case *ast.SelectorExpr:
			what = concurrentName(node)
		}
		if what == "" {
			return true
		}
		found = append(found, fmt.Sprintf("%d %s", fset.Position(n.Pos()).Line, what))
		return true
	})
	return found
}

// concurrentName is what a package-qualified name says about running beside
// something, or nothing: a lock or an atomic, or a timer that calls back on
// a goroutine of its own.
func concurrentName(node *ast.SelectorExpr) string {
	id, ok := node.X.(*ast.Ident)
	if !ok {
		return ""
	}
	switch {
	case id.Name == "sync" || id.Name == "atomic":
		return "uses " + id.Name + "." + node.Sel.Name
	case id.Name == "time" && node.Sel.Name == "AfterFunc":
		return "hands a callback to a timer's goroutine (time.AfterFunc)"
	case id.Name == "context" && node.Sel.Name == "AfterFunc":
		// The same shape as the timer's, found on 2026-10-27 when the memory
		// queue in internal/engine/parallel.go took one: the callback runs on
		// a goroutine of its own when the context ends, and the scan had no
		// name for it.
		return "hands a callback to the goroutine a context's end starts (context.AfterFunc)"
	}
	return ""
}

// The scan sees each kind of concurrency it names, asked of source written
// here - because the tree may hold none of a kind outside the declared files,
// and a scan that stopped seeing it would then stay green.
func TestTheConcurrencyScanSeesEachKindItLooksFor(t *testing.T) {
	for _, c := range []struct{ name, body string }{
		{"a goroutine", `go f()`},
		{"a channel", `var c chan int; _ = c`},
		{"a lock", `var m sync.Mutex; m.Lock()`},
		{"a timer's callback", `time.AfterFunc(0, f)`},
		{"a context's callback", `context.AfterFunc(ctx, f)`},
	} {
		src := "package x\nfunc f() {}\nfunc g() {\n" + c.body + "\n}\n"
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "x.go", src, 0)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(concurrencyIn(fset, file)) == 0 {
			t.Errorf("the scan does not see %s: %s", c.name, c.body)
		}
	}
	// And a name from package time that runs nothing beside anything is not
	// reported, so the timer rule is about the callback and not the package.
	src := "package x\nfunc g() {\n_ = time.Now()\n}\n"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := concurrencyIn(fset, file); len(got) != 0 {
		t.Errorf("the scan calls a plain duration concurrency: %v", got)
	}
}

// onlyCancellation reports whether every case of a select is either a receive
// from something named Done or the default branch.
func onlyCancellation(s *ast.SelectStmt) bool {
	for _, stmt := range s.Body.List {
		clause, ok := stmt.(*ast.CommClause)
		if !ok {
			return false
		}
		if clause.Comm == nil {
			continue // default:
		}
		expr, ok := clause.Comm.(*ast.ExprStmt)
		if !ok {
			return false
		}
		unary, ok := expr.X.(*ast.UnaryExpr)
		if !ok || unary.Op != token.ARROW {
			return false
		}
		call, ok := unary.X.(*ast.CallExpr)
		if !ok || !isCancellation(call.Fun) {
			return false
		}
	}
	return true
}

// TestTheRaceDetectorIsRunForEveryFileThatDeclaresConcurrency ties the map
// above to the list in .github/scripts/touched.py that decides whether a pull
// request runs the race detector, and over which package.
//
// There are two lists because the map is Go and the question is asked before
// anything is compiled. Adding a file to the map alone would leave it green
// here and the detector skipped for that file, which reads like a decision
// rather than a gap.
func TestTheRaceDetectorIsRunForEveryFileThatDeclaresConcurrency(t *testing.T) {
	python := pythonForGate(t)
	for file := range mayBeConcurrent {
		answer := touchedAnswer(t, python, file)
		if answer["race"] != "true" || answer["near"] != path.Dir(file) {
			t.Errorf("%s declares concurrency, and a change of it answers race=%s near=%q.\n"+
				"The detector is the only thing in this project that sees a data race. Add the file to CONCURRENT in .github/scripts/touched.py.",
				file, answer["race"], answer["near"])
		}
	}
	if answer := touchedAnswer(t, python, "internal/format/png/png.go"); answer["race"] != "false" {
		t.Error("a file that declares no concurrency runs the race detector too, so the check above proves nothing")
	}
}
