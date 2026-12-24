package convert_for_length_to_range_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_loops/convert_for_length_to_range"
	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("loops/convert-for-length-to-range", convert_for_length_to_range.Plugin{})

func TestConvertForLengthToRange(t *testing.T) {
	Test(t, "loops/convert-for-length-to-range: report: convert-for-length-to-range", func(t *T) {
		t.Report("convert-for-length-to-range", "use range over the collection")
		t.End()
	})

	Test(t, "loops/convert-for-length-to-range: transform: convert-for-length-to-range", func(t *T) {
		t.Transform("convert-for-length-to-range")
		t.End()
	})

	Test(t, "loops/convert-for-length-to-range: no report: keep-1", func(t *T) {
		t.NoReport("keep-1")
		t.End()
	})

	Test(t, "loops/convert-for-length-to-range: no report: keep-2", func(t *T) {
		t.NoReport("keep-2")
		t.End()
	})
}
