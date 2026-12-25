package apply_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/apply"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("apply", apply.Plugin{})

func TestApply(t *testing.T) {
	Test(t, "apply: report: apply", func(t *T) {
		t.Report("apply", "Apply type checker to 'isA'")
		t.End()
	})

	Test(t, "apply: transform: apply", func(t *T) {
		t.Transform("apply")
		t.End()
	})

	Test(t, "apply: report: conditions", func(t *T) {
		t.Report("conditions", "Apply type checker to 'isA'")
		t.End()
	})

	Test(t, "apply: transform: conditions", func(t *T) {
		t.Transform("conditions")
		t.End()
	})

	Test(t, "apply: report: chain", func(t *T) {
		t.Report("chain", "Apply type checker to 'isA'")
		t.End()
	})

	Test(t, "apply: transform: chain", func(t *T) {
		t.Transform("chain")
		t.End()
	})

	Test(t, "apply: report: or", func(t *T) {
		t.Report("or", "Apply type checker to 'isA'")
		t.End()
	})

	Test(t, "apply: transform: or", func(t *T) {
		t.Transform("or")
		t.End()
	})

	Test(t, "apply: report: success", func(t *T) {
		t.Report("success", "Apply type checker to 'isA'")
		t.End()
	})

	Test(t, "apply: transform: success", func(t *T) {
		t.Transform("success")
		t.End()
	})

	Test(t, "apply: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})

	Test(t, "apply: transform: negated", func(t *T) {
		t.Transform("negated")
		t.End()
	})
}
