package engineering

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

const doubledPreparation17 = "First compute the doubled values of the input sequence. Then sum those values in encounter order. Include every occurrence."

func checkpoint17Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint16Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "doubled-sequence", Result: "sequence<int64>", BodyFile: "doubled-sequence.txt", Participants: []Formal{{ID: "source", Forms: []string{"the source"}, Type: "sequence<int64>", Access: "read_only"}}})
	v.Sources["doubled-sequence.txt"] = "Collect the source values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the doubled value of that value before appending it."
	v.Terms = append(v.Terms, Term{ID: "doubled-values", Canonical: "the doubled values of", Forms: []string{"the doubled values of"}, ResultForms: []string{"those values"}, Category: "sequence_concept", Operation: "produce", Participants: []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "sequence<int64>"}}, Definition: "Apply the transformed sequence definition.", Realization: &Realization{Kind: "composed", Definition: "doubled-sequence", Bindings: []Binding{{Formal: "source", Actual: "source"}}}})
	return c, v, p
}

func requireDiagnostic17(t *testing.T, err error, category string) *Diagnostic {
	t.Helper()
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != category || diagnostic.At.Kind == "" || diagnostic.At.Span == nil {
		t.Fatalf("diagnostic = %#v, want category %q with source location", err, category)
	}
	return diagnostic
}

func TestCheckpoint17ResolvedScalarReferenceIdentity(t *testing.T) {
	t.Run("declared formal keeps admitted spelling", func(t *testing.T) {
		c, v, p := checkpoint16Config(t)
		for i := range v.Definitions {
			if v.Definitions[i].ID == "integer-double" {
				v.Definitions[i].Participants[0].Forms = []string{"that value"}
				v.Sources[v.Definitions[i].BodyFile] = "Return that value."
			}
		}
		d, err := Compile(doublingCollection, c, v, p)
		if err != nil {
			t.Fatal(err)
		}
		x, err := Execute(d, conditionalInputs([]int64{7}, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget})
		if err != nil || !reflect.DeepEqual(*x.Collection, []int64{7}) {
			t.Fatalf("declared formal was not preserved: %v %#v", err, x.Collection)
		}
	})

	t.Run("occurrence remains structural and collision is ambiguous", func(t *testing.T) {
		c, v, p := checkpoint16Config(t)
		d, err := Compile(doublingCollection, c, v, p)
		if err != nil {
			t.Fatal(err)
		}
		if x := execute16(t, d, []int64{3}, 0); !reflect.DeepEqual(*x.Collection, []int64{6}) {
			t.Fatal(*x.Collection)
		}
		// Candidate type cannot resolve a grammatical collision: the parser must
		// report ambiguity before the resolver considers operand compatibility.
		c.Inputs = append(c.Inputs, Input{ID: "collision", Forms: []string{"that value"}, Type: "boolean"})
		_, err = Compile(doublingCollection, c, v, p)
		requireDiagnostic17(t, err, "reference")
	})

	t.Run("outside occurrence scope is unresolved", func(t *testing.T) {
		c, v, p := checkpoint16Config(t)
		v.Definitions = append(v.Definitions, Definition{ID: "unresolved-current", Result: "int64", BodyFile: "unresolved-current.txt"})
		v.Sources["unresolved-current.txt"] = "Return that value."
		_, err := Compile(doublingCollection, c, v, p)
		requireDiagnostic17(t, err, "reference")
	})
}

func TestCheckpoint17ScalarReturnPlacementIsRecursive(t *testing.T) {
	c, v, p := conditionalConfig(t)
	for _, source := range []string{
		"Return the threshold.",
		"If the threshold is greater than the cutoff, return the threshold. Otherwise, return the cutoff.",
		"If the threshold is greater than the cutoff, first compute the number of values in the input. Then return that number. Otherwise, return the cutoff.",
	} {
		_, err := Compile(source, c, v, p)
		requireDiagnostic17(t, err, "syntax")
	}

	v.Definitions = append(v.Definitions, Definition{ID: "conditional-scalar-return", Result: "int64", BodyFile: "conditional-scalar-return.txt", Participants: []Formal{
		{ID: "high", Forms: []string{"the high value"}, Type: "int64", Access: "read_only"},
		{ID: "low", Forms: []string{"the low value"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["conditional-scalar-return.txt"] = "If the high value is greater than the low value, return the high value. Otherwise, return the low value."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := library.checkAll(); err != nil {
		t.Fatalf("ordinary definition conditional scalar return rejected: %v", err)
	}
}

func TestCheckpoint17TransformedDefinitionComposesThroughPreparation(t *testing.T) {
	c, v, p := checkpoint17Config(t)
	d, err := Compile(doubledPreparation17, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	input := []int64{3, -2, 3, 0}
	x, err := Execute(d, conditionalInputs(input, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 8 {
		t.Fatalf("prepared transformed sum: %v %#v", err, x.Integer)
	}
	if got := selectedDefinitionOrder(x, "doubled-sequence", "integer-double"); !reflect.DeepEqual(got, []string{"doubled-sequence", "integer-double", "integer-double", "integer-double", "integer-double"}) {
		t.Fatalf("producer order %v", got)
	}
	var sequenceBind TraceEvent
	sequenceBinder := ""
	if d.Body.Kind == "bind_result" && d.Body.Binder != nil {
		sequenceBinder = d.Body.Binder.ID
	}
	for _, event := range x.Trace {
		if event.Kind == "result_bind" && event.SemanticID == sequenceBinder {
			sequenceBind = event
		}
	}
	visits, inserts := 0, 0
	for _, event := range x.Trace {
		if event.Kind == "insert" {
			inserts++
		}
		if event.Kind == "visit" && sequenceBind.Source != "" && event.Source == sequenceBind.Source {
			visits++
			if event.SourceActivation != sequenceBind.SourceActivation {
				t.Fatalf("aggregation lost returned provenance: %#v %#v", sequenceBind, event)
			}
		}
	}
	if inserts != 4 || visits != 4 || !reflect.DeepEqual(input, []int64{3, -2, 3, 0}) {
		t.Fatalf("inserts/returned visits/input = %d/%d/%v", inserts, visits, input)
	}
}

func TestCheckpoint17TransformedDefinitionInstancesAreFresh(t *testing.T) {
	c, v, p := checkpoint17Config(t)
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := *v.Terms[len(v.Terms)-1].Realization
	makeInstance := func(actual string) *Node {
		n, err := r.instantiate(realization, map[string]Reference{"source": {ID: "input:" + actual, Type: "sequence<int64>"}}, Origin{Kind: "test"})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	a, b := makeInstance("input"), makeInstance("reference")
	ids := func(root *Node) map[string]bool {
		out := map[string]bool{}
		visitNodes(root, func(n *Node) {
			for _, id := range []string{n.ID, n.Target} {
				if id != "" {
					out[id] = true
				}
			}
			if n.Store != nil {
				out[n.Store.ID] = true
			}
			if n.Binder != nil {
				out[n.Binder.ID] = true
			}
		})
		return out
	}
	for id := range ids(a) {
		if ids(b)[id] {
			t.Fatalf("instances share local identity %q", id)
		}
	}
	actuals := conditionalInputs([]int64{1, 2}, []int64{-3, 0}, 0, 0)
	execute := func(root *Node, want []int64) Execution {
		x, err := Execute(&Composition{Body: root, Inputs: c.Inputs}, actuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, want) {
			t.Fatalf("%v %#v", err, x.Collection)
		}
		return x
	}
	xa := execute(a, []int64{2, 4})
	execute(b, []int64{-6, 0})
	(*xa.Collection)[0] = 99
	execute(a, []int64{2, 4})
	execute(b, []int64{-6, 0})
	if !reflect.DeepEqual(actuals["input"].sequence, []int64{1, 2}) || !reflect.DeepEqual(actuals["reference"].sequence, []int64{-3, 0}) {
		t.Fatal("returned mutation escaped")
	}
}

func TestCheckpoint17TransformationInsideConditional(t *testing.T) {
	c, v, p := checkpoint16Config(t)
	source := "If the threshold is greater than the cutoff, " + doublingCollection + " Otherwise, collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	skipped, err := Execute(d, conditionalInputs([]int64{math.MaxInt64}, nil, 0, 1), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*skipped.Collection, []int64{math.MaxInt64}) || len(definitionEvents(skipped, "integer-double")) != 0 {
		t.Fatalf("skipped: %v %#v", err, skipped)
	}
	reached, err := Execute(d, conditionalInputs([]int64{math.MaxInt64}, nil, 1, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || reached.Collection != nil {
		t.Fatalf("reached: %v %#v", err, reached.Collection)
	}

	broken := *d
	broken.Body = cloneNodeForTest(t, d.Body)
	marked := false
	visitNodes(broken.Body.Then, func(n *Node) {
		if !marked && n.Kind == "definition_instance" && n.Instance.Definition == "integer-double" {
			n.Deferred, marked = true, true
		}
	})
	preflight, err := Execute(&broken, conditionalInputs(nil, nil, 0, 1), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("preflight: %v %d", err, preflight.Steps)
	}
}

func TestCheckpoint17ScalarOperandsExecuteLeftToRight(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		c, v, p := checkpoint16Config(t)
		body := "Return the sum of the doubled value of the input value and the quadrupled value of the input value using checked addition."
		if reverse {
			body = "Return the sum of the quadrupled value of the input value and the doubled value of the input value using checked addition."
		}
		v.Definitions = append(v.Definitions, Definition{ID: "mixed-scalar", Result: "int64", BodyFile: "mixed-scalar.txt", Participants: []Formal{{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}})
		v.Sources["mixed-scalar.txt"] = body
		v.Terms = append(v.Terms, Term{ID: "mixed-value", Canonical: "the mixed value of", Forms: []string{"the mixed value of"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply the mixed scalar definition.", Realization: &Realization{Kind: "composed", Definition: "mixed-scalar", Bindings: []Binding{{Formal: "input", Actual: "value"}}}})
		source := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the mixed value of that value before appending it."
		d, err := Compile(source, c, v, p)
		if err != nil {
			t.Fatal(err)
		}
		x, err := Execute(d, conditionalInputs([]int64{1}, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || !reflect.DeepEqual(*x.Collection, []int64{6}) {
			t.Fatalf("small: %v %#v", err, x.Collection)
		}
		var final *TraceEvent
		for i := range x.Trace {
			if x.Trace[i].Kind == "checked_addition" && x.Trace[i].Left != nil && x.Trace[i].Right != nil && x.Trace[i].Left.Value != x.Trace[i].Right.Value {
				final = &x.Trace[i]
			}
		}
		if final == nil || (!reverse && (final.Left.Value != 2 || final.Right.Value != 4)) || (reverse && (final.Left.Value != 4 || final.Right.Value != 2)) {
			t.Fatalf("final operand provenance %#v", final)
		}

		failed, err := Execute(d, conditionalInputs([]int64{4611686018427387903}, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || failed.Collection != nil {
			t.Fatalf("large: %v", err)
		}
		order := selectedDefinitionOrder(failed, "integer-double", "integer-quadruple")
		if !reverse && !reflect.DeepEqual(order, []string{"integer-double", "integer-quadruple", "integer-double", "integer-double"}) {
			t.Fatalf("forward order %v", order)
		}
		if reverse && !reflect.DeepEqual(order, []string{"integer-quadruple", "integer-double", "integer-double"}) {
			t.Fatalf("reverse order %v", order)
		}
		for _, event := range failed.Trace {
			if event.Kind == "checked_addition" && event.Left != nil && event.Right != nil && event.Left.Value != event.Right.Value {
				t.Fatal("final addition executed after operand failure")
			}
		}
	}
}

func TestCheckpoint17TargetedScalarRejections(t *testing.T) {
	for _, tc := range []struct {
		name, source, category string
		mutate                 func(*Vocabulary)
	}{
		{"unknown unary concept", "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the tripled value of that value before appending it.", "reference", nil},
		{"incomplete checked addition", doublingCollection, "reference", func(v *Vocabulary) {
			v.Sources["double.txt"] = "Return the sum of the input value and using checked addition."
		}},
		{"incomplete transformation clause", "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with before appending it.", "reference", nil},
		{"unsupported trailing arithmetic", doublingCollection, "syntax", func(v *Vocabulary) { v.Sources["double.txt"] = "Return the input value plus the input value." }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := checkpoint16Config(t)
			if tc.mutate != nil {
				tc.mutate(&v)
			}
			_, err := Compile(tc.source, c, v, p)
			requireDiagnostic17(t, err, tc.category)
		})
	}

	for _, tc := range []struct {
		name, category string
		mutate         func(*Vocabulary)
	}{
		{"sequence supplied to unary", "definition_binding", func(v *Vocabulary) { v.Terms[len(v.Terms)-2].Realization.Bindings[0].Actual = "source" }},
		{"incompatible unary signature", "definition_type", func(v *Vocabulary) { v.Definitions[len(v.Definitions)-2].Participants[0].Type = "sequence<int64>" }},
		{"scalar body result mismatch", "definition_type", func(v *Vocabulary) { v.Definitions[len(v.Definitions)-2].Result = "sequence<int64>" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := checkpoint16Config(t)
			tc.mutate(&v)
			_, err := Compile(doublingCollection, c, v, p)
			var diagnostic *Diagnostic
			if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category || diagnostic.At.Kind == "" {
				t.Fatalf("%s: %#v", tc.name, err)
			}
		})
	}
}

func TestCheckpoint17RenamedUnaryMetadataDrivesInvocation(t *testing.T) {
	c, v, p := checkpoint16Config(t)
	for i := range v.Definitions {
		if v.Definitions[i].ID == "integer-double" {
			v.Definitions[i].ID = "renamed-scalar-producer"
		}
	}
	for i := range v.Terms {
		if v.Terms[i].ID == "doubled-value" {
			v.Terms[i].ID = "renamed-unary-concept"
			v.Terms[i].Canonical = "the paired value of"
			v.Terms[i].Forms = []string{"the paired value of"}
			v.Terms[i].Realization.Definition = "renamed-scalar-producer"
		}
	}
	v.Sources["quadruple.txt"] = "Return the paired value of the paired value of the input value."
	source := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the paired value of that value before appending it."
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(d, conditionalInputs([]int64{2}, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{4}) || len(definitionEvents(x, "renamed-scalar-producer")) != 2 || len(definitionEvents(x, "integer-double")) != 0 {
		t.Fatalf("renamed metadata invocation: %v %#v", err, x)
	}
}
