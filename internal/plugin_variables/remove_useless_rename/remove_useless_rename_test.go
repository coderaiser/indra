package remove_useless_rename_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_variables/remove_useless_rename"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("variables/remove-useless-rename", remove_useless_rename.Plugin{})

func TestRemoveUselessRename(t *testing.T) {
	Test(t, "variables/remove-useless-rename: report: remove-useless-rename", func(t *T) {
		t.Report("remove-useless-rename", "remove useless import rename")
		t.End()
	})

	Test(t, "variables/remove-useless-rename: transform: remove-useless-rename", func(t *T) {
		t.Transform("remove-useless-rename")
		t.End()
	})

	Test(t, "variables/remove-useless-rename: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
