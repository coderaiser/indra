package remove_useless_not_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/remove_useless_not"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/remove-useless-not", remove_useless_not.Plugin{})

func TestRemoveUselessNot(t *testing.T) {
	Test(t, "type-checker/remove-useless-not: report: remove-useless-not", func(t *T) {
		t.Report("remove-useless-not", "Avoid useless '!': '+: -> !+' -> '+: -> -'")
		t.End()
	})

	Test(t, "type-checker/remove-useless-not: transform: remove-useless-not", func(t *T) {
		t.Transform("remove-useless-not")
		t.End()
	})

	Test(t, "type-checker/remove-useless-not: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
