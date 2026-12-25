package add_missing_spaces_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/add_missing_spaces"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/add-missing-spaces", add_missing_spaces.Plugin{})

func TestAddMissingSpaces(t *testing.T) {
	Test(t, "type-checker/add-missing-spaces: report: add-missing-spaces", func(t *T) {
		t.Report("add-missing-spaces", "Add missing spaces: '+:Name->Ident' -> '+: Name -> Ident'")
		t.End()
	})

	Test(t, "type-checker/add-missing-spaces: transform: add-missing-spaces", func(t *T) {
		t.Transform("add-missing-spaces")
		t.End()
	})

	Test(t, "type-checker/add-missing-spaces: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
