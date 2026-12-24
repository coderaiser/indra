# conditions/remove-same-values-condition

Assigning a value that is already there changes nothing.

## ❌ Incorrect code example

    func f(a, b int) {
    	if a != b {
    		a = b
    	}
    }

## ✅ Correct code example

    func f(a, b int) {
    	a = b
    }
