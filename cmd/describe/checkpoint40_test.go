package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"sort"
	"testing"

	"github.com/stated-lang/stated/engineering"
)

func checkpoint40Args(source, context, vocabulary string) []string {
	return []string{"-source", "../../docs/checkpoints/checkpoint-40/" + source, "-context", "../../docs/checkpoints/checkpoint-40/" + context, "-vocabulary", "../../docs/checkpoints/checkpoint-40/" + vocabulary, "-profile", "../../engineering/testdata/profile.json"}
}

func TestCheckpoint40PublicCorpus(t *testing.T) {
	args := append(checkpoint40Args("historical.txt", "context-tabulation.json", "vocabulary-historical.json"), "-execute", "-inputs", "../../docs/checkpoints/checkpoint-40/historical.inputs.json")
	var stdout, stderr bytes.Buffer
	if code := run(args, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("historical code=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	var execution struct {
		Result []int64 `json:"result"`
		Steps  uint64  `json:"steps"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &execution); err != nil || !reflect.DeepEqual(execution.Result, []int64{0, 0, 4, 7, 8, 15, 15}) || execution.Steps != 218 {
		t.Fatalf("historical = %#v / %v", execution, err)
	}

	for _, test := range []struct {
		source, context, vocabulary, category string
		candidates                            []string
	}{
		{"ambiguous-scalar.txt", "context-scalar.json", "vocabulary-scalar.json", "reference", []string{"checkpoint40-scalar-sequence", "checkpoint40-scalar-unary"}},
		{"ambiguous-recurrence.txt", "context-tabulation.json", "vocabulary-recurrence.json", "reference", []string{"checkpoint40-external-recurrence", "checkpoint40-historical-recurrence"}},
		{"incompatible-scalar.txt", "context-scalar.json", "vocabulary-incompatible.json", "type", []string{}},
	} {
		stdout.Reset()
		stderr.Reset()
		if code := run(checkpoint40Args(test.source, test.context, test.vocabulary), &stdout, &stderr); code != 1 || stdout.Len() != 0 {
			t.Fatalf("%s code=%d stdout=%s stderr=%s", test.source, code, stdout.String(), stderr.String())
		}
		var diagnostic engineering.Diagnostic
		if err := json.Unmarshal(stderr.Bytes(), &diagnostic); err != nil || diagnostic.Category != test.category {
			t.Fatalf("%s diagnostic=%#v / %v", test.source, diagnostic, err)
		}
		ids := []string{}
		for _, candidate := range diagnostic.Candidates {
			ids = append(ids, candidate.ID)
			if candidate.Declaration.Kind != "vocabulary" || candidate.Declaration.Path != "terms."+candidate.ID {
				t.Fatalf("%s candidate=%#v", test.source, candidate)
			}
		}
		sort.Strings(ids)
		if !reflect.DeepEqual(ids, test.candidates) {
			t.Fatalf("%s candidates=%v", test.source, ids)
		}
	}
}
