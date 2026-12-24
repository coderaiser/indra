//go:build ignore

package fixture

import (
	"testing"

	. "coderaiser/indra/internal/test"
)

var Test = CreateTest("remove-useless-t-end", nil)

func f(t *testing.T) {
	Test(t, "a second end fails", func(t *T) {
		tt := recorded()
		tt.End()
		tt.End()
		t.Ok(tt.Failed())
		t.End()
	})
}
