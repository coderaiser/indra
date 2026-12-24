# loops/apply-for-n

Go 1.22 ranges over an integer.

## ❌ Incorrect code example

    func f() {
    	for i := 0; i < 10; i++ {
    		g(i)
    	}
    }

## ✅ Correct code example

    func f() {
    	for i := range 10 {
    		g(i)
    	}
    }
