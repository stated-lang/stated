package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

const filteringProject = `The program accepts an integer sequence named input.
The program accepts an integer named threshold.
The program computes the following result.
Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold. Replace each retained value with the doubled value of that value before appending it.`

func TestBuildEndToEnd(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "project.ce")
	binary := filepath.Join(directory, "filter")
	if err := os.WriteFile(source, []byte(filteringProject), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-source", source, "-output", binary}, &stdout, &stderr); code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("build: code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	command := exec.Command(binary)
	command.Stdin = bytes.NewBufferString(`{"input":[1,4,7,4],"threshold":3}`)
	result, err := command.Output()
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		ResultType string  `json:"result_type"`
		Result     []int64 `json:"result"`
		Steps      uint64  `json:"steps"`
	}
	if err := json.Unmarshal(result, &wire); err != nil || wire.ResultType != "sequence<int64>" || !reflect.DeepEqual(wire.Result, []int64{8, 14, 8}) || wire.Steps == 0 {
		t.Fatalf("result: %s / %v", result, err)
	}
}

func TestBuildDiagnostics(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 1 || stdout.Len() != 0 || !json.Valid(stderr.Bytes()) {
		t.Fatalf("diagnostic: %d %q %q", code, stdout.String(), stderr.String())
	}
}

func TestBuiltBinaryProcessContract(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "project.ce")
	binary := filepath.Join(directory, "filter")
	if err := os.WriteFile(source, []byte(filteringProject), 0o600); err != nil {
		t.Fatal(err)
	}
	var buildOut, buildErr bytes.Buffer
	if code := run([]string{"-source", source, "-output", binary}, &buildOut, &buildErr); code != 0 {
		t.Fatalf("build: %d %s", code, buildErr.String())
	}
	valid := []struct {
		name  string
		input string
		want  []int64
	}{
		{"representative", `{"input":[1,4,7,4],"threshold":3}`, []int64{8, 14, 8}},
		{"empty", `{"input":[],"threshold":3}`, []int64{}},
		{"all rejected", `{"input":[-4,0,3,3],"threshold":3}`, []int64{}},
		{"repeated retained order", `{"input":[5,3,5,4],"threshold":3}`, []int64{10, 10, 8}},
		{"negative values", `{"input":[-3,-1,0,2],"threshold":-2}`, []int64{-2, 0, 4}},
		{"rejected overflowing value", `{"input":[9223372036854775807,2],"threshold":9223372036854775807}`, []int64{}},
	}
	for _, test := range valid {
		t.Run(test.name, func(t *testing.T) {
			command := exec.Command(binary)
			command.Dir = directory
			command.Stdin = bytes.NewBufferString(test.input)
			var stdout, stderr bytes.Buffer
			command.Stdout, command.Stderr = &stdout, &stderr
			if err := command.Run(); err != nil || stderr.Len() != 0 {
				t.Fatalf("run: %v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
			}
			var wire struct {
				ResultType string  `json:"result_type"`
				Result     []int64 `json:"result"`
				Steps      uint64  `json:"steps"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &wire); err != nil || wire.ResultType != "sequence<int64>" || !reflect.DeepEqual(wire.Result, test.want) || wire.Steps == 0 || !bytes.HasSuffix(stdout.Bytes(), []byte("\n")) {
				t.Fatalf("wire=%#v err=%v stdout=%q", wire, err, stdout.String())
			}
		})
	}
	invalid := []struct {
		name, input, category string
	}{
		{"retained overflow", `{"input":[` + "9223372036854775807" + `],"threshold":0}`, "execution_overflow"},
		{"malformed JSON", `{"input":[1],"threshold":0`, "runtime_input"},
		{"wrong input type", `{"input":1,"threshold":0}`, "runtime_input"},
		{"wrong threshold type", `{"input":[1],"threshold":"0"}`, "runtime_input"},
		{"missing input", `{"threshold":0}`, "runtime_input"},
		{"missing threshold", `{"input":[1]}`, "runtime_input"},
		{"duplicate input key", `{"input":[1],"input":[2],"threshold":0}`, "runtime_input"},
		{"duplicate threshold key", `{"input":[1],"threshold":0,"threshold":1}`, "runtime_input"},
		{"unknown field", `{"input":[1],"threshold":0,"other":2}`, "runtime_input"},
		{"out of range", `{"input":[` + "9223372036854775808" + `],"threshold":0}`, "runtime_input"},
		{"trailing JSON", `{"input":[1],"threshold":0}{}`, "runtime_input"},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			command := exec.Command(binary)
			command.Dir = directory
			command.Stdin = bytes.NewBufferString(test.input)
			var stdout, stderr bytes.Buffer
			command.Stdout, command.Stderr = &stdout, &stderr
			if err := command.Run(); err == nil || stdout.Len() != 0 {
				t.Fatalf("expected failure: %v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
			}
			var diagnostic struct {
				Category string `json:"category"`
				Message  string `json:"message"`
			}
			if err := json.Unmarshal(stderr.Bytes(), &diagnostic); err != nil || diagnostic.Category != test.category || diagnostic.Message == "" || !bytes.HasSuffix(stderr.Bytes(), []byte("\n")) {
				t.Fatalf("diagnostic=%#v err=%v stderr=%q", diagnostic, err, stderr.String())
			}
		})
	}
}
