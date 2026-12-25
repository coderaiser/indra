//go:build ignore

package fixture

func f() {
	now := time.Now()
	expected := []byte("a")
	t.Equal(result, now)
	t.Equal(result, expected)
}
