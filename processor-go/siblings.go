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

func siblingFiles(path string, fset *token.FileSet) []*ast.File {
	var files []*ast.File
	dir := filepath.Dir(path)
	current, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.PackageClauseOnly)
	if err != nil {
		return nil
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, match := range matches {
		if filepath.Base(match) == filepath.Base(path) {
			continue
		}
		file, err := parser.ParseFile(fset, match, nil, 0)
		if err == nil && file.Name.Name == current.Name.Name {
			files = append(files, file)
		}
	}
	return files
}
