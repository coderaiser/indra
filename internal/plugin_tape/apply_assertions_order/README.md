# tape/apply-assertions-order

Apply assertions order.

## ❌ Incorrect code example

    package fixture

    import (
    	"fmt"
    	"testing"
    )

    func TestFoo(t *testing.T) {
    	t.Equal(1, 1)
    	fmt.Println("gap")
    	t.End()
    }

## ✅ Correct code example

    package fixture

    import (
    	"fmt"
    	"testing"
    )

    func TestFoo(t *testing.T) {

    	fmt.Println("gap")
    	t.Equal(1, 1)

    	t.End()
    }
