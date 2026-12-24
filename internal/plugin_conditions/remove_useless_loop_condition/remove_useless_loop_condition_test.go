package remove_useless_loop_condition_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/remove_useless_loop_condition"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("conditions/remove-useless-loop-condition", remove_useless_loop_condition.Plugin{})

func TestRemoveUselessLoopCondition(t *testing.T) {
	Test(t, "conditions/remove-useless-loop-condition: report: remove-useless-loop-condition", func(t *T) {
		t.Report("remove-useless-loop-condition", "remove useless loop condition")
		t.End()
	})

	Test(t, "conditions/remove-useless-loop-condition: transform: remove-useless-loop-condition", func(t *T) {
		t.Transform("remove-useless-loop-condition")
		t.End()
	})

	Test(t, "conditions/remove-useless-loop-condition: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
