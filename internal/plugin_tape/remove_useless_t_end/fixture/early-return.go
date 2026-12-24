//go:build ignore

package fixture

import (
	"testing"

	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("remove-useless-t-end", nil)

func f(t *testing.T) {
	Test(t, "early return", func(t *T) {
		if skip {
			t.End()
			return
		}

		t.Ok(true)
		t.End()
	})
}
