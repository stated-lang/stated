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
