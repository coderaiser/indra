# conditions/remove-zero

Adding or subtracting zero does nothing.

## ❌ Incorrect code example

    func f(a int) int {
    	return a + 0
    }

## ✅ Correct code example

    func f(a int) int {
    	return a
    }
