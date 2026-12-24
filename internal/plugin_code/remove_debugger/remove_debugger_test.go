package remove_debugger_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_code/remove_debugger"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("code/remove-debugger", remove_debugger.Plugin{})

func TestRemoveDebugger(t *testing.T) {
	Test(t, "code/remove-debugger: report: remove-debugger", func(t *T) {
		t.Report("remove-debugger", "remove debug output")
		t.End()
	})

	Test(t, "code/remove-debugger: transform: remove-debugger", func(t *T) {
		t.Transform("remove-debugger")
		t.End()
	})

	Test(t, "code/remove-debugger: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
