package remove_useless_success_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/remove_useless_success"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/remove-useless-success", remove_useless_success.Plugin{})

func TestRemoveUselessSuccess(t *testing.T) {
	Test(t, "type-checker/remove-useless-success: report: remove-useless-success", func(t *T) {
		t.Report("remove-useless-success", "'-: -> !Ident' -> '+: -> Ident'")
		t.End()
	})

	Test(t, "type-checker/remove-useless-success: transform: remove-useless-success", func(t *T) {
		t.Transform("remove-useless-success")
		t.End()
	})

	Test(t, "type-checker/remove-useless-success: transform: negated", func(t *T) {
		t.Transform("negated")
		t.End()
	})

	Test(t, "type-checker/remove-useless-success: transform: boolean", func(t *T) {
		t.Transform("boolean")
		t.End()
	})

	Test(t, "type-checker/remove-useless-success: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})

	Test(t, "type-checker/remove-useless-success: remove-useless-success: transform: function", func(t *T) {
		t.Transform("function")
		t.End()
	})

	Test(t, "type-checker/remove-useless-success: remove-useless-success: transform: negated-function", func(t *T) {
		t.Transform("negated-function")
		t.End()
	})

	Test(t, "type-checker/remove-useless-success: remove-useless-success: transform: comparison", func(t *T) {
		t.Transform("comparison")
		t.End()
	})

	Test(t, "type-checker/remove-useless-success: remove-useless-success: no report: unmergeable", func(t *T) {
		t.NoReport("unmergeable")
		t.End()
	})
}
