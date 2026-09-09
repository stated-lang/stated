package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stated-lang/stated/engineering"
)

func TestParameterizedSequenceCLI(t *testing.T) {
	for _, name := range []string{"application", "nested", "collection"} {
		context := "context.json"
		input := "absent.json"
		if name == "collection" {
			context = "collection.context.json"
			input = "collection.inputs.json"
		}
		base := []string{"-source", "../../docs/checkpoints/checkpoint-7/" + name + ".txt", "-context", "../../docs/checkpoints/checkpoint-7/" + context, "-vocabulary", "../../docs/checkpoints/checkpoint-7/vocabulary.json", "-profile", "../../engineering/testdata/profile.json"}
		for _, trace := range []bool{false, true} {
			args := append(append([]string{}, base...), "-execute", "-inputs", "../../docs/checkpoints/checkpoint-7/"+input)
			if trace {
				args = append(args, "-trace")
			}
			var out, errout bytes.Buffer
			if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
				t.Fatal(code, &out, &errout)
			}
			var x struct {
				Result     json.RawMessage
				ResultType string `json:"result_type"`
				Steps      uint64
				Trace      []engineering.TraceEvent
			}
			if err := json.Unmarshal(out.Bytes(), &x); err != nil {
				t.Fatal(err)
			}
			if x.Steps == 0 || (len(x.Trace) > 0) != trace {
				t.Fatal(x)
			}
			if name == "collection" {
				var got []int64
				if err := json.Unmarshal(x.Result, &got); err != nil || x.ResultType != "sequence<int64>" || !reflect.DeepEqual(got, []int64{7, 8, 7}) {
					t.Fatal(x)
				}
			} else if string(x.Result) != "false" || x.ResultType != "" {
				t.Fatal(x)
			}
			if trace {
				selected, final := []int64{}, []int64{}
				var bound engineering.TraceEvent
				for _, e := range x.Trace {
					if e.Kind == "greater_than" {
						selected = append(selected, e.Left.Value)
					}
					if e.Kind == "result_bind" {
						bound = e
					}
					if e.Kind == "equality" {
						if e.Left.Source != bound.Source || e.Left.SourceActivation != bound.SourceActivation {
							t.Fatal("consumer source mismatch")
						}
						final = append(final, e.Left.Value)
					}
				}
				if !reflect.DeepEqual(selected, []int64{4, 7, 4, 8, 7}) {
					t.Fatal(selected)
				}
				if name != "collection" && !reflect.DeepEqual(final, []int64{7, 8, 7}) {
					t.Fatal(final)
				}
			}
		}
		var out, errout bytes.Buffer
		if run(base, &out, &errout) != 0 || !bytes.Contains(out.Bytes(), []byte(`"kind": "greater_than"`)) {
			t.Fatal("inspection", &out, &errout)
		}
		if name != "collection" && !bytes.Contains(out.Bytes(), []byte(`"kind": "bind_result"`)) {
			t.Fatal("missing result binding")
		}
		out.Reset()
		errout.Reset()
		if run(append(base, "-execute", "-inputs", "../../docs/checkpoints/checkpoint-7/"+input, "-steps", "5"), &out, &errout) != 1 || out.Len() != 0 || !bytes.Contains(errout.Bytes(), []byte(`"category":"execution_budget"`)) {
			t.Fatal("budget", &out, &errout)
		}
	}
}
