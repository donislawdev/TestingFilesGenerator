package guard

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A function shorter than this many words may be written again: four or five
// lines. Below it are the methods an interface asks every type for - each of
// the refusals of a tool says itself in 25 words - and loops where a name
// shared between two packages would cost the reader more than the two copies.
//
// It only goes down, like the ceilings in codeshape_test.go.
const shortEnoughToRepeat = 26

// TestNoFunctionIsWrittenTwice holds that what the program does is written in
// one place.
//
// A copy is right on the day it is made. Then the original learns something and
// the copy does not: the window turned a recipe into targets with a copy of the
// command line's function, the command line's learned to damage a file, and
// version 0.7.0 went out with a window that wrote every damaged file whole.
//
// It compares word for word, with only the names of a function's own variables
// left out, because that is what a copy looks like when it is made. Functions
// that say almost the same thing are for a reader to judge, and
// tools/probes/clones lists them.
func TestNoFunctionIsWrittenTwice(t *testing.T) {
	var all []writtenFunc
	for _, p := range shippedSource(t) {
		for _, path := range p.files {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, functionsOf(t, p.rel+"/"+filepath.Base(path), src)...)
		}
	}
	if len(all) < 1000 {
		t.Fatalf("read %d functions of %d words or more, and this tree holds well over a thousand - the walk is not reading it", len(all), shortEnoughToRepeat)
	}

	for _, places := range writtenTwice(all) {
		t.Errorf("one function is written in %d places:\n    %s\n"+
			"Reason: the day one of them is changed, the others go on doing what it did before.\n"+
			"Keep one, in a package all of them can import, and call it from the rest.",
			len(places), strings.Join(places, "\n    "))
	}
}

// writtenFunc is one function: where it stands and the words it is made of.
type writtenFunc struct {
	place string
	words string
}

// functionsOf is every function of one file that is long enough to count.
func functionsOf(t *testing.T, rel string, src []byte) []writtenFunc {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, rel, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var out []writtenFunc
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		own := ownNames(fn)
		body := src[fset.Position(fn.Body.Pos()).Offset:fset.Position(fn.Body.End()).Offset]
		words := codeWords(body, own)
		if len(words) >= shortEnoughToRepeat {
			out = append(out, writtenFunc{place: rel + " " + nameOf(fn), words: strings.Join(words, " ")})
		}
	}
	return out
}

// nameOf is the name of a function, with the type a method belongs to.
func nameOf(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	kind := fn.Recv.List[0].Type
	if star, ok := kind.(*ast.StarExpr); ok {
		kind = star.X
	}
	if of, ok := kind.(*ast.IndexExpr); ok {
		kind = of.X
	}
	if id, ok := kind.(*ast.Ident); ok {
		return id.Name + "." + fn.Name.Name
	}
	return fn.Name.Name
}

// ownNames is every name a function gives to something of its own: what it
// takes and returns, and what it declares on the way.
func ownNames(fn *ast.FuncDecl) map[string]bool {
	own := map[string]bool{}
	add := func(e ast.Expr) {
		if id, ok := e.(*ast.Ident); ok {
			own[id.Name] = true
		}
	}
	ast.Inspect(fn, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Field:
			for _, id := range n.Names {
				own[id.Name] = true
			}
		case *ast.ValueSpec:
			for _, id := range n.Names {
				own[id.Name] = true
			}
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				for _, e := range n.Lhs {
					add(e)
				}
			}
		case *ast.RangeStmt:
			if n.Tok == token.DEFINE {
				add(n.Key)
				add(n.Value)
			}
		}
		return true
	})
	return own
}

// codeWords is a piece of code as words, without its comments and with the
// function's own names told apart only by the order they first come up in.
func codeWords(src []byte, own map[string]bool) []string {
	var s scanner.Scanner
	fset := token.NewFileSet()
	s.Init(fset.AddFile("", fset.Base(), len(src)), src, nil, 0)
	numbers := map[string]int{}
	var out []string
	last := token.ILLEGAL
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}
		switch {
		case tok == token.SEMICOLON:
			// Where a line ends is layout, whoever wrote the semicolon.
			continue
		case tok == token.IDENT && own[lit] && last != token.PERIOD:
			if _, known := numbers[lit]; !known {
				numbers[lit] = len(numbers)
			}
			out = append(out, "own"+strconv.Itoa(numbers[lit]))
		case tok == token.IDENT || tok.IsLiteral():
			out = append(out, lit)
		default:
			out = append(out, tok.String())
		}
		last = tok
	}
}

// writtenTwice is the places of every function that stands in more than one.
func writtenTwice(all []writtenFunc) [][]string {
	by := map[string][]string{}
	for _, f := range all {
		by[f.words] = append(by[f.words], f.place)
	}
	var out [][]string
	for _, places := range by {
		if len(places) > 1 {
			slices.Sort(places)
			out = append(out, places)
		}
	}
	slices.SortFunc(out, slices.Compare[[]string])
	return out
}

// TestACopyIsSeenUnderOtherNamesAndAnotherFunctionIsNot is the canary of the
// guard above, on functions written here.
func TestACopyIsSeenUnderOtherNamesAndAnotherFunctionIsNot(t *testing.T) {
	const original = `package a
func (s *store) sum(rows []row) (int64, error) {
	var total int64
	for i, r := range rows {
		if r.Bytes < 0 {
			return 0, fmt.Errorf("row %d says %d bytes", i, r.Bytes)
		}
		total += r.Bytes // what it came to
	}
	return total, s.Err()
}`
	read := func(name, code string) []writtenFunc { return functionsOf(t, name, []byte(code)) }
	copied := strings.NewReplacer("rows", "lines", "total", "all", "i, r", "n, line", "i, r.", "n, line.", "r.Bytes", "line.Bytes",
		"s *store", "k keeper", "s.Err", "k.Err", "sum", "added", " // what it came to", "").Replace(original)
	for _, c := range []struct {
		what, code string
		want       int
	}{
		{"the same function under other names", copied, 1},
		{"the same function saying another sentence", strings.Replace(original, "row %d says", "line %d says", 1), 0},
		{"the same function reading another field", strings.ReplaceAll(original, "r.Bytes", "r.Lines"), 0},
		{"two of its own names the other way round", strings.Replace(original, "i, r.Bytes)", "r, i)", 1), 0},
	} {
		if c.code == original {
			t.Fatalf("%s: nothing was changed", c.what)
		}
		got := writtenTwice(append(read("a.go", original), read("b.go", c.code)...))
		if len(got) != c.want {
			t.Errorf("%s: found %v, and %d was planted", c.what, got, c.want)
		}
	}
}
