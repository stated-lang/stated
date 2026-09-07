package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestCheckpoint41FinalTabulationObservationsCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-41/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-41/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs string
		want           int64
		steps          uint64
	}{
		{"nonadjacent-final.txt", "nonadjacent.inputs.json", 15, 219},
		{"fibonacci-doubled.txt", "fibonacci.inputs.json", 26, 180},
		{"position-length.txt", "position.inputs.json", 5, 89},
		{"zero-extension.txt", "zero-extension.inputs.json", 10, 22},
		{"empty-length.txt", "empty.inputs.json", 0, 15},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-41/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-41/"+tc.inputs)
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
			t.Fatalf("%s/%s: code=%d stdout=%s stderr=%s", tc.source, tc.inputs, code, stdout.String(), stderr.String())
		}
		var execution struct {
			ResultType string `json:"result_type"`
			Result     int64  `json:"result"`
			Steps      uint64 `json:"steps"`
		}
		if err := json.Unmarshal(stdout.Bytes(), &execution); err != nil || execution.ResultType != "int64" || execution.Result != tc.want || execution.Steps != tc.steps {
			t.Fatalf("%s/%s: %#v / %v", tc.source, tc.inputs, execution, err)
		}
	}

	for _, tc := range []struct {
		source, inputs, category string
	}{
		{"empty-entry.txt", "empty.inputs.json", "execution_bounds"},
		{"final-overflow.txt", "overflow.inputs.json", "execution_overflow"},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-41/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-41/"+tc.inputs)
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 1 || stdout.Len() != 0 || !bytes.Contains(stderr.Bytes(), []byte(tc.category)) {
			t.Fatalf("%s/%s: code=%d stdout=%s stderr=%s", tc.source, tc.inputs, code, stdout.String(), stderr.String())
		}
	}
}
