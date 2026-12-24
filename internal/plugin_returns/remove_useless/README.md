# return/remove-useless

The last `return` of a function without results does nothing.

## ❌ Incorrect code example

    func f() {
    	a()
    	return
    }

## ✅ Correct code example

    func f() {
    	a()
    }
