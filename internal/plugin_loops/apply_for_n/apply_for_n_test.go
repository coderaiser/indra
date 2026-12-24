package apply_for_n_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_loops/apply_for_n"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("loops/apply-for-n", apply_for_n.Plugin{})

func TestApplyForN(t *testing.T) {
	Test(t, "loops/apply-for-n: report: apply-for-n", func(t *T) {
		t.Report("apply-for-n", "use range over an integer")
		t.End()
	})

	Test(t, "loops/apply-for-n: transform: apply-for-n", func(t *T) {
		t.Transform("apply-for-n")
		t.End()
	})

	Test(t, "loops/apply-for-n: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
