package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint38TabulationCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-38/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-38/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs string
		want           []int64
	}{
		{"fibonacci.txt", "fibonacci.inputs.json", []int64{0, 1, 1, 2, 3, 5, 8, 13}},
		{"position-addition.txt", "position.inputs.json", []int64{10, 11, 13, 16, 20}},
		{"fibonacci.txt", "zero.inputs.json", []int64{}},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-38/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-38/"+tc.inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%s/%s: %d %s", tc.source, tc.inputs, code, errout.String())
		}
		var wire struct {
			ResultType string  `json:"result_type"`
			Result     []int64 `json:"result"`
			Steps      uint64  `json:"steps"`
		}
		if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.ResultType != "sequence<int64>" || !reflect.DeepEqual(wire.Result, tc.want) || wire.Steps == 0 {
			t.Fatalf("%s/%s: %v %s", tc.source, tc.inputs, err, out.String())
		}
	}
	for _, tc := range []struct{ inputs, category string }{{"insufficient.inputs.json", "execution_bounds"}, {"overflow.inputs.json", "execution_overflow"}} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-38/fibonacci.txt"}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-38/"+tc.inputs)
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte(tc.category)) {
			t.Fatalf("%s: %d %s %s", tc.inputs, code, out.String(), errout.String())
		}
	}
}
