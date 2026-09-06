package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint20PairAccumulationCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-20/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-20/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs string
		want           []int64
	}{
		{"fibonacci.txt", "fibonacci-inputs.json", []int64{5, 8}},
		{"sum-count.txt", "sum-count-inputs.json", []int64{30, 5}},
		{"sum-count.txt", "empty-inputs.json", []int64{9, -2}},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-20/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-20/"+tc.inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%s: %d %s", tc.source, code, errout.String())
		}
		var wire struct {
			ResultType string            `json:"result_type"`
			Result     []int64           `json:"result"`
			Trace      []json.RawMessage `json:"trace"`
		}
		if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.ResultType != "pair<int64,int64>" || !reflect.DeepEqual(wire.Result, tc.want) || len(wire.Trace) == 0 {
			t.Fatalf("wire = %v %s", err, out.String())
		}
	}
	for _, inputs := range []string{"first-overflow-inputs.json", "second-overflow-inputs.json"} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-20/sum-count.txt"}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-20/"+inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte("execution_overflow")) {
			t.Fatalf("overflow %s: %d %s %s", inputs, code, out.String(), errout.String())
		}
	}
}
