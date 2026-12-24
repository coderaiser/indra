package apply_early_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_returns/apply_early"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("return/apply-early", apply_early.Plugin{})

func TestApplyEarly(t *testing.T) {
	Test(t, "return/apply-early: report: apply-early", func(t *T) {
		t.Report("apply-early", "return early instead of assigning in both branches")
		t.End()
	})

	Test(t, "return/apply-early: transform: apply-early", func(t *T) {
		t.Transform("apply-early")
		t.End()
	})

	Test(t, "return/apply-early: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
