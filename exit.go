package indra

import (
	"errors"
	"fmt"
	"strings"
)

const (
	ExitOK                = 0
	ExitPlace             = 1
	ExitStage             = 2
	ExitNoFiles           = 3
	ExitNoFormatter       = 5
	ExitWasStop           = 6
	ExitInvalidOption     = 7
	ExitRulerWithFix      = 10
	ExitRulerNoFiles      = 11
	ExitInvalidConfig     = 12
	ExitUnhandled         = 13
	ExitCannotLintStaged  = 14
	ExitInteractiveCancel = 15
)

var (
	ErrInvalidOption = errors.New("invalid option")
	ErrLintFailed    = errors.New("lint failed")
)

type invalidOption string

func (e invalidOption) Error() string {
	name := strings.TrimLeft(string(e), "-")
	name, _, _ = strings.Cut(name, "=")
	if len(name) < 2 {
		return fmt.Sprintf("Invalid option '-%s'", name)
	}
	return fmt.Sprintf("Invalid option `--%s`. Perhaps you meant `--%s`", name, closest(name, optionNames))
}

func (e invalidOption) Unwrap() error { return ErrInvalidOption }

var optionNames = []string{
	"ci", "cache", "version", "help", "fix", "fresh", "raw", "worker",
	"enable-all", "disable-all", "config", "staged", "interactive",
	"format", "disable", "enable", "rulesdir", "transform", "plugins", "match",
	"fix-count",
}

func closest(name string, list []string) string {
	best := list[0]
	for _, item := range list[1:] {
		if distance(name, item) < distance(name, best) {
			best = item
		}
	}
	return best
}

func distance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		diagonal := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := diagonal
			if a[i-1] != b[j-1] {
				cost++
			}
			diagonal = row[j]
			row[j] = min(cost, row[j]+1, row[j-1]+1)
		}
	}
	return row[len(b)]
}

type ExitError struct {
	Code int
	Err  error
}

func (e ExitError) Error() string { return e.Err.Error() }
func (e ExitError) Unwrap() error { return e.Err }

func fail(code int, format string, args ...any) error {
	return ExitError{Code: code, Err: fmt.Errorf(format, args...)}
}

func Code(err error) int {
	var exit ExitError
	switch {
	case err == nil:
		return ExitOK
	case errors.As(err, &exit):
		return exit.Code
	}
	return ExitPlace
}
