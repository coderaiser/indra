//go:build ignore

package fixture

func f() {
	now := time.Now()
	expected := []byte("a")
	t.DeepEqual(result, now)
	t.DeepEqual(result, expected)
}
