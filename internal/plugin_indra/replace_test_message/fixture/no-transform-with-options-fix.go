//go:build ignore

package fixture

import . "coderaiser/indra/internal/test"

var Test = CreateTest("x", nil)

func f(t *testing.T) {
	Test(t, "x: no transform with options", func(t *T) {
		t.NoTransformWithOptions("x", nil)
		t.End()
	})
}
