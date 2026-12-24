package remove_same_values_condition_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/remove_same_values_condition"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("conditions/remove-same-values-condition", remove_same_values_condition.Plugin{})

func TestRemoveSameValuesCondition(t *testing.T) {
	Test(t, "conditions/remove-same-values-condition: report: remove-same-values-condition", func(t *T) {
		t.Report("remove-same-values-condition", "remove condition that checks the assigned value")
		t.End()
	})

	Test(t, "conditions/remove-same-values-condition: transform: remove-same-values-condition", func(t *T) {
		t.Transform("remove-same-values-condition")
		t.End()
	})

	Test(t, "conditions/remove-same-values-condition: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
