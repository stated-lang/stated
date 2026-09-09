package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stated-lang/stated/language"
)

func TestRunner(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"boolean:true", "boolean:false", "integer:10", "integer:20", "integer:30"}, "integer:10\n"},
		{[]string{"boolean:false", "boolean:true", "integer:10", "integer:20", "integer:30"}, "integer:20\n"},
		{[]string{"boolean:false", "boolean:false", "integer:10", "integer:20", "integer:30"}, "integer:30\n"},
		{[]string{"boolean:true", "boolean:false", "integer:9223372036854775807", "integer:0", "integer:0"}, "integer:9223372036854775807\n"},
		{[]string{"boolean:false", "boolean:false", "integer:0", "integer:0", "integer:-9223372036854775808"}, "integer:-9223372036854775808\n"},
	} {
		var out, errout bytes.Buffer
		args := append([]string{"../../language/testdata/choose.ce", "choose among three"}, tc.args...)
		if code := run(args, &out, &errout); code != 0 || out.String() != tc.want || errout.Len() != 0 {
			t.Fatalf("code/output/errors: %d %q %q", code, out.String(), errout.String())
		}
	}
}

func TestRunnerErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "source.ce")
	if err := os.WriteFile(path, []byte("define `f` accepting () returning boolean. Its result is true."), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args     []string
		category string
	}{
		{nil, "usage"}, {[]string{path}, "usage"}, {[]string{path + ".missing", "f"}, "io"},
		{[]string{path, "missing"}, "entry"}, {[]string{path, "f", "integer:1"}, "argument"},
		{[]string{path, "f", "integer:9223372036854775808"}, "argument"},
		{[]string{path, "f", "integer:-9223372036854775809"}, "argument"},
		{[]string{path, "f", "integer:+1"}, "argument"}, {[]string{path, "f", "integer:1.0"}, "argument"},
		{[]string{path, "f", "boolean:TRUE"}, "argument"}, {[]string{path, "f", "true"}, "argument"},
	} {
		var out, errout bytes.Buffer
		if code := run(tc.args, &out, &errout); code != 1 || out.Len() != 0 {
			t.Fatalf("unexpected code/output: %d %q", code, out.String())
		}
		var d language.Diagnostic
		if err := json.Unmarshal(errout.Bytes(), &d); err != nil {
			t.Fatal(err)
		}
		if d.Category != tc.category || d.Message == "" || d.Location.Line != 1 {
			t.Fatalf("bad diagnostic: %+v", d)
		}
	}
	if err := os.WriteFile(path, []byte("bad source"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errout bytes.Buffer
	if code := run([]string{path, "f"}, &out, &errout); code != 1 {
		t.Fatal("invalid source accepted")
	}
	var d language.Diagnostic
	if err := json.Unmarshal(errout.Bytes(), &d); err != nil || d.Category != "syntax" {
		t.Fatalf("bad compiler diagnostic: %s", errout.String())
	}
}

func TestZeroArgumentBooleanRunner(t *testing.T) {
	var out, errout bytes.Buffer
	if code := run([]string{"../../language/testdata/boolean.ce", "decision"}, &out, &errout); code != 0 || out.String() != "boolean:true\n" {
		t.Fatalf("%d %q %q", code, out.String(), errout.String())
	}
}
