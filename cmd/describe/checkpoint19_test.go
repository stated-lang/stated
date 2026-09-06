package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint19EarlyStoppingCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-19/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-19/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		name, source, inputs, resultType string
		integer                          *int64
		sequence                         []int64
	}{
		{"final", "final.txt", "inputs.json", "int64", int64Pointer18(7), nil},
		{"prefix", "prefix.txt", "inputs.json", "sequence<int64>", nil, []int64{3, 7}},
		{"equality", "prefix.txt", "equality-inputs.json", "sequence<int64>", nil, []int64{2, 5, 6}},
		{"initial above", "prefix.txt", "initial-above-inputs.json", "sequence<int64>", nil, []int64{-10, 20}},
		{"doubled", "doubled-prefix.txt", "doubled-inputs.json", "sequence<int64>", nil, []int64{1, 4, 11}},
		{"skipped overflow", "prefix.txt", "skipped-overflow-inputs.json", "sequence<int64>", nil, []int64{1}},
		{"empty", "prefix.txt", "empty-inputs.json", "sequence<int64>", nil, []int64{}},
		{"no match", "prefix.txt", "no-match-inputs.json", "sequence<int64>", nil, []int64{1, 3}},
		{"last", "prefix.txt", "last-inputs.json", "sequence<int64>", nil, []int64{1, 3}},
		{"prepared limit", "prepared-limit.txt", "prepared-limit-inputs.json", "sequence<int64>", nil, []int64{3, 7}},
		{"producer consumer", "producer-consumer.txt", "producer-consumer-inputs.json", "int64", int64Pointer18(10), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"-source", "../../docs/checkpoints/checkpoint-19/" + tc.source}, base...)
			args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-19/"+tc.inputs, "-trace")
			var out, errout bytes.Buffer
			if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
				t.Fatalf("exit %d: %s", code, errout.String())
			}
			var wire struct {
				ResultType string            `json:"result_type"`
				Result     json.RawMessage   `json:"result"`
				Trace      []json.RawMessage `json:"trace"`
			}
			if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.ResultType != tc.resultType || len(wire.Trace) == 0 {
				t.Fatalf("wire: %v %s", err, out.String())
			}
			if tc.integer != nil {
				var got int64
				if json.Unmarshal(wire.Result, &got) != nil || got != *tc.integer {
					t.Fatalf("integer %s", wire.Result)
				}
			} else {
				var got []int64
				if json.Unmarshal(wire.Result, &got) != nil || !reflect.DeepEqual(got, tc.sequence) {
					t.Fatalf("sequence %v", got)
				}
			}
		})
	}

	args := append([]string{"-source", "../../docs/checkpoints/checkpoint-19/prefix.txt"}, base...)
	args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-19/reached-overflow-inputs.json", "-trace")
	var out, errout bytes.Buffer
	if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte("execution_overflow")) {
		t.Fatalf("overflow: %d %s %s", code, out.String(), errout.String())
	}
}
