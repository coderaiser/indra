package remove_useless_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_returns/remove_useless"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("return/remove-useless", remove_useless.Plugin{})

func TestRemoveUseless(t *testing.T) {
	Test(t, "return/remove-useless: report: remove-useless", func(t *T) {
		t.Report("remove-useless", "remove useless return")
		t.End()
	})

	Test(t, "return/remove-useless: transform: remove-useless", func(t *T) {
		t.Transform("remove-useless")
		t.End()
	})

	Test(t, "return/remove-useless: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
