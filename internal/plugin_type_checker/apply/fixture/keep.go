//go:build ignore

package fixture

func f0(path Path) bool {
	return isA(path)
}

func f1(path Path) bool {
	if isA(path) {
		return false
	}
	return false
}

func f2(path Path) bool {
	if isA(path) {
		return ok
	}
	return true
}

func f3(path Path) bool {
	if isA(path) {
		print()
	}
	return true
}

func f4(path Path) bool {
	if isA(path) {
		print()
		return true
	}
	return true
}

func f5(path Path) bool {
	if run(path) {
		return true
	}
	return true
}

func f6(path Path) bool {
	if isA(x) {
		return true
	}
	return true
}

func f7(path Path) bool {
	if path.Node == x {
		return true
	}
	return true
}

func f8(path Path) bool {
	if path.Node+1 {
		return true
	}
	return true
}

func f9(path Path) bool {
	if x == nil {
		return true
	}
	return true
}

func f10(path Path) bool {
	if len(path, 1) == 0 {
		return true
	}
	return true
}

func f11(path Path) bool {
	if path.Node.Args[i] == nil {
		return true
	}
	return true
}

func f12(path Path) bool {
	if -path.Node.Size > 0 {
		return true
	}
	return true
}

func f13(path Path) bool {
	x = path
	return true
}

func f14(path Path) bool {
	x := run()
	return true
}

func f15(path Path) bool {
	x, y := path.Node
	return true
}

func f16(path Path) bool {
	print()
	return true
}

func f17(path Path) bool {
	if isA(path) {
		return true
	}
	print()
}

func f18(path Path) bool {
	if isA(path) {
		return true
	}
	return x
}

func f19(path Path) bool {
	if isA(path) {
		return true
	}
	return isA(path) && x
}

func f20(path Path) bool {
	// keep
	if isA(path) {
		return true
	}
	return true
}

func other(node ast.Node) bool {
	return true
}

func number(path Path) int {
	return 1
}

func (t T) method(path Path) bool { return true }
