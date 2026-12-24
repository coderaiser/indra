//go:build ignore

package fixture

func f(name string) error {
	return fmt.Errorf("read: %v", name)
}
