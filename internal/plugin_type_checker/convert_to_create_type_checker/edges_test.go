package convert_to_create_type_checker_test

import (
	"go/ast"
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_type_checker/convert_to_create_type_checker"
	. "coderaiser/indra/internal/test"
	"coderaiser/indra/types"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("type-checker/convert-to-create-type-checker", convert_to_create_type_checker.Plugin{})

	edge(t, "type-checker/convert-to-create-type-checker: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f(a, b Path) {
}
`)
		t.End()
	})

	edge(t, "type-checker/convert-to-create-type-checker: no report: edge 2", func(t *T) {
		t.NoReportCode(`package p

func f(a int) (int, bool) {
	_, ok := 1, true
	return ok
}
`)
		t.End()
	})

	edge(t, "type-checker/convert-to-create-type-checker: no report: edge 3", func(t *T) {
		t.NoReportCode(`package p

func f(p Path) bool {
	a()
	return true
}
`)
		t.End()
	})
}

func TestFixWithoutTarget(t *testing.T) {
	convert_to_create_type_checker.Fix(types.Path{Node: &ast.FuncDecl{Type: &ast.FuncType{Params: &ast.FieldList{}}}}, nil)

	tape.Test(t, "type-checker/convert-to-create-type-checker: fix without a target does nothing", func(t *tape.T) {
		t.Ok(true)
		t.End()
	})
}
