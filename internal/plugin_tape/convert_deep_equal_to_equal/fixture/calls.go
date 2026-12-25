//go:build ignore

package fixture

func f() {
	joined := strings.Join(parts, "")
	var declared = "a"
	t.DeepEqual(a, int64(1))
	t.DeepEqual(a, fmt.Sprintf("a%s", b))
	t.DeepEqual(a, montag(`a`))
	t.DeepEqual(a, joined)
	t.DeepEqual(a, declared)
}
