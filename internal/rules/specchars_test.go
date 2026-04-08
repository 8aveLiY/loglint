package rules_test

import (
	"go/token"
	"testing"

	"github.com/8aveLiY/loglint/internal/logcall"
	"github.com/8aveLiY/loglint/internal/rules"
)

func TestSpecCharsRule(t *testing.T) {
	rule := rules.SpecCharsRule{}

	tests := []struct {
		name    string
		msg     string
		wantErr bool
	}{
		{"clean ok", "server started successfully", false},
		{"exclamation bad", "server started!", true},
		{"question bad", "what happened?", true},
		{"ellipsis bad", "something went wrong...", true},
		{"colon suffix bad", "connection failed:", true},
		{"newline bad", "warning\nsomething happened", true},
		{"emoji rocket bad", "server started 🚀", true},
		{"emoji fire bad", "error occurred 🔥", true},
		{"empty ok", "", false},
		{"dot in middle ok", "e.g. something happened", false},
		{"colon in middle ok", "failed to connect: retrying", false},
		{"numbers ok", "retrying attempt 3", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := logcall.Call{
				Pos:    token.NoPos,
				MsgLit: tt.msg,
			}
			_, got := rule.Check(call)
			if got != tt.wantErr {
				t.Errorf("SpecCharsRule.Check(%q) = %v, want %v", tt.msg, got, tt.wantErr)
			}
		})
	}
}
