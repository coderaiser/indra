//go:build ignore

package fixture

import . "coderaiser/indra/internal/test"

var Test = CreateTest("x", nil)

func f(t *testing.T) {
	Test(t, "x: wrong", func(t *T) {
		t.Report("x", "msg")
		t.End()
	})
}
