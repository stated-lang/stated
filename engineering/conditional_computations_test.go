package engineering

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const conditionalInteger = "If the threshold is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence."
const conditionalSequence = "If the threshold is greater than the cutoff, collect the distinct values of the input sequence in encounter order into a fresh sequence. Retain every occurrence. Otherwise, collect the input values in encounter order into a fresh sequence. Retain every occurrence."
const conditionalPrepared = "First compute the number of values in the reference sequence. Then if that number is greater than the threshold, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence."
const conditionalLocal = "If the threshold is greater than the cutoff, first compute the sum of values in the reference sequence. Then count the input values in encounter order. Include each value only when it is greater than that sum. Otherwise, count the input values in encounter order. Include every occurrence."
const conditionalBoolean = "If the threshold is greater than the cutoff, determine whether the candidate belongs to the input sequence by searching the input in encounter order for a value equal to the candidate. Stop at the first matching value. Otherwise, determine whether the candidate belongs to the reference sequence by searching the reference sequence in encounter order for a value equal to the candidate. Stop at the first matching value."

func conditionalConfig(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint13Config(t, true)
	c.Inputs = append(c.Inputs,
		Input{ID: "threshold", Forms: []string{"the threshold"}, Type: "int64"},
		Input{ID: "cutoff", Forms: []string{"the cutoff"}, Type: "int64"})
	return c, v, p
}

func compile14(t *testing.T, source string) *Composition {
	t.Helper()
	c, v, p := conditionalConfig(t)
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func conditionalInputs(input, reference []int64, threshold, cutoff int64) map[string]RuntimeValue {
	return map[string]RuntimeValue{"input": RuntimeSequence(input), "reference": RuntimeSequence(reference), "candidate": RuntimeInt(7), "threshold": RuntimeInt(threshold), "cutoff": RuntimeInt(cutoff)}
}

func TestConditionalCompleteComputations(t *testing.T) {
	integer := compile14(t, conditionalInteger)
	for _, tc := range []struct {
		threshold, cutoff, want int64
		counting                bool
	}{{5, 3, 3, true}, {3, 5, 15, false}, {3, 3, 15, false}} {
		x, err := Execute(integer, conditionalInputs([]int64{4, 7, 4}, nil, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("integer %d/%d: %v %#v", tc.threshold, tc.cutoff, err, x.Integer)
		}
		comparisons, updates := 0, 0
		var contributions []int64
		for _, e := range x.Trace {
			if e.Kind == "greater_than" {
				comparisons++
			}
			if e.Kind == "accumulator_update" {
				updates++
				if e.Contribution == nil {
					t.Fatalf("missing contribution: %#v", e)
				}
				contributions = append(contributions, *e.Contribution)
			}
		}
		if comparisons != 1 || updates != 3 {
			t.Fatalf("guard/updates %d/%d", comparisons, updates)
		}
		wantContributions := []int64{4, 7, 4}
		if tc.counting {
			wantContributions = []int64{1, 1, 1}
		}
		if !reflect.DeepEqual(contributions, wantContributions) {
			t.Fatalf("contributions %v want %v", contributions, wantContributions)
		}
	}

	sequence := compile14(t, conditionalSequence)
	for _, tc := range []struct {
		threshold, cutoff int64
		want              []int64
		distinct          bool
	}{{5, 3, []int64{4, 7}, true}, {3, 5, []int64{4, 7, 4}, false}} {
		x, err := Execute(sequence, conditionalInputs([]int64{4, 7, 4}, nil, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatalf("sequence: %v %#v", err, x.Collection)
		}
		got := selectedDefinitionOrder(x, "stable-integer-collection")
		wantDistinct := 0
		if tc.distinct {
			wantDistinct = 1
		}
		if len(got) != wantDistinct {
			t.Fatalf("distinct activations %d want %d: %v", len(got), wantDistinct, got)
		}
		if tc.distinct {
			(*x.Collection)[0] = 100
			again, err := Execute(sequence, conditionalInputs([]int64{4, 7, 4}, nil, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget})
			if err != nil || !reflect.DeepEqual(*again.Collection, tc.want) {
				t.Fatalf("conditional result ownership: %v %#v", err, again.Collection)
			}
		}
	}

	prepared := compile14(t, conditionalPrepared)
	for _, tc := range []struct {
		threshold, want int64
	}{{2, 3}, {3, 15}} {
		x, err := Execute(prepared, conditionalInputs([]int64{4, 7, 4}, []int64{9, 9, 2}, tc.threshold, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("prepared: %v %#v", err, x.Integer)
		}
		if got := selectedDefinitionOrder(x, "integer-count", "integer-sum"); !reflect.DeepEqual(got, []string{"integer-count"}) {
			t.Fatalf("outer producer %v", got)
		}
	}

	boolean := compile14(t, conditionalBoolean)
	for _, tc := range []struct {
		threshold, cutoff int64
		want              bool
		seen              []int64
	}{{5, 3, true, []int64{4, 7}}, {3, 5, false, []int64{9, 9, 2}}} {
		x, err := Execute(boolean, conditionalInputs([]int64{4, 7, 4}, []int64{9, 9, 2}, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Result == nil || *x.Result != tc.want {
			t.Fatalf("boolean: %v %#v", err, x.Result)
		}
		var seen []int64
		for _, e := range x.Trace {
			if e.Kind == "equality" && e.Left != nil {
				seen = append(seen, e.Left.Value)
			}
		}
		if !reflect.DeepEqual(seen, tc.seen) {
			t.Fatalf("boolean traversal %v", seen)
		}
	}
}

func TestConditionalBranchLocalPreparationAndFailure(t *testing.T) {
	d := compile14(t, conditionalLocal)
	for _, tc := range []struct {
		input             []int64
		threshold, cutoff int64
		want              int64
	}{{[]int64{4, 7, 4}, 0, 1, 3}, {nil, 0, 1, 0}} {
		x, err := Execute(d, conditionalInputs(tc.input, []int64{math.MaxInt64, 1}, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Integer == nil || *x.Integer != tc.want || len(selectedDefinitionOrder(x, "integer-sum")) != 0 {
			t.Fatalf("skipped overflow: %v %#v", err, x.Integer)
		}
	}
	for _, input := range [][]int64{{4, 7, 4}, nil} {
		x, err := Execute(d, conditionalInputs(input, []int64{math.MaxInt64, 1}, 1, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Integer != nil {
			t.Fatalf("selected overflow: %v %#v", err, x.Integer)
		}
	}
}

func TestConditionalOuterFailureBudgetAndPreflight(t *testing.T) {
	outer := compile14(t, "First compute the sum of values in the reference sequence. Then if the threshold is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.")
	var d *Diagnostic
	for _, operands := range [][2]int64{{0, 1}, {1, 0}} {
		x, err := Execute(outer, conditionalInputs([]int64{4, 7, 4}, []int64{math.MaxInt64, 1}, operands[0], operands[1]), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if !errors.As(err, &d) || d.Category != "execution_overflow" || x.Integer != nil {
			t.Fatalf("outer failure: %v %#v", err, x.Integer)
		}
		for _, e := range x.Trace {
			if e.Kind == "greater_than" {
				t.Fatal("guard ran after failed enclosing preparation")
			}
		}
	}

	valid := compile14(t, conditionalInteger)
	broken := *valid
	broken.Body = cloneNodeForTest(t, valid.Body)
	broken.Body.Else.Deferred = true
	x, err := Execute(&broken, conditionalInputs([]int64{4, 7, 4}, nil, 5, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &d) || d.Category != "execution_deferred" || x.Steps != 0 {
		t.Fatalf("unselected preflight: %v steps=%d", err, x.Steps)
	}
	x, err = Execute(valid, conditionalInputs([]int64{4, 7, 4}, nil, 5, 3), ExecutionOptions{StepBudget: 1, Trace: true})
	if !errors.As(err, &d) || d.Category != "execution_budget" || x.Integer != nil {
		t.Fatalf("guard budget: %v %#v", err, x.Integer)
	}
	x, err = Execute(valid, conditionalInputs([]int64{4, 7, 4}, nil, 5, 3), ExecutionOptions{StepBudget: 8, Trace: true})
	if !errors.As(err, &d) || d.Category != "execution_budget" || x.Integer != nil {
		t.Fatalf("selected budget: %v %#v", err, x.Integer)
	}
	for _, e := range x.Trace {
		if e.Kind == "accumulator_update" && e.Contribution != nil && *e.Contribution != 1 {
			t.Fatal("unselected summation started after selected-branch budget failure")
		}
	}
	x, err = Execute(valid, conditionalInputs([]int64{4, 7, 4}, nil, 3, 5), ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || x.Integer == nil || *x.Integer != 15 {
		t.Fatalf("subsequent run: %v %#v", err, x.Integer)
	}
}

func cloneNodeForTest(t *testing.T, n *Node) *Node {
	t.Helper()
	b, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	var out Node
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return &out
}

func TestConditionalInsideSourceDefinition(t *testing.T) {
	c, v, p := conditionalConfig(t)
	definition := Definition{ID: "conditional-aggregation", Result: "int64", BodyFile: "conditional-aggregation.txt", Participants: []Formal{{ID: "items", Forms: []string{"the local input"}, Type: "sequence<int64>", Access: "read_only"}}}
	v.Definitions = append(v.Definitions, definition)
	body := "First compute the number of values in the local input. Then compute the sum of values in the local input. Then if that number is greater than that sum, count the local input values in encounter order. Include every occurrence. Otherwise, sum the local input values in encounter order. Include every occurrence."
	v.Sources[definition.BodyFile] = body
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Version: "engineering-composition-v1", Vocabulary: v.ID, Profile: p.ID, Inputs: c.Inputs, Commitments: map[string]Commitment{}}}
	actual := Reference{ID: "input:input", Type: "sequence<int64>", Origin: Origin{Kind: "context", Path: "inputs.input"}}
	instantiate := func() *Node {
		n, err := r.instantiate(Realization{Kind: "composed", Definition: definition.ID, Bindings: []Binding{{Formal: "items", Actual: "source"}}}, map[string]Reference{"source": actual}, Origin{Kind: "source"})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	first := instantiate()
	second := instantiate()
	if first.ID == second.ID {
		t.Fatal("definition instances did not receive fresh executable identities")
	}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: c.Inputs, Body: first}
	for _, tc := range []struct {
		input []int64
		want  int64
	}{{[]int64{-1, -2}, 2}, {[]int64{1, 2}, 3}} {
		x, err := Execute(composition, conditionalInputs(tc.input, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("definition %v: %v %#v", tc.input, err, x.Integer)
		}
	}
	v.Sources[definition.BodyFile] = strings.Replace(body, "count the local input values in encounter order. Include every occurrence. Otherwise", "sum the local input values in encounter order. Include every occurrence. Otherwise", 1)
	library, err = newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	r.library = library
	composition.Body = instantiate()
	for _, tc := range []struct {
		input []int64
		want  int64
	}{{[]int64{-1, -2}, -3}, {[]int64{1, 2}, 3}} {
		x, err := Execute(composition, conditionalInputs(tc.input, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget})
		if err != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("changed %v: %v %#v", tc.input, err, x.Integer)
		}
	}
}

func TestConditionalTypeAndGrammarBoundaries(t *testing.T) {
	c, v, p := conditionalConfig(t)
	for _, tc := range []struct{ source, category string }{
		{"If is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.", "reference"},
		{"If the threshold is greater than the cutoff, count the input values in encounter order. Include every occurrence.", "syntax"},
		{"If the threshold is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise,", "syntax"},
		{"If the threshold is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, collect the input values in encounter order into a fresh sequence. Retain every occurrence.", "type"},
		{"If the input is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.", "type"},
		{"If it is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.", "reference"},
		{"If that number is greater than the cutoff, first compute the number of values in the reference sequence. Then count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.", "reference"},
		{"If the threshold is greater than the cutoff, first compute the sum of values in the reference sequence. Then count the input values in encounter order. Include every occurrence. Otherwise, count the input values in encounter order. Include each value only when it is greater than that sum.", "reference"},
		{"If the threshold is greater than the cutoff, if the threshold is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.", "syntax"},
		{"First compute the number of values in the reference sequence. Then compute the number of values in the input. Then if that number is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.", "reference"},
		{conditionalInteger + " trailing", "syntax"},
	} {
		_, err := Compile(tc.source, c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category {
			t.Fatalf("%s: %v", tc.category, err)
		}
	}
}

func TestPreparedAndCompletedResultPhraseIsAmbiguous(t *testing.T) {
	c, v, p := conditionalConfig(t)
	source := "First compute the distinct values of the reference sequence. Then determine whether the candidate belongs to the distinct values of the input sequence by searching those values in encounter order for a value equal to the candidate. Stop at the first matching value."
	_, err := Compile(source, c, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "reference" || len(d.Candidates) != 2 {
		t.Fatalf("expected preparation/completed-result ambiguity, got %#v %v", d, err)
	}
}
