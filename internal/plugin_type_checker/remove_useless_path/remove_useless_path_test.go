package remove_useless_path_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/remove_useless_path"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/remove-useless-path", remove_useless_path.Plugin{})

func TestRemoveUselessPath(t *testing.T) {
	Test(t, "type-checker/remove-useless-path: report: remove-useless-path", func(t *T) {
		t.Report("remove-useless-path", "Avoid useless 'path': '+: path.parentPath -> +' -> '+: parentPath -> +'")
		t.End()
	})

	Test(t, "type-checker/remove-useless-path: transform: remove-useless-path", func(t *T) {
		t.Transform("remove-useless-path")
		t.End()
	})

	Test(t, "type-checker/remove-useless-path: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
