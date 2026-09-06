package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint37StoppingCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-37/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-37/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs string
		want           []int64
	}{
		{"fifo.txt", "graph.inputs.json", []int64{0, 1, 2, 3}},
		{"lifo.txt", "graph.inputs.json", []int64{0, 2, 4, 3}},
		{"fifo.txt", "immediate.inputs.json", []int64{0}},
		{"fifo.txt", "exhaustion.inputs.json", []int64{0, 1, 2, 3, 4}},
		{"fifo.txt", "skipped-invalid.inputs.json", []int64{0, 7}},
		{"prepared-target.txt", "prepared.inputs.json", []int64{0, 1, 2, 3}},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-37/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-37/"+tc.inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%s/%s: %d %s", tc.source, tc.inputs, code, errout.String())
		}
		var wire struct {
			ResultType string            `json:"result_type"`
			Result     []int64           `json:"result"`
			Steps      uint64            `json:"steps"`
			Trace      []json.RawMessage `json:"trace"`
		}
		if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.ResultType != "sequence<int64>" || !reflect.DeepEqual(wire.Result, tc.want) || wire.Steps == 0 || len(wire.Trace) == 0 {
			t.Fatalf("%s/%s: %v %s", tc.source, tc.inputs, err, out.String())
		}
	}

	var out, errout bytes.Buffer
	args := append([]string{"-source", "../../docs/checkpoints/checkpoint-37/fifo.txt"}, base...)
	args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-37/reached-bounds.inputs.json")
	if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte("execution_bounds")) {
		t.Fatalf("bounds: %d %s %s", code, out.String(), errout.String())
	}
}
