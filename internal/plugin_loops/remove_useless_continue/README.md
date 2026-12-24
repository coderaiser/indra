# loops/remove-useless-continue

The last `continue` of a loop does nothing.

## ❌ Incorrect code example

    func f(a []int) {
    	for range a {
    		g()
    		continue
    	}
    }

## ✅ Correct code example

    func f(a []int) {
    	for range a {
    		g()
    	}
    }
