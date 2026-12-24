# indra/apply-insert-before

Plugins use the operators, not the methods of a path.

## ❌ Incorrect code example

    import (
    	. "coderaiser/indra/operator"
    	. "coderaiser/indra/types"
    )

    func fix(path Path) {
    	path.InsertBefore(node)
    }

## ✅ Correct code example

    import (
    	. "coderaiser/indra/operator"
    	. "coderaiser/indra/types"
    )

    func fix(path Path) {
    	InsertBefore(path, node)
    }
