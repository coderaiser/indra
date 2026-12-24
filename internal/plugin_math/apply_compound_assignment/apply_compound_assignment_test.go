package apply_compound_assignment_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_math/apply_compound_assignment"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("math/apply-compound-assignment", apply_compound_assignment.Plugin{})

func TestApplyCompoundAssignment(t *testing.T) {
	Test(t, "math/apply-compound-assignment: report: apply-compound-assignment", func(t *T) {
		t.Report("apply-compound-assignment", "use compound assignment")
		t.End()
	})

	Test(t, "math/apply-compound-assignment: transform: apply-compound-assignment", func(t *T) {
		t.Transform("apply-compound-assignment")
		t.End()
	})

	Test(t, "math/apply-compound-assignment: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
