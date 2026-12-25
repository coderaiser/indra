package remove_useless_colon_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/remove_useless_colon"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("remove-useless-colon", remove_useless_colon.Plugin{})

func TestRemoveUselessColon(t *testing.T) {
	Test(t, "remove-useless-colon: report: remove-useless-colon", func(t *T) {
		t.Report("remove-useless-colon", `Remove useless colon: '+:' -> '+'`)
		t.End()
	})

	Test(t, "remove-useless-colon: transform: remove-useless-colon", func(t *T) {
		t.Transform("remove-useless-colon")
		t.End()
	})

	Test(t, "remove-useless-colon: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
