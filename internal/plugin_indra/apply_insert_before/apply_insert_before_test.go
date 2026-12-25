package apply_insert_before_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_indra/apply_insert_before"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("indra/apply-insert-before", apply_insert_before.Plugin{})

func TestApplyInsertBefore(t *testing.T) {
	Test(t, "indra/apply-insert-before: report: apply-insert-before", func(t *T) {
		t.Report("apply-insert-before", "use InsertBefore from operator")
		t.End()
	})

	Test(t, "indra/apply-insert-before: transform: apply-insert-before", func(t *T) {
		t.Transform("apply-insert-before")
		t.End()
	})

	Test(t, "indra/apply-insert-before: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})

	Test(t, "indra/apply-insert-before: report: any-name", func(t *T) {
		t.Report("any-name", "use InsertBefore from operator")
		t.End()
	})

	Test(t, "indra/apply-insert-before: transform: any-name", func(t *T) {
		t.Transform("any-name")
		t.End()
	})
}
