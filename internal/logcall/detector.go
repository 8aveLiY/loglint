package logcall

import (
	"go/ast"
	"go/token"
)

// Call представляет найденный вызов логгера
type Call struct {
	Pos     token.Pos
	MsgLit  string
	msgNode *ast.BasicLit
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

func Extract(file *ast.File) []Call {
	var calls []Call

	ast.Inspect(file, func(n ast.Node) bool {
		callExpr, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		sel, ok := callExpr.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		if !loggerMethods[sel.Sel.Name] {
			return true
		}

		if len(callExpr.Args) == 0 {
			return true
		}

		lit, ok := callExpr.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}

		msg := lit.Value
		if len(msg) < 2 {
			return true
		}

		msg = msg[1 : len(msg)-1]

		calls = append(calls, Call{
			Pos:     lit.Pos(),
			MsgLit:  msg,
			msgNode: lit,
		})
		return true

	})
	return calls
}
