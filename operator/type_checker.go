package operator

import (
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
	"strconv"
	"strings"

	"coderaiser/indra/types"
)

type typeCheck struct {
	result   bool
	selector []string
	not      bool
	expected string
}

func CreateTypeChecker(checkers ...string) func(types.Path) bool {
	checks := make([]typeCheck, len(checkers))
	hasSuccess := false

	for index, checker := range checkers {
		checks[index] = parseTypeCheck(checker)
		hasSuccess = hasSuccess || checks[index].result
	}

	if !hasSuccess {
		panic("operator: CreateTypeChecker: missing '+' checker, it will always fail")
	}

	return func(path types.Path) bool {
		for _, check := range checks {
			if matchTypeCheck(path, check) {
				return check.result
			}
		}

		return false
	}
}

func parseTypeCheck(checker string) typeCheck {
	sign, rest, hasColon := strings.Cut(checker, ": ")
	selector, expected, hasArrow := strings.Cut(rest, "-> ")

	if !hasColon || !hasArrow || (sign != "+" && sign != "-") || expected == "" {
		panic("operator: CreateTypeChecker: wrong checker: " + checker)
	}

	check := typeCheck{
		result:   sign == "+",
		expected: expected,
	}

	if expected != token.NOT.String() && expected != token.NEQ.String() {
		check.expected, check.not = strings.CutPrefix(expected, "!")
	}

	if selector = strings.TrimSpace(selector); selector != "" {
		check.selector = strings.Split(selector, ".")
	}

	return check
}

func matchTypeCheck(path types.Path, check typeCheck) bool {
	value, ok := selectValue(path, check.selector)

	return matchValue(value, ok, check.expected) != check.not
}

func matchValue(value any, ok bool, expected string) bool {
	if expected == "+" {
		return ok
	}

	if expected == "-" {
		return !ok
	}

	return ok && typeNameOf(value) == expected
}

func selectValue(path types.Path, selector []string) (any, bool) {
	current := any(path.Node)

	for _, key := range selector {
		switch key {
		case "node":
			current = path.Node
		case "parentPath":
			parent, ok := path.ParentPath()

			if !ok {
				return nil, false
			}

			path = parent
			current = path.Node
		default:
			child, ok := selectChild(current, key)

			if !ok {
				return nil, false
			}

			current = child
		}
	}

	return current, !isNil(current)
}

func selectChild(parent any, key string) (any, bool) {
	value := reflect.Indirect(reflect.ValueOf(parent))
	var child reflect.Value

	switch value.Kind() {
	case reflect.Struct:
		child = value.FieldByName(key)
	case reflect.Slice:
		index, err := strconv.Atoi(key)

		if err == nil && index >= 0 && index < value.Len() {
			child = value.Index(index)
		}
	}

	if !child.IsValid() {
		return nil, false
	}

	return child.Interface(), true
}

func isNil(value any) bool {
	reflected := reflect.ValueOf(value)

	if reflected.Kind() == reflect.Pointer {
		return reflected.IsNil()
	}

	return !reflected.IsValid()
}

func typeNameOf(value any) string {
	if node, ok := value.(ast.Node); ok {
		return reflect.TypeOf(node).Elem().Name()
	}

	return fmt.Sprint(value)
}
