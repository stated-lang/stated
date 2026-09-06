package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestAccumulatorCLI(t *testing.T) {
	for _, tc := range []struct {
		source, context, input string
		want                   int64
		failure                string
	}{
		{"count", "context", "inputs", 5, ""},
		{"conditional-count", "conditional.context", "conditional.inputs", 3, ""},
		{"conditional-sum", "conditional.context", "conditional.inputs", 22, ""},
		{"sum", "context", "inputs", 30, ""},
		{"count", "context", "empty", 0, ""},
		{"sum", "context", "boundary", 9223372036854775807, ""},
		{"sum", "context", "overflow", 0, "execution_overflow"},
	} {
		base := []string{"-source", "../../docs/checkpoints/checkpoint-9/" + tc.source + ".txt", "-context", "../../docs/checkpoints/checkpoint-9/" + tc.context + ".json", "-vocabulary", "../../docs/checkpoints/checkpoint-9/vocabulary.json", "-profile", "../../engineering/testdata/profile.json"}
		for _, trace := range []bool{false, true} {
			args := append(append([]string{}, base...), "-execute", "-inputs", "../../docs/checkpoints/checkpoint-9/"+tc.input+".json")
			if trace {
				args = append(args, "-trace")
			}
			var out, errout bytes.Buffer
			code := run(args, &out, &errout)
			if tc.failure != "" {
				if code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte(tc.failure)) {
					t.Fatal(code, &out, &errout)
				}
				continue
			}
			if code != 0 || errout.Len() != 0 {
				t.Fatal(code, &out, &errout)
			}
			var wire struct {
				ResultType string `json:"result_type"`
				Result     *int64
				Steps      uint64
				Trace      []json.RawMessage
			}
			if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.Result == nil || *wire.Result != tc.want || wire.ResultType != "int64" || wire.Steps == 0 || (len(wire.Trace) > 0) != trace {
				t.Fatal(out.String(), err)
			}
		}
		var out, errout bytes.Buffer
		if run(base, &out, &errout) != 0 || !bytes.Contains(out.Bytes(), []byte(`"kind": "checked_add_store"`)) {
			t.Fatal("inspection", &out, &errout)
		}
	}
	var out, errout bytes.Buffer
	args := []string{"-source", "../../docs/checkpoints/checkpoint-9/count.txt", "-context", "../../docs/checkpoints/checkpoint-9/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-9/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute", "-inputs", "../../docs/checkpoints/checkpoint-9/inputs.json", "-steps", "5"}
	if run(args, &out, &errout) != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte("execution_budget")) {
		t.Fatal(&out, &errout)
	}
}
