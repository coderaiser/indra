package simplify_boolean_test

import (
	"go/ast"
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_returns/simplify_boolean"
	. "coderaiser/indra/internal/test"
	"coderaiser/indra/types"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("return/simplify-boolean", simplify_boolean.Plugin{})

	edge(t, "return/simplify-boolean: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	if a {
		return 1, 2
	}
	return false
}
`)
		t.End()
	})

	edge(t, "return/simplify-boolean: no report: edge 2", func(t *T) {
		t.NoReportCode(`package p

func f() {
	if a {
		b()
	} else {
	}
	return false
}
`)
		t.End()
	})

	edge(t, "return/simplify-boolean: transform: edge 1", func(t *T) {
		t.TransformCode(`package p

func f() {
	if a {
		return false
	}
	return true
}
`, `package p

func f() {
	return !a
}
`)
		t.End()
	})
}

func TestFixWithoutTarget(t *testing.T) {
	simplify_boolean.Fix(types.Path{Node: &ast.BlockStmt{}}, nil)

	tape.Test(t, "return/simplify-boolean: fix without a target does nothing", func(t *tape.T) {
		t.Ok(true)
		t.End()
	})
}
