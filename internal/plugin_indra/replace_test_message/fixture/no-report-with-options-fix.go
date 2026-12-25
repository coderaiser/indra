//go:build ignore

package fixture

import . "coderaiser/indra/internal/test"

var Test = CreateTest("x", nil)

func f(t *testing.T) {
	Test(t, "x: no report with options", func(t *T) {
		t.NoReportWithOptions("x", nil)
		t.End()
	})
}
