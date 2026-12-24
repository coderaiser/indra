package remove_useless_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_variables/remove_useless"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("variables/remove-useless", remove_useless.Plugin{})

func TestRemoveUseless(t *testing.T) {
	Test(t, "variables/remove-useless: report: remove-useless", func(t *T) {
		t.Report("remove-useless", "remove useless variable")
		t.End()
	})

	Test(t, "variables/remove-useless: transform: remove-useless", func(t *T) {
		t.Transform("remove-useless")
		t.End()
	})

	Test(t, "variables/remove-useless: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
