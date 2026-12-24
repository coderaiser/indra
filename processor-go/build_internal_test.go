package processor_go

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestIsBuildIgnored(t *testing.T) {
	after := isBuildIgnored([]byte("package p\n\n//go:build ignore\n"))
	broken := isBuildIgnored([]byte("not go"))
	other := isBuildIgnored([]byte("//go:build windows\n\npackage p\n"))

	Test(t, "processor: only a real constraint skips a file", func(t *T) {
		t.NotOk(after || broken || other)
		t.End()
	})
}
