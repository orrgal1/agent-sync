package daemon

import (
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{"help", []string{"--help"}, ExitOK, "Usage:", ""},
		{"unknown argument", []string{"--bogus"}, ExitUsage, "", "unknown argument"},
		{"serve stubbed", nil, ExitNotImplemented, "", "not implemented"},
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
