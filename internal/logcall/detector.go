package logcall

import (
	"go/ast"
	"go/token"
)

// Call представляет найденный вызов логгера
type Call struct {
	Pos      token.Pos
	MsgLit   string
	MsgNode  *ast.BasicLit
	IsConcat bool
	RawExpr  ast.Expr
}

// loggerMethods - методы, которые мы считаем лог-вызовами
var loggerMethods = map[string]bool{
	"Debug":   true,
	"Info":    true,
	"Warn":    true,
	"Warning": true,
	"Error":   true,
	"Fatal":   true,
	"Panic":   true,
	"Print":   true,
	"Printf":  true,
	"Println": true,
}

// Extract находит все вызовы логгеров в файле и возвращает список Call.
func Extract(file *ast.File) []Call {
	var calls []Call

	ast.Inspect(file, func(n ast.Node) bool {
		// Нас интересуют только вызовы функций
		callExpr, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		// Вызов должен быть методом: selector.Method(...)
		sel, ok := callExpr.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		// Метод должен быть в нашем списке
		if !loggerMethods[sel.Sel.Name] {
			return true
		}

		// Первый аргумент должен быть строковым литералом
		if len(callExpr.Args) == 0 {
			return true
		}

		firstArg := callExpr.Args[0]

		switch arg := firstArg.(type) {
		case *ast.BasicLit:
			if arg.Kind != token.STRING {
				return true
			}
			msg := stripQuotes(arg.Value)
			calls = append(calls, Call{
				Pos:      arg.Pos(),
				MsgLit:   msg,
				MsgNode:  arg,
				IsConcat: false,
				RawExpr:  arg,
			})

		case *ast.BinaryExpr:
			msg := extractStringParts(arg)
			calls = append(calls, Call{
				Pos:      arg.Pos(),
				MsgLit:   msg,
				IsConcat: true,
				RawExpr:  arg,
			})
		}
		return true
	})

	return calls
}

// extractStringParts рекурсивно собирает все строковые литералы из бинарного выражения конкатенации
func extractStringParts(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			return stripQuotes(e.Value)
		}
	case *ast.BinaryExpr:
		return extractStringParts(e.X) + extractStringParts(e.Y)
	}
	// Если это переменная или что-то другое - возвращаем пустую строку
	// но сам факт конкатенации уже записан в IsConcat
	return ""
}

func stripQuotes(s string) string {
	if len(s) < 2 {
		return s
	}
	return s[1 : len(s)-1]
}
