# indra/apply-remove

Plugins use the operators, not the methods of a path.

## ❌ Incorrect code example

    import (
    	. "coderaiser/indra/operator"
    	. "coderaiser/indra/types"
    )

    func fix(path Path) {
    	path.Delete()
    }

## ✅ Correct code example

    import (
    	. "coderaiser/indra/operator"
    	. "coderaiser/indra/types"
    )

    func fix(path Path) {
    	Remove(path)
    }
