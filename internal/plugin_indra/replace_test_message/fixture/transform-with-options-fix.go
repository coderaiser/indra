//go:build ignore

package fixture

import . "coderaiser/indra/internal/test"

var Test = CreateTest("x", nil)

func f(t *testing.T) {
	Test(t, "x: transform with options", func(t *T) {
		t.TransformWithOptions("x", nil)
		t.End()
	})
}
