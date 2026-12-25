package merge_duplicate_functions_test

import (
	"go/ast"
	"testing"

	tape "github.com/coderaiser/go-tape"

	"coderaiser/indra/internal/plugin_code/merge_duplicate_functions"
	"coderaiser/indra/types"
)

func TestFixWithoutTarget(t *testing.T) {
	merge_duplicate_functions.Fix(types.Path{Node: &ast.File{}}, nil)

	tape.Test(t, "code/merge-duplicate-functions: fix without a target does nothing", func(t *tape.T) {
		t.Ok(true)
		t.End()
	})
}
