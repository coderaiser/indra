package add_missing_arrow_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/add_missing_arrow"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/add-missing-arrow", add_missing_arrow.Plugin{})

func TestAddMissingArrow(t *testing.T) {
	Test(t, "type-checker/add-missing-arrow: report: add-missing-arrow", func(t *T) {
		t.Report("add-missing-arrow", "Add missing arrow: '+: Ident' -> '+: -> Ident'")
		t.End()
	})

	Test(t, "type-checker/add-missing-arrow: transform: add-missing-arrow", func(t *T) {
		t.Transform("add-missing-arrow")
		t.End()
	})

	Test(t, "type-checker/add-missing-arrow: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
