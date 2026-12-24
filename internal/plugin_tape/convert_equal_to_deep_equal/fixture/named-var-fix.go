//go:build ignore

package fixture

import "github.com/coderaiser/go-tape"

func f() {
	blocks := []Block{}
	t.DeepEqual(x, blocks)
}
