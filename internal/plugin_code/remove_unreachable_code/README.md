# code/remove-unreachable-code

Code after `return`, `panic`, `break`, `continue` or `goto` never runs.

## ❌ Incorrect code example

    func f() {
    	return
    	a()
    }

## ✅ Correct code example

    func f() {
    	return
    }
