# variables/remove-useless-duplicates

The second of two equal assignments does nothing.

## ❌ Incorrect code example

    func f(a, b int) {
    	a = b
    	a = b
    }

## ✅ Correct code example

    func f(a, b int) {
    	a = b
    }
