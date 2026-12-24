package engine_runner

import (
	"go/parser"
	"go/token"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestDropComments(t *testing.T) {
	src := "package p\n\n// doc\nfunc a() {\n\t// inside\n} // tail\n\n// free\n\n// spec\nvar b, c = 1, 2\n\ntype d int\n"
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "", src, parser.ParseComments)
	before := declarations(file)
	file.Decls = file.Decls[1:]
	dropComments(fset, file, before)

	Test(t, "runner: comments go with a removed declaration", func(t *T) {
		result := len(file.Comments)
		t.Equal(result, 2)
		t.End()
	})
}
