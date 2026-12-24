# declare/add-missing-import

A used package of the standard library is imported.

## ❌ Incorrect code example

    func f() {
    	fmt.Println()
    }

## ✅ Correct code example

    import "fmt"

    func f() {
    	fmt.Println()
    }
