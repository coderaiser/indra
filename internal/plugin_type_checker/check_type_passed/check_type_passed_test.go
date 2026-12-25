package check_type_passed_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/check_type_passed"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/check-type-passed", check_type_passed.Plugin{})

func TestCheckTypePassed(t *testing.T) {
	Test(t, "type-checker/check-type-passed: report: check-type-passed", func(t *T) {
		t.Report("check-type-passed", "Unknown type detected: 'WrongType'")
		t.End()
	})

	Test(t, "type-checker/check-type-passed: no transform: check-type-passed", func(t *T) {
		t.NoTransform("check-type-passed")
		t.End()
	})

	Test(t, "type-checker/check-type-passed: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
