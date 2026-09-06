package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint24PreUpdateGuardCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-23/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-23/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute", "-trace"}
	for _, tc := range []struct {
		source, inputs, resultType string
		want                       any
	}{{"final.txt", "basic-inputs.json", "int64", float64(8)}, {"prefix.txt", "basic-inputs.json", "sequence<int64>", []any{float64(2), float64(4), float64(8)}}, {"prefix.txt", "equality-inputs.json", "sequence<int64>", []any{}}, {"indexed.txt", "indexed-inputs.json", "sequence<int64>", []any{float64(10), float64(20), float64(30)}}, {"prepared-indexed.txt", "empty-inputs.json", "sequence<int64>", []any{}}} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-24/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-24/"+tc.inputs)
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%s/%s: %d %s", tc.source, tc.inputs, code, errout.String())
		}
		var wire struct {
			ResultType string            `json:"result_type"`
			Result     any               `json:"result"`
			Trace      []json.RawMessage `json:"trace"`
		}
		if err := json.Unmarshal(out.Bytes(), &wire); err != nil {
			t.Fatalf("%s wire: %v %s", tc.source, err, out.String())
		}
		got := wire.Result
		if wire.ResultType != tc.resultType || !reflect.DeepEqual(got, tc.want) || len(wire.Trace) == 0 {
			t.Fatalf("%s/%s wire = %#v", tc.source, tc.inputs, wire)
		}
	}
}
