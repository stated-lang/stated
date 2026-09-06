package engineering

import (
	"errors"
	"math"
	"os"
	"reflect"
	"testing"
)

func gapConfig(t *testing.T, contextName string) (Context, Vocabulary, Profile) {
	t.Helper()
	_, _, p := config(t, "single")
	var c Context
	var v Vocabulary
	for _, item := range []struct {
		name string
		dst  any
	}{{contextName + ".json", &c}, {"vocabulary.json", &v}} {
		data, err := os.ReadFile("../docs/checkpoints/checkpoint-12/" + item.name)
		if err != nil {
			t.Fatal(err)
		}
		if err = Decode(data, item.dst); err != nil {
			t.Fatal(err)
		}
	}
	if err := LoadDefinitionSources(&v, "../docs/checkpoints/checkpoint-12"); err != nil {
		t.Fatal(err)
	}
	return c, v, p
}

func gapSource(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../docs/checkpoints/checkpoint-12/" + name + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func enteredDefinitions(x Execution) []string {
	out := []string{}
	for _, event := range x.Trace {
		if event.Kind == "definition_enter" {
			out = append(out, event.Definition)
		}
	}
	return out
}

func compileGap(t *testing.T, name string) (*Composition, Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := gapConfig(t, "context")
	d, err := Compile(gapSource(t, name), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d, c, v, p
}

func TestPreparedMembershipUsesOneScalarReference(t *testing.T) {
	d, _, _, _ := compileGap(t, "prepared-membership")
	if d.Body.Kind != "bind_result" || d.Body.Binder.Type != "int64" {
		t.Fatal("missing prepared integer binding")
	}
	binder := d.Body.Binder.ID
	if len(d.Outcome.Participants) != 2 || d.Outcome.Participants[0].ID != binder {
		t.Fatalf("candidate is not prepared binder: %#v", d.Outcome.Participants)
	}
	var equalityNode *Node
	visitNodes(d.Body.Items[1], func(n *Node) {
		if n.Kind == "equality" {
			equalityNode = n
		}
	})
	if equalityNode == nil || equalityNode.Right.ID != binder {
		t.Fatal("search target differs from requested candidate binder")
	}

	for _, tc := range []struct {
		input    []int64
		want     bool
		compared []int64
	}{{[]int64{1, 3, 4}, true, []int64{1, 3}}, {[]int64{1, 4}, false, []int64{1, 4}}} {
		x, err := Execute(d, integerInputs(tc.input, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Result == nil || *x.Result != tc.want {
			t.Fatalf("input %v: %v %#v", tc.input, err, x.Result)
		}
		if !reflect.DeepEqual(enteredDefinitions(x), []string{"integer-count"}) {
			t.Fatalf("producer entries %v", enteredDefinitions(x))
		}
		seen := []int64{}
		countReturnStep, searchVisitStep := uint64(0), uint64(0)
		for _, event := range x.Trace {
			if event.Kind == "definition_return" && event.Definition == "integer-count" {
				if event.Value == nil || *event.Value != 3 {
					t.Fatal("count did not return 3")
				}
				countReturnStep = event.Step
			}
			if event.Kind == "visit" && event.Source == "input:input" {
				if searchVisitStep == 0 {
					searchVisitStep = event.Step
				}
			}
			if event.Kind == "equality" {
				seen = append(seen, event.Left.Value)
				if event.Right.Reference != binder || event.Right.Value != 3 {
					t.Fatalf("wrong scalar operand %#v", event.Right)
				}
			}
		}
		if !reflect.DeepEqual(seen, tc.compared) || countReturnStep == 0 || searchVisitStep <= countReturnStep {
			t.Fatalf("comparison/order %v %d %d", seen, countReturnStep, searchVisitStep)
		}
	}
}

func TestPreparedSequenceParameterAndDependencies(t *testing.T) {
	d, _, _, _ := compileGap(t, "prepared-parameter")
	countBinder := d.Body.Binder.ID
	var selection *Node
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Instance.Definition == "integer-selection" {
			selection = n
		}
	})
	if selection == nil {
		t.Fatal("missing selection instance")
	}
	var limit Reference
	for _, binding := range selection.Instance.Bindings {
		if binding.Formal == "limit" {
			limit = binding.Actual
		}
	}
	if limit.ID != countBinder {
		t.Fatalf("selection formal %s != %s", limit.ID, countBinder)
	}
	x, err := Execute(d, integerInputs([]int64{1, 3, 4, 5}, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{4, 5}) {
		t.Fatalf("%v %#v", err, x.Collection)
	}
	if !reflect.DeepEqual(enteredDefinitions(x), []string{"integer-count", "integer-selection"}) {
		t.Fatalf("order %v", enteredDefinitions(x))
	}
	var provenance uint64
	comparisons := 0
	var countResult TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "result_bind" && event.SemanticID == countBinder {
			countResult = event
		}
	}
	if countResult.SourceActivation == 0 {
		t.Fatal("missing count result binding provenance")
	}
	for _, event := range x.Trace {
		if event.Kind == "greater_than" && event.Right != nil && event.Right.Reference == countBinder {
			comparisons++
			if event.Right.Reference != countBinder || event.Right.Value != 3 {
				t.Fatalf("selection operand %#v", event.Right)
			}
			if event.Right.Source != countResult.Source || event.Right.SourceActivation != countResult.SourceActivation {
				t.Fatalf("selection operand did not come from count producer: %#v, bind %#v", event.Right, countResult)
			}
			if provenance == 0 {
				provenance = event.Right.SourceActivation
			}
			if provenance != event.Right.SourceActivation {
				t.Fatal("selection did not reuse producer provenance")
			}
		}
	}
	if comparisons != 4 {
		t.Fatalf("selection comparison count %d", comparisons)
	}

	dependent, _, _, _ := compileGap(t, "dependent")
	for _, tc := range []struct {
		reference  []int64
		count, sum int64
	}{{[]int64{9, 9, 2}, 3, 9}, {[]int64{9}, 1, 12}} {
		x, err := Execute(dependent, integerInputs([]int64{1, 3, 4, 5}, tc.reference), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || !reflect.DeepEqual(*x.Collection, []int64{}) {
			t.Fatalf("reference %v: %v %#v", tc.reference, err, x.Collection)
		}
		if !reflect.DeepEqual(enteredDefinitions(x), []string{"integer-count", "integer-selection", "integer-sum"}) {
			t.Fatalf("order %v", enteredDefinitions(x))
		}
		returns := map[string]int64{}
		for _, event := range x.Trace {
			if event.Kind == "definition_return" && event.Value != nil {
				returns[event.Definition] = *event.Value
			}
		}
		if returns["integer-count"] != tc.count || returns["integer-sum"] != tc.sum {
			t.Fatalf("ordinary binding values %#v", returns)
		}
	}

	empty, err := Execute(dependent, integerInputs(nil, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*empty.Collection, []int64{}) || !reflect.DeepEqual(enteredDefinitions(empty), []string{"integer-count", "integer-selection", "integer-sum"}) {
		t.Fatal("empty final traversal skipped preparations")
	}
}

func TestOrderedPreparationFailureIsIsolated(t *testing.T) {
	c, v, p := gapConfig(t, "failure.context")
	d, err := Compile(gapSource(t, "ordered-failure"), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	inputs := map[string]RuntimeValue{"input": RuntimeSequence([]int64{1, 3, 4, 5}), "reference": RuntimeSequence([]int64{9, 9, 2}), "overflow": RuntimeSequence([]int64{math.MaxInt64, 1})}
	x, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Result != nil || x.Integer != nil || x.Collection != nil {
		t.Fatalf("%v %#v", err, x)
	}
	if !reflect.DeepEqual(enteredDefinitions(x), []string{"integer-count", "integer-sum"}) {
		t.Fatalf("failure order %v", enteredDefinitions(x))
	}
	countDone := false
	for _, event := range x.Trace {
		if event.Kind == "definition_return" && event.Definition == "integer-count" && event.Value != nil && *event.Value == 3 {
			countDone = true
		}
		if event.Kind == "store_create" {
			t.Fatal("final computation began")
		}
	}
	if !countDone {
		t.Fatal("earlier preparation did not complete")
	}
	// A fresh evaluator/run has no accumulator or failure state from the first.
	inputs["overflow"] = RuntimeSequence([]int64{2, 3})
	later, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*later.Collection, []int64{1, 3, 4, 5}) {
		t.Fatalf("independent run: %v %#v", err, later.Collection)
	}
}

func TestSharedScalarReferenceDiagnostics(t *testing.T) {
	c, v, p := gapConfig(t, "context")
	cases := []struct{ name, source, category string }{
		{"sequence as integer", "Determine whether the reference sequence belongs to the input sequence by searching the input sequence in encounter order for a value equal to the reference sequence. Stop at the first matching value.", "type"},
		{"prepared as sequence", "First compute the number of values in the reference sequence. Then determine whether that number belongs to that number by searching that number in encounter order for a value equal to that number. Stop at the first matching value.", "type"},
		{"before declaration", "Collect the values above that number in the input sequence in encounter order into a fresh sequence. Retain every occurrence.", "reference"},
		{"computed candidate", "Determine whether the number of values in the reference sequence belongs to the input sequence by searching the input sequence in encounter order for a value equal to the number of values in the reference sequence. Stop at the first matching value.", "reference"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compile(tc.source, c, v, p)
			var d *Diagnostic
			if !errors.As(err, &d) || d.Category != tc.category {
				t.Fatalf("%v", err)
			}
		})
	}

	ambiguous := "First compute the number of values in the reference sequence. Then compute the number of values in the input. Then collect the values above that number in the input sequence in encounter order into a fresh sequence. Retain every occurrence."
	_, err := Compile(ambiguous, c, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || len(d.Candidates) != 2 || d.Candidates[0].ID == d.Candidates[1].ID {
		t.Fatalf("distinct preparation diagnostics %#v", d)
	}
	if d.Candidates[0].Declaration.Span == nil || d.Candidates[1].Declaration.Span == nil || d.Candidates[0].Declaration.Span.Start == d.Candidates[1].Declaration.Span.Start {
		t.Fatal("declaration spans were not preserved")
	}

	c.Inputs = append(c.Inputs, Input{ID: "collision", Forms: []string{"that number"}, Type: "int64"})
	_, err = Compile(gapSource(t, "prepared-parameter"), c, v, p)
	if !errors.As(err, &d) || len(d.Candidates) != 2 {
		t.Fatalf("context collision %#v", d)
	}
}

func TestDependentPreparationDefinitionFreshening(t *testing.T) {
	_, v, p := gapConfig(t, "context")
	var def Definition
	for _, candidate := range v.Definitions {
		if candidate.ID == "dependent-prepared-filter" {
			def = candidate
		}
	}
	if def.ID == "" {
		t.Fatal("missing dependent prepared definition")
	}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: def.ID, Bindings: []Binding{{Formal: "items", Actual: "items"}, {Formal: "reference", Actual: "reference"}}}
	instantiate := func(items, reference string) *Node {
		n, err := r.instantiate(realization, map[string]Reference{"items": {ID: "input:" + items, Type: "sequence<int64>"}, "reference": {ID: "input:" + reference, Type: "sequence<int64>"}}, Origin{Kind: "test"})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	a, b := instantiate("a", "ra"), instantiate("b", "rb")
	identities := func(root *Node) map[string]bool {
		out := map[string]bool{}
		visitNodes(root, func(n *Node) {
			if n.ID != "" {
				out[n.ID] = true
			}
			if n.Binder != nil {
				out[n.Binder.ID] = true
			}
			if n.Store != nil {
				out[n.Store.ID] = true
			}
		})
		return out
	}
	aIDs, bIDs := identities(a), identities(b)
	for id := range aIDs {
		if bIDs[id] {
			t.Fatalf("local identity shared across instances: %s", id)
		}
	}
	preparationDeclarations := func(root *Node) map[string]bool {
		prepared := map[string]bool{}
		// Preparations are the consecutive outer bind_result declarations. Identify
		// declarations by tree role, never by generated-name spelling.
		for n := root.Items[0]; n != nil && n.Kind == "bind_result"; n = n.Items[1] {
			prepared[n.Binder.ID] = true
		}
		return prepared
	}
	aPrepared, bPrepared := preparationDeclarations(a), preparationDeclarations(b)
	allPrepared := map[string]bool{}
	for id := range aPrepared {
		allPrepared[id] = true
	}
	for id := range bPrepared {
		allPrepared[id] = true
	}
	for i, root := range []*Node{a, b} {
		prepared := []map[string]bool{aPrepared, bPrepared}[i]
		if len(prepared) != 2 {
			t.Fatalf("prepared binders %#v", prepared)
		}
		visitNodes(root, func(n *Node) {
			for _, ref := range []*Reference{n.Source, n.Left, n.Right} {
				if ref != nil && allPrepared[ref.ID] && !prepared[ref.ID] {
					t.Fatalf("cross-instance prepared capture %s", ref.ID)
				}
			}
			if n.Instance != nil {
				for _, binding := range n.Instance.Bindings {
					ref := binding.Actual
					if allPrepared[ref.ID] && !prepared[ref.ID] {
						t.Fatalf("formal captured wrong prepared binder %s", ref.ID)
					}
				}
			}
		})
	}
	executeInstance := func(root *Node, inputs map[string]RuntimeValue) Execution {
		c := &Composition{Inputs: []Input{{ID: "a", Type: "sequence<int64>"}, {ID: "ra", Type: "sequence<int64>"}, {ID: "b", Type: "sequence<int64>"}, {ID: "rb", Type: "sequence<int64>"}}, Body: root}
		x, err := Execute(c, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	inputs := map[string]RuntimeValue{"a": RuntimeSequence([]int64{1, 3, 4, 5}), "ra": RuntimeSequence([]int64{9, 9, 2}), "b": RuntimeSequence([]int64{10, 20}), "rb": RuntimeSequence([]int64{7})}
	xa, xb := executeInstance(a, inputs), executeInstance(b, inputs)
	returns := func(x Execution) map[string]int64 {
		out := map[string]int64{}
		for _, event := range x.Trace {
			if event.Kind == "definition_return" && event.Value != nil {
				out[event.Definition] = *event.Value
			}
		}
		return out
	}
	if returns(xa)["integer-count"] != 3 || returns(xa)["integer-sum"] != 9 || returns(xb)["integer-count"] != 1 || returns(xb)["integer-sum"] != 30 {
		t.Fatalf("actual binding A=%v B=%v", returns(xa), returns(xb))
	}
	xa2 := executeInstance(a, inputs)
	if !reflect.DeepEqual(*xa.Collection, *xa2.Collection) || !reflect.DeepEqual(returns(xa), returns(xa2)) {
		t.Fatal("repeated execution shared runtime state")
	}

	// Definition parsers have isolated preparation scopes: a sibling cannot see
	// a declaration merely because another body uses the same vocabulary form.
	escaping := v
	escaping.Definitions = append(append([]Definition{}, v.Definitions...), Definition{ID: "escaping", Result: "sequence<int64>", BodyFile: "escaping.txt", Participants: []Formal{{ID: "items", Forms: []string{"the escaping input"}, Type: "sequence<int64>", Access: "read_only"}}})
	escaping.Sources = make(map[string]string, len(v.Sources)+1)
	for k, value := range v.Sources {
		escaping.Sources[k] = value
	}
	escaping.Sources["escaping.txt"] = "Collect the values above that number in the escaping input in encounter order into a fresh sequence. Retain every occurrence."
	bad, err := newDefinitionLibrary(escaping, p)
	if err != nil {
		t.Fatal(err)
	}
	err = bad.checkAll()
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" {
		t.Fatalf("escaping reference: %v", err)
	}
}
