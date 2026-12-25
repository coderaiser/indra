package remove_useless_prefix_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	gotypes "go/types"
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_tape/remove_useless_prefix"
	"coderaiser/indra/types"
)

func TestPackageNames(t *testing.T) {
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "a.go", "package p\n\nimport tape \"github.com/coderaiser/go-tape\"\n\nfunc f() {\n\ttape.Test(nil, \"\", nil)\n}\n", 0)
	sibling, _ := parser.ParseFile(fset, "b.go", "package p\n\nvar Test = 1\n\nfunc g() {\n\tlocal := 1\n\t_ = local\n}\n", 0)
	info := &gotypes.Info{Defs: map[*ast.Ident]gotypes.Object{}}
	checker := gotypes.Config{Error: func(error) {}}
	_, _ = checker.Check("p", fset, []*ast.File{file, sibling}, info)
	path := types.Path{Node: file, Fset: fset, Info: func() *gotypes.Info { return info }}
	pushed := 0
	remove_useless_prefix.Plugin{}.Traverse()["*ast.File"](path, func(types.Path) { pushed++ })

	tape.Test(t, "tape/remove-useless-prefix: a name of the package is a collision", func(t *tape.T) {
		t.Equal(pushed, 0)
		t.End()
	})
}

func TestWithoutTypes(t *testing.T) {
	file, _ := parser.ParseFile(token.NewFileSet(), "a.go", "package p\n\nimport tape \"github.com/coderaiser/go-tape\"\n\nfunc f() {\n\ttape.Test(nil, \"\", nil)\n}\n", 0)
	pushed := 0
	remove_useless_prefix.Plugin{}.Traverse()["*ast.File"](types.Path{Node: file}, func(types.Path) { pushed++ })

	tape.Test(t, "tape/remove-useless-prefix: works without types", func(t *tape.T) {
		t.Equal(pushed, 1)
		t.End()
	})
}
