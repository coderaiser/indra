package remove_useless_arrow_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/remove_useless_arrow"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/remove-useless-arrow", remove_useless_arrow.Plugin{})

func TestRemoveUselessArrow(t *testing.T) {
	Test(t, "type-checker/remove-useless-arrow: report: remove-useless-arrow", func(t *T) {
		t.Report("remove-useless-arrow", "Remove useless arrow: '+: -> -> Ident' -> '+: -> Ident'")
		t.End()
	})

	Test(t, "type-checker/remove-useless-arrow: transform: remove-useless-arrow", func(t *T) {
		t.Transform("remove-useless-arrow")
		t.End()
	})

	Test(t, "type-checker/remove-useless-arrow: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})

	Test(t, "type-checker/remove-useless-arrow: remove-useless-arrow: transform: comparison", func(t *T) {
		t.Transform("comparison")
		t.End()
	})
}
