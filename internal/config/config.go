// Package config parses the .indra.toml configuration file and provides
// ignore-pattern matching.
package config

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	loader "coderaiser/indra/engine_loader"

	"github.com/BurntSushi/toml"
)

// Config is the parsed .indra.toml.
// Rules values are either "on"/"off" strings or option tables
// ([rules."tape/remove-skip"] allowed = [...]) which enable the rule and
// carry its Options.
type Config struct {
	Rules    map[string]any `toml:"rules"`
	Plugins  []string       `toml:"plugins"`
	Ignore   IgnoreConfig   `toml:"ignore"`
	Progress ProgressConfig `toml:"progress"`
	Match    MatchConfig    `toml:"match"`
	Rulesdir []string       `toml:"rulesdir"`
	Dir      string         `toml:"-"`
}

// MatchConfig maps a file glob pattern to per-rule on/off overrides. It backs
// the [match] section: for files matching the pattern, each listed rule is
// switched on or off regardless of the global [rules] value.
type MatchConfig map[string]map[string]any

// OverrideRules returns the merged rule overrides that apply to filename.
// Patterns are matched against the file's base name after sorting for
// deterministic order; when several patterns match the same rule, the last
// (alphabetically) matching pattern wins.
func (m MatchConfig) OverrideRules(filename string) map[string]any {
	out := map[string]any{}
	if len(m) == 0 {
		return out
	}
	base := filepath.Base(filename)
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, pat := range keys {
		name := base
		if strings.Contains(pat, "/") {
			name = filepath.ToSlash(filename)
		}
		if !matchGlob(pat, name) {
			continue
		}
		for rule, val := range m[pat] {
			out[rule] = val
		}
	}
	return out
}

// IgnoreConfig holds the ignore patterns.
type IgnoreConfig struct {
	Patterns []string `toml:"patterns"`
}

func (c *IgnoreConfig) UnmarshalTOML(data any) error {
	list, ok := data.([]any)
	if table, isTable := data.(map[string]any); isTable {
		for key := range table {
			if key != "patterns" {
				return fmt.Errorf("unknown key %q", "ignore."+key)
			}
		}
		list, ok = table["patterns"].([]any)
	}
	if !ok {
		return errors.New("ignore must be a list of patterns")
	}
	for _, item := range list {
		pattern, ok := item.(string)
		if !ok {
			return errors.New("ignore must be a list of patterns")
		}
		c.Patterns = append(c.Patterns, pattern)
	}
	return nil
}

// ProgressConfig holds progress-bar display options from [progress] in .indra.toml.
type ProgressConfig struct {
	Color    string `toml:"color"`
	MinCount int    `toml:"minCount"`
}

// defaultToml is the built-in configuration embedded into the binary. It is a
// var (not const) so tests can drive the malformed-default path in Default().
//
//go:embed default.toml
var defaultToml []byte

// Default returns the built-in default configuration.
func Default() Config {
	var cfg Config
	if err := toml.Unmarshal(defaultToml, &cfg); err != nil {
		panic("indra: malformed default.toml: " + err.Error())
	}
	return cfg
}

func Bare() Config {
	cfg := Default()
	cfg.Rules = nil
	cfg.Match = nil
	return cfg
}

func Add(cfg Config, path string) (Config, error) {
	user, err := read(path)
	if err != nil {
		return cfg, err
	}
	return Merge(cfg, user), nil
}

// Merge returns a new Config where user values override defaults.
// Rules: user entry wins over default entry.
// Match: user patterns are added; for the same pattern, user rules win.
// Ignore, Progress: user values win if non-zero, otherwise default.
func Merge(defaults, user Config) Config {
	result := defaults

	// merge rules — user wins
	if result.Rules == nil {
		result.Rules = make(map[string]any)
	}
	for rule, val := range user.Rules {
		result.Rules[rule] = val
	}

	// merge match — user patterns added, user rules win per pattern
	if result.Match == nil {
		result.Match = make(MatchConfig)
	}
	for pattern, rules := range user.Match {
		if result.Match[pattern] == nil {
			result.Match[pattern] = make(map[string]any)
		}
		for rule, val := range rules {
			result.Match[pattern][rule] = val
		}
	}

	// merge ignore — append user patterns after defaults
	result.Ignore.Patterns = append(result.Ignore.Patterns, user.Ignore.Patterns...)

	// merge plugins — user list appended after defaults
	result.Plugins = append(result.Plugins, user.Plugins...)

	result.Rulesdir = append(result.Rulesdir, user.Rulesdir...)

	// merge progress — user wins if non-zero
	if user.Progress.Color != "" {
		result.Progress.Color = user.Progress.Color
	}
	if user.Progress.MinCount != 0 {
		result.Progress.MinCount = user.Progress.MinCount
	}

	return result
}

const Name = ".indra.toml"

func Find(dir string) (string, bool) {
	current, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	for {
		path := filepath.Join(current, Name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", false
		}
		current = parent
	}
}

func Load(dir string) (Config, error) {
	result := Default()
	path, found := Find(dir)
	if !found {
		result.Dir, _ = filepath.Abs(dir)
		return result, nil
	}
	paths := []string{path}
	for current := filepath.Dir(path); current != filepath.Dir(current); current = filepath.Dir(path) {
		path, found = Find(filepath.Dir(current))
		if !found {
			break
		}
		paths = append(paths, path)
	}
	for i := len(paths) - 1; i >= 0; i-- {
		user, err := read(paths[i])
		if err != nil {
			return Default(), err
		}
		result = Merge(result, user)
	}
	result.Dir = filepath.Dir(paths[0])
	return result, nil
}

func read(path string) (Config, error) {
	var user Config
	meta, err := toml.DecodeFile(path, &user)
	var parseError toml.ParseError
	if errors.As(err, &parseError) {
		return user, fmt.Errorf("%s:%d: %s", path, parseError.Position.Line, parseError.Message)
	}
	if err != nil {
		return user, fmt.Errorf("%s: %w", path, err)
	}
	for _, key := range meta.Undecoded() {
		if key[0] != "rules" && key[0] != "match" {
			return user, unknown(path, key.String())
		}
	}
	simplify(user.Rules)
	for _, rules := range user.Match {
		simplify(rules)
	}
	return user, validate(path, user)
}

func simplify(rules map[string]any) {
	for rule, value := range rules {
		list, ok := value.([]any)
		if !ok || len(list) != 2 {
			continue
		}
		options, ok := list[1].(map[string]any)
		switch {
		case ok && list[0] == "on":
			rules[rule] = options
		case ok && list[0] == "off":
			rules[rule] = "off"
		}
	}
}

func unknown(path, key string) error {
	data, _ := os.ReadFile(path)
	name := key[strings.LastIndex(key, ".")+1:]
	line := 1
	for i, text := range strings.Split(string(data), "\n") {
		if strings.Contains(text, name) {
			line = i + 1
			break
		}
	}
	return fmt.Errorf("%s:%d: unknown key %q", path, line, key)
}

func validate(path string, cfg Config) error {
	check := func(rules map[string]any) error {
		for rule, value := range rules {
			switch v := value.(type) {
			case map[string]any:
				continue
			case string:
				if v == "on" || v == "off" {
					continue
				}
			}
			return fmt.Errorf("%s: rule %q must be \"on\", \"off\" or a table", path, rule)
		}
		return nil
	}
	if err := check(cfg.Rules); err != nil {
		return err
	}
	for _, rules := range cfg.Match {
		if err := check(rules); err != nil {
			return err
		}
	}
	return nil
}

// IsIgnored reports whether relPath is ignored by the pattern list.
// Patterns are evaluated in order; the last matching pattern wins.
// A pattern prefixed with "!" negates: the path is not ignored if the
// last matching pattern is a negation.
// relPath must be slash-separated and relative to the walk root.
func IsIgnored(patterns []string, relPath string) bool {
	relPath = filepath.ToSlash(relPath)
	ignored := false
	for _, pat := range patterns {
		negate := strings.HasPrefix(pat, "!")
		if negate {
			pat = pat[1:]
		}
		if matchGlob(pat, relPath) {
			ignored = !negate
		}
	}
	return ignored
}

// DefaultIgnorePatterns are the built-in base patterns, replacing the
// previously hardcoded vendor/testdata/dot-dir skips in processor-go.
var DefaultIgnorePatterns = []string{
	"vendor/**",
	"testdata/**",
	".*/**",
}

// ToLoaderConfig translates the [rules] section into a loader.Config.
// "on" → enabled, "off" → disabled; an option table → enabled with Options.
func (c Config) ToLoaderConfig() loader.Config {
	lc := make(loader.Config, len(c.Rules))
	for rule, val := range c.Rules {
		switch v := val.(type) {
		case string:
			lc[rule] = loader.RuleState{Enabled: v == "on"}
		case map[string]any:
			lc[rule] = loader.RuleState{Enabled: true, Options: v}
		}
	}
	return lc
}

func matchGlob(pattern, path string) bool {
	return matchSegments(strings.Split(pattern, "/"), strings.Split(path, "/"))
}

func matchSegments(pat, path []string) bool {
	for len(pat) > 0 && len(path) > 0 {
		if pat[0] == "**" {
			pat = pat[1:]
			for i := 0; i <= len(path); i++ {
				if matchSegments(pat, path[i:]) {
					return true
				}
			}
			return false
		}
		ok, err := filepath.Match(pat[0], path[0])
		if err != nil || !ok {
			return false
		}
		pat = pat[1:]
		path = path[1:]
	}
	return len(pat) == 0 && len(path) == 0
}
