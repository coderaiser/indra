package type_checker

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestRules(t *testing.T) {
	Test(t, "type-checker: every rule has a plugin", func(t *T) {
		ok := len(Rules()) > 0
		for _, r := range Rules() {
			ok = ok && r.Name != "" && r.Plugin != nil
		}
		t.Ok(ok)
		t.End()
	})
}
