package lowerCase

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "loglowercase",
	Doc:  "checks that log messages start with lowercase letter",
	Run:  run,
}

var englishRegexp = regexp.MustCompile(`^[a-zA-Z0-9 ]+$`)

var invalidSymbolsRegexp = regexp.MustCompile(`[^a-zA-Z0-9 ]`)

func run(pass *analysis.Pass) (interface{}, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			// Ищем log.Info / log.Error / slog.Info и т.п.
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}

			// Проверяем имя метода
			methodName := sel.Sel.Name
			if methodName != "Info" && methodName != "Error" &&
				methodName != "Warn" && methodName != "Debug" {
				return true
			}

			if len(call.Args) == 0 {
				return true
			}

			// Проверяем первый аргумент
			arg := call.Args[0]
			lit, ok := arg.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}

			// Убираем кавычки
			msg := strings.Trim(lit.Value, `"`)

			if msg == "" {
				return true
			}

			// Первая проверка
			firstRune := []rune(msg)[0]
			if unicode.IsUpper(firstRune) {
				pass.Reportf(lit.Pos(), "log message should start with lowercase letter")
			}

			// Вторая проверка
			if !validateEnglish(msg) {
				pass.Reportf(lit.Pos(), "log message must contain only English letters, numbers, and spaces")
			}

			// Третья проверка
			if invalidSymbolsRegexp.MatchString(msg) {
				pass.Reportf(lit.Pos(), "log message must not contain special symbols or emojis")
			}

			return true
		})
	}

	return nil, nil
}

func validateEnglish(msg string) bool {
	return englishRegexp.MatchString(msg)
}
