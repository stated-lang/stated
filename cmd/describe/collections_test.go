package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/stated-lang/stated/engineering"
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

func TestCheckpoint16CollectionTransformationCLI(t *testing.T) {
	var context engineering.Context
	var vocabulary engineering.Vocabulary
	for path, destination := range map[string]any{
		"../../docs/checkpoints/checkpoint-14/context.json":    &context,
		"../../docs/checkpoints/checkpoint-13/vocabulary.json": &vocabulary,
	} {
		data, err := os.ReadFile(path)
		if err != nil || engineering.Decode(data, destination) != nil {
			t.Fatal(path, err)
		}
	}
	if err := engineering.LoadDefinitionSources(&vocabulary, "../../docs/checkpoints/checkpoint-13"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for i := range vocabulary.Definitions {
		body := vocabulary.Sources[vocabulary.Definitions[i].BodyFile]
		vocabulary.Definitions[i].BodyFile = "existing-" + vocabulary.Definitions[i].ID + ".txt"
		if err := os.WriteFile(filepath.Join(dir, vocabulary.Definitions[i].BodyFile), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	vocabulary.Definitions = append(vocabulary.Definitions,
		engineering.Definition{ID: "integer-double", Result: "int64", BodyFile: "double.txt", Participants: []engineering.Formal{{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}},
		engineering.Definition{ID: "integer-quadruple", Result: "int64", BodyFile: "quadruple.txt", Participants: []engineering.Formal{{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}},
	)
	vocabulary.Terms = append(vocabulary.Terms,
		engineering.Term{ID: "doubled-value", Canonical: "the doubled value of", Forms: []string{"the doubled value of"}, Category: "integer_concept", Operation: "produce", Participants: []engineering.Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "ordinary scalar definition", Realization: &engineering.Realization{Kind: "composed", Definition: "integer-double", Bindings: []engineering.Binding{{Formal: "input", Actual: "value"}}}},
		engineering.Term{ID: "quadrupled-value", Canonical: "the quadrupled value of", Forms: []string{"the quadrupled value of"}, Category: "integer_concept", Operation: "produce", Participants: []engineering.Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "ordinary scalar definition", Realization: &engineering.Realization{Kind: "composed", Definition: "integer-quadruple", Bindings: []engineering.Binding{{Formal: "input", Actual: "value"}}}},
	)
	files := map[string][]byte{
		"context.json": mustJSON(t, context), "vocabulary.json": mustJSON(t, vocabulary), "inputs.json": []byte(`{"input":[2,-3,0],"reference":[],"candidate":0,"threshold":0,"cutoff":0}`),
		"double.txt":    []byte("Return the sum of the input value and the input value using checked addition."),
		"quadruple.txt": []byte("Return the doubled value of the doubled value of the input value."),
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		source string
		want   []int64
	}{
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the doubled value of that value before appending it.", []int64{4, -6, 0}},
		{"Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold. Replace each retained value with the doubled value of that value before appending it.", []int64{4}},
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the quadrupled value of that value before appending it.", []int64{8, -12, 0}},
	} {
		if err := os.WriteFile(filepath.Join(dir, "source.txt"), []byte(tc.source), 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{"-source", filepath.Join(dir, "source.txt"), "-context", filepath.Join(dir, "context.json"), "-vocabulary", filepath.Join(dir, "vocabulary.json"), "-profile", "../../engineering/testdata/profile.json", "-execute", "-inputs", filepath.Join(dir, "inputs.json"), "-trace"}
		var out, errout bytes.Buffer
		if code := run(args, &out, &errout); code != 0 || errout.Len() != 0 {
			t.Fatalf("%d %s", code, errout.String())
		}
		var result struct {
			Result     []int64 `json:"result"`
			ResultType string  `json:"result_type"`
		}
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.ResultType != "sequence<int64>" || !reflect.DeepEqual(result.Result, tc.want) {
			t.Fatalf("%v %s", err, out.String())
		}
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
