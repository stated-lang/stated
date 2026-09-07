package engineering

import (
	"bytes"
	"errors"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

func repairReleaseConfig(t *testing.T, contextPath, sourcePath string) (Context, Vocabulary, Profile, string) {
	t.Helper()
	read := func(path string, dst any) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := Decode(data, dst); err != nil {
			t.Fatal(err)
		}
	}
	var context Context
	var vocabulary Vocabulary
	var profile Profile
	read(contextPath, &context)
	read("../release/library/vocabulary.json", &vocabulary)
	read("../release/library/profile.json", &profile)
	if err := LoadDefinitionSources(&vocabulary, "../release/library"); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	return context, vocabulary, profile, string(source)
}

func repairCompile(t *testing.T, contextPath, sourcePath string) *Composition {
	t.Helper()
	context, vocabulary, profile, source := repairReleaseConfig(t, contextPath, sourcePath)
	composition, err := Compile(source, context, vocabulary, profile)
	if err != nil {
		t.Fatal(err)
	}
	return composition
}

func repairCategory(err error) string {
	var diagnostic *Diagnostic
	if errors.As(err, &diagnostic) {
		return diagnostic.Category
	}
	return ""
}

func TestRepairOrderedAndGeneratedParityAndValidation(t *testing.T) {
	composition := repairCompile(t, "../release/regressions/task-1/context.json", "../release/regressions/task-1/program.ce")
	inputs := map[string]RuntimeValue{"input": RuntimeSequence([]int64{4, 7, 14, 7, 8}), "threshold": RuntimeInt(4)}
	interpreted, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || interpreted.Collection == nil || !reflect.DeepEqual(*interpreted.Collection, []int64{14, 14, 16}) || interpreted.Steps != 93 {
		t.Fatalf("canonical interpreter = %#v, %v", interpreted, err)
	}
	bin := buildStandalone44(t, composition)
	generated, diagnostic := runStandalone44(t, bin, `{"input":[4,7,14,7,8],"threshold":4}`, DefaultStepBudget)
	if diagnostic != nil || generated.Steps != interpreted.Steps || !bytes.Equal(generated.Result, []byte(`[14,14,16]`)) {
		t.Fatalf("canonical generated = %#v, %#v", generated, diagnostic)
	}
	for _, budget := range []uint64{interpreted.Steps, interpreted.Steps - 1} {
		_, interpreterErr := Execute(composition, inputs, ExecutionOptions{StepBudget: budget})
		_, generatedDiagnostic := runStandalone44(t, bin, `{"input":[4,7,14,7,8],"threshold":4}`, budget)
		if budget == interpreted.Steps {
			if interpreterErr != nil || generatedDiagnostic != nil {
				t.Fatalf("exact budget %d: %v/%v", budget, interpreterErr, generatedDiagnostic)
			}
		} else if repairCategory(interpreterErr) != "execution_budget" || generatedDiagnostic == nil || generatedDiagnostic.Category != "execution_budget" {
			t.Fatalf("one-below budget %d: %v/%v", budget, interpreterErr, generatedDiagnostic)
		}
	}

	// A false first operand skips membership and the dangerous transformation.
	skippedInputs := map[string]RuntimeValue{"input": RuntimeSequence([]int64{math.MaxInt64}), "threshold": RuntimeInt(math.MaxInt64)}
	skipped, err := Execute(composition, skippedInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || skipped.Collection == nil || len(*skipped.Collection) != 0 || len(definitionEvents(skipped, "integer-sequence-membership")) != 0 || len(definitionEvents(skipped, "integer-double")) != 0 {
		t.Fatalf("skipped condition = %#v, %v", skipped, err)
	}
	reachedInputs := map[string]RuntimeValue{"input": RuntimeSequence([]int64{math.MaxInt64}), "threshold": RuntimeInt(4)}
	_, reachedErr := Execute(composition, reachedInputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	_, reachedGenerated := runStandalone44(t, bin, `{"input":[9223372036854775807],"threshold":4}`, DefaultStepBudget)
	if repairCategory(reachedErr) != "execution_overflow" || reachedGenerated == nil || reachedGenerated.Category != "execution_overflow" {
		t.Fatalf("reached condition = %v/%v", reachedErr, reachedGenerated)
	}

	generatedSource, err := CompileGo(composition)
	if err != nil || !bytes.Contains(generatedSource, []byte("condition := true")) || !bytes.Contains(generatedSource, []byte("if v_")) {
		t.Fatalf("ordered control was not emitted: %v", err)
	}
	broken := *composition
	broken.Body = cloneNodeForTest(t, composition.Body)
	changed := false
	visitNodes(broken.Body, func(node *Node) {
		if !changed && node.Kind == "and" && len(node.Items) > 1 {
			node.Items[1].Kind = "unsupported_skipped_operand"
			changed = true
		}
	})
	brokenGo, brokenErr := CompileGo(&broken)
	if !changed || len(brokenGo) != 0 || repairCategory(brokenErr) != "backend_unsupported" {
		t.Fatalf("whole-tree validation = changed:%t source:%d err:%v", changed, len(brokenGo), brokenErr)
	}
}

func TestRepairPackagedLowerBoundInvocationOrder(t *testing.T) {
	composition := repairCompile(t, "../release/regressions/task-4/context.json", "../release/regressions/task-4/program.ce")
	inputs := map[string]RuntimeValue{"targets": RuntimeSequence([]int64{0, 1, 2}), "reference": RuntimeSequence([]int64{1, 3, 3, 7})}
	result, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || result.Collection == nil || !reflect.DeepEqual(*result.Collection, []int64{0, 1, 3}) || result.Steps != 523 {
		t.Fatalf("canonical lower bound = %#v, %v", result, err)
	}
	doubles := definitionEvents(result, "integer-double")
	copies := definitionEvents(result, "integer-sequence-copy")
	searches := definitionEvents(result, "direct-full-lower-bound")
	if len(doubles) != 6 || len(copies) != 6 || len(searches) != 6 {
		t.Fatalf("definition enter/return counts = %d/%d/%d", len(doubles), len(copies), len(searches))
	}
	for i := 0; i < 3; i++ {
		if doubles[2*i+1].Kind != "definition_return" || copies[2*i].Kind != "definition_enter" || copies[2*i+1].Kind != "definition_return" || searches[2*i].Kind != "definition_enter" || !(doubles[2*i+1].Step < copies[2*i].Step && copies[2*i+1].Step < searches[2*i].Step) {
			t.Fatalf("invocation %d ordering = double:%#v copy:%#v search:%#v", i, doubles[2*i:2*i+2], copies[2*i:2*i+2], searches[2*i:2*i+2])
		}
	}
	bin := buildStandalone44(t, composition)
	generated, diagnostic := runStandalone44(t, bin, `{"targets":[0,1,2],"reference":[1,3,3,7]}`, DefaultStepBudget)
	if diagnostic != nil || generated.Steps != result.Steps || !bytes.Equal(generated.Result, []byte(`[0,1,3]`)) {
		t.Fatalf("generated lower bound = %#v/%#v", generated, diagnostic)
	}
	for _, budget := range []uint64{result.Steps, result.Steps - 1} {
		_, interpreterErr := Execute(composition, inputs, ExecutionOptions{StepBudget: budget})
		_, generatedDiagnostic := runStandalone44(t, bin, `{"targets":[0,1,2],"reference":[1,3,3,7]}`, budget)
		if budget == result.Steps && (interpreterErr != nil || generatedDiagnostic != nil) || budget < result.Steps && (repairCategory(interpreterErr) != "execution_budget" || generatedDiagnostic == nil || generatedDiagnostic.Category != "execution_budget") {
			t.Fatalf("budget %d = %v/%v", budget, interpreterErr, generatedDiagnostic)
		}
	}
	overflow, overflowErr := Execute(composition, map[string]RuntimeValue{"targets": RuntimeSequence([]int64{math.MaxInt64}), "reference": RuntimeSequence([]int64{1, 3})}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if repairCategory(overflowErr) != "execution_overflow" || overflow.Collection != nil || len(definitionEvents(overflow, "integer-sequence-copy")) != 0 || len(definitionEvents(overflow, "direct-full-lower-bound")) != 0 {
		t.Fatalf("overflow produced copy/search = %#v, %v", overflow, overflowErr)
	}
}

func TestRepairPreparedWorklistNounBoundary(t *testing.T) {
	context, vocabulary, profile, natural := repairReleaseConfig(t, "../release/regressions/natural-prepared-worklist/context.json", "../release/regressions/natural-prepared-worklist/program.ce")
	legacy := strings.Replace(natural, "Process those values using", "Process those values values using", 1)
	for name, source := range map[string]string{"natural prepared": natural, "legacy prepared": legacy} {
		if _, err := Compile(source, context, vocabulary, profile); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	contextReference := context
	contextReference.Inputs = append([]Input(nil), context.Inputs...)
	contextReference.Inputs[0].Forms = []string{"the seed"}
	contextSource := strings.Replace(natural, "First compute the distinct values of the seed sequence. Then Process those values", "Process the seed values", 1)
	if _, err := Compile(contextSource, contextReference, vocabulary, profile); err != nil {
		t.Fatalf("context reference requiring occurrence noun: %v", err)
	}
	competing := context
	competing.Inputs = append(competing.Inputs, Input{ID: "competing", Forms: []string{"those values"}, Type: "int64"})
	_, err := Compile(natural, competing, vocabulary, profile)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) < 2 {
		t.Fatalf("competing declaration did not retain ambiguity-before-type: %v", err)
	}
}
