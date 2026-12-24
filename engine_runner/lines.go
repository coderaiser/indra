package engine_runner

import (
	"go/ast"
	"go/token"
	"maps"
	"slices"
)

func tokenLines(fset *token.FileSet, file *ast.File) map[int]bool {
	lines := map[int]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		switch node.(type) {
		case nil, *ast.CommentGroup, *ast.Comment:
			return false
		}
		if node.Pos().IsValid() {
			lines[fset.PositionFor(node.Pos(), false).Line] = true
			lines[fset.PositionFor(node.End()-1, false).Line] = true
		}
		return true
	})
	return lines
}

func collapse(fset *token.FileSet, file *ast.File, before map[int]bool) {
	handle := fset.File(file.Package)
	if handle == nil {
		return
	}
	gone := maps.Clone(before)
	for line := range tokenLines(fset, file) {
		delete(gone, line)
	}
	for _, group := range file.Comments {
		for line := handle.Line(group.Pos()); line <= handle.Line(group.End()); line++ {
			delete(gone, line)
		}
	}
	for _, line := range slices.Backward(slices.Sorted(maps.Keys(gone))) {
		if line < handle.LineCount() {
			handle.MergeLine(line)
		}
	}
}
