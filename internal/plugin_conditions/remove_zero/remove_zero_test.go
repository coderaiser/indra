package remove_zero_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_conditions/remove_zero"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("conditions/remove-zero", remove_zero.Plugin{})

func TestRemoveZero(t *testing.T) {
	Test(t, "conditions/remove-zero: report: remove-zero", func(t *T) {
		t.Report("remove-zero", "remove useless zero")
		t.End()
	})

	Test(t, "conditions/remove-zero: transform: remove-zero", func(t *T) {
		t.Transform("remove-zero")
		t.End()
	})

	Test(t, "conditions/remove-zero: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
