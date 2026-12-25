package remove_constant_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/remove_constant"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("conditions/remove-constant", remove_constant.Plugin{})

	edge(t, "conditions/remove-constant: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	if false {
	} else {
		a := 1
		_ = a
	}
}
`)
		t.End()
	})

	edge(t, "conditions/remove-constant: transform: edge 1", func(t *T) {
		t.TransformCode(`package p

func f() {
	if false {
		a()
	} else {
		b()
	}
}
`, `package p

func f() {
	b()
}
`)
		t.End()
	})

	edge(t, "conditions/remove-constant: transform: edge 2", func(t *T) {
		t.TransformCode(`package p

func f() {
	if false {
		a()
	} else if x {
		b()
	}
}
`, `package p

func f() {
	if x {
		b()
	}
}
`)
		t.End()
	})
}
