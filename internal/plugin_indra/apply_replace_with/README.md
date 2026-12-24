# indra/apply-replace-with

Plugins use the operators, not the methods of a path.

## ❌ Incorrect code example

    import (
    	. "coderaiser/indra/operator"
    	. "coderaiser/indra/types"
    )

    func fix(path Path) {
    	path.Replace(node)
    }

## ✅ Correct code example

    import (
    	. "coderaiser/indra/operator"
    	. "coderaiser/indra/types"
    )

    func fix(path Path) {
    	ReplaceWith(path, node)
    }
