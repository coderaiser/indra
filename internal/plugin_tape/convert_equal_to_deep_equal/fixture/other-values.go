//go:build ignore

package fixture

func f() {
	expected := name
	other := []byte("a")
	t.Equal(result, expected)
	t.Equal(result, other)
	t.Equal(result, "a")
}
