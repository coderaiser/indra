//go:build ignore

package fixture

func f() {
	switch {
	case true:
		setup()
		other()
		t.End()
	}
	<-done
	x := t.End()
	setup()
	other()
	t.End()
}
