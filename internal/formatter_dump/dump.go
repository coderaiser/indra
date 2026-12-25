// Package formatter_dump renders lint findings as a plain-text dump.
package formatter_dump

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"coderaiser/indra/types"
)

// Format is the dump formatter — called once per file with running totals.
// It returns the rendered block for the given file, or "" when there is
// nothing to print (no places mid-run, or a clean last file). On the last
// file it appends a summary of errors.
func Format(name string, _ []byte, places []types.Place, index, count, filesWithIssues, errorsCount int) string {
	last := index == count-1

	if len(places) == 0 {
		if !last || errorsCount == 0 {
			return ""
		}
		return summary(errorsCount, filesWithIssues)
	}

	block := table(name, places)

	if last {
		block += summary(errorsCount, filesWithIssues)
	}
	return block
}

func table(name string, places []types.Place) string {
	rows := make([][3]string, len(places))
	var widths [3]int
	for i, pl := range places {
		rows[i] = [3]string{
			fmt.Sprintf("%d:%d", pl.Position.Line, pl.Position.Column),
			"error   " + pl.Message,
			pl.Rule,
		}
		for j, cell := range rows[i] {
			widths[j] = max(widths[j], utf8.RuneCountInString(cell))
		}
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "\033[4m%s\033[24m\n", name)
	for _, row := range rows {
		var cells [3]string
		for j, cell := range row {
			cells[j] = cell + strings.Repeat(" ", widths[j]-utf8.RuneCountInString(cell))
		}
		fmt.Fprintf(&sb, " \033[90m%s\033[39m  \033[31merror\033[39m%s  \033[90m%s\033[39m \n",
			cells[0], strings.TrimPrefix(cells[1], "error"), cells[2])
	}
	sb.WriteByte('\n')
	return sb.String()
}

func summary(errorsCount, filesWithIssues int) string {
	errWord := "errors"
	if errorsCount == 1 {
		errWord = "error"
	}
	fileWord := "files"
	if filesWithIssues == 1 {
		fileWord = "file"
	}
	return fmt.Sprintf("\033[1;91m✖ %d %s in %d %s\033[0m\n\033[1;91m  fixable with the `--fix` option\033[0m\n",
		errorsCount, errWord, filesWithIssues, fileWord)
}

// Summary returns the final error count line. Exported for use by other formatters.
func Summary(errorsCount, filesWithIssues int) string {
	return summary(errorsCount, filesWithIssues)
}
