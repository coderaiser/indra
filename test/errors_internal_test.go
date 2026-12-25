package test

import (
	"errors"
	"testing"

	"coderaiser/indra/types"

	tape "github.com/coderaiser/go-tape"
)

func TestOperatorErrors(t *testing.T) {
	tape.Test(t, "test: parse errors are fatal", func(base *tape.T) {
		failing, calls := newRecording(base, errLint(errors.New("broken")), nil, "")
		failing.TransformCode("a", "a")
		failing.ReportCode("a", "x")
		result := len(*calls)
		base.Equal(result, 2)
		base.End()
	})

	tape.Test(t, "test: only the first message is compared", func(base *tape.T) {
		many, _ := newRecording(base, placesLint([]types.Place{{Message: "a"}, {Message: "b"}}), []any{"other"}, "")
		many.ReportCode("a", "a")
		base.End()
	})

	tape.Test(t, "test: options keep foreign plugins", func(base *tape.T) {
		other, _ := newRecording(base, noopLint, []any{"other"}, "")
		result := other.withOptions(nil)
		expected := []any{"other"}
		base.DeepEqual(result, expected)
		base.End()
	})
}
