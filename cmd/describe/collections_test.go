package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCollectionCLI(t *testing.T) {
	for _, name := range []string{"conditional", "unconditional"} {
		for _, empty := range []bool{false, true} {
			for _, trace := range []bool{false, true} {
				input := "inputs"
				want := []int64{4, 7, 8}
				if name == "unconditional" {
					want = []int64{4, 7, 4, 8, 7}
				}
				if empty {
					input = "empty"
					want = []int64{}
				}
				args := []string{"-source", "../../docs/checkpoints/checkpoint-5/" + name + ".txt", "-context", "../../docs/checkpoints/checkpoint-5/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-5/vocabulary.json", "-profile", "../../engineering/testdata/profile.json", "-execute", "-inputs", "../../docs/checkpoints/checkpoint-5/" + input + ".json"}
				if trace {
					args = append(args, "-trace")
				}
				var out, errout bytes.Buffer
				if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
					t.Fatal(code, &out, &errout)
				}
				var result struct {
					ResultType string  `json:"result_type"`
					Result     []int64 `json:"result"`
					Steps      uint64
					Trace      []json.RawMessage
				}
				if e := json.Unmarshal(out.Bytes(), &result); e != nil {
					t.Fatal(e)
				}
				if result.ResultType != "sequence<int64>" || !reflect.DeepEqual(result.Result, want) || result.Steps == 0 || (len(result.Trace) > 0) != trace {
					t.Fatal(out.String())
				}
			}
		}
		base := []string{"-source", "../../docs/checkpoints/checkpoint-5/" + name + ".txt", "-context", "../../docs/checkpoints/checkpoint-5/context.json", "-vocabulary", "../../docs/checkpoints/checkpoint-5/vocabulary.json", "-profile", "../../engineering/testdata/profile.json"}
		var out, errout bytes.Buffer
		if run(base, &out, &errout) != 0 || !bytes.Contains(out.Bytes(), []byte(`"kind": "value_scope"`)) || bytes.Contains(out.Bytes(), []byte(`"result_type"`)) {
			t.Fatal("inspection", &out, &errout)
		}
		out.Reset()
		errout.Reset()
		if run(append(base, "-execute", "-inputs", "../../docs/checkpoints/checkpoint-5/inputs.json", "-steps", "5", "-trace"), &out, &errout) != 1 || out.Len() != 0 {
			t.Fatal("expected diagnostic only", &out, &errout)
		}
		var diagnostic struct{ Category string }
		if json.Unmarshal(errout.Bytes(), &diagnostic) != nil || diagnostic.Category != "execution_budget" {
			t.Fatal(errout.String())
		}
	}
}
