package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func args(name, context string) []string {
	return []string{"-source", "../../engineering/testdata/" + name + ".txt", "-context", "../../engineering/testdata/" + context + ".context.json", "-vocabulary", "../../engineering/testdata/vocabulary.json", "-profile", "../../engineering/testdata/profile.json"}
}
func TestCLI(t *testing.T) {
	for _, tc := range []struct{ name, context string }{{"pairwise", "single"}, {"incremental", "single"}, {"shared-hash", "two"}, {"shared-linear", "two"}, {"membership", "membership"}} {
		var out, err bytes.Buffer
		if code := run(args(tc.name, tc.context), &out, &err); code != 0 || err.Len() != 0 || !json.Valid(out.Bytes()) {
			t.Fatalf("%s: %d %s %s", tc.name, code, &out, &err)
		}
	}
}
func TestDiagnostics(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "bad.txt")
	if e := os.WriteFile(bad, []byte("Do something magical."), 0600); e != nil {
		t.Fatal(e)
	}
	sourceArgs := args("pairwise", "single")
	sourceArgs[1] = bad
	meta := filepath.Join(t.TempDir(), "bad.json")
	if e := os.WriteFile(meta, []byte(`{"unknown": true}`), 0600); e != nil {
		t.Fatal(e)
	}
	metaArgs := args("pairwise", "single")
	metaArgs[3] = meta
	for _, tc := range []struct {
		args     []string
		category string
	}{{nil, "usage"}, {sourceArgs, "syntax"}, {metaArgs, "metadata"}, {args("absent", "single"), "io"}} {
		var out, err bytes.Buffer
		if run(tc.args, &out, &err) != 1 || out.Len() != 0 {
			t.Fatal("expected diagnostic only")
		}
		var d struct{ Category string }
		if e := json.Unmarshal(err.Bytes(), &d); e != nil || d.Category != tc.category {
			t.Fatalf("%s", &err)
		}
	}
}

func TestMissingBodyFileDiagnostic(t *testing.T) {
	data, err := os.ReadFile("../../engineering/testdata/vocabulary.json")
	if err != nil {
		t.Fatal(err)
	}
	var vocab map[string]any
	if err = json.Unmarshal(data, &vocab); err != nil {
		t.Fatal(err)
	}
	vocab["definitions"].([]any)[0].(map[string]any)["body_file"] = "absent-body.txt"
	data, err = json.Marshal(vocab)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "vocabulary.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	call := args("shared-linear", "two")
	call[5] = path
	var out, errout bytes.Buffer
	if run(call, &out, &errout) != 1 || out.Len() != 0 {
		t.Fatal("missing source must not emit composition")
	}
	var diagnostic struct{ Category string }
	if err = json.Unmarshal(errout.Bytes(), &diagnostic); err != nil || diagnostic.Category != "definition_source" {
		t.Fatal("missing body was not diagnosed", err, &errout)
	}
}
