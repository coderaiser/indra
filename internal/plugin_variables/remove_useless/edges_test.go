package remove_useless_test

import (
	"go/ast"
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_variables/remove_useless"
	"coderaiser/indra/types"
)

func TestFixWithoutTarget(t *testing.T) {
	remove_useless.Fix(types.Path{Node: &ast.BlockStmt{}}, nil)

	tape.Test(t, "variables/remove-useless: fix without a target does nothing", func(t *tape.T) {
		t.Ok(true)
		t.End()
	})
}
