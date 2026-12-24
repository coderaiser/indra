package indra

import (
	_ "embed"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	loader "coderaiser/indra/engine_loader"
	processor "coderaiser/indra/engine_processor"
	runner "coderaiser/indra/engine_runner"
	"coderaiser/indra/internal/config"
	"coderaiser/indra/types"
)

//go:embed cmd/indra/help.toml
var helpToml []byte

type helpConfig struct {
	Usage   struct{ Text string }
	Options []struct {
		Flag string
		Desc string
		Note string
	}
}

func loadUsage() string { return parseUsage(helpToml) }

func parseUsage(data []byte) string {
	var cfg helpConfig
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return "Usage: indra [options] [path ...]\n"
	}
	var sb strings.Builder
	sb.WriteString(cfg.Usage.Text + "\n\nOptions:\n")
	for _, o := range cfg.Options {
		fmt.Fprintf(&sb, "  %-24s %s\n", o.Flag, o.Desc)
		if o.Note != "" {
			fmt.Fprintf(&sb, "                         %s\n", o.Note)
		}
	}
	sb.WriteString("\n")
	return sb.String()
}

// loadPlugins resolves all enabled plugins into runnable items.
func loadPlugins(registry []loader.PluginFuncs, lc loader.Config) []runner.PluginItem {
	kinds := loader.Load(registry, lc)
	items := make([]runner.PluginItem, 0, len(kinds))
	for _, k := range kinds {
		items = append(items, runner.PluginItem{Rule: k.Name(), Plugin: k})
	}
	return items
}

// filterPlugins restricts items to those named in the [plugins] list. A list
// entry matches a rule exactly or, for a group name like "tape", all of its
// "tape/*" sub-rules. items is filtered in place.
func filterPlugins(items []runner.PluginItem, names []string) []runner.PluginItem {
	out := items[:0]
	for _, item := range items {
		for _, name := range names {
			if item.Rule == name || strings.HasPrefix(item.Rule, name+"/") {
				out = append(out, item)
				break
			}
		}
	}
	return out
}

func configForFile(cfg config.Config, filename string) loader.Config {
	lc := cfg.ToLoaderConfig()
	relative := filename
	if absolute, err := filepath.Abs(filename); err == nil {
		if rel, err := filepath.Rel(cfg.Dir, absolute); err == nil {
			relative = rel
		}
	}
	for rule, val := range cfg.Match.OverrideRules(relative) {
		st := lc[rule]
		switch v := val.(type) {
		case string:
			st.Enabled = v == "on"
		case map[string]any:
			st.Enabled, st.Options = true, v
		}
		lc[rule] = st
	}
	return lc
}

func Lint(registry []loader.PluginFuncs, src []byte, fix bool) ([]byte, []types.Place, error) {
	res, err := processor.Process(processor.Params{
		Src:     src,
		Fix:     fix,
		Plugins: loadPlugins(registry, loader.DefaultConfig()),
	})
	return res.Out, res.Places, err
}
