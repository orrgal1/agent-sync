package cli

import (
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string // substring of stdout
		wantErr  string // substring of stderr
	}{
		{"no args prints usage", nil, ExitUsage, "", "Usage:"},
		{"help", []string{"help"}, ExitOK, "Usage:", ""},
		{"help flag", []string{"--help"}, ExitOK, "Usage:", ""},
		{"unknown command", []string{"bogus"}, ExitUsage, "", "unknown command"},
		{"lock stubbed", []string{"lock", "res"}, ExitNotImplemented, "", "not implemented"},
		{"unlock stubbed", []string{"unlock", "res"}, ExitNotImplemented, "", "not implemented"},
		{"locks stubbed", []string{"locks"}, ExitNotImplemented, "", "not implemented"},
		{"port needs subcommand", []string{"port"}, ExitUsage, "", "subcommand"},
		{"port claim stubbed", []string{"port", "claim", "p"}, ExitNotImplemented, "", "not implemented"},
		{"port ls stubbed", []string{"port", "ls"}, ExitNotImplemented, "", "not implemented"},
		{"port release stubbed", []string{"port", "release", "p"}, ExitNotImplemented, "", "not implemented"},
		{"unknown port subcommand", []string{"port", "bogus"}, ExitUsage, "", "unknown port subcommand"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, err strings.Builder
			code := Run(tt.args, &out, &err)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if tt.wantOut != "" && !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("stdout %q missing %q", out.String(), tt.wantOut)
			}
			if tt.wantErr != "" && !strings.Contains(err.String(), tt.wantErr) {
				t.Errorf("stderr %q missing %q", err.String(), tt.wantErr)
			}
		})
	}
}
