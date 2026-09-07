package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestCheckpoint42PublicFixtures(t *testing.T) {
	base := filepath.Join("..", "..", "docs", "checkpoints", "checkpoint-42")
	vocabulary := filepath.Join(base, "vocabulary.json")
	profile := filepath.Join("..", "..", "engineering", "testdata", "profile.json")
	for _, tc := range []struct {
		name, source, context, inputs string
		want                          any
	}{
		{"empty", "empty-construction.txt", "empty.context.json", "empty.inputs.json", []any{}},
		{"singleton", "singleton-construction.txt", "empty.context.json", "empty.inputs.json", []any{float64(1)}},
		{"ordered", "construction.txt", "construction.context.json", "construction.inputs.json", []any{float64(3), float64(8), float64(3)}},
		{"prepared", "prepared-reuse.txt", "construction.context.json", "construction.inputs.json", []any{float64(3), float64(8), float64(3)}},
		{"Fibonacci", "fibonacci.txt", "fibonacci.context.json", "fibonacci.inputs.json", []any{float64(0), float64(1), float64(1), float64(2), float64(3), float64(5), float64(8), float64(13)}},
		{"nonadjacent", "nonadjacent.txt", "nonadjacent.context.json", "nonadjacent.inputs.json", float64(15)},
		{"self-contained", "self-contained.txt", "self-contained.context.json", "self-contained.inputs.json", float64(15)},
		{"self-contained empty", "self-contained.txt", "self-contained.context.json", "self-contained-empty.inputs.json", float64(0)},
		{"self-contained negative", "self-contained.txt", "self-contained.context.json", "self-contained-negative.inputs.json", float64(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"-source", filepath.Join(base, tc.source), "-context", filepath.Join(base, tc.context), "-vocabulary", vocabulary, "-profile", profile, "-execute", "-inputs", filepath.Join(base, tc.inputs), "-trace"}
			var stdout, stderr bytes.Buffer
			if code := run(args, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
				t.Fatalf("code=%d stderr=%s", code, stderr.String())
			}
			var result map[string]any
			if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			got, _ := json.Marshal(result["result"])
			want, _ := json.Marshal(tc.want)
			if !bytes.Equal(got, want) || result["steps"].(float64) <= 0 || result["trace"] == nil {
				t.Fatalf("result=%s want=%s", got, want)
			}
		})
	}
}

func TestCheckpoint42PublicFailureFixtures(t *testing.T) {
	base := filepath.Join("..", "..", "docs", "checkpoints", "checkpoint-42")
	vocabulary := filepath.Join(base, "vocabulary.json")
	profile := filepath.Join("..", "..", "engineering", "testdata", "profile.json")
	for _, tc := range []struct {
		source, context, inputs, category string
	}{
		{"overflow.txt", "construction.context.json", "overflow.inputs.json", "execution_overflow"},
		{"bounds.txt", "bounds.context.json", "bounds.inputs.json", "execution_bounds"},
		{"malformed.txt", "empty.context.json", "empty.inputs.json", "reference"},
		{"non-int-element.txt", "self-contained.context.json", "self-contained.inputs.json", "type"},
		{"trailing.txt", "empty.context.json", "empty.inputs.json", "syntax"},
		{"unresolved-prepared.txt", "empty.context.json", "empty.inputs.json", "reference"},
		{"local-binding-escape.txt", "empty.context.json", "empty.inputs.json", "reference"},
		{"ambiguous.txt", "ambiguous.context.json", "ambiguous.inputs.json", "reference"},
	} {
		args := []string{"-source", filepath.Join(base, tc.source), "-context", filepath.Join(base, tc.context), "-vocabulary", vocabulary, "-profile", profile, "-execute", "-inputs", filepath.Join(base, tc.inputs), "-trace"}
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 1 || stdout.Len() != 0 {
			t.Fatalf("%s code=%d stdout=%s", tc.source, code, stdout.String())
		}
		var diagnostic map[string]any
		if err := json.Unmarshal(stderr.Bytes(), &diagnostic); err != nil || diagnostic["category"] != tc.category {
			t.Fatalf("%s diagnostic=%s err=%v", tc.source, stderr.String(), err)
		}
	}
}
