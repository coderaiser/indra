package apply_remove_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_indra/apply_remove"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("indra/apply-remove", apply_remove.Plugin{})

func TestApplyRemove(t *testing.T) {
	Test(t, "indra/apply-remove: report: apply-remove", func(t *T) {
		t.Report("apply-remove", "use Remove from operator")
		t.End()
	})

	Test(t, "indra/apply-remove: transform: apply-remove", func(t *T) {
		t.Transform("apply-remove")
		t.End()
	})

	Test(t, "indra/apply-remove: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})

	Test(t, "indra/apply-remove: report: any-name", func(t *T) {
		t.Report("any-name", "use Remove from operator")
		t.End()
	})

	Test(t, "indra/apply-remove: transform: any-name", func(t *T) {
		t.Transform("any-name")
		t.End()
	})
}
