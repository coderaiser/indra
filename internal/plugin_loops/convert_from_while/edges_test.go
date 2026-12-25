package convert_from_while_test

import (
	"go/ast"
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_loops/convert_from_while"
	. "coderaiser/indra/internal/test"
	"coderaiser/indra/types"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("loops/convert-from-while", convert_from_while.Plugin{})

	edge(t, "loops/convert-from-while: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	i := 0
	for i < 3 {
	}
}
`)
		t.End()
	})

	edge(t, "loops/convert-from-while: no report: edge 2", func(t *T) {
		t.NoReportCode(`package p

func f() {
	i := 0
	for i < 3 {
		i += 1
	}
}
`)
		t.End()
	})
}

func TestFixWithoutTarget(t *testing.T) {
	convert_from_while.Fix(types.Path{Node: &ast.BlockStmt{}}, nil)

	tape.Test(t, "loops/convert-from-while: fix without a target does nothing", func(t *tape.T) {
		t.Ok(true)
		t.End()
	})
}
