package convert_for_length_to_range_test

import (
	"testing"

	"coderaiser/indra/internal/plugin_loops/convert_for_length_to_range"
	. "coderaiser/indra/internal/test"
)

func TestEdges(t *testing.T) {
	edge := CreateTest("loops/convert-for-length-to-range", convert_for_length_to_range.Plugin{})

	edge(t, "loops/convert-for-length-to-range: no report: edge 1", func(t *T) {
		t.NoReportCode(`package p

func f() {
	for i := 0; i > 3; i-- {
	}
}
`)
		t.End()
	})

	edge(t, "loops/convert-for-length-to-range: no report: edge 2", func(t *T) {
		t.NoReportCode(`package p

func f() {
	for i := 1; i < 3; i++ {
	}
}
`)
		t.End()
	})

	edge(t, "loops/convert-for-length-to-range: no report: edge 3", func(t *T) {
		t.NoReportCode(`package p

func f() {
	for i := 0; i < g(a, b); i++ {
	}
}
`)
		t.End()
	})

	edge(t, "loops/convert-for-length-to-range: no report: edge 4", func(t *T) {
		t.NoReportCode(`package p

func f() {
	for i := 0; i < n; i++ {
	}
}
`)
		t.End()
	})

	edge(t, "loops/convert-for-length-to-range: no report: edge 5", func(t *T) {
		t.NoReportCode(`package p

func f() {
	for i := 0; i < len(x); i++ {
	}
}
`)
		t.End()
	})
}
