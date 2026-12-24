package remove_unreachable_code_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_code/remove_unreachable_code"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("code/remove-unreachable-code", remove_unreachable_code.Plugin{})

func TestRemoveUnreachableCode(t *testing.T) {
	Test(t, "code/remove-unreachable-code: report: remove-unreachable-code", func(t *T) {
		t.Report("remove-unreachable-code", "remove unreachable code")
		t.End()
	})

	Test(t, "code/remove-unreachable-code: transform: remove-unreachable-code", func(t *T) {
		t.Transform("remove-unreachable-code")
		t.End()
	})

	Test(t, "code/remove-unreachable-code: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
