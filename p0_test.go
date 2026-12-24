package indra_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"

	indra "coderaiser/indra"
)

func fixFile(t *testing.T, name, src string) string {
	dir := t.TempDir()
	file := writeFile(t, dir, name, src)
	var buf bytes.Buffer
	indra.Indra(testRegistry, []string{"--fix", "-f", "dump", file}, &buf)
	out, _ := os.ReadFile(file)
	return string(out)
}

func TestIndraCaseClause(t *testing.T) {
	src := "package p\n\nfunc F() {\n\tswitch {\n\tcase ok:\n\t\tt.Equal(1, []int{1})\n\t}\n\tselect {\n\tdefault:\n\t\tt.Equal(1, []int{1})\n\t}\n}\n"
	out := fixFile(t, "a_test.go", src)

	Test(t, "lint: fixes statements of case and comm clauses", func(t *T) {
		result := strings.Count(out, "t.DeepEqual")
		t.Equal(result, 2)
		t.End()
	})
}

func TestIndraBuildIgnore(t *testing.T) {
	text := "package p\n\nconst s = \"//go:build ignore\"\n\nfunc F() {\n\tt.Equal(1, []int{1})\n}\n"
	real := "//go:build ignore\n\npackage p\n\nfunc F() {\n\tt.Equal(1, []int{1})\n}\n"
	outText := fixFile(t, "a_test.go", text)
	outReal := fixFile(t, "a_test.go", real)

	Test(t, "lint: a string constant does not skip a file", func(t *T) {
		t.Ok(strings.Contains(outText, "DeepEqual"))
		t.End()
	})

	Test(t, "lint: a build constraint skips a file", func(t *T) {
		t.Equal(outReal, real)
		t.End()
	})
}

func TestIndraTapeOnlyInTests(t *testing.T) {
	dir := t.TempDir()
	file := writeFile(t, dir, "a.go", matchSrc)
	var buf bytes.Buffer
	error := indra.Indra(testRegistry, []string{"-f", "dump", filepath.Clean(file)}, &buf)

	Test(t, "lint: tape is off outside of test files", func(t *T) {
		t.Ok(error == nil && buf.Len() == 0)
		t.End()
	})
}

func TestIndraKeepsBodyComments(t *testing.T) {
	src := "package p\n\nfunc F() {\n\t// before\n\tTest.Skip(t, \"a\", func(t *Test.T) {\n\t\t// first\n\t\tt.Equal(1, []int{1}) // tail\n\t\t// last\n\t})\n}\n"
	expected := "package p\n\nfunc F() {\n\t// before\n\tTest(t, \"a\", func(t *Test.T) {\n\t\t// first\n\t\texpected := []int{1}\n\t\tt.DeepEqual(1, expected) // tail\n\t\t// last\n\t\tt.End()\n\t})\n}\n"
	out := fixFile(t, "a_test.go", src)

	Test(t, "lint: fix keeps comments in place", func(t *T) {
		t.Equal(out, expected)
		t.End()
	})
}

func TestIndraBrokenFileWithConstraint(t *testing.T) {
	dir := t.TempDir()
	file := writeFile(t, dir, "a.go", "not go")
	var buf bytes.Buffer
	error := indra.Indra(testRegistry, []string{"-f", "dump", file}, &buf)

	Test(t, "lint: a file without a package clause is reported", func(t *T) {
		t.Ok(error)
		t.End()
	})
}
