package merge_duplicate_functions_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_code/merge_duplicate_functions"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("code/merge-duplicate-functions", merge_duplicate_functions.Plugin{})

func TestMergeDuplicateFunctions(t *testing.T) {
	Test(t, "code/merge-duplicate-functions: report: merge-duplicate-functions", func(t *T) {
		t.Report("merge-duplicate-functions", "merge duplicate functions")
		t.End()
	})

	Test(t, "code/merge-duplicate-functions: transform: merge-duplicate-functions", func(t *T) {
		t.Transform("merge-duplicate-functions")
		t.End()
	})

	Test(t, "code/merge-duplicate-functions: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
