package engineering

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseProjectDocument(t *testing.T) {
	source := "The program accepts an integer sequence named input.\nThe program accepts an integer named threshold.\nThe program computes the following result.\nCollect the input values in encounter order into a fresh sequence. Retain every occurrence."
	body, context, err := ParseProjectDocument(source)
	if err != nil {
		t.Fatal(err)
	}
	want := Context{Inputs: []Input{
		{ID: "input", Forms: []string{"the input"}, Type: "sequence<int64>"},
		{ID: "threshold", Forms: []string{"the threshold"}, Type: "int64"},
	}}
	if !reflect.DeepEqual(context, want) {
		t.Fatalf("context = %#v", context)
	}
	if body != "Collect the input values in encounter order into a fresh sequence. Retain every occurrence." {
		t.Fatalf("body = %q", body)
	}
}

func TestProjectDeclarationCoordination(t *testing.T) {
	want := []Input{
		{ID: "input", Forms: []string{"the input"}, Type: "sequence<int64>"},
		{ID: "lower", Forms: []string{"the lower"}, Type: "int64"},
		{ID: "upper", Forms: []string{"the upper"}, Type: "int64"},
	}
	for _, declaration := range []string{
		"an integer sequence named input, an integer named lower and another integer named upper",
		"an integer sequence named input, an integer named lower, and another integer named upper",
	} {
		source := "The program accepts " + declaration + ". The program computes the following result. Return the lower."
		_, context, err := ParseProjectDocument(source)
		if err != nil || !reflect.DeepEqual(context.Inputs, want) {
			t.Fatalf("%s: %#v %v", declaration, context.Inputs, err)
		}
	}
	separate := "The program accepts an integer sequence named input. The program accepts an integer named lower. The program accepts an integer named upper. The program computes the following result. Return the lower."
	_, separateContext, err := ParseProjectDocument(separate)
	if err != nil || !reflect.DeepEqual(separateContext.Inputs, want) {
		t.Fatalf("separate declarations = %#v %v", separateContext.Inputs, err)
	}
}

func TestProjectDeclarationCoordinationDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		declaration, contains string
	}{
		{"another integer named first", "noninitial"},
		{"an integer sequence named input and another integer named upper", "already used"},
		{"an integer named lower or an integer named upper", "does not support 'or'"},
		{"an integer named lower, an integer named upper", "requires a final"},
		{"an integer named lower and", "expected an"},
		{"an integer named lower and an integer named lower", "duplicate"},
		{"an integer named lower, and, an integer named upper", "expected an"},
	} {
		source := "The program accepts " + tc.declaration + ". The program computes the following result. Return one."
		_, _, err := ParseProjectDocument(source)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.At.Span == nil || !strings.Contains(diagnostic.Message, tc.contains) {
			t.Fatalf("%q: %#v", tc.declaration, err)
		}
	}
}

func TestJoinedProjectDeclarationsCompileAndBindEqualValues(t *testing.T) {
	_, vocabulary, profile, _ := repairReleaseConfig(t, "../release/regressions/task-1/context.json", "../release/regressions/task-1/program.ce")
	source := "The program accepts an integer sequence named input, an integer named lower and another integer named upper.\n" +
		"The program computes the following result.\n" +
		"If the lower is greater than the upper, collect the input values in encounter order into a fresh sequence. Retain every occurrence. Otherwise, collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	composition, err := CompileProject(source, vocabulary, profile)
	if err != nil {
		t.Fatal(err)
	}
	if got := composition.Inputs; len(got) != 3 || got[0].ID != "input" || got[1].ID != "lower" || got[2].ID != "upper" {
		t.Fatalf("ordered project bindings = %#v", got)
	}
	result, err := Execute(composition, map[string]RuntimeValue{
		"input": RuntimeSequence([]int64{2, 3}), "lower": RuntimeInt(7), "upper": RuntimeInt(7),
	}, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || result.Collection == nil || !reflect.DeepEqual(*result.Collection, []int64{2, 3}) {
		t.Fatalf("equal values = %#v %v", result.Collection, err)
	}
}

func TestParseProjectDocumentDiagnostics(t *testing.T) {
	for _, source := range []string{
		"Collect the input values in encounter order into a fresh sequence. Retain every occurrence.",
		"The program accepts a string named input. The program computes the following result. Return one.",
		"The program accepts an integer named input The program computes the following result. Return one.",
		"The program accepts an integer named input.",
	} {
		_, _, err := ParseProjectDocument(source)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category == "" {
			t.Fatalf("%q: %#v", source, err)
		}
	}
}
