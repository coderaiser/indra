package merge_tuples_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/merge_tuples"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("merge-tuples", merge_tuples.Plugin{})

func TestMergeTuples(t *testing.T) {
	Test(t, "merge-tuples: report: merge-tuples", func(t *T) {
		t.Report("merge-tuples", "Merge tuple of type checker")
		t.End()
	})

	Test(t, "merge-tuples: transform: merge-tuples", func(t *T) {
		t.Transform("merge-tuples")
		t.End()
	})

	Test(t, "merge-tuples: report: forms", func(t *T) {
		t.Report("forms", "Merge tuple of type checker")
		t.End()
	})

	Test(t, "merge-tuples: transform: forms", func(t *T) {
		t.Transform("forms")
		t.End()
	})

	Test(t, "merge-tuples: report: arrow", func(t *T) {
		t.Report("arrow", "Merge tuple of type checker")
		t.End()
	})

	Test(t, "merge-tuples: transform: arrow", func(t *T) {
		t.Transform("arrow")
		t.End()
	})

	Test(t, "merge-tuples: report: negated", func(t *T) {
		t.Report("negated", "Merge tuple of type checker")
		t.End()
	})

	Test(t, "merge-tuples: transform: negated", func(t *T) {
		t.Transform("negated")
		t.End()
	})

	Test(t, "merge-tuples: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
