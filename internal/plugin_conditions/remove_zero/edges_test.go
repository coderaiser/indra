package remove_zero_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/remove_zero"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("conditions/remove-zero", remove_zero.Plugin{})

	edge(t, "conditions/remove-zero: transform: edge 1", func(t *T) {
		t.TransformCode(`package p

func f() {
	_ = 0 + x
}
`, `package p

func f() {
	_ = x
}
`)
		t.End()
	})
}
