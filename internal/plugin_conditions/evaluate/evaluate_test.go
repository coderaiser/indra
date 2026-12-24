package evaluate_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/evaluate"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("conditions/evaluate", evaluate.Plugin{})

func TestEvaluate(t *testing.T) {
	Test(t, "conditions/evaluate: report: evaluate", func(t *T) {
		t.Report("evaluate", "evaluate constant condition")
		t.End()
	})

	Test(t, "conditions/evaluate: transform: evaluate", func(t *T) {
		t.Transform("evaluate")
		t.End()
	})

	Test(t, "conditions/evaluate: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})

	Test(t, "conditions/evaluate: no report: keep-2", func(t *T) {
		t.NoReport("keep-2")
		t.End()
	})
}
