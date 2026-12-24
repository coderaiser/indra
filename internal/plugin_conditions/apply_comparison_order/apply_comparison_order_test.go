package apply_comparison_order_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/apply_comparison_order"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("conditions/apply-comparison-order", apply_comparison_order.Plugin{})

func TestApplyComparisonOrder(t *testing.T) {
	Test(t, "conditions/apply-comparison-order: report: apply-comparison-order", func(t *T) {
		t.Report("apply-comparison-order", "put the constant on the right of a comparison")
		t.End()
	})

	Test(t, "conditions/apply-comparison-order: transform: apply-comparison-order", func(t *T) {
		t.Transform("apply-comparison-order")
		t.End()
	})

	Test(t, "conditions/apply-comparison-order: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
