package guard

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"
)

// Nothing is deleted from a slice by gluing the halves on either side of it.
//
// append(x[:i], x[i+1:]...) moves the tail down one place and leaves the last
// place of the array holding what stood there, so a list of pointers keeps the
// last one alive until something is written over it - a batch taken off the
// recipe screen, boxes and all (R19 of the stability review). slices.Delete
// clears that place. Asked of the code rather than of a screen, because a
// widget that was ever drawn may be held by the library that drew it, and a
// guard asking whether the batch was let go would be red for a reason that has
// nothing to do with the list.
func TestNothingIsDeletedFromASliceByGluingItsHalves(t *testing.T) {
	root := repoRoot(t)
	read := 0
	var glued []string
	for _, dir := range []string{"internal", "cmd"} {
		walkGo(t, filepath.Join(root, dir), func(path string, file *ast.File) {
			read++
			ast.Inspect(file, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && gluesItsHalves(call) {
					rel, _ := filepath.Rel(root, path)
					glued = append(glued, filepath.ToSlash(rel)+": "+types.ExprString(call))
				}
				return true
			})
		})
	}
	if read < 100 {
		t.Fatalf("read %d Go files, so the walk did not reach the code", read)
	}
	for _, g := range glued {
		t.Errorf("%s - use slices.Delete, which clears the place left at the end", g)
	}
}

// gluesItsHalves is append(x[:i], x[i+1:]...) with the same x on both sides,
// however x and i are spelled.
func gluesItsHalves(call *ast.CallExpr) bool {
	fun, ok := call.Fun.(*ast.Ident)
	if !ok || fun.Name != "append" || !call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return false
	}
	head, ok1 := call.Args[0].(*ast.SliceExpr)
	tail, ok2 := call.Args[1].(*ast.SliceExpr)
	if !ok1 || !ok2 || head.Low != nil || head.High == nil || tail.Low == nil || tail.High != nil {
		return false
	}
	return types.ExprString(head.X) == types.ExprString(tail.X) &&
		types.ExprString(tail.Low) == types.ExprString(head.High)+" + 1"
}
