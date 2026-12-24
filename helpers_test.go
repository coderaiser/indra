package indra_test

import (
	"go/ast"
	"go/parser"
	"go/token"
)

func parseDecl(src string) ast.Decl {
	file, _ := parser.ParseFile(token.NewFileSet(), "", "package p\n"+src, 0)
	return file.Decls[0]
}
