//go:build ignore

package fixture

func f(err error) error {
	return fmt.Errorf("read: %v", err)
}
