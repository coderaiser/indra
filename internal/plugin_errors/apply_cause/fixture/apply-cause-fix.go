//go:build ignore

package fixture

func f(err error) error {
	return fmt.Errorf("read: %w", err)
}
