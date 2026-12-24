# errors/apply-cause

`%w` keeps the cause of an error.

## ❌ Incorrect code example

    func f(err error) error {
    	return fmt.Errorf("read: %v", err)
    }

## ✅ Correct code example

    func f(err error) error {
    	return fmt.Errorf("read: %w", err)
    }
