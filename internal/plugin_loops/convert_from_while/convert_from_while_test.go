package convert_from_while_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_loops/convert_from_while"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("loops/convert-from-while", convert_from_while.Plugin{})

func TestConvertFromWhile(t *testing.T) {
	Test(t, "loops/convert-from-while: report: convert-from-while", func(t *T) {
		t.Report("convert-from-while", "move the counter into the for statement")
		t.End()
	})

	Test(t, "loops/convert-from-while: transform: convert-from-while", func(t *T) {
		t.Transform("convert-from-while")
		t.End()
	})

	Test(t, "loops/convert-from-while: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})
}
