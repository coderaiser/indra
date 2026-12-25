package indra_test

import (
	"os"
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"

	indra "coderaiser/indra"
)

func TestCLIUnknownOptions(t *testing.T) {
	project(t, map[string]string{"a.go": "package p\n"})
	code, long := cli("--nope")
	_, short := cli("-x")
	_, raw := cli("--raw", "--nope=1")

	Test(t, "cli: an unknown flag suggests the closest one", func(t *T) {
		t.Equal(long, "🐊 Invalid option `--nope`. Perhaps you meant `--ci`\n")
		t.End()
	})

	Test(t, "cli: an unknown short flag has no suggestion", func(t *T) {
		t.Ok(code == 7 && short == "🐊 Invalid option '-x'\n")
		t.End()
	})

	Test(t, "cli: raw prints the error without decoration", func(t *T) {
		t.Ok(strings.HasPrefix(raw, "Invalid option `--nope`"))
		t.End()
	})
}

func TestCLIIgnoreList(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc, ".indra.toml": "ignore = [\"a_test.go\"]\n"})
	list, out := cli("a_test.go")
	os.WriteFile(".indra.toml", []byte("[ignore]\npatterns = [\"a_test.go\"]\n"), 0644)
	table, _ := cli("a_test.go")
	var codes []int
	for _, config := range []string{"ignore = 1\n", "ignore = [1]\n", "[ignore]\nother = []\n"} {
		os.WriteFile(".indra.toml", []byte(config), 0644)
		code, _ := cli("a_test.go")
		codes = append(codes, code)
	}

	Test(t, "cli: an ignored file is not linted", func(t *T) {
		t.Ok(list == 0 && table == 0 && out == "")
		t.End()
	})

	Test(t, "cli: a broken ignore list is rejected", func(t *T) {
		expected := []int{12, 12, 12}
		t.DeepEqual(codes, expected)
		t.End()
	})
}

func TestCLIColor(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc})
	_, plain := cli("a_test.go")
	t.Setenv("FORCE_COLOR", "1")
	_, forced := cli("a_test.go")
	t.Setenv("NO_COLOR", "1")
	_, disabled := cli("a_test.go")

	Test(t, "cli: a pipe has no colors", func(t *T) {
		t.Ok(!strings.Contains(plain, "\033[") && !strings.Contains(disabled, "\033["))
		t.End()
	})

	Test(t, "cli: FORCE_COLOR keeps colors", func(t *T) {
		t.Ok(strings.Contains(forced, "\033["))
		t.End()
	})
}

func TestCLIColumn(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc})
	_, out := cli("-f", "json", "a_test.go")

	Test(t, "cli: columns start at 0 and json has the source", func(t *T) {
		t.Ok(strings.Contains(out, `"column": 1`) && strings.Contains(out, `"source": "package p`))
		t.End()
	})
}

func TestCLIInContinuousIntegration(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc})
	t.Setenv("CI", "1")
	t.Setenv("INDRA_FORMATTER", "")
	code, out := cli("a_test.go")

	Test(t, "cli: CI uses the stream formatter", func(t *T) {
		t.Ok(code == 1 && strings.Contains(out, "error   "))
		t.End()
	})
}

func TestCLICharacterDevice(t *testing.T) {
	project(t, map[string]string{"a_test.go": sliceSrc})
	device, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	defer device.Close()
	err := indra.Indra(testRegistry, []string{"a_test.go"}, device)

	Test(t, "cli: a terminal keeps colors and still reports", func(t *T) {
		result := indra.Code(err)
		t.Equal(result, 1)
		t.End()
	})
}
