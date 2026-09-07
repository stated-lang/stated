package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint39InputDependentTabulationCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-39/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-39/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs string
		want           []int64
	}{
		{"nonadjacent.txt", "ordinary.inputs.json", []int64{0, 0, 4, 7, 8, 15, 15}},
		{"nonadjacent.txt", "empty.inputs.json", []int64{0, 0}},
		{"nonadjacent.txt", "negative.inputs.json", []int64{0, 0, 0, 0, 0}},
		{"prepared-source.txt", "ordinary.inputs.json", []int64{0, 0, 4, 7, 8, 15, 15}},
		{"derived-length.txt", "ordinary.inputs.json", []int64{0, 0, 4, 7, 8, 15, 15}},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-39/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-39/"+tc.inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%s/%s: %d %s", tc.source, tc.inputs, code, errout.String())
		}
		var wire struct {
			ResultType string  `json:"result_type"`
			Result     []int64 `json:"result"`
		}
		if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.ResultType != "sequence<int64>" || !reflect.DeepEqual(wire.Result, tc.want) {
			t.Fatalf("%s/%s: %v %s", tc.source, tc.inputs, err, out.String())
		}
	}
	for _, tc := range []struct{ inputs, category string }{{"overflow.inputs.json", "execution_overflow"}, {"bounds.inputs.json", "execution_bounds"}} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-39/nonadjacent.txt"}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-39/"+tc.inputs)
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte(tc.category)) {
			t.Fatalf("%s: %d %s %s", tc.inputs, code, out.String(), errout.String())
		}
	}
}
