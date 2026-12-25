package add_missing_colon_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/add_missing_colon"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/add-missing-colon", add_missing_colon.Plugin{})

func TestAddMissingColon(t *testing.T) {
	Test(t, "type-checker/add-missing-colon: report: add-missing-colon", func(t *T) {
		t.Report("add-missing-colon", "Add missing colon: '+ -> Ident' -> '+: -> Ident'")
		t.End()
	})

	Test(t, "type-checker/add-missing-colon: transform: add-missing-colon", func(t *T) {
		t.Transform("add-missing-colon")
		t.End()
	})

	Test(t, "type-checker/add-missing-colon: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
