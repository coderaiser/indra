package remove_useless_spaces_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/remove_useless_spaces"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/remove-useless-spaces", remove_useless_spaces.Plugin{})

func TestRemoveUselessSpaces(t *testing.T) {
	Test(t, "type-checker/remove-useless-spaces: report: remove-useless-spaces", func(t *T) {
		t.Report("remove-useless-spaces", "Remove useless spaces: '+ : ->  Ident' -> '+: -> Ident'")
		t.End()
	})

	Test(t, "type-checker/remove-useless-spaces: transform: remove-useless-spaces", func(t *T) {
		t.Transform("remove-useless-spaces")
		t.End()
	})

	Test(t, "type-checker/remove-useless-spaces: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
