package convert_arrow_to_checker_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_type_checker/convert_arrow_to_checker"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("convert-arrow-to-checker", convert_arrow_to_checker.Plugin{})

func TestConvertArrowToChecker(t *testing.T) {
	Test(t, "convert-arrow-to-checker: report: convert-arrow-to-checker", func(t *T) {
		t.Report("convert-arrow-to-checker", `Convert arrow to checker: '+: Fun', isIdent`)
		t.End()
	})

	Test(t, "convert-arrow-to-checker: transform: convert-arrow-to-checker", func(t *T) {
		t.Transform("convert-arrow-to-checker")
		t.End()
	})

	Test(t, "convert-arrow-to-checker: report: negated", func(t *T) {
		t.Report("negated", `Convert arrow to checker: '-: Args.0 -> !', isIdent`)
		t.End()
	})

	Test(t, "convert-arrow-to-checker: transform: negated", func(t *T) {
		t.Transform("negated")
		t.End()
	})

	Test(t, "convert-arrow-to-checker: report: node-itself", func(t *T) {
		t.Report("node-itself", `Convert arrow to checker: '+', isIdent`)
		t.End()
	})

	Test(t, "convert-arrow-to-checker: transform: node-itself", func(t *T) {
		t.Transform("node-itself")
		t.End()
	})

	Test(t, "convert-arrow-to-checker: no report: keep", func(t *T) {
		t.NoReport("keep")
		t.End()
	})
}
