package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint18AccumulationCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-18/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-18/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs, resultType string
		integer                    *int64
		sequence                   []int64
	}{
		{"final.txt", "inputs.json", "int64", int64Pointer18(14), nil},
		{"prefix.txt", "inputs.json", "sequence<int64>", nil, []int64{13, 11, 14, 14}},
		{"doubled-prefix.txt", "doubled-inputs.json", "sequence<int64>", nil, []int64{1, 4, 11}},
		{"prepared-initial.txt", "prepared-inputs.json", "sequence<int64>", nil, []int64{4, 6}},
		{"empty-final.txt", "empty-inputs.json", "int64", int64Pointer18(7), nil},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-18/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-18/"+tc.inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%s: %d %s", tc.source, code, errout.String())
		}
		var wire struct {
			ResultType string            `json:"result_type"`
			Result     json.RawMessage   `json:"result"`
			Trace      []json.RawMessage `json:"trace"`
		}
		if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.ResultType != tc.resultType || len(wire.Trace) == 0 {
			t.Fatalf("%s: %v %s", tc.source, err, out.String())
		}
		if tc.integer != nil {
			var got int64
			if json.Unmarshal(wire.Result, &got) != nil || got != *tc.integer {
				t.Fatalf("integer %s", wire.Result)
			}
		}
		if tc.sequence != nil {
			var got []int64
			if json.Unmarshal(wire.Result, &got) != nil || !reflect.DeepEqual(got, tc.sequence) {
				t.Fatalf("sequence %v", got)
			}
		}
	}
	var out, errout bytes.Buffer
	args := append([]string{"-source", "../../docs/checkpoints/checkpoint-18/overflow-prefix.txt"}, base...)
	args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-18/overflow-inputs.json")
	if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte("execution_overflow")) {
		t.Fatalf("overflow: %d %s %s", code, out.String(), errout.String())
	}
}

func int64Pointer18(v int64) *int64 { return &v }
