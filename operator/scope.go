package operator

import (
	"go/ast"
	"go/parser"
	"go/token"
	gotypes "go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ast/astutil"

	"coderaiser/indra/compare"
	"coderaiser/indra/types"
)

func TemplateValues(node ast.Node, pattern string) types.Vars {
	return compare.GetTemplateValues(node, pattern)
}

func CompareAll(nodes []ast.Node, pattern string) bool {
	for _, node := range nodes {
		if compare.GetTemplateValues(node, pattern) == nil {
			return false
		}
	}
	return len(nodes) > 0
}

func TraversePath(path types.Path, visitors map[string]func(types.Path)) {
	path.Traverse(visitors)
}

func Contains(node ast.Node, pattern string) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		if child != nil && compare.GetTemplateValues(child, pattern) != nil {
			found = true
		}
		return !found
	})
	return found
}

func InsertImport(path types.Path, importPath string) bool {
	file := rootFile(path)
	if file == nil || path.Fset == nil {
		return false
	}
	return astutil.AddImport(path.Fset, file, importPath)
}

func Declare(path types.Path, source string) bool {
	if rest, ok := strings.CutPrefix(source, "import "); ok {
		fields := strings.Fields(rest)
		value, err := strconv.Unquote(fields[len(fields)-1])
		if err != nil {
			return false
		}
		return InsertImport(path, value)
	}
	file := rootFile(path)
	parsed, err := parser.ParseFile(token.NewFileSet(), "", "package p\n"+source, 0)
	if file == nil || err != nil {
		return false
	}
	for _, decl := range parsed.Decls {
		clearPositions(decl)
		file.Decls = append(file.Decls, decl)
	}
	return true
}

func FindFileUp(dir, name string) (string, bool) {
	current, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	for {
		candidate := filepath.Join(current, name)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", false
		}
		current = parent
	}
}

func References(path types.Path, ident *ast.Ident) []*ast.Ident {
	if path.Info == nil {
		return nil
	}
	info := path.Info()
	object := info.ObjectOf(ident)
	if object == nil {
		return nil
	}
	var out []*ast.Ident
	for used, target := range info.Uses {
		if target == object {
			out = append(out, used)
		}
	}
	slices.SortFunc(out, func(a, b *ast.Ident) int { return int(a.Pos() - b.Pos()) })
	return out
}

func IsUsed(path types.Path, ident *ast.Ident) bool {
	return len(References(path, ident)) > 0
}

func GetType(path types.Path, expr ast.Expr) gotypes.Type {
	if path.Info == nil {
		return nil
	}
	return path.Info().TypeOf(expr)
}

func rootFile(path types.Path) *ast.File {
	if file, ok := path.Node.(*ast.File); ok {
		return file
	}
	return findFile(path)
}

func ClearPositions(node ast.Node) {
	clearPositions(node)
}

func clearPositions(node ast.Node) {
	copyPos(node, token.NoPos)
}
