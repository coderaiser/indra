package convert_to_create_type_checker_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/convert_to_create_type_checker"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("type-checker/convert-to-create-type-checker", convert_to_create_type_checker.Plugin{})

func TestConvertToCreateTypeChecker(t *testing.T) {
	Test(t, "type-checker/convert-to-create-type-checker: report: convert-to-create-type-checker", func(t *T) {
		t.Report("convert-to-create-type-checker", "use CreateTypeChecker")
		t.End()
	})

	Test(t, "type-checker/convert-to-create-type-checker: transform: convert-to-create-type-checker", func(t *T) {
		t.Transform("convert-to-create-type-checker")
		t.End()
	})

	Test(t, "type-checker/convert-to-create-type-checker: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
