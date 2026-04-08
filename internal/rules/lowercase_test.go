package rules_test

import (
	"go/token"
	"testing"

	"github.com/8aveLiY/loglint/internal/logcall"
	"github.com/8aveLiY/loglint/internal/rules"
)

func TestLowercaseRule(t *testing.T) {
	rule := rules.LowercaseRule{}

	tests := []struct {
		name    string
		msg     string
		wantErr bool
	}{
		{"lowercase ok", "starting server", false},
		{"uppercase bad", "Starting server", true},
		{"empty ok", "", false},
		{"digit start ok", "404 not found", false},
		{"cyrillic upper bad", "Запуск сервера", true},
		{"single lower ok", "s", false},
		{"single upper bad", "S", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := logcall.Call{
				Pos:    token.NoPos,
				MsgLit: tt.msg,
			}
			_, got := rule.Check(call)
			if got != tt.wantErr {
				t.Errorf("LowercaseRule.Check(%q) = %v, want %v", tt.msg, got, tt.wantErr)
			}
		})
	}
}
