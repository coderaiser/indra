package declarative

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	loader "coderaiser/indra/engine_loader"
	"coderaiser/indra/types"
)

type Plugin struct {
	report  string
	replace types.Replacer
	exclude []string
}

func (p Plugin) Report() string          { return p.report }
func (p Plugin) Replace() types.Replacer { return p.replace }
func (p Plugin) Exclude() []string       { return p.exclude }

type file struct {
	Report  string            `toml:"report"`
	Replace map[string]string `toml:"replace"`
	Exclude []string          `toml:"exclude"`
}

func New(report string, replace map[string]string) Plugin {
	return Plugin{report: report, replace: replace}
}

func Load(dirs []string) ([]loader.PluginFuncs, error) {
	var out []loader.PluginFuncs
	for _, dir := range dirs {
		if _, err := os.Stat(dir); err != nil {
			return nil, fmt.Errorf("rulesdir: %w", err)
		}
		paths, _ := filepath.Glob(filepath.Join(dir, "*.toml"))
		for _, path := range paths {
			plugin, err := read(path)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			name := strings.TrimSuffix(filepath.Base(path), ".toml")
			out = append(out, loader.PluginFuncs{Name: name, Plugin: plugin})
		}
	}
	return out, nil
}

func read(path string) (Plugin, error) {
	var parsed file
	meta, err := toml.DecodeFile(path, &parsed)
	if err != nil {
		return Plugin{}, err
	}
	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		return Plugin{}, fmt.Errorf("unknown key %q", undecoded[0].String())
	}
	if parsed.Report == "" || len(parsed.Replace) == 0 {
		return Plugin{}, fmt.Errorf("report and [replace] are required")
	}
	return Plugin{report: parsed.Report, replace: parsed.Replace, exclude: parsed.Exclude}, nil
}
