package indra

import (
	"errors"
	"fmt"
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

func (e invalidOption) Error() string { return fmt.Sprintf("Invalid option `%s`.", string(e)) }
func (e invalidOption) Unwrap() error { return ErrInvalidOption }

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
