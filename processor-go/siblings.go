package processor_go

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func siblingIdents(path string) map[string]bool {
	names := map[string]bool{}
	dir := filepath.Dir(path)
	entries, _ := os.ReadDir(dir)

	for _, entry := range entries {
		name := entry.Name()

		if name == filepath.Base(path) || !strings.HasSuffix(name, ".go") {
			continue
		}

		file, _ := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, 0)
		collectIdents(file, names)
	}

	return names
}

func collectIdents(file *ast.File, names map[string]bool) {
	if file == nil {
		return
	}

	ast.Inspect(file, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok {
			names[ident.Name] = true
		}

		return true
	})
}
