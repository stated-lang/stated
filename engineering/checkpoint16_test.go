package engineering

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

const (
	doublingCollection    = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the doubled value of that value before appending it."
	conditionalDoubling   = "Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold. Replace each retained value with the doubled value of that value before appending it."
	quadruplingCollection = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the quadrupled value of that value before appending it."
)

func checkpoint16Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := conditionalConfig(t)
	v.Definitions = append(v.Definitions,
		Definition{ID: "integer-double", Result: "int64", BodyFile: "double.txt", Participants: []Formal{{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}},
		Definition{ID: "integer-quadruple", Result: "int64", BodyFile: "quadruple.txt", Participants: []Formal{{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}},
	)
	v.Terms = append(v.Terms,
		Term{ID: "doubled-value", Canonical: "the doubled value of", Forms: []string{"the doubled value of"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply the declared scalar definition.", Realization: &Realization{Kind: "composed", Definition: "integer-double", Bindings: []Binding{{Formal: "input", Actual: "value"}}}},
		Term{ID: "quadrupled-value", Canonical: "the quadrupled value of", Forms: []string{"the quadrupled value of"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply the declared scalar definition.", Realization: &Realization{Kind: "composed", Definition: "integer-quadruple", Bindings: []Binding{{Formal: "input", Actual: "value"}}}},
	)
	v.Sources["double.txt"] = "Return the sum of the input value and the input value using checked addition."
	v.Sources["quadruple.txt"] = "Return the doubled value of the doubled value of the input value."
	return c, v, p
}

func compile16(t *testing.T, source string, mutate func(*Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint16Config(t)
	if mutate != nil {
		mutate(&v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func execute16(t *testing.T, d *Composition, values []int64, threshold int64) Execution {
	t.Helper()
	x, err := Execute(d, conditionalInputs(values, nil, threshold, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint16Transformations(t *testing.T) {
	for _, tc := range []struct {
		source     string
		in, want   []int64
		definition string
		calls      int
	}{
		{doublingCollection, []int64{3, -2, 3, 0}, []int64{6, -4, 6, 0}, "integer-double", 4},
		{conditionalDoubling, []int64{-2, 0, 3, 3}, []int64{6, 6}, "integer-double", 2},
		{quadruplingCollection, []int64{2, -3, 0}, []int64{8, -12, 0}, "integer-quadruple", 3},
	} {
		d := compile16(t, tc.source, nil)
		x := execute16(t, d, tc.in, 0)
		if !reflect.DeepEqual(*x.Collection, tc.want) || len(definitionEvents(x, tc.definition)) != tc.calls*2 {
			t.Fatalf("%v %#v", *x.Collection, x.Trace)
		}
	}
	empty := execute16(t, compile16(t, doublingCollection, nil), nil, 0)
	if !reflect.DeepEqual(*empty.Collection, []int64{}) || len(definitionEvents(empty, "integer-double")) != 0 {
		t.Fatal("empty transformed")
	}
}

func TestCheckpoint16OrderNestingAndTransformedDestination(t *testing.T) {
	d := compile16(t, doublingCollection, nil)
	x := execute16(t, d, []int64{3, -2}, 0)
	lastReturn := -1
	visits, inserts := 0, 0
	for i, event := range x.Trace {
		switch {
		case event.Kind == "visit":
			visits++
		case event.Kind == "definition_return" && event.Definition == "integer-double":
			lastReturn = i
		case event.Kind == "insert":
			if lastReturn < 0 || i <= lastReturn {
				t.Fatalf("append did not follow transformation return: %#v", x.Trace)
			}
			lastReturn = -1
			inserts++
		}
	}
	if visits != 2 || inserts != 2 {
		t.Fatalf("visits/inserts %d/%d", visits, inserts)
	}

	quad := execute16(t, compile16(t, quadruplingCollection, nil), []int64{2, -3, 0}, 0)
	inside := false
	var perOccurrence [][]int64
	for _, event := range quad.Trace {
		if event.Kind == "definition_enter" && event.Definition == "integer-quadruple" {
			inside = true
			perOccurrence = append(perOccurrence, nil)
		}
		if inside && event.Kind == "definition_return" && event.Definition == "integer-double" && event.Value != nil {
			perOccurrence[len(perOccurrence)-1] = append(perOccurrence[len(perOccurrence)-1], *event.Value)
		}
		if event.Kind == "definition_return" && event.Definition == "integer-quadruple" {
			inside = false
		}
	}
	if !reflect.DeepEqual(perOccurrence, [][]int64{{4, 8}, {-6, -12}, {0, 0}}) {
		t.Fatalf("nested values %v", perOccurrence)
	}

	absence := "Collect the input values in encounter order into a fresh sequence. Retain each value only when it is absent from the collected sequence, using linear search. Replace each retained value with the doubled value of that value before appending it."
	distinct := execute16(t, compile16(t, absence, nil), []int64{1, 1, 2}, 0)
	if !reflect.DeepEqual(*distinct.Collection, []int64{2, 2}) {
		t.Fatal(*distinct.Collection)
	}
	var candidates, stored []int64
	for _, event := range distinct.Trace {
		if event.Kind == "equality" && event.Left != nil && event.Right != nil {
			stored = append(stored, event.Left.Value)
			candidates = append(candidates, event.Right.Value)
		}
	}
	if !reflect.DeepEqual(candidates, []int64{1, 2}) || !reflect.DeepEqual(stored, []int64{2, 2}) {
		t.Fatalf("membership candidates/stored %v/%v", candidates, stored)
	}
}

func TestCheckpoint16OverflowSkippingAndSourceBehavior(t *testing.T) {
	d := compile16(t, doublingCollection, nil)
	var diag *Diagnostic
	for n, want := range map[int64]int64{4611686018427387903: 9223372036854775806, -4611686018427387904: math.MinInt64} {
		got := execute16(t, d, []int64{n}, 0)
		if !reflect.DeepEqual(*got.Collection, []int64{want}) {
			t.Fatalf("boundary %d: %v", n, *got.Collection)
		}
	}
	for _, n := range []int64{math.MaxInt64, math.MinInt64} {
		x, err := Execute(d, conditionalInputs([]int64{n}, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if !errors.As(err, &diag) || diag.Category != "execution_overflow" || x.Collection != nil {
			t.Fatalf("%d: %v %#v", n, err, x.Collection)
		}
	}
	x := execute16(t, compile16(t, conditionalDoubling, nil), []int64{math.MinInt64, 1}, 0)
	if !reflect.DeepEqual(*x.Collection, []int64{2}) {
		t.Fatal(*x.Collection)
	}
	identity := compile16(t, doublingCollection, func(v *Vocabulary) { v.Sources["double.txt"] = "Return the input value." })
	if got := execute16(t, identity, []int64{3, -2, 3, 0}, 0); !reflect.DeepEqual(*got.Collection, []int64{3, -2, 3, 0}) {
		t.Fatal(*got.Collection)
	}
	quadIdentity := compile16(t, quadruplingCollection, func(v *Vocabulary) { v.Sources["double.txt"] = "Return the input value." })
	if got := execute16(t, quadIdentity, []int64{3, -2}, 0); !reflect.DeepEqual(*got.Collection, []int64{3, -2}) {
		t.Fatal(*got.Collection)
	}
	quad := compile16(t, quadruplingCollection, nil)
	failed, quadErr := Execute(quad, conditionalInputs([]int64{4611686018427387903}, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(quadErr, &diag) || diag.Category != "execution_overflow" || failed.Collection != nil {
		t.Fatalf("quad overflow: %v", quadErr)
	}
	returns := definitionEvents(failed, "integer-double")
	if len(returns) != 4 || returns[1].Kind != "definition_return" || returns[1].Value == nil || *returns[1].Value != 9223372036854775806 || returns[3].Reason != "error" {
		t.Fatalf("nested failure trace %#v", returns)
	}
}

func TestCheckpoint16BudgetAndPreflight(t *testing.T) {
	d := compile16(t, doublingCollection, nil)
	inputs := conditionalInputs([]int64{1, math.MaxInt64, 2}, nil, 0, 0)
	x, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_overflow" || x.Collection != nil {
		t.Fatalf("overflow: %v %#v", err, x.Collection)
	}
	visits, inserts := 0, 0
	for _, event := range x.Trace {
		if event.Kind == "visit" {
			visits++
		}
		if event.Kind == "insert" {
			inserts++
		}
	}
	if visits != 2 || inserts != 1 {
		t.Fatalf("overflow visits/inserts %d/%d", visits, inserts)
	}

	success := execute16(t, d, []int64{1, 2}, 0)
	for _, event := range success.Trace {
		if event.Kind != "definition_enter" || event.Definition != "integer-double" {
			continue
		}
		failed, budgetErr := Execute(d, conditionalInputs([]int64{1, 2}, nil, 0, 0), ExecutionOptions{StepBudget: event.Step - 1, Trace: true})
		if !errors.As(budgetErr, &diag) || diag.Category != "execution_budget" || failed.Collection != nil {
			t.Fatalf("budget: %v", budgetErr)
		}
		for _, later := range failed.Trace {
			if later.Kind == "definition_enter" && later.Definition == "integer-double" {
				t.Fatal("budgeted transformation began")
			}
		}
		break
	}

	broken := *d
	broken.Body = cloneNodeForTest(t, d.Body)
	marked := false
	visitNodes(broken.Body, func(n *Node) {
		if !marked && n.Kind == "definition_instance" && n.Instance.Definition == "integer-double" {
			n.Deferred = true
			marked = true
		}
	})
	preflight, preflightErr := Execute(&broken, conditionalInputs(nil, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(preflightErr, &diag) || diag.Category != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("preflight: %v steps=%d", preflightErr, preflight.Steps)
	}
	again := execute16(t, d, []int64{2}, 0)
	if !reflect.DeepEqual(*again.Collection, []int64{4}) {
		t.Fatal(*again.Collection)
	}
}
