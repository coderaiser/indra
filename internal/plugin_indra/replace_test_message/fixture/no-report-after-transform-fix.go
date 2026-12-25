//go:build ignore

package fixture

import . "coderaiser/indra/internal/test"

var Test = CreateTest("x", nil)

func f(t *testing.T) {
	Test(t, "x: no report after transform", func(t *T) {
		t.NoReportAfterTransform("x")
		t.End()
	})
}
