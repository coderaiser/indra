# variables/remove-useless

A variable that is returned at once is not needed.

## ❌ Incorrect code example

    func f() int {
    	x := g()
    	return x
    }

## ✅ Correct code example

    func f() int {
    	return g()
    }
