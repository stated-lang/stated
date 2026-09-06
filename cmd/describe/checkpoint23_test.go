package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCheckpoint23IndexedReadCLI(t *testing.T) {
	base := []string{"-context", "../../docs/checkpoints/checkpoint-23/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-23/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute"}
	for _, tc := range []struct {
		source, inputs string
		want           []any
	}{
		{"gather.txt", "gather-inputs.json", []any{float64(30), float64(10), float64(30)}},
		{"guarded-gather.txt", "guarded-inputs.json", []any{float64(20)}},
		{"computed-positions.txt", "computed-inputs.json", []any{float64(10), float64(30), float64(50)}},
		{"prepared-source.txt", "prepared-inputs.json", []any{float64(2), float64(9)}},
		{"state-driven.txt", "state-inputs.json", []any{float64(10), float64(20), float64(30)}},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-23/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-23/"+tc.inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%s: %d %s", tc.source, code, errout.String())
		}
		var wire struct {
			ResultType string            `json:"result_type"`
			Result     []any             `json:"result"`
			Trace      []json.RawMessage `json:"trace"`
		}
		if err := json.Unmarshal(out.Bytes(), &wire); err != nil || wire.ResultType != "sequence<int64>" || !reflect.DeepEqual(wire.Result, tc.want) || len(wire.Trace) == 0 {
			t.Fatalf("%s wire = %v %s", tc.source, err, out.String())
		}
	}

	for _, tc := range []struct{ source, inputs, category string }{
		{"bounds-failure.txt", "bounds-inputs.json", "execution_bounds"},
		{"position-overflow.txt", "overflow-inputs.json", "execution_overflow"},
	} {
		args := append([]string{"-source", "../../docs/checkpoints/checkpoint-23/" + tc.source}, base...)
		args = append(args, "-inputs", "../../docs/checkpoints/checkpoint-23/"+tc.inputs, "-trace")
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte(tc.category)) {
			t.Fatalf("%s failure = %d %s %s", tc.source, code, out.String(), errout.String())
		}
	}
}
