package apply_replace_with_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_indra/apply_replace_with"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("indra/apply-replace-with", apply_replace_with.Plugin{})

func TestApplyReplaceWith(t *testing.T) {
	Test(t, "indra/apply-replace-with: report: apply-replace-with", func(t *T) {
		t.Report("apply-replace-with", "use ReplaceWith from operator")
		t.End()
	})

	Test(t, "indra/apply-replace-with: transform: apply-replace-with", func(t *T) {
		t.Transform("apply-replace-with")
		t.End()
	})

	Test(t, "indra/apply-replace-with: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})

	Test(t, "indra/apply-replace-with: report: any-name", func(t *T) {
		t.Report("any-name", "use ReplaceWith from operator")
		t.End()
	})

	Test(t, "indra/apply-replace-with: transform: any-name", func(t *T) {
		t.Transform("any-name")
		t.End()
	})
}
