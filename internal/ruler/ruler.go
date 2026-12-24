package ruler

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

var header = regexp.MustCompile(`^\s*\[`)

func Set(path string, rules []string, value string) error {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var lines []string
	if len(data) > 0 {
		lines = strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	}
	for _, rule := range rules {
		lines = set(lines, rule, value)
	}
	return write(path, lines)
}

func set(lines []string, rule, value string) []string {
	entry := fmt.Sprintf("%q = %q", rule, value)
	start := slices.IndexFunc(lines, func(line string) bool {
		return strings.TrimSpace(line) == "[rules]"
	})
	if start < 0 {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		return append(lines, "[rules]", entry)
	}
	end := start + 1
	for ; end < len(lines) && !header.MatchString(lines[end]); end++ {
		key, _, ok := strings.Cut(lines[end], "=")
		if ok && strings.Trim(strings.TrimSpace(key), `"`) == rule {
			lines[end] = entry
			return lines
		}
	}
	for end > start+1 && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return slices.Insert(lines, end, entry)
}

func Match(path, pattern string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	start := slices.IndexFunc(lines, func(line string) bool {
		return strings.TrimSpace(line) == "[rules]"
	})
	if start < 0 {
		return fmt.Errorf("\"rules\" is missing in %q", path)
	}
	lines[start] = fmt.Sprintf("[match.%q]", pattern)
	return write(path, lines)
}

func write(path string, lines []string) error {
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0644)
}
