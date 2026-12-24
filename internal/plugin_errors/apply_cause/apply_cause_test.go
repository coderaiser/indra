package apply_cause_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_errors/apply_cause"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("errors/apply-cause", apply_cause.Plugin{})

func TestApplyCause(t *testing.T) {
	Test(t, "errors/apply-cause: report: apply-cause", func(t *T) {
		t.Report("apply-cause", "wrap the error with %w")
		t.End()
	})

	Test(t, "errors/apply-cause: transform: apply-cause", func(t *T) {
		t.Transform("apply-cause")
		t.End()
	})

	Test(t, "errors/apply-cause: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
