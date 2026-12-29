package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Everything the window is told from beside its thread crosses through Post.
//
// All of the window belongs to one thread, and the library it is drawn with takes
// no locks. engine.Options.OnProgress is called from the goroutine doing the
// writing, so what it says has to be handed over (O63).
//
// The rule is read from the code rather than run, because a run that touches the
// window from beside its thread usually goes well: the race is inside the library,
// and it shows on the day two goroutines meet there.
//
// The rule is deny by default. Inside a body that runs beside the thread, a call
// that changes what is on the screen has to sit inside a Post closure. Anything
// else - the engine, the disk, arithmetic - is free. Calls are known by name,
// because these files are parsed rather than type checked: a method of ours that
// shares a name costs a false positive and never a false negative.

// A threadRule is the rule above, as the packages it is about and the names it knows.
type threadRule struct {
	// covers says which packages the rule is about.
	covers func(rel string) bool
	// across reports whether a call is the way onto the thread.
	across func(sel *ast.SelectorExpr) bool
	// calls and writes report whether a method, or writing a field, changes what
	// is on the screen.
	calls  func(name string) bool
	writes func(field string) bool
	// answers is the name of the call whose function ends with another one, which
	// that call runs on the thread by itself.
	answers string
	// say is what a red guard tells.
	say string
}

// ofTheWindow are the packages that belong to the thread of the window.
var ofTheWindow = map[string]bool{
	"internal/gui/app": true, "internal/gui/hand": true, "internal/gui/host": true,
	"internal/gui/kit": true, "internal/gui/screens": true,
}

// postRule is the rule of the window. The calls it forbids beside the thread
// are every method of a part of the window or of a screen, read from the code, so
// a method written tomorrow is on the list tomorrow. Writing any field is the
// same crossing, because all of a screen belongs to the thread.
func postRule(t *testing.T) threadRule {
	t.Helper()
	names := map[string]bool{"ToTop": true, "Wear": true}
	for _, p := range packages(t) {
		if p.rel != "internal/gui/kit" && p.rel != "internal/gui/screens" {
			continue
		}
		for _, path := range p.files {
			for _, decl := range parsedFile(t, path).Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv != nil {
					names[fn.Name.Name] = true
				}
			}
		}
	}
	delete(names, "Post")
	if len(names) < 100 {
		t.Fatalf("only %d methods of the window were found, so the rule would forbid next to nothing", len(names))
	}
	return threadRule{
		covers: func(rel string) bool { return ofTheWindow[rel] },
		across: func(sel *ast.SelectorExpr) bool { return sel.Sel.Name == "Post" },
		calls:  func(name string) bool { return names[name] },
		writes: func(string) bool { return true },
		// Ask of jobs.Latest.
		answers: "Ask",
		say: "All of the window belongs to one thread, and the library takes no locks. " +
			"Hand the change over with Surface.Post(func() { ... }).",
	}
}

func parsedFile(t *testing.T, path string) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("parsing %s: %v", path, err)
	}
	return file
}

func TestTheWindowIsOnlyTouchedFromTheInterfaceThread(t *testing.T) {
	postRule(t).check(t)
}

// The rule is asked about code that breaks it in each of the
// ways there are, and about the way that is right.
func TestTheRuleOfTheWindowsThreadSeesWhatItForbids(t *testing.T) {
	rule := postRule(t)
	for body, wrong := range map[string]int{
		`go func() { s.slot.Fill() }()`:                                       1,
		`go func() { s.number = 4 }()`:                                        1,
		`go func() { helper() }()`:                                            1,
		`time.AfterFunc(d, func() { s.on.Rebuild() })`:                        1,
		`frame.OnWindowEvent(e, func(*E) { s.on.Fit(1, 2) })`:                 1,
		`s.asked.Ask(func(ctx C) func() { s.on.Say("x"); return func() {} })`: 1,
		`s.asked.Ask(func(ctx C) func() { return func() { s.slot.Fill() } })`: 0,
		// A function that is handed back to anybody else runs where they are.
		`go func() { change()() }()`: 1,
		`go func() { run(func() func() { return func() { s.slot.Fill() } }) }()`:                     1,
		`s.asked.Ask(func(ctx C) func() { run(func() func() { return func() { s.slot.Fill() } }) })`: 1,
		`go func() { n := work(); s.on.Post(func() { s.number = n; helper() }) }()`:                  0,
		`time.AfterFunc(d, func() { s.on.Post(s.slot.late) })`:                                       0,
		`s.slot.Fill()`:          0,
		`go func() { asks() }()`: 0,
	} {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "planted.go", "package p\nfunc f(s *S) { "+body+" }\nfunc helper() { slot.Swap() }\nfunc asks() { on.Post(func() { slot.Swap() }) }\n"+
			"func change() func() { return func() { slot.Swap() } }\nfunc (s *S) Post(do func()) { slot.Swap() }\n", 0)
		if err != nil {
			t.Fatalf("the planted code does not parse: %v\n%s", err, body)
		}
		touches := rule.touchers([]*ast.File{file})
		got := 0
		for _, off := range rule.offThreadBodies(file) {
			got += len(rule.crossings(fset, "planted.go", off, touches))
		}
		if got != wrong {
			t.Errorf("%d crossing(s) seen where %d were planted: %s", got, wrong, body)
		}
	}
}

func (rule threadRule) check(t *testing.T) {
	var found []string
	bodies := 0

	for _, p := range packages(t) {
		if !rule.covers(p.rel) {
			continue
		}
		for _, path := range p.files {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatalf("parsing %s: %v", path, err)
			}
			rel := relative(t, path)
			touches := rule.touchers([]*ast.File{file})

			for _, off := range rule.offThreadBodies(file) {
				bodies++
				found = append(found, rule.crossings(fset, rel, off, touches)...)
			}
		}
	}

	// A rule nobody breaks because nobody does the thing any more is a rule
	// that has stopped being checked. Removing the goroutine would leave this
	// green while proving nothing, so the count is asserted too.
	if bodies == 0 {
		t.Fatal("no off thread body was examined - this guard would pass without checking anything. " +
			"If the window genuinely no longer works in the background, delete this guard and say so in docs/OBSERVATIONS.md")
	}

	if len(found) > 0 {
		sort.Strings(found)
		t.Errorf("%d place(s) change the screen from a worker without handing the change to the thread of the window:\n  %s\n\n%s",
			len(found), strings.Join(found, "\n  "), rule.say)
	}
	t.Logf("%d off thread body(s) examined, every screen change handed over", bodies)
}

func relative(t *testing.T, path string) string {
	t.Helper()
	rel, err := filepath.Rel(repoRoot(t), path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

// touchers is every function of these files that reaches the screen, whether
// it does so itself or through another one of ours.
//
// Worked out to a fixed point rather than one level deep, because one level is
// bypassed by writing a helper. A worker calling runFinished, which calls
// setRunning, which disables a button, is the same crossing three names further
// away.
func (rule threadRule) touchers(files []*ast.File) map[string]bool {
	direct := map[string]bool{}
	calls := map[string][]string{}

	var decls []ast.Decl
	for _, file := range files {
		decls = append(decls, file.Decls...)
	}
	for _, decl := range decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		name := fn.Name.Name
		over := rule.allHandedOver(fn.Body)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if n == nil || over[n] {
				return true
			}
			if rule.touches(n) {
				direct[name] = true
			}
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := call.Fun.(*ast.Ident); ok {
					calls[name] = append(calls[name], id.Name)
				}
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && !rule.across(sel) {
					calls[name] = append(calls[name], sel.Sel.Name)
				}
			}
			return true
		})
	}

	for changed := true; changed; {
		changed = false
		for name, called := range calls {
			if direct[name] {
				continue
			}
			for _, c := range called {
				if direct[c] {
					direct[name] = true
					changed = true
					break
				}
			}
		}
	}
	return direct
}

// touches reports whether one node changes what is on screen.
func (rule threadRule) touches(n ast.Node) bool {
	switch v := n.(type) {
	case *ast.CallExpr:
		sel, ok := v.Fun.(*ast.SelectorExpr)
		return ok && rule.calls(sel.Sel.Name) && !rule.across(sel)
	case *ast.AssignStmt:
		for _, lhs := range v.Lhs {
			if sel, ok := lhs.(*ast.SelectorExpr); ok && rule.writes(sel.Sel.Name) {
				return true
			}
		}
	}
	return false
}

// calledBeside are the calls that run what they are given beside the thread of
// the window: a timer, the system telling the frame something, and Ask of
// jobs.Latest, which runs the question and hands the answer back itself.
var calledBeside = map[string]bool{"AfterFunc": true, "OnWindowEvent": true, "RegisterHook": true, "Ask": true}

// offThreadBodies are the function bodies that do not run on the interface
// thread: the body of a goroutine, what a call of the list above is given, and
// the callback the engine reports progress through, which it calls from the
// goroutine doing the writing.
func (rule threadRule) offThreadBodies(file *ast.File) []offThread {
	var out []offThread
	ast.Inspect(file, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.GoStmt:
			if lit, ok := v.Call.Fun.(*ast.FuncLit); ok {
				out = append(out, offThread{body: lit.Body})
			}
		case *ast.CallExpr:
			if sel, ok := v.Fun.(*ast.SelectorExpr); ok && calledBeside[sel.Sel.Name] && len(v.Args) > 0 {
				if lit, ok := v.Args[len(v.Args)-1].(*ast.FuncLit); ok {
					out = append(out, offThread{lit.Body, sel.Sel.Name == rule.answers})
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range v.Lhs {
				sel, ok := lhs.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "OnProgress" || i >= len(v.Rhs) {
					continue
				}
				if lit, ok := v.Rhs[i].(*ast.FuncLit); ok {
					out = append(out, offThread{body: lit.Body})
				}
			}
		}
		return true
	})
	return out
}

// offThread is one such body. When it answers, the function it ends with runs on
// the thread.
type offThread struct {
	body    *ast.BlockStmt
	answers bool
}

// crossings walks one off thread body and reports every change to the screen
// that is not handed over.
func (rule threadRule) crossings(fset *token.FileSet, rel string, off offThread, touches map[string]bool) []string {
	var out []string

	safe := rule.allHandedOver(off.body)
	if off.answers {
		markAnswers(off.body, safe)
	}

	ast.Inspect(off.body, func(n ast.Node) bool {
		if n == nil || safe[n] {
			return true
		}
		what := ""
		switch {
		case rule.touches(n):
			what = "changes the screen"
		default:
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			// The way across is no crossing, also in the file that defines it.
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && rule.across(sel) {
				return true
			}
			name := calledName(call)
			if name == "" || !touches[name] {
				return true
			}
			what = "calls " + name + ", which changes the screen"
		}
		out = append(out, fmt.Sprintf("%s:%d %s", rel, fset.Position(n.Pos()).Line, what))
		return true
	})
	return out
}

// allHandedOver is everything in the closures that run on the interface thread,
// so what is inside them is allowed. Collected first, because a walk meets the
// inner nodes before it can know which closure they sit in.
func (rule threadRule) allHandedOver(body *ast.BlockStmt) map[ast.Node]bool {
	safe := map[ast.Node]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if over, ok := call.Args[0].(*ast.FuncLit); ok && rule.across(sel) {
			markAll(over.Body, safe)
		}
		if asked, ok := call.Args[len(call.Args)-1].(*ast.FuncLit); ok && sel.Sel.Name == rule.answers {
			markAnswers(asked.Body, safe)
		}
		return true
	})
	return safe
}

func markAll(body *ast.BlockStmt, safe map[ast.Node]bool) {
	ast.Inspect(body, func(n ast.Node) bool {
		safe[n] = true
		return true
	})
}

// markAnswers marks the functions a body itself hands back. One that is handed back
// by a function inside it goes to whoever called that.
func markAnswers(body *ast.BlockStmt, safe map[ast.Node]bool) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			for _, result := range v.Results {
				if lit, ok := result.(*ast.FuncLit); ok {
					markAll(lit.Body, safe)
				}
			}
		}
		return true
	})
}

func calledName(call *ast.CallExpr) string {
	switch fn := call.Fun.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	}
	return ""
}
