package operator

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"coderaiser/indra/types"
)

type Checks [][]any

type typeCheck struct {
	result   bool
	selector []string
	not      bool
	test     func(value any, path types.Path, found bool) bool
}

func CreateTypeChecker(checkers Checks) func(types.Path) bool {
	checks := make([]typeCheck, len(checkers))
	hasSuccess := false

	for index, checker := range checkers {
		checks[index] = parseCheck(checker)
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

func wrong(checker any) string {
	return fmt.Sprintf("operator: CreateTypeChecker: wrong checker: %v", checker)
}

func parseCheck(tuple []any) typeCheck {
	if len(tuple) == 1 {
		return parseSingle(tuple[0])
	}

	if len(tuple) != 2 && len(tuple) != 3 {
		panic(wrong(tuple))
	}

	operation, ok := tuple[0].(string)

	if !ok {
		panic(wrong(tuple))
	}

	check := parseOperation(operation)

	if len(tuple) == 3 {
		check.test = compareTest(tuple)
		return check
	}

	check.test = valueTest(tuple)

	return check
}

func parseSingle(checker any) typeCheck {
	switch value := checker.(type) {
	case string:
		return parseTypeCheck(value)
	case func(types.Path) bool, func(ast.Node) bool, func(any) bool:
		return parseCheck([]any{"+", value})
	}

	panic(wrong(checker))
}

func parseOperation(operation string) typeCheck {
	sign, command, _ := strings.Cut(operation, ":")

	if sign != "+" && sign != "-" {
		panic(wrong(operation))
	}

	selector, not, _ := strings.Cut(command, "->")

	if not = strings.TrimSpace(not); not != "" && not != "!" {
		panic(wrong(operation))
	}

	return typeCheck{
		result:   sign == "+",
		selector: splitSelector(selector),
		not:      not == "!",
	}
}

func splitSelector(selector string) []string {
	if selector = strings.TrimSpace(selector); selector != "" {
		return strings.Split(selector, ".")
	}

	return nil
}

func valueTest(tuple []any) func(any, types.Path, bool) bool {
	switch expected := tuple[1].(type) {
	case string:
		return func(value any, _ types.Path, found bool) bool {
			return matchValue(value, found, expected)
		}
	case func(types.Path) bool:
		return func(_ any, path types.Path, found bool) bool {
			return found && path.Node != nil && expected(path)
		}
	case func(ast.Node) bool:
		return func(_ any, path types.Path, found bool) bool {
			return found && path.Node != nil && expected(path.Node)
		}
	case func(any) bool:
		return func(value any, _ types.Path, found bool) bool {
			return found && expected(value)
		}
	}

	panic(wrong(tuple))
}

func compareTest(tuple []any) func(any, types.Path, bool) bool {
	operator, _ := tuple[1].(string)
	accept, ok := comparisons[operator]

	if !ok {
		panic(wrong(tuple))
	}

	expected := tuple[2]

	return func(value any, _ types.Path, found bool) bool {
		if !found {
			return operator == "!="
		}

		left, isLeft := toNumber(value)
		right, isRight := toNumber(expected)

		if isLeft && isRight {
			return accept(cmp.Compare(left, right))
		}

		if operator != "=" && operator != "!=" {
			return false
		}

		order := 1

		if typeNameOf(value) == fmt.Sprint(expected) {
			order = 0
		}

		return accept(order)
	}
}

var comparisons = map[string]func(int) bool{
	"=":  func(order int) bool { return order == 0 },
	"!=": func(order int) bool { return order != 0 },
	"<":  func(order int) bool { return order < 0 },
	">":  func(order int) bool { return order > 0 },
	"<=": func(order int) bool { return order <= 0 },
	">=": func(order int) bool { return order >= 0 },
}

func toNumber(value any) (float64, bool) {
	switch number := value.(type) {
	case int:
		return float64(number), true
	case float64:
		return number, true
	}

	return 0, false
}

func parseTypeCheck(checker string) typeCheck {
	sign, rest, hasColon := strings.Cut(checker, ": ")
	selector, expected, hasArrow := strings.Cut(rest, "-> ")

	if !hasColon || !hasArrow || (sign != "+" && sign != "-") || expected == "" {
		panic(wrong(checker))
	}

	check := typeCheck{
		result:   sign == "+",
		selector: splitSelector(selector),
	}

	if expected != token.NOT.String() && expected != token.NEQ.String() {
		expected, check.not = strings.CutPrefix(expected, "!")
	}

	check.test = func(value any, _ types.Path, found bool) bool {
		return matchValue(value, found, expected)
	}

	return check
}

func matchTypeCheck(path types.Path, check typeCheck) bool {
	value, selected, found := selectValue(path, check.selector)

	return check.test(value, selected, found) != check.not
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

func selectValue(path types.Path, selector []string) (any, types.Path, bool) {
	current := any(path.Node)

	for _, key := range selector {
		switch key {
		case "node":
			current = path.Node
		case "parentPath":
			parent, ok := path.ParentPath()

			if !ok {
				return nil, types.Path{}, false
			}

			path = parent
			current = path.Node
		default:
			child, ok := selectChild(current, key)

			if !ok {
				return nil, types.Path{}, false
			}

			current = child

			if node, ok := child.(ast.Node); ok && !isNil(node) {
				path.Stack = append(slices.Clone(path.Stack), path.Node)
				path.Node = node
				path.Cursor = nil
			}
		}
	}

	if node, ok := current.(ast.Node); !ok || node != path.Node {
		path.Node = nil
	}

	return current, path, !isNil(current)
}

func selectChild(parent any, key string) (any, bool) {
	value := reflect.Indirect(reflect.ValueOf(parent))

	if key == "length" && (value.Kind() == reflect.Slice || value.Kind() == reflect.String) {
		return value.Len(), true
	}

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
