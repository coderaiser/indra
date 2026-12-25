//go:build ignore

package fixture

func f(t *testing.T) {
	Test(t, "x: report", func(t *T) {
		t.ComparePlaces("x", nil)
	})
}
