package simplify_boolean_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_returns/simplify_boolean"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("return/simplify-boolean", simplify_boolean.Plugin{})

func TestSimplifyBoolean(t *testing.T) {
	Test(t, "return/simplify-boolean: report: simplify-boolean", func(t *T) {
		t.Report("simplify-boolean", "return the condition")
		t.End()
	})

	Test(t, "return/simplify-boolean: transform: simplify-boolean", func(t *T) {
		t.Transform("simplify-boolean")
		t.End()
	})

	Test(t, "return/simplify-boolean: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
