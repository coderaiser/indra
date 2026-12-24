# loops/convert-for-length-to-range

`for i := range a` says the same as a counted loop over `len(a)`.

## ❌ Incorrect code example

    func f(a []int) {
    	for i := 0; i < len(a); i++ {
    		g(i, a[i])
    	}
    }

## ✅ Correct code example

    func f(a []int) {
    	for i := range a {
    		g(i, a[i])
    	}
    }
