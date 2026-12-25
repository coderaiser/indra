package apply_comparison_order_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/apply_comparison_order"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("conditions/apply-comparison-order", apply_comparison_order.Plugin{})

	edge(t, "conditions/apply-comparison-order: report: edge 1", func(t *T) {
		t.ReportCode(`package p

func f() {
	_ = 1 == f()
}
`, "put the constant on the right of a comparison")
		t.End()
	})
}
