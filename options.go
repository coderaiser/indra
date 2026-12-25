package indra

import (
	"os"
	"strconv"
	"strings"
)

type options struct {
	help        bool
	version     bool
	fix         bool
	fixCount    int
	format      string
	staged      bool
	config      bool
	cache       bool
	fresh       bool
	ci          bool
	raw         bool
	worker      bool
	plugins     []string
	transform   []string
	rulesdir    []string
	enable      []string
	disable     []string
	enableAll   bool
	disableAll  bool
	match       string
	interactive bool
	files       []string
}

func (o options) ruler() bool {
	return len(o.enable) > 0 || len(o.disable) > 0 || o.enableAll || o.disableAll
}

func split(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool { return r == ',' })
}

func parseOptions(args []string) (options, error) {
	o := options{config: true, cache: true, ci: true, worker: true, format: os.Getenv("INDRA_FORMATTER")}
	flags := map[string]*bool{
		"-h": &o.help, "--help": &o.help,
		"-v": &o.version, "--version": &o.version,
		"--fix": &o.fix, "-s": &o.staged, "--staged": &o.staged,
		"--cache": &o.cache, "--fresh": &o.fresh, "--ci": &o.ci,
		"--config":     &o.config,
		"--enable-all": &o.enableAll, "--disable-all": &o.disableAll,
		"--interactive": &o.interactive, "-i": &o.interactive,
		"--raw": &o.raw, "--worker": &o.worker,
	}
	negated := map[string]*bool{
		"--no-config": &o.config, "--no-cache": &o.cache, "--no-ci": &o.ci,
		"--no-worker": &o.worker,
	}
	values := map[string]func(string) error{
		"-f":          func(v string) error { o.format = v; return nil },
		"--format":    func(v string) error { o.format = v; return nil },
		"--plugins":   func(v string) error { o.plugins = append(o.plugins, split(v)...); return nil },
		"-t":          func(v string) error { o.transform = append(o.transform, v); return nil },
		"--transform": func(v string) error { o.transform = append(o.transform, v); return nil },
		"--rulesdir":  func(v string) error { o.rulesdir = append(o.rulesdir, v); return nil },
		"--enable":    func(v string) error { o.enable = append(o.enable, v); return nil },
		"--disable":   func(v string) error { o.disable = append(o.disable, v); return nil },
		"--match":     func(v string) error { o.match = v; return nil },
		"--fix-count": func(v string) error {
			count, err := strconv.Atoi(v)
			if err != nil || count < 1 {
				return fail(ExitInvalidOption, "%w: --fix-count %s", ErrInvalidOption, v)
			}
			o.fixCount = count
			return nil
		},
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		name, value, inline := strings.Cut(arg, "=")
		if flag, ok := flags[arg]; ok {
			*flag = true
		} else if flag, ok := negated[arg]; ok {
			*flag = false
		} else if set, ok := values[name]; ok {
			if !inline {
				if i+1 >= len(args) {
					return o, fail(ExitInvalidOption, "%w: %s needs a value", ErrInvalidOption, name)
				}
				i++
				value = args[i]
			}
			if err := set(value); err != nil {
				return o, err
			}
		} else if strings.HasPrefix(arg, "-") {
			return o, ExitError{Code: ExitInvalidOption, Err: invalidOption(arg)}
		} else {
			o.files = append(o.files, arg)
		}
	}
	return o, nil
}
