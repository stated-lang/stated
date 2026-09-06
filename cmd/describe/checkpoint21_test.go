package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint21ObservationCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-21/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-20/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs, resultType string
		want                       any
	}{
		{"final.txt", "sum-inputs.json", "int64", float64(30)},
		{"prefix.txt", "fibonacci-inputs.json", "sequence<int64>", []any{float64(1), float64(1), float64(2), float64(3), float64(5)}},
		{"stopped.txt", "sum-inputs.json", "sequence<int64>", []any{float64(4), float64(11), float64(15)}},
		{"computed.txt", "computed-inputs.json", "sequence<int64>", []any{float64(2), float64(6)}},
		{"final.txt", "empty-inputs.json", "int64", float64(10)},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-21/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-21/"+tc.inputs, "-trace")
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

	args := append([]string{"-source", "../../docs/checkpoints/checkpoint-21/overflow.txt"}, base...)
	args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-21/overflow-inputs.json", "-trace")
	var out, errout bytes.Buffer
	if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte("execution_overflow")) {
		t.Fatalf("overflow: %d %s %s", code, out.String(), errout.String())
	}
}
