# return/simplify-boolean

An `if` that returns booleans can return its condition.

## ❌ Incorrect code example

    func f(a int) bool {
    	if a > 1 {
    		return true
    	}
    	return false
    }

## ✅ Correct code example

    func f(a int) bool {
    	return a > 1
    }
