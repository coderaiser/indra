package check_if_success_possible_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/check_if_success_possible"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/check-if-success-possible", check_if_success_possible.Plugin{})

func TestCheckIfSuccessPossible(t *testing.T) {
	Test(t, "type-checker/check-if-success-possible: report: check-if-success-possible", func(t *T) {
		t.Report("check-if-success-possible", "Success path ('+') is absent in Type Checker, all branches routes to fail ('-')")
		t.End()
	})

	Test(t, "type-checker/check-if-success-possible: no transform: check-if-success-possible", func(t *T) {
		t.NoTransform("check-if-success-possible")
		t.End()
	})

	Test(t, "type-checker/check-if-success-possible: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
