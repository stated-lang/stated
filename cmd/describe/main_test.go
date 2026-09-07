package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func args(name, context string) []string {
	return []string{"-source", "../../engineering/testdata/" + name + ".txt", "-context", "../../engineering/testdata/" + context + ".context.json", "-vocabulary", "../../engineering/testdata/vocabulary.json", "-profile", "../../engineering/testdata/profile.json"}
}

func TestStandaloneGoEmissionCLI(t *testing.T) {
	dir := t.TempDir()
	mainFile := filepath.Join(dir, "main.go")
	call := []string{
		"-source", "../../docs/checkpoints/checkpoint-42/construction.txt",
		"-context", "../../docs/checkpoints/checkpoint-42/construction.context.json",
		"-vocabulary", "../../docs/checkpoints/checkpoint-42/vocabulary.json",
		"-profile", "../../engineering/testdata/profile.json",
		"-emit-go", mainFile,
	}
	var out, errout bytes.Buffer
	if code := run(call, &out, &errout); code != 0 || out.Len() != 0 || errout.Len() != 0 {
		t.Fatalf("emit: code=%d stdout=%q stderr=%q", code, out.String(), errout.String())
	}
	bin := filepath.Join(dir, "ordered")
	if output, err := exec.Command("go", "build", "-o", bin, mainFile).CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, output)
	}
	cmd := exec.Command(bin)
	cmd.Stdin = bytes.NewBufferString(`{"initial":3,"increment":4}`)
	result, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		ResultType string  `json:"result_type"`
		Result     []int64 `json:"result"`
		Steps      uint64  `json:"steps"`
	}
	if err := json.Unmarshal(result, &got); err != nil || got.ResultType != "sequence<int64>" || got.Steps != 35 || len(got.Result) != 3 || got.Result[0] != 3 || got.Result[1] != 8 || got.Result[2] != 3 {
		t.Fatalf("result: %s (%v)", result, err)
	}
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

func runtimeFile(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "inputs.json")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestExecutionAndTraceCLI(t *testing.T) {
	for _, tc := range []struct {
		name, context, inputs string
		want                  bool
	}{{"pairwise", "single", `{"input":[4,7,4,7]}`, true}, {"incremental-linear", "single", `{"input":[4,7,4]}`, true}, {"shared-linear", "two", `{"first":[8,3,8],"second":[5,3,9]}`, true}, {"membership", "membership", `{"candidate":5,"input":[8,3,8]}`, false}, {"pairwise", "single", `{"input":[-9223372036854775808,9223372036854775807]}`, false}} {
		file := runtimeFile(t, tc.inputs)
		var steps uint64
		for _, trace := range []bool{false, true} {
			call := append(args(tc.name, tc.context), "-execute", "-inputs", file)
			if trace {
				call = append(call, "-trace")
			}
			var out, errout bytes.Buffer
			if code := run(call, &out, &errout); code != 0 || errout.Len() != 0 {
				t.Fatalf("%s: %d %s", tc.name, code, &errout)
			}
			var result struct {
				Result *bool
				Steps  uint64
				Trace  []json.RawMessage
			}
			if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Result == nil || *result.Result != tc.want {
				t.Fatal("wrong execution result", err, &out)
			}
			if trace {
				if len(result.Trace) == 0 || steps != result.Steps {
					t.Fatal("trace changed work or failed to record actions")
				}
			} else {
				steps = result.Steps
				if len(result.Trace) != 0 {
					t.Fatal("trace should be opt-in")
				}
			}
		}
	}
}
func TestExecutionCLIDiagnostics(t *testing.T) {
	file := runtimeFile(t, `{"first":[8,3,8],"second":[5,3,9]}`)
	pair := runtimeFile(t, `{"input":[4,7,4,7]}`)
	for _, tc := range []struct {
		call     []string
		category string
	}{{append(args("shared-hash", "two"), "-execute", "-inputs", file), "execution_deferred"}, {append(args("pairwise", "single"), "-execute", "-inputs", pair, "-steps", "1"), "execution_budget"}, {append(args("pairwise", "single"), "-execute"), "usage"}, {append(args("pairwise", "single"), "-trace"), "usage"}, {append(args("pairwise", "single"), "-execute", "-inputs", file), "runtime_input"}} {
		var out, errout bytes.Buffer
		if code := run(tc.call, &out, &errout); code != 1 || out.Len() != 0 {
			t.Fatal("execution failure must not emit a false result")
		}
		var diagnostic struct{ Category string }
		if err := json.Unmarshal(errout.Bytes(), &diagnostic); err != nil || diagnostic.Category != tc.category {
			t.Fatal("wrong diagnostic", err, &errout)
		}
	}
}
func TestInspectionCommandPreserved(t *testing.T) {
	var out, errout bytes.Buffer
	if code := run(args("shared-hash", "two"), &out, &errout); code != 0 {
		t.Fatal(&errout)
	}
	var inspection struct {
		Body    json.RawMessage
		Version string
		Result  *bool
	}
	if err := json.Unmarshal(out.Bytes(), &inspection); err != nil || len(inspection.Body) == 0 || inspection.Version == "" || inspection.Result != nil {
		t.Fatal("inspection must still emit resolved composition", err)
	}
}
