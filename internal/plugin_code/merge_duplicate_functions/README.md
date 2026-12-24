# code/merge-duplicate-functions

Two functions with the same body can be one.

## ❌ Incorrect code example

    func a() {
    	g()
    }

    func b() {
    	g()
    }

## ✅ Correct code example

    func a() {
    	g()
    }

    var b = a
