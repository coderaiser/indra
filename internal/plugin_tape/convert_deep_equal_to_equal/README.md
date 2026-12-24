# tape/convert-deep-equal-to-equal

Use equal() when comparing primitives.

## ❌ Incorrect code example

    package fixture

    import "testing"

    func TestFoo(t *testing.T) {
    	t.DeepEqual(name, "hello")
    	t.End()
    }

## ✅ Correct code example

    package fixture

    import "testing"

    func TestFoo(t *testing.T) {
    	t.Equal(name, "hello")
    	t.End()
    }
