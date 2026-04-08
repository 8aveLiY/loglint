package logcall

import (
	"go/ast"
	"go/token"
)

// Call представляет найденный вызов логгера
type Call struct {
	Pos     token.Pos
	MsgLit  string
	MsgNode *ast.BasicLit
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

		lit, ok := callExpr.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}

		// Убираем кавычки из строки
		msg := lit.Value
		if len(msg) < 2 {
			return true
		}
		msg = msg[1 : len(msg)-1] // убираем " с обоих концов

		calls = append(calls, Call{
			Pos:     lit.Pos(),
			MsgLit:  msg,
			MsgNode: lit,
		})

		return true
	})

	return calls
}
