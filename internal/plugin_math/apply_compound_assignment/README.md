# math/apply-compound-assignment

`x = x + 1` is `x++`.

## ❌ Incorrect code example

    func f(a, b int) {
    	a = a + 1
    	b = b * 2
    }

## ✅ Correct code example

    func f(a, b int) {
    	a++
    	b *= 2
    }
