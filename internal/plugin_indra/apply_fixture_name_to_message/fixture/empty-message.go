//go:build ignore

package fixture

var Test = x.Create("a")

var Other, Test = create(), CreateTest(name)

func f(t *testing.T) {
	Test(t, "", func(t *T) {
		t.Report("a")
	})
	Test(t, "a: b", func(t *T) {
		t.Report(name)
		t.Report()
	})
}
