// Package formatter_codeframe shows each error with surrounding source
// context, highlighting the offending line.
package formatter_codeframe

import (
	"fmt"
	"strconv"
	"strings"

	dump "coderaiser/indra/internal/formatter_dump"
	"coderaiser/indra/types"
)

const (
	above = 2
	below = 3
)

// Format shows each error with surrounding source context.
func Format(name string, source []byte, places []types.Place, index, count, filesWithIssues, errorsCount int) string {
	var sb strings.Builder
	lines := splitLines(source)

	for _, pl := range places {
		fmt.Fprintf(&sb, "%s:%d:%d\n%s\n", name, pl.Position.Line, pl.Position.Column, frame(lines, pl))
	}

	if index == count-1 && errorsCount > 0 {
		sb.WriteString(dump.Summary(errorsCount, filesWithIssues))
	}
	return sb.String()
}

func frame(lines []string, pl types.Place) string {
	message := fmt.Sprintf("%s \033[90m(%s)\033[39m", pl.Message, pl.Rule)
	line := pl.Position.Line
	if line < 1 || line > len(lines) {
		return message + "\n"
	}

	start := max(line-above-1, 0)
	end := min(line+below, len(lines))
	width := len(strconv.Itoa(end))

	var sb strings.Builder
	for i := start; i < end; i++ {
		marker := " "
		if i+1 == line {
			marker = "\033[31m>\033[39m"
		}
		text := lines[i]
		if text != "" {
			text = " " + text
		}
		fmt.Fprintf(&sb, "%s\033[90m %*d |\033[39m%s\n", marker, width, i+1, text)
		if i+1 == line {
			fmt.Fprintf(&sb, " \033[90m %*s |\033[39m %s\033[31m^\033[39m %s\n", width, "", spacing(lines[i], pl.Position.Column), message)
		}
	}
	return sb.String()
}

func spacing(line string, column int) string {
	column = min(max(column, 0), len(line))
	return strings.Map(func(r rune) rune {
		if r == '\t' {
			return r
		}
		return ' '
	}, line[:column])
}

func splitLines(src []byte) []string {
	if src == nil {
		return nil
	}
	return strings.Split(string(src), "\n")
}
