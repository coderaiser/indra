package remove_constant_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/remove_constant"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("conditions/remove-constant", remove_constant.Plugin{})

func TestRemoveConstant(t *testing.T) {
	Test(t, "conditions/remove-constant: report: remove-constant", func(t *T) {
		t.Report("remove-constant", "remove constant condition")
		t.End()
	})

	Test(t, "conditions/remove-constant: transform: remove-constant", func(t *T) {
		t.Transform("remove-constant")
		t.End()
	})

	Test(t, "conditions/remove-constant: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})

	Test(t, "conditions/remove-constant: no report: keep-2", func(t *T) {
		t.NoReport("keep-2")
		t.End()
	})
}
