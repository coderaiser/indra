package add_missing_import_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	gotypes "go/types"
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_declare/add_missing_import"
	. "coderaiser/indra/internal/test"
	"coderaiser/indra/types"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("declare/add-missing-import", add_missing_import.Plugin{})

	edge(t, "declare/add-missing-import: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

import f "fmt"

func g() {
	f.Println()
}
`)
		t.End()
	})

	edge(t, "declare/add-missing-import: no report: edge 2", func(t *T) {
		t.NoReportCode(`package p

func g(strings struct{ a int }) {
	_ = strings.a
}
`)
		t.End()
	})
}

func TestResolvedByTypes(t *testing.T) {
	file, _ := parser.ParseFile(token.NewFileSet(), "", "package p\n\nvar a = strings.b\n", 0)
	info := &gotypes.Info{Uses: map[*ast.Ident]gotypes.Object{}}
	for _, ident := range file.Unresolved {
		info.Uses[ident] = gotypes.Universe.Lookup("nil")
	}
	path := types.Path{Node: file, Info: func() *gotypes.Info { return info }}
	pushed := 0
	add_missing_import.Plugin{}.Traverse()["*ast.File"](path, func(types.Path) { pushed++ })

	tape.Test(t, "declare/add-missing-import: a resolved name is skipped", func(t *tape.T) {
		t.Equal(pushed, 0)
		t.End()
	})
}
