package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint22IterationCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-22/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-22/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs, resultType string
		want                       any
	}{
		{"doubling.txt", "doubling-inputs.json", "int64", float64(8)},
		{"doubling-prefix.txt", "doubling-inputs.json", "sequence<int64>", []any{float64(2), float64(4), float64(8)}},
		{"fibonacci-prefix.txt", "fibonacci-inputs.json", "sequence<int64>", []any{float64(1), float64(1), float64(2), float64(3), float64(5), float64(8), float64(13), float64(21)}},
		{"fibonacci-final.txt", "fibonacci-inputs.json", "pair<int64,int64>", []any{float64(21), float64(34)}},
		{"fibonacci-observed.txt", "fibonacci-inputs.json", "int64", float64(34)},
		{"fibonacci-prefix.txt", "initial-above-inputs.json", "sequence<int64>", []any{float64(20)}},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-22/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-22/"+tc.inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%s: %d %s", tc.source, code, errout.String())
		}
		var wire struct {
			ResultType string            `json:"result_type"`
			Result     any               `json:"result"`
			Trace      []json.RawMessage `json:"trace"`
		}
		if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.ResultType != tc.resultType || !reflect.DeepEqual(wire.Result, tc.want) || len(wire.Trace) == 0 {
			t.Fatalf("wire = %v %s", err, out.String())
		}
	}

	for _, tc := range []struct {
		inputs   string
		steps    string
		category string
	}{{"overflow-inputs.json", "100", "execution_overflow"}, {"nonterminating-inputs.json", "40", "execution_budget"}} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-22/doubling.txt"}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-22/"+tc.inputs, "-steps", tc.steps, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte(tc.category)) {
			t.Fatalf("failure: %d %s %s", code, out.String(), errout.String())
		}
	}
}
