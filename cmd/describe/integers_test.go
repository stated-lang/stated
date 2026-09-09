package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stated-lang/stated/engineering"
)

func TestIntegerOperandCLI(t *testing.T) {
	for _, tc := range []struct {
		source, context, input      string
		want                        []int64
		integerCalls, sequenceCalls int
		failure                     string
	}{
		{"count", "context", "inputs", []int64{4, 5}, 4, 0, ""},
		{"nested", "context", "inputs", []int64{3, 4, 5}, 4, 4, ""},
		{"sum", "conditional.context", "sum.inputs", []int64{7}, 1, 0, ""},
		{"sum", "conditional.context", "skipped-overflow", []int64{}, 0, 0, ""},
		{"sum", "conditional.context", "empty-overflow", []int64{}, 0, 0, ""},
		{"sum", "conditional.context", "reached-overflow", nil, 0, 0, "execution_overflow"},
	} {
		base := []string{"-source", "../../docs/checkpoints/checkpoint-10/" + tc.source + ".txt", "-context", "../../docs/checkpoints/checkpoint-10/" + tc.context + ".json", "-vocabulary", "../../docs/checkpoints/checkpoint-10/vocabulary.json", "-profile", "../../engineering/testdata/profile.json"}
		var steps uint64
		for _, trace := range []bool{false, true} {
			args := append(append([]string{}, base...), "-execute", "-inputs", "../../docs/checkpoints/checkpoint-10/"+tc.input+".json")
			if trace {
				args = append(args, "-trace")
			}
			var out, errout bytes.Buffer
			code := run(args, &out, &errout)
			if tc.failure != "" {
				if code != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte(tc.failure)) {
					t.Fatal(code, &out, &errout)
				}
				continue
			}
			var x struct {
				ResultType string `json:"result_type"`
				Result     []int64
				Steps      uint64
				Trace      []engineering.TraceEvent
			}
			if code != 0 || errout.Len() != 0 {
				t.Fatal(code, &out, &errout)
			}
			if e := json.Unmarshal(out.Bytes(), &x); e != nil || x.ResultType != "sequence<int64>" || !reflect.DeepEqual(x.Result, tc.want) || (len(x.Trace) > 0) != trace {
				t.Fatal(out.String(), e)
			}
			if !trace {
				steps = x.Steps
				continue
			}
			if x.Steps != steps {
				t.Fatal("trace changes budget")
			}
			integers, sequences := 0, 0
			for _, e := range x.Trace {
				if e.Kind == "definition_return" {
					if e.ResultType == "int64" {
						integers++
					}
					if e.ResultType == "sequence<int64>" {
						sequences++
					}
				}
			}
			if integers != tc.integerCalls || sequences != tc.sequenceCalls {
				t.Fatal("producer placement", integers, sequences)
			}
		}
		var out, errout bytes.Buffer
		if run(base, &out, &errout) != 0 || !bytes.Contains(out.Bytes(), []byte(`"kind": "bind_result"`)) {
			t.Fatal("inspection", &out, &errout)
		}
	}
}
