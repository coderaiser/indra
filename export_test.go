package indra

import (
	"io"
	"strings"
)

func WithInput(input string, run func() int) int {
	previous := stdin
	defer func() { stdin = previous }()
	stdin = strings.NewReader(input)
	return run()
}

func WithStderr(w io.Writer, run func() error) error {
	previous := stderr
	defer func() { stderr = previous }()
	stderr = w
	return run()
}
