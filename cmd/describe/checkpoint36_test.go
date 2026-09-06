package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint36GraphCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-36/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-36/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs string
		want           []int64
	}{
		{"fifo.txt", "graph.inputs.json", []int64{0, 1, 2, 3, 4}},
		{"lifo.txt", "graph.inputs.json", []int64{0, 2, 4, 3, 1}},
		{"fifo.txt", "empty.inputs.json", []int64{}},
		{"fifo.txt", "cycle.inputs.json", []int64{0, 1}},
		{"fifo.txt", "duplicate-neighbors.inputs.json", []int64{0, 1}},
		{"fifo.txt", "isolated.inputs.json", []int64{0}},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-36/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-36/"+tc.inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%s/%s: %d %s", tc.source, tc.inputs, code, errout.String())
		}
		var wire struct {
			ResultType string            `json:"result_type"`
			Result     []int64           `json:"result"`
			Trace      []json.RawMessage `json:"trace"`
		}
		if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.ResultType != "sequence<int64>" || !reflect.DeepEqual(wire.Result, tc.want) || len(wire.Trace) == 0 {
			t.Fatalf("%s/%s: %v %s", tc.source, tc.inputs, err, out.String())
		}
	}
	var out, errout bytes.Buffer
	args := append([]string{"-source", "../../docs/checkpoints/checkpoint-36/fifo.txt"}, base...)
	args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-36/bounds.inputs.json")
	if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte("execution_bounds")) {
		t.Fatalf("bounds: %d %s %s", code, out.String(), errout.String())
	}
}
