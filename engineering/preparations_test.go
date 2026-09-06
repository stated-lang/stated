package engineering

import (
	"errors"
	"math"
	"os"
	"reflect"
	"testing"
)

func preparationConfig(t *testing.T, conditional bool) (Context, Vocabulary, Profile) {
	t.Helper()
	_, _, p := config(t, "single")
	contextName := "context.json"
	if conditional {
		contextName = "conditional.context.json"
	}
	var c Context
	var v Vocabulary
	for _, x := range []struct {
		name string
		dst  any
	}{{contextName, &c}, {"vocabulary.json", &v}} {
		b, err := os.ReadFile("../checkpoint-11/" + x.name)
		if err != nil {
			t.Fatal(err)
		}
		if err = Decode(b, x.dst); err != nil {
			t.Fatal(err)
		}
	}
	if err := LoadDefinitionSources(&v, "../checkpoint-11"); err != nil {
		t.Fatal(err)
	}
	return c, v, p
}

func preparationSource(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../checkpoint-11/" + name + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func runPreparation(t *testing.T, name string, conditional bool, inputs map[string]RuntimeValue) (*Composition, Execution) {
	t.Helper()
	c, v, p := preparationConfig(t, conditional)
	d, err := Compile(preparationSource(t, name), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return d, x
}

func definitionEvents(x Execution, id string) []TraceEvent {
	var out []TraceEvent
	for _, event := range x.Trace {
		if event.Definition == id && (event.Kind == "definition_enter" || event.Kind == "definition_return") {
			out = append(out, event)
		}
	}
	return out
}

func TestPreparedIntegerEvidence(t *testing.T) {
	inputs := integerInputs([]int64{1, 3, 4, 5}, []int64{9, 9, 2})
	_, prepared := runPreparation(t, "prepared-count", false, inputs)
	if !reflect.DeepEqual(*prepared.Collection, []int64{4, 5}) {
		t.Fatalf("prepared result %v", *prepared.Collection)
	}
	events := definitionEvents(prepared, "integer-count")
	if len(events) != 2 || events[0].Kind != "definition_enter" || events[1].Kind != "definition_return" || *events[1].Value != 3 || events[0].Activation != events[1].Activation {
		t.Fatalf("count activation: %#v", events)
	}
	firstStore, firstConsumerVisit := -1, -1
	for i, event := range prepared.Trace {
		if event.Kind == "store_create" && firstStore < 0 {
			firstStore = i
		}
		if event.Kind == "visit" && event.SemanticID != "" && firstStore >= 0 && i > firstStore && firstConsumerVisit < 0 {
			firstConsumerVisit = i
		}
	}
	if firstStore < 0 || firstConsumerVisit < firstStore || events[1].Step >= prepared.Trace[firstStore].Step {
		t.Fatalf("preparation did not complete before collection: return step %d store %d visit %d", events[1].Step, firstStore, firstConsumerVisit)
	}
	var returnedActivation uint64
	for _, event := range prepared.Trace {
		if event.Kind != "greater_than" {
			continue
		}
		if event.Right == nil || event.Right.Value != 3 {
			t.Fatalf("comparison did not reuse value: %#v", event.Right)
		}
		if returnedActivation == 0 {
			returnedActivation = event.Right.SourceActivation
		}
		if event.Right.SourceActivation != returnedActivation {
			t.Fatalf("comparison did not reuse activation: %#v", event.Right)
		}
	}

	c, v, p := integerConfig(t)
	inlineDoc, err := Compile(integerSource(t, "count"), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	inline, err := Execute(inlineDoc, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(*inline.Collection, []int64{4, 5}) || len(definitionEvents(inline, "integer-count")) != 8 {
		t.Fatal("inline count was not evaluated four independent times")
	}

	_, distinct := runPreparation(t, "prepared-distinct", false, inputs)
	if !reflect.DeepEqual(*distinct.Collection, []int64{3, 4, 5}) || len(definitionEvents(distinct, "integer-count")) != 2 {
		t.Fatal("nested prepared distinct/count evidence failed")
	}
	nestedOrder := []string{}
	for _, event := range distinct.Trace {
		if event.Kind == "definition_enter" && (event.Definition == "stable-integer-collection" || event.Definition == "integer-count") {
			nestedOrder = append(nestedOrder, event.Definition)
		}
	}
	if !reflect.DeepEqual(nestedOrder, []string{"stable-integer-collection", "integer-count"}) {
		t.Fatalf("nested producer order %v", nestedOrder)
	}
	_, aggregate := runPreparation(t, "prepared-aggregation", false, inputs)
	if aggregate.Integer == nil || *aggregate.Integer != 2 {
		t.Fatalf("prepared aggregation: %#v", aggregate.Integer)
	}
}

func TestPreparedRepeatedAndMultiple(t *testing.T) {
	c, v, p := preparationConfig(t, false)
	source := "First compute the number of values in the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than that number and it is greater than that number."
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(d, integerInputs([]int64{1, 3, 4, 5}, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(definitionEvents(x, "integer-count")) != 2 {
		t.Fatal("repeated reference reran producer")
	}

	_, multiple := runPreparation(t, "multiple", false, integerInputs([]int64{1, 7, 8}, []int64{2, 3}))
	if !reflect.DeepEqual(*multiple.Collection, []int64{7, 8}) {
		t.Fatalf("multiple result %v", *multiple.Collection)
	}
	order := []string{}
	for _, event := range multiple.Trace {
		if event.Kind == "definition_enter" && (event.Definition == "integer-count" || event.Definition == "integer-sum") {
			order = append(order, event.Definition)
		}
	}
	if !reflect.DeepEqual(order, []string{"integer-count", "integer-sum"}) {
		t.Fatalf("preparation order %v", order)
	}
	if len(definitionEvents(multiple, "integer-count")) != 2 || len(definitionEvents(multiple, "integer-sum")) != 2 {
		t.Fatal("multiple preparation was duplicated")
	}
}

func TestPreparedSumIsEager(t *testing.T) {
	c, v, p := preparationConfig(t, true)
	for _, input := range [][]int64{{}, {1, 4}} {
		d, err := Compile(preparationSource(t, "prepared-sum"), c, v, p)
		if err != nil {
			t.Fatal(err)
		}
		x, err := Execute(d, map[string]RuntimeValue{"input": RuntimeSequence(input), "reference": RuntimeSequence([]int64{math.MaxInt64, 1}), "threshold": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" {
			t.Fatalf("input %v: %v", input, err)
		}
		for _, event := range x.Trace {
			if event.Kind == "store_create" || event.Kind == "visit" && event.Source == "input:input" {
				t.Fatal("final collection began after eager failure")
			}
		}
	}

	unused := "First compute the sum of values in the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	d, err := Compile(unused, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(d, map[string]RuntimeValue{"input": RuntimeSequence(nil), "reference": RuntimeSequence([]int64{math.MaxInt64, 1}), "threshold": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Collection != nil || x.Integer != nil || x.Result != nil {
		t.Fatal("unused preparation was not eager or exposed a result")
	}

	budgetX, err := Execute(d, map[string]RuntimeValue{"input": RuntimeSequence(nil), "reference": RuntimeSequence([]int64{1}), "threshold": RuntimeInt(4)}, ExecutionOptions{StepBudget: 1, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" {
		t.Fatalf("preparation budget: %v", err)
	}
	for _, event := range budgetX.Trace {
		if event.Kind == "store_create" {
			t.Fatal("budget exhaustion began final computation")
		}
	}

	// Preflight inspects an unused producer before runtime control flow.
	d.Body.Items[0].Deferred = true
	_, err = Execute(d, map[string]RuntimeValue{"input": RuntimeSequence(nil), "reference": RuntimeSequence(nil), "threshold": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" {
		t.Fatalf("unused preparation preflight: %v", err)
	}

	// Checkpoint 10 remains guarded evaluation-at-use.
	d, err = Compile(integerSource(t, "sum"), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range [][]int64{{}, {1, 4}} {
		x, err := Execute(d, map[string]RuntimeValue{"input": RuntimeSequence(input), "reference": RuntimeSequence([]int64{math.MaxInt64, 1}), "threshold": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || !reflect.DeepEqual(*x.Collection, []int64{}) {
			t.Fatalf("inline skipped sum input %v: %v %#v", input, err, x.Collection)
		}
	}
}

func TestPreparationReferenceRejections(t *testing.T) {
	c, v, p := preparationConfig(t, false)
	cases := []struct{ name, source, category string }{
		{"unresolved", "Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than that number.", "reference"},
		{"ambiguous", "First compute the number of values in the reference sequence. Then compute the number of values in the input. Then collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than that number.", "reference"},
		{"missing expression", "First compute. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence.", "reference"},
		{"missing final", "First compute the number of values in the reference sequence.", "syntax"},
		{"malformed", "First compute the number of values in the reference sequence. Collect the input values in encounter order into a fresh sequence. Retain every occurrence.", "syntax"},
		{"sequence producer", "First compute the distinct values of the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence.", "reference"},
		{"boolean producer", "First compute true. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence.", "reference"},
		{"nested intermediate", "First compute the number of values in the distinct values of the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than those values.", "reference"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compile(tc.source, c, v, p)
			var d *Diagnostic
			if !errors.As(err, &d) || d.Category != tc.category {
				t.Fatalf("%v", err)
			}
			if tc.name == "ambiguous" && len(d.Candidates) != 2 {
				t.Fatalf("missing competing declarations: %#v", d)
			}
		})
	}

	conflicting := c
	conflicting.Inputs = append(conflicting.Inputs, Input{ID: "context-number", Forms: []string{"that number"}, Type: "int64"})
	_, err := Compile(preparationSource(t, "prepared-count"), conflicting, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "reference" || len(d.Candidates) != 2 {
		t.Fatalf("context conflict: %#v", d)
	}
}

func TestPreparationInsideOrdinaryDefinition(t *testing.T) {
	_, v, p := preparationConfig(t, false)
	var def Definition
	for _, candidate := range v.Definitions {
		if candidate.ID == "prepared-filter" {
			def = candidate
		}
	}
	if def.ID == "" {
		t.Fatal("missing prepared source definition")
	}
	makeInstance := func(t *testing.T, vocabulary Vocabulary) (*Node, *resolver) {
		library, err := newDefinitionLibrary(vocabulary, p)
		if err != nil {
			t.Fatal(err)
		}
		if err = library.checkAll(); err != nil {
			t.Fatal(err)
		}
		r := &resolver{library: library, v: vocabulary, profile: p, out: &Composition{Commitments: map[string]Commitment{}}}
		n, err := r.instantiate(Realization{Kind: "composed", Definition: def.ID, Bindings: []Binding{{Formal: "items", Actual: "items"}, {Formal: "reference", Actual: "reference"}}}, map[string]Reference{
			"items": {ID: "input:input", Type: "sequence<int64>"}, "reference": {ID: "input:reference", Type: "sequence<int64>"},
		}, Origin{Kind: "test"})
		if err != nil {
			t.Fatal(err)
		}
		return n, r
	}
	execute := func(t *testing.T, n *Node) Execution {
		c := &Composition{Inputs: []Input{{ID: "input", Type: "sequence<int64>"}, {ID: "reference", Type: "sequence<int64>"}}, Body: n}
		x, err := Execute(c, integerInputs([]int64{1, 3, 4, 5}, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	first, resolver := makeInstance(t, v)
	second, _ := resolver.instantiate(Realization{Kind: "composed", Definition: def.ID, Bindings: []Binding{{Formal: "items", Actual: "items"}, {Formal: "reference", Actual: "reference"}}}, map[string]Reference{
		"items": {ID: "input:input", Type: "sequence<int64>"}, "reference": {ID: "input:reference", Type: "sequence<int64>"},
	}, Origin{Kind: "test"})
	if first.ID == second.ID {
		t.Fatal("definition instance or returned-result binders were not freshened")
	}
	x1, x2 := execute(t, first), execute(t, second)
	if !reflect.DeepEqual(*x1.Collection, []int64{4, 5}) || !reflect.DeepEqual(*x2.Collection, []int64{4, 5}) || len(definitionEvents(x1, "integer-count")) != 2 || len(definitionEvents(x2, "integer-count")) != 2 {
		t.Fatal("invocations shared state or did not bind actuals")
	}

	// Preserve the count concept identity/signature and replace only its ordinary
	// source definition body, proving behavior derives from source structure.
	v2 := v
	v2.Sources = make(map[string]string, len(v.Sources))
	for k, body := range v.Sources {
		v2.Sources[k] = body
	}
	for _, definition := range v2.Definitions {
		if definition.ID == "integer-count" {
			v2.Sources[definition.BodyFile] = preparationSource(t, "sum")
		}
	}
	replaced, _ := makeInstance(t, v2)
	x3 := execute(t, replaced)
	if !reflect.DeepEqual(*x3.Collection, []int64{}) || len(definitionEvents(x3, "integer-count")) != 2 {
		t.Fatal("source replacement did not change prepared result once")
	}
	for _, event := range x3.Trace {
		if event.Kind == "greater_than" && (event.Right == nil || event.Right.Value != 20) {
			t.Fatalf("replacement prepared value: %#v", event.Right)
		}
	}
}
