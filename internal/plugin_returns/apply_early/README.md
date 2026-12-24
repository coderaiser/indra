# return/apply-early

Return from each branch instead of assigning a result.

## ❌ Incorrect code example

    func f(c bool) int {
    	var x int
    	if c {
    		x = 1
    	} else {
    		x = 2
    	}
    	return x
    }

## ✅ Correct code example

    func f(c bool) int {
    	if c {
    		return 1
    	}
    	return 2
    }
