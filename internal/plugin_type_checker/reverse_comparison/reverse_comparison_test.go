package reverse_comparison_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/reverse_comparison"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("reverse-comparison", reverse_comparison.Plugin{})

func TestReverseComparison(t *testing.T) {
	Test(t, "reverse-comparison: report: reverse-comparison", func(t *T) {
		t.Report("reverse-comparison", "Reverse comparison")
		t.End()
	})

	Test(t, "reverse-comparison: transform: reverse-comparison", func(t *T) {
		t.Transform("reverse-comparison")
		t.End()
	})

	Test(t, "reverse-comparison: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
