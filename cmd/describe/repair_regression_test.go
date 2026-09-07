package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepairInterpreterDuplicateInputExitContract(t *testing.T) {
	base := []string{
		"-source", "../../release/regressions/task-1/program.ce",
		"-context", "../../release/regressions/task-1/context.json",
		"-vocabulary", "../../release/library/vocabulary.json",
		"-profile", "../../release/library/profile.json",
		"-execute",
	}
	for _, tc := range []struct {
		name, input, message string
	}{
		{"duplicate sequence", `{"input":[],"input":[7],"threshold":4}`, `duplicate JSON key "input"`},
		{"duplicate scalar", `{"input":[],"threshold":4,"threshold":5}`, `duplicate JSON key "threshold"`},
		{"escaped equivalent", `{"input":[],"threshold":4,"thr\u0065shold":5}`, `duplicate JSON key "threshold"`},
		{"trailing", `{"input":[],"threshold":4} {}`, "trailing JSON"},
		{"malformed", `{"input":[],"threshold":4`, "EOF"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "inputs.json")
			if err := os.WriteFile(path, []byte(tc.input), 0o600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if code := run(append(append([]string{}, base...), "-inputs", path), &stdout, &stderr); code != 1 || stdout.Len() != 0 {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
			var diagnostic struct {
				Category string `json:"category"`
				Message  string `json:"message"`
			}
			if err := json.Unmarshal(stderr.Bytes(), &diagnostic); err != nil || diagnostic.Category != "runtime_input" || !strings.Contains(diagnostic.Message, tc.message) {
				t.Fatalf("diagnostic=%q err=%v", stderr.String(), err)
			}
		})
	}
}
