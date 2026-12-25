package remove_trailing_spaces_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/remove_trailing_spaces"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/remove-trailing-spaces", remove_trailing_spaces.Plugin{})

func TestRemoveTrailingSpaces(t *testing.T) {
	Test(t, "type-checker/remove-trailing-spaces: report: remove-trailing-spaces", func(t *T) {
		t.Report("remove-trailing-spaces", "Avoid trailing spaces: '+: -> Ident ' -> '+: -> Ident'")
		t.End()
	})

	Test(t, "type-checker/remove-trailing-spaces: transform: remove-trailing-spaces", func(t *T) {
		t.Transform("remove-trailing-spaces")
		t.End()
	})

	Test(t, "type-checker/remove-trailing-spaces: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
