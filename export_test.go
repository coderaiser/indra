package indra

import "strings"

func WithInput(input string, run func() int) int {
	previous := stdin
	defer func() { stdin = previous }()
	stdin = strings.NewReader(input)
	return run()
}
