package apply_insert_after_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_indra/apply_insert_after"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("indra/apply-insert-after", apply_insert_after.Plugin{})

func TestApplyInsertAfter(t *testing.T) {
	Test(t, "indra/apply-insert-after: report: apply-insert-after", func(t *T) {
		t.Report("apply-insert-after", "use InsertAfter from operator")
		t.End()
	})

	Test(t, "indra/apply-insert-after: transform: apply-insert-after", func(t *T) {
		t.Transform("apply-insert-after")
		t.End()
	})

	Test(t, "indra/apply-insert-after: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})

	Test(t, "indra/apply-insert-after: report: any-name", func(t *T) {
		t.Report("any-name", "use InsertAfter from operator")
		t.End()
	})

	Test(t, "indra/apply-insert-after: transform: any-name", func(t *T) {
		t.Transform("any-name")
		t.End()
	})
}
