package remove_useless_duplicates_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_variables/remove_useless_duplicates"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("variables/remove-useless-duplicates", remove_useless_duplicates.Plugin{})

func TestRemoveUselessDuplicates(t *testing.T) {
	Test(t, "variables/remove-useless-duplicates: report: remove-useless-duplicates", func(t *T) {
		t.Report("remove-useless-duplicates", "remove duplicate assignment")
		t.End()
	})

	Test(t, "variables/remove-useless-duplicates: transform: remove-useless-duplicates", func(t *T) {
		t.Transform("remove-useless-duplicates")
		t.End()
	})

	Test(t, "variables/remove-useless-duplicates: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
