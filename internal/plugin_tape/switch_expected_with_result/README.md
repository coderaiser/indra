# tape/switch-expected-with-result

"result" should be before "expected".

## ❌ Incorrect code example

    package fixture

    import "testing"

    func TestFoo(t *testing.T) {
    	t.Equal(expected, actual)
    	t.End()
    }

## ✅ Correct code example

    package fixture

    import "testing"

    func TestFoo(t *testing.T) {
    	t.Equal(actual, expected)
    	t.End()
    }
