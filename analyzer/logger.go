package analyzer

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
)

func extractLogMessage(call *ast.CallExpr, pass *analysis.Pass) (string, token.Pos) {
	if len(call.Args) == 0 {
		return "", 0
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", 0
	}

	obj := pass.TypesInfo.Uses[sel.Sel]
	if obj == nil {
		return "", 0
	}

	pkg := obj.Pkg()
	if pkg == nil {
		return "", 0
	}

	if !isSupportedLogger(pkg.Path(), sel.Sel.Name) {
		return "", 0
	}

	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok {
		return "", 0
	}

	return trimQuotes(lit.Value), lit.Pos()
}

func isSupportedLogger(pkg, method string) bool {
	if pkg == "log/slog" {
		return true
	}
	if pkg == "go.uber.org/zap" {
		return true
	}
	return false
}

func trimQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') ||
			(s[0] == '`' && s[len(s)-1] == '`') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
