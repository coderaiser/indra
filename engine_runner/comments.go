package engine_runner

import (
	"go/ast"
	"go/token"
	"slices"
)

type declared struct {
	node  ast.Node
	start token.Pos
	end   token.Pos
}

func declarations(file *ast.File) []declared {
	var out []declared
	add := func(node ast.Node, doc *ast.CommentGroup) {
		start := node.Pos()
		if doc != nil {
			start = doc.Pos()
		}
		out = append(out, declared{node: node, start: start, end: node.End()})
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			add(d, d.Doc)
		case *ast.GenDecl:
			add(d, d.Doc)
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.ValueSpec:
					add(s, s.Doc)
				case *ast.TypeSpec:
					add(s, s.Doc)
				}
			}
		}
	}
	return out
}

func dropComments(fset *token.FileSet, file *ast.File, before []declared) {
	present := map[ast.Node]bool{}
	for _, d := range declarations(file) {
		present[d.node] = true
	}
	for _, d := range before {
		if present[d.node] {
			continue
		}
		line := fset.Position(d.end).Line
		file.Comments = slices.DeleteFunc(file.Comments, func(group *ast.CommentGroup) bool {
			inside := group.Pos() >= d.start && group.End() <= d.end
			trailing := group.Pos() >= d.end && fset.Position(group.Pos()).Line == line
			return inside || trailing
		})
	}
}
