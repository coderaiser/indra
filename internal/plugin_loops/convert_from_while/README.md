# loops/convert-from-while

A counter used only by the loop belongs to the `for` statement.

## ❌ Incorrect code example

    func f(n int) {
    	i := 0
    	for i < n {
    		g(i)
    		i++
    	}
    }

## ✅ Correct code example

    func f(n int) {
    	for i := 0; i < n; i++ {
    		g(i)
    	}
    }
