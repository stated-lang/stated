package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stated-lang/stated/engineering"
)

func TestConditionCLI(t *testing.T) {
	for _, name := range []string{"comparison-first", "membership-first"} {
		base := []string{"-source", "../../docs/checkpoints/checkpoint-8/" + name + ".txt", "-context", "../../docs/checkpoints/checkpoint-7/collection.context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-7/vocabulary.json", "-profile", "../../engineering/testdata/profile.json"}
		var steps uint64
		for _, trace := range []bool{false, true} {
			args := append(append([]string{}, base...), "-execute", "-inputs", "../../docs/checkpoints/checkpoint-7/collection.inputs.json")
			if trace {
				args = append(args, "-trace")
			}
			var out, errout bytes.Buffer
			if run(args, &out, &errout) != 0 || errout.Len() != 0 {
				t.Fatal(&out, &errout)
			}
			var x struct {
				Result     []int64
				ResultType string `json:"result_type"`
				Steps      uint64
				Trace      []engineering.TraceEvent
			}
			if err := json.Unmarshal(out.Bytes(), &x); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(x.Result, []int64{7, 8}) || x.ResultType != "sequence<int64>" || (len(x.Trace) > 0) != trace {
				t.Fatal(x)
			}
			if !trace {
				steps = x.Steps
				continue
			}
			if x.Steps != steps {
				t.Fatal("trace dependency")
			}
			got := []string{}
			for _, e := range x.Trace {
				switch e.Kind {
				case "greater_than":
					got = append(got, "G")
				case "definition_enter":
					got = append(got, "Q")
				case "equality":
					got = append(got, "E")
				case "insert":
					got = append(got, "I")
				}
			}
			want := []string{"G", "G", "Q", "I", "G", "G", "Q", "E", "I", "G", "Q", "E"}
			if name == "membership-first" {
				want = []string{"Q", "G", "Q", "G", "I", "Q", "E", "G", "Q", "E", "G", "I", "Q", "E"}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatal(got)
			}
		}
		var out, errout bytes.Buffer
		if run(base, &out, &errout) != 0 || !bytes.Contains(out.Bytes(), []byte(`"kind": "and"`)) || !bytes.Contains(out.Bytes(), []byte(`"kind": "not"`)) {
			t.Fatal("inspection", &out, &errout)
		}
	}
}
