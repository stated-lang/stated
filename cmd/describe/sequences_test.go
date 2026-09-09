package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stated-lang/stated/engineering"
)

func TestSequenceConceptCLI(t *testing.T) {
	for _, name := range []string{"distinct", "copy", "nested"} {
		for _, input := range []string{"absent", "present", "empty"} {
			for _, trace := range []bool{false, true} {
				args := []string{"-source", "../../docs/checkpoints/checkpoint-6/" + name + ".txt", "-context", "../../docs/checkpoints/checkpoint-6/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-6/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute", "-inputs", "../../docs/checkpoints/checkpoint-6/" + input + ".json"}
				if trace {
					args = append(args, "-trace")
				}
				var out, errout bytes.Buffer
				if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
					t.Fatal(code, &out, &errout)
				}
				var x struct {
					Result     *bool
					ResultType string `json:"result_type"`
					Steps      uint64
					Trace      []engineering.TraceEvent
				}
				if err := json.Unmarshal(out.Bytes(), &x); err != nil {
					t.Fatal(err)
				}
				if x.Result == nil || *x.Result != (input == "present") || x.ResultType != "" || x.Steps == 0 || (len(x.Trace) > 0) != trace {
					t.Fatal(out.String())
				}
				if trace {
					// Final search's returned source is the last explicitly bound result.
					var bound engineering.TraceEvent
					for _, e := range x.Trace {
						if e.Kind == "result_bind" {
							bound = e
						}
					}
					got := []int64{}
					definitions := []string{}
					lengths := []int{}
					for _, e := range x.Trace {
						if e.Kind == "equality" && e.Left.Source == bound.Source && e.Left.SourceActivation == bound.SourceActivation {
							got = append(got, e.Left.Value)
						}
						if e.Kind == "definition_return" && e.ResultType == "sequence<int64>" {
							definitions = append(definitions, e.Definition)
							lengths = append(lengths, *e.Length)
						}
					}
					want := []int64{4, 7, 8}
					wantDefs := []string{"stable-integer-collection"}
					wantLengths := []int{3}
					if name == "copy" {
						want = []int64{4, 7, 4, 8, 7}
						wantDefs = []string{"integer-sequence-copy"}
						wantLengths = []int{5}
					}
					if name == "nested" {
						wantDefs = []string{"stable-integer-collection", "integer-sequence-copy"}
						wantLengths = []int{3, 3}
					}
					if input == "present" {
						want = []int64{4}
					}
					if input == "empty" {
						want = []int64{}
						wantLengths = make([]int, len(wantDefs))
					}
					if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(definitions, wantDefs) || !reflect.DeepEqual(lengths, wantLengths) {
						t.Fatal(name, input, got, definitions, lengths)
					}
				}
			}
		}
		base := []string{"-source", "../../docs/checkpoints/checkpoint-6/" + name + ".txt", "-context", "../../docs/checkpoints/checkpoint-6/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-6/vocabulary.json", "-profile", "../../engineering/testdata/profile.json"}
		var out, errout bytes.Buffer
		if run(base, &out, &errout) != 0 || !bytes.Contains(out.Bytes(), []byte(`"kind": "bind_result"`)) {
			t.Fatal("inspection", &out, &errout)
		}
		out.Reset()
		errout.Reset()
		if run(append(base, "-execute", "-inputs", "../../docs/checkpoints/checkpoint-6/absent.json", "-steps", "5", "-trace"), &out, &errout) != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte(`"category":"execution_budget"`)) {
			t.Fatal("budget CLI", &out, &errout)
		}
	}
}
