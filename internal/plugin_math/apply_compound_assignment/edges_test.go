package apply_compound_assignment_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_math/apply_compound_assignment"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("math/apply-compound-assignment", apply_compound_assignment.Plugin{})

	edge(t, "math/apply-compound-assignment: transform: edge 1", func(t *T) {
		t.TransformCode(`package p

func f() {
	x = x - 1
}
`, `package p

func f() {
	x--
}
`)
		t.End()
	})
}
