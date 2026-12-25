//go:build ignore

package fixture

import . "coderaiser/indra/internal/test"

var Test = CreateTest("x", nil)

func f(t *testing.T) {
	Test(t, "x: report", func(t *T) {
		t.NoTransform("x")
		t.End()
	})
}
