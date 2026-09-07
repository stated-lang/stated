package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestCheckpoint43PublicFixtures(t *testing.T) {
	base := filepath.Join("..", "..", "docs", "checkpoints", "checkpoint-43")
	vocabulary := filepath.Join("..", "..", "docs", "checkpoints", "checkpoint-33", "vocabulary.json")
	profile := filepath.Join("..", "..", "engineering", "testdata", "profile.json")
	for _, tc := range []struct {
		name, source, inputs string
		want                 any
	}{
		{"constructed indexed", "constructed-indexed.txt", "constructed.inputs.json", []any{float64(20), float64(10), float64(20)}},
		{"distinct length", "distinct-length.txt", "distinct.inputs.json", []any{float64(2), float64(2)}},
		{"copied lower bound", "copied-lower-bound.txt", "lower-bound.inputs.json", []any{float64(0), float64(1), float64(4)}},
		{"prepared lower bound", "prepared-lower-bound.txt", "lower-bound.inputs.json", []any{float64(0), float64(1), float64(4)}},
		{"row indexed", "row-indexed.txt", "row.inputs.json", []any{float64(20), float64(10)}},
		{"skipped failure", "skipped-failure.txt", "skipped.inputs.json", []any{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"-source", filepath.Join(base, tc.source), "-context", filepath.Join(base, "context.json"), "-vocabulary", vocabulary, "-profile", profile, "-execute", "-inputs", filepath.Join(base, tc.inputs), "-trace"}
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
			if !bytes.Equal(got, want) || result["trace"] == nil {
				t.Fatalf("result=%s want=%s", got, want)
			}
		})
	}
}

func TestCheckpoint43PublicCompetingFailure(t *testing.T) {
	base := filepath.Join("..", "..", "docs", "checkpoints", "checkpoint-43")
	args := []string{"-source", filepath.Join(base, "competing-failure.txt"), "-context", filepath.Join(base, "context.json"), "-vocabulary", filepath.Join("..", "..", "docs", "checkpoints", "checkpoint-33", "vocabulary.json"), "-profile", filepath.Join("..", "..", "engineering", "testdata", "profile.json"), "-execute", "-inputs", filepath.Join(base, "competing.inputs.json"), "-trace"}
	var stdout, stderr bytes.Buffer
	if code := run(args, &stdout, &stderr); code != 1 || stdout.Len() != 0 {
		t.Fatalf("code=%d stdout=%s", code, stdout.String())
	}
	var diagnostic map[string]any
	if err := json.Unmarshal(stderr.Bytes(), &diagnostic); err != nil || diagnostic["category"] != "execution_overflow" {
		t.Fatalf("diagnostic=%s err=%v", stderr.String(), err)
	}
}
