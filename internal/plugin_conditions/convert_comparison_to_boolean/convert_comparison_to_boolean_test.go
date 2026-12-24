package convert_comparison_to_boolean_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/convert_comparison_to_boolean"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("conditions/convert-comparison-to-boolean", convert_comparison_to_boolean.Plugin{})

func TestConvertComparisonToBoolean(t *testing.T) {
	Test(t, "conditions/convert-comparison-to-boolean: report: convert-comparison-to-boolean", func(t *T) {
		t.Report("convert-comparison-to-boolean", "convert comparison to boolean")
		t.End()
	})

	Test(t, "conditions/convert-comparison-to-boolean: transform: convert-comparison-to-boolean", func(t *T) {
		t.Transform("convert-comparison-to-boolean")
		t.End()
	})

	Test(t, "conditions/convert-comparison-to-boolean: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
