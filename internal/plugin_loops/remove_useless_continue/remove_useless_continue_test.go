package remove_useless_continue_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_loops/remove_useless_continue"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("loops/remove-useless-continue", remove_useless_continue.Plugin{})

func TestRemoveUselessContinue(t *testing.T) {
	Test(t, "loops/remove-useless-continue: report: remove-useless-continue", func(t *T) {
		t.Report("remove-useless-continue", "remove useless continue")
		t.End()
	})

	Test(t, "loops/remove-useless-continue: transform: remove-useless-continue", func(t *T) {
		t.Transform("remove-useless-continue")
		t.End()
	})

	Test(t, "loops/remove-useless-continue: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
