package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stated-lang/stated/engineering"
	installed "github.com/stated-lang/stated/release"
)

const copyProject = `The program accepts an integer sequence named input.
The program computes the following result.
Collect the input values in encounter order into a fresh sequence. Retain every occurrence.`

const conjunctionProject = `The program accepts an integer sequence named input.
The program accepts an integer named threshold.
The program accepts an integer named other-threshold.
The program computes the following result.
Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold and it is greater than the other-threshold. Replace each retained value with the doubled value of that value before appending it.`

const wantCopyGo = `package generated

func Compute(input []int64) ([]int64, error) {
	result := make([]int64, len(input))
	copy(result, input)
	return result, nil
}
`

const wantConjunctionGo = `package generated

import (
	"errors"
	"math"
)

func Compute(input []int64, threshold int64, other_threshold int64) ([]int64, error) {
	result := make([]int64, 0)
	for _, value := range input {
		if value > threshold && value > other_threshold {
			if value > math.MaxInt64/2 || value < math.MinInt64/2 {
				return nil, errors.New("integer overflow")
			}
			result = append(result, value+value)
		}
	}
	return result, nil
}
`

func TestBuildDiagnostics(t *testing.T) {
	for _, args := range [][]string{nil, {"-source", "project.ce", "-output", "program"}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 1 || stdout.Len() != 0 || !json.Valid(stderr.Bytes()) {
			t.Fatalf("args=%q diagnostic: %d %q %q", args, code, stdout.String(), stderr.String())
		}
	}
}

func emitGo(t *testing.T, source string) (string, string) {
	t.Helper()
	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "project.ce")
	generatedPath := filepath.Join(directory, "generated.go")
	if err := os.WriteFile(sourcePath, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-source", sourcePath, "-emit-go", generatedPath}, &stdout, &stderr); code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("emit: code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	contents, err := os.ReadFile(generatedPath)
	if err != nil {
		t.Fatal(err)
	}
	return directory, string(contents)
}

func testGeneratedPackage(t *testing.T, directory, testSource string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module generatedtest\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "generated_test.go"), []byte(testSource), 0o600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("go", "test", "./...")
	command.Dir = directory
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("test generated package: %v\n%s", err, output)
	}
}

func TestEmitGoExactCopyAndExternalCalls(t *testing.T) {
	directory, got := emitGo(t, copyProject)
	if got != wantCopyGo {
		t.Fatalf("copy output:\n%s", got)
	}
	_, repeated := emitGo(t, copyProject)
	if repeated != got {
		t.Fatal("copy emission is not deterministic")
	}
	testGeneratedPackage(t, directory, `package generated_test

import (
	"reflect"
	"testing"

	generated "generatedtest"
)

func TestCompute(t *testing.T) {
	for _, tc := range []struct {
		name string
		input, want []int64
	}{
		{"ordinary", []int64{1, 4, 7}, []int64{1, 4, 7}},
		{"empty", []int64{}, []int64{}},
		{"duplicates", []int64{5, 5, 2, 5}, []int64{5, 5, 2, 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := generated.Compute(tc.input)
			if err != nil || !reflect.DeepEqual(got, tc.want) { t.Fatalf("got=%v err=%v", got, err) }
			if len(got) != 0 {
				got[0]++
				if reflect.DeepEqual(got, tc.input) { t.Fatal("result aliases input") }
			}
		})
	}
}
`)
}

func TestEmitGoExactConjunctionAndExternalCalls(t *testing.T) {
	directory, got := emitGo(t, conjunctionProject)
	if got != wantConjunctionGo {
		t.Fatalf("filter/double output:\n%s", got)
	}
	testGeneratedPackage(t, directory, `package generated_test

import (
	"math"
	"reflect"
	"testing"

	generated "generatedtest"
)

func TestCompute(t *testing.T) {
	valid := []struct {
		name string
		input []int64
		threshold, other int64
		want []int64
	}{
		{"both thresholds and equality", []int64{3, 4, 5, 6}, 4, 3, []int64{10, 12}},
		{"other threshold controls", []int64{4, 5, 6}, 2, 5, []int64{12}},
		{"negative values", []int64{-5, -2, -3, 0}, -4, -3, []int64{-4, 0}},
		{"empty output", []int64{1, 2, 3}, 3, 0, []int64{}},
		{"duplicates and order", []int64{7, 5, 7, 6}, 4, 4, []int64{14, 10, 14, 12}},
		{"safe maximum", []int64{math.MaxInt64 / 2}, 0, 0, []int64{math.MaxInt64 - 1}},
		{"safe minimum", []int64{math.MinInt64 / 2}, math.MinInt64, math.MinInt64, []int64{math.MinInt64}},
		{"rejected overflow", []int64{math.MaxInt64, 2}, math.MaxInt64, 0, []int64{}},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := generated.Compute(tc.input, tc.threshold, tc.other)
			if err != nil || !reflect.DeepEqual(got, tc.want) { t.Fatalf("got=%v err=%v", got, err) }
		})
	}
	for _, value := range []int64{math.MaxInt64/2 + 1, math.MinInt64/2 - 1} {
		if got, err := generated.Compute([]int64{value}, math.MinInt64, math.MinInt64); err == nil || got != nil || err.Error() != "integer overflow" {
			t.Fatalf("overflow %d: got=%v err=%v", value, got, err)
		}
	}
}
`)
}

func TestEmitGoUsesResolvedNamesComparisonsAndArithmetic(t *testing.T) {
	filterOnly := `The program accepts an integer sequence named input.
The program accepts an integer named threshold.
The program computes the following result.
Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold.`
	_, filtered := emitGo(t, filterOnly)
	if strings.Contains(filtered, `"errors"`) || strings.Contains(filtered, `"math"`) || !strings.Contains(filtered, "result = append(result, value)") {
		t.Fatalf("filter-only output contains non-required code:\n%s", filtered)
	}

	renamed := `The program accepts an integer sequence named supplied-values.
The program accepts an integer named upper-bound.
The program accepts an integer named lower-bound.
The program computes the following result.
Collect the supplied-values values in encounter order into a fresh sequence. Retain each value only when it is greater than the upper-bound and it is greater than the lower-bound. Replace each retained value with the doubled value of that value before appending it.`
	_, got := emitGo(t, renamed)
	for _, fragment := range []string{
		"func Compute(supplied_values []int64, upper_bound int64, lower_bound int64)",
		"if value > upper_bound && value > lower_bound {",
	} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("renamed/comparison output lacks %q:\n%s", fragment, got)
		}
	}

	vocabulary, profile, err := installed.LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	changed := false
	for _, definition := range vocabulary.Definitions {
		if strings.Contains(vocabulary.Sources[definition.BodyFile], "the input value and the input value using checked addition") {
			vocabulary.Sources[definition.BodyFile] = "Return the sum of the input value and one using checked addition."
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("doubling definition not found")
	}
	composition, err := engineering.CompileProject(conjunctionProject, vocabulary, profile)
	if err != nil {
		t.Fatal(err)
	}
	generated, err := engineering.CompileGoFunction(composition)
	var diagnostic *engineering.Diagnostic
	if len(generated) != 0 || !errors.As(err, &diagnostic) || diagnostic.Category != "backend_unsupported" {
		t.Fatalf("changed arithmetic: generated=%q err=%v", generated, err)
	}
}

func TestEmitGoRejectsUnsupportedAndUnselectedOperationsWithoutOutput(t *testing.T) {
	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "unsupported.ce")
	outputPath := filepath.Join(directory, "generated.go")
	unsupported := `The program accepts an integer sequence named input.
The program computes the following result.
Collect the input values in encounter order into a fresh sequence. Retain each value only when it is absent from the collected sequence, using linear search.`
	if err := os.WriteFile(sourcePath, []byte(unsupported), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-source", sourcePath, "-emit-go", outputPath}, &stdout, &stderr); code != 1 || stdout.Len() != 0 {
		t.Fatalf("unsupported: code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	var diagnostic engineering.Diagnostic
	if err := json.Unmarshal(stderr.Bytes(), &diagnostic); err != nil || diagnostic.Category != "backend_unsupported" {
		t.Fatalf("diagnostic=%#v err=%v", diagnostic, err)
	}
	if _, err := os.Stat(outputPath); !os.IsNotExist(err) {
		t.Fatalf("unsupported operation emitted an artifact: %v", err)
	}

	vocabulary, profile, err := installed.LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	composition, err := engineering.CompileProject(conjunctionProject, vocabulary, profile)
	if err != nil {
		t.Fatal(err)
	}
	cloneBytes, _ := json.Marshal(composition)
	var broken engineering.Composition
	if err := json.Unmarshal(cloneBytes, &broken); err != nil {
		t.Fatal(err)
	}
	branch := broken.Body.Items[1].Items[0]
	branch.Else.Kind = "unsupported_unselected_operation"
	generated, err := engineering.CompileGoFunction(&broken)
	var branchDiagnostic *engineering.Diagnostic
	if len(generated) != 0 || !errors.As(err, &branchDiagnostic) || branchDiagnostic.Category != "backend_unsupported" || !strings.Contains(branchDiagnostic.Reference, "items[0]") {
		t.Fatalf("unselected validation: generated=%q diagnostic=%#v err=%v", generated, branchDiagnostic, err)
	}
}
