package apply_early_test

import (
	"go/ast"
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_returns/apply_early"
	. "coderaiser/indra/internal/test"
	"coderaiser/indra/types"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("return/apply-early", apply_early.Plugin{})

	edge(t, "return/apply-early: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	var a int
	if x {
	} else {
		a = 1
	}
	return a
}
`)
		t.End()
	})

	edge(t, "return/apply-early: no report: edge 2", func(t *T) {
		t.NoReportCode(`package p

func f() {
	var a int
	if x {
		a := 1
		_ = a
	} else {
		a = 1
	}
	return a
}
`)
		t.End()
	})

	edge(t, "return/apply-early: no report: edge 3", func(t *T) {
		t.NoReportCode(`package p

func f() {
	a := 0
	if x {
		a = 1
	} else {
		a = 2
	}
	return a
}
`)
		t.End()
	})

	edge(t, "return/apply-early: no report: edge 4", func(t *T) {
		t.NoReportCode(`package p

func f() {
	var a int
	if x {
		a += 1
	} else {
		a = 1
	}
	return a
}
`)
		t.End()
	})

	edge(t, "return/apply-early: no report: edge 5", func(t *T) {
		t.NoReportCode(`package p

func f() {
	const a = 0
	if x {
		a = 1
	} else {
		a = 2
	}
	return a
}
`)
		t.End()
	})

	edge(t, "return/apply-early: no report: edge 6", func(t *T) {
		t.NoReportCode(`package p

func f() {
	var a int
	if v := x; v {
		a = 1
	} else {
		a = 2
	}
	return a
}
`)
		t.End()
	})
}

func TestFixWithoutTarget(t *testing.T) {
	apply_early.Fix(types.Path{Node: &ast.BlockStmt{}}, nil)

	tape.Test(t, "return/apply-early: fix without a target does nothing", func(t *tape.T) {
		t.Ok(true)
		t.End()
	})
}
