package engine_runner

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"strings"

	"coderaiser/indra/compare"
	loader "coderaiser/indra/engine_loader"
)

func Validate(items []PluginItem) error {
	for _, item := range items {
		var patterns []string
		switch plugin := item.Plugin.(type) {
		case loader.ReplacerPlugin:
			if plugin.Foreign() {
				continue
			}
			replace := plugin.Replace()
			patterns = replacerPatterns(plugin.Match(), replace, plugin.Rewrite())
			for _, template := range replace {
				if template != "" && !validTemplate(template) {
					return fmt.Errorf("%s: cannot parse replacement %q", item.Rule, template)
				}
			}
		case loader.TraverserPlugin:
			for key := range plugin.Traverse() {
				if !strings.HasPrefix(key, "*ast.") {
					patterns = append(patterns, key)
				}
			}
		}
		for _, pattern := range patterns {
			if !compare.Valid(pattern) {
				return fmt.Errorf("%s: cannot parse pattern %q", item.Rule, pattern)
			}
		}
	}
	return nil
}

func validTemplate(template string) bool {
	for _, source := range []string{"package p\nfunc _() {\n" + template + "\n}\n", "package p\n" + template} {
		if _, err := parser.ParseFile(token.NewFileSet(), "", source, 0); err == nil {
			return true
		}
	}
	return false
}

func excluded(item PluginItem, node ast.Node) bool {
	plugin, ok := item.Plugin.(interface{ Exclude() []string })
	if !ok {
		return false
	}
	name := reflect.TypeOf(node).Elem().Name()
	return slices.ContainsFunc(plugin.Exclude(), func(exclude string) bool {
		return strings.TrimPrefix(exclude, "*ast.") == name || compare.GetTemplateValues(node, exclude) != nil
	})
}
