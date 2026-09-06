package engineering

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

const (
	runningFinal18  = "Accumulate the input values in encounter order, starting from the initial value, using running addition. Return the final accumulated value."
	runningPrefix18 = "Accumulate the input values in encounter order, starting from the initial value, using running addition. Collect each updated accumulated value into a fresh sequence."
	doubledPrefix18 = "Accumulate the input values in encounter order, starting from the initial value, using doubled accumulation. Collect each updated accumulated value into a fresh sequence."
)

func checkpoint18Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint16Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"})
	v.Definitions = append(v.Definitions,
		Definition{ID: "running-addition", Result: "int64", BodyFile: "running-addition.txt", Participants: []Formal{
			{ID: "accumulated", Forms: []string{"the accumulated value"}, Type: "int64", Access: "read_only"},
			{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"},
		}},
		Definition{ID: "doubled-accumulation", Result: "int64", BodyFile: "doubled-accumulation.txt", Participants: []Formal{
			{ID: "accumulated", Forms: []string{"the accumulated value"}, Type: "int64", Access: "read_only"},
			{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"},
		}},
	)
	v.Sources["running-addition.txt"] = "Return the sum of the accumulated value and the input value using checked addition."
	v.Sources["doubled-accumulation.txt"] = "Return the sum of the doubled value of the accumulated value and the input value using checked addition."
	v.Terms = append(v.Terms,
		Term{ID: "running-addition", Canonical: "running addition", Forms: []string{"running addition"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "current", Type: "int64"}, {Name: "accumulated", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply the ordinary update definition.", Realization: &Realization{Kind: "composed", Definition: "running-addition", Bindings: []Binding{{Formal: "accumulated", Actual: "accumulated"}, {Formal: "input", Actual: "current"}}}},
		Term{ID: "doubled-accumulation", Canonical: "doubled accumulation", Forms: []string{"doubled accumulation"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "accumulated", Type: "int64"}, {Name: "current", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply the ordinary update definition.", Realization: &Realization{Kind: "composed", Definition: "doubled-accumulation", Bindings: []Binding{{Formal: "accumulated", Actual: "accumulated"}, {Formal: "input", Actual: "current"}}}},
	)
	return c, v, p
}

func compile18(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint18Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func inputs18(xs []int64, initial int64) map[string]RuntimeValue {
	in := conditionalInputs(xs, nil, 0, 0)
	in["initial"] = RuntimeInt(initial)
	return in
}

func execute18(t *testing.T, d *Composition, xs []int64, initial int64) Execution {
	t.Helper()
	x, err := Execute(d, inputs18(xs, initial), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint18FinalPrefixAndRepresentation(t *testing.T) {
	final := compile18(t, runningFinal18, nil)
	prefix := compile18(t, runningPrefix18, nil)
	xf := execute18(t, final, []int64{3, -2, 3, 0}, 10)
	xp := execute18(t, prefix, []int64{3, -2, 3, 0}, 10)
	if xf.Integer == nil || *xf.Integer != 14 || xp.Collection == nil || !reflect.DeepEqual(*xp.Collection, []int64{13, 11, 14, 14}) {
		t.Fatalf("final/prefix = %#v/%#v", xf.Integer, xp.Collection)
	}
	for _, x := range []Execution{xf, xp} {
		var prior, next []int64
		var left, right []int64
		enters, returns := 0, 0
		for i, event := range x.Trace {
			switch {
			case event.Kind == "definition_enter" && event.Definition == "running-addition":
				enters++
			case event.Kind == "definition_return" && event.Definition == "running-addition":
				returns++
			case event.Kind == "accumulator_replace":
				prior, next = append(prior, *event.Prior), append(next, *event.Value)
				if i < 2 || x.Trace[i-2].Kind != "definition_return" || x.Trace[i-1].Kind != "result_bind" {
					t.Fatal("replacement did not follow successful update return and binding")
				}
			case event.Kind == "checked_addition" && event.Left != nil && event.Right != nil:
				left, right = append(left, event.Left.Value), append(right, event.Right.Value)
			}
		}
		if enters != 4 || returns != 4 || !reflect.DeepEqual(left, []int64{10, 13, 11, 14}) || !reflect.DeepEqual(right, []int64{3, -2, 3, 0}) || !reflect.DeepEqual(prior, []int64{10, 13, 11, 14}) || !reflect.DeepEqual(next, []int64{13, 11, 14, 14}) {
			t.Fatalf("trace %#v", x.Trace)
		}
	}
	awaitingAppend := false
	for _, event := range xp.Trace {
		if event.Kind == "accumulator_replace" {
			if awaitingAppend {
				t.Fatal("replacement before prior append")
			}
			awaitingAppend = true
		}
		if event.Kind == "insert" {
			if !awaitingAppend || event.Value == nil {
				t.Fatal("append without replacement")
			}
			awaitingAppend = false
		}
	}
	if awaitingAppend {
		t.Fatal("replacement lacked append")
	}
	root := prefix.Body
	updateStep := root.Items[2].Items[0].Items[0]
	if root.Kind != "value_scope" || root.Items[0].Kind != "create_accumulator" || root.Items[1].Kind != "create_store" || root.Items[2].Kind != "traverse" || root.Items[2].Items[0].Kind != "sequence" || updateStep.Kind != "bind_result" || updateStep.Items[0].Kind != "definition_instance" || updateStep.Items[1].Kind != "replace_accumulator" || root.Items[2].Items[0].Items[1].Kind != "insert" || root.Items[3].Kind != "return_value" {
		t.Fatalf("accumulation operations are not exposed: %#v", root)
	}
	if empty := execute18(t, final, nil, 7); empty.Integer == nil || *empty.Integer != 7 || len(definitionEvents(empty, "running-addition")) != 0 {
		t.Fatal("empty final")
	}
	if empty := execute18(t, prefix, nil, 7); empty.Collection == nil || len(*empty.Collection) != 0 || len(definitionEvents(empty, "running-addition")) != 0 {
		t.Fatal("empty prefix")
	}
}

func TestCheckpoint18DoubledRoleBindingAndSourceReplacement(t *testing.T) {
	d := compile18(t, doubledPrefix18, nil)
	x := execute18(t, d, []int64{1, 2, 3}, 0)
	if !reflect.DeepEqual(*x.Collection, []int64{1, 4, 11}) {
		t.Fatal(*x.Collection)
	}
	var doubledOperands []int64
	insideDouble := false
	for _, e := range x.Trace {
		if e.Kind == "definition_enter" && e.Definition == "integer-double" {
			insideDouble = true
			continue
		}
		if insideDouble && e.Kind == "checked_addition" && e.Left != nil && e.Right != nil {
			doubledOperands = append(doubledOperands, e.Left.Value)
		}
		if e.Kind == "definition_return" && e.Definition == "integer-double" {
			insideDouble = false
		}
	}
	if !reflect.DeepEqual(doubledOperands, []int64{0, 1, 4}) {
		t.Fatalf("doubling operands %v", doubledOperands)
	}
	finalSource := "Accumulate the input values in encounter order, starting from the initial value, using doubled accumulation. Return the final accumulated value."
	if final := execute18(t, compile18(t, finalSource, nil), []int64{1, 2, 3}, 0); final.Integer == nil || *final.Integer != 11 {
		t.Fatal("doubled final")
	}
	swapped := compile18(t, doubledPrefix18, func(_ *Context, v *Vocabulary) {
		for i := range v.Terms {
			if v.Terms[i].ID == "doubled-accumulation" {
				v.Terms[i].Realization.Bindings = []Binding{{Formal: "accumulated", Actual: "current"}, {Formal: "input", Actual: "accumulated"}}
			}
		}
	})
	if got := execute18(t, swapped, []int64{1, 2, 3}, 0); !reflect.DeepEqual(*got.Collection, []int64{2, 6, 12}) {
		t.Fatalf("swapped role result %v", *got.Collection)
	}

	identityFinal := compile18(t, runningFinal18, func(_ *Context, v *Vocabulary) { v.Sources["running-addition.txt"] = "Return the input value." })
	identityPrefix := compile18(t, runningPrefix18, func(_ *Context, v *Vocabulary) { v.Sources["running-addition.txt"] = "Return the input value." })
	if got := execute18(t, identityFinal, []int64{3, -2, 3, 0}, 10); *got.Integer != 0 {
		t.Fatal(*got.Integer)
	}
	got := execute18(t, identityPrefix, []int64{3, -2, 3, 0}, 10)
	if !reflect.DeepEqual(*got.Collection, []int64{3, -2, 3, 0}) {
		t.Fatal(*got.Collection)
	}
	if empty := execute18(t, identityFinal, nil, 10); empty.Integer == nil || *empty.Integer != 10 {
		t.Fatal("identity empty final")
	}
	if len(definitionEvents(got, "running-addition")) != 8 {
		t.Fatal("identity update activation count")
	}
	for _, e := range got.Trace {
		if e.Kind == "checked_addition" {
			t.Fatal("replaced body still added")
		}
	}
}

func TestCheckpoint18PreparedInitialAndComposition(t *testing.T) {
	prepared := "First compute the number of values in the reference sequence. Then Accumulate the input values in encounter order, starting from that number, using running addition. Collect each updated accumulated value into a fresh sequence."
	d := compile18(t, prepared, nil)
	in := inputs18([]int64{1, 2}, 99)
	in["reference"] = RuntimeSequence([]int64{9, 9, 2})
	x, err := Execute(d, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	// The declared initial input is still part of the context but this description
	// deliberately selects the completed count instead.
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{4, 6}) {
		t.Fatalf("prepared initial: %v %#v", err, x.Collection)
	}
	countReturns := 0
	for _, e := range x.Trace {
		if e.Kind == "definition_return" && e.Definition == "integer-count" {
			countReturns++
		}
	}
	if countReturns != 1 {
		t.Fatalf("count returns %d", countReturns)
	}

	c, v, p := checkpoint18Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "prefix-producer", Result: "sequence<int64>", BodyFile: "prefix-producer.txt", Participants: []Formal{{ID: "source", Forms: []string{"the source input"}, Type: "sequence<int64>", Access: "read_only"}}})
	v.Sources["prefix-producer.txt"] = "First compute the number of values in the source input. Then Accumulate the source input values in encounter order, starting from that number, using running addition. Collect each updated accumulated value into a fresh sequence."
	v.Terms = append(v.Terms, Term{ID: "prefix-values", Canonical: "the prefix values of", Forms: []string{"the prefix values of"}, ResultForms: []string{"those prefixes"}, Category: "sequence_concept", Operation: "produce", Participants: []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "sequence<int64>"}}, Definition: "Apply the ordinary prefix producer.", Realization: &Realization{Kind: "composed", Definition: "prefix-producer", Bindings: []Binding{{Formal: "source", Actual: "source"}}}})
	consumer := "First compute the prefix values of the input. Then sum those prefixes in encounter order. Include every occurrence."
	d, err = Compile(consumer, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err = Execute(d, inputs18([]int64{1, 2}, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 8 {
		t.Fatalf("producer consumer = %v %#v", err, x.Integer)
	}
	updates, producerReturns := 0, 0
	for _, e := range x.Trace {
		if e.Kind == "accumulator_replace" {
			updates++
		}
		if e.Kind == "definition_return" && e.Definition == "prefix-producer" {
			producerReturns++
		}
	}
	if updates != 2 || producerReturns != 1 {
		t.Fatalf("updates/producer returns %d/%d", updates, producerReturns)
	}

	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := *v.Terms[len(v.Terms)-1].Realization
	makeInstance := func(id string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{"source": {ID: "input:" + id, Type: "sequence<int64>"}}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	a, b := makeInstance("input"), makeInstance("reference")
	ids := func(n *Node) map[string]bool {
		out := map[string]bool{}
		visitNodes(n, func(x *Node) {
			if x.ID != "" {
				out[x.ID] = true
			}
			if x.Binder != nil {
				out[x.Binder.ID] = true
			}
			if x.Store != nil {
				out[x.Store.ID] = true
			}
		})
		return out
	}
	for id := range ids(a) {
		if ids(b)[id] {
			t.Fatalf("instances share private identity %q", id)
		}
	}
	actuals := inputs18([]int64{1, 2}, 0)
	actuals["reference"] = RuntimeSequence([]int64{9, 9, 2})
	for _, tc := range []struct {
		root *Node
		want []int64
	}{{a, []int64{3, 5}}, {b, []int64{12, 21, 23}}, {a, []int64{3, 5}}} {
		run, e := Execute(&Composition{Body: tc.root, Inputs: c.Inputs}, actuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if e != nil || run.Collection == nil || !reflect.DeepEqual(*run.Collection, tc.want) {
			t.Fatalf("fresh instance: %v %#v", e, run.Collection)
		}
	}
}

func TestCheckpoint18ConditionalSkippingBudgetAndOwnership(t *testing.T) {
	source := "If the threshold is greater than the cutoff, " + runningPrefix18 + " Otherwise, collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	d := compile18(t, source, nil)
	skipped, err := Execute(d, inputs18([]int64{math.MaxInt64}, math.MaxInt64), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || skipped.Collection == nil || !reflect.DeepEqual(*skipped.Collection, []int64{math.MaxInt64}) || len(definitionEvents(skipped, "running-addition")) != 0 {
		t.Fatalf("skipped = %v %#v", err, skipped.Collection)
	}
	reached, err := Execute(d, func() map[string]RuntimeValue {
		in := inputs18([]int64{1}, math.MaxInt64)
		in["threshold"] = RuntimeInt(1)
		return in
	}(), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_overflow" || reached.Collection != nil {
		t.Fatalf("reached = %v", err)
	}

	prefix := compile18(t, runningPrefix18, nil)
	success := execute18(t, prefix, []int64{-2, -2, 5}, 3)
	(*success.Collection)[0] = 999
	again := execute18(t, prefix, []int64{-2, -2, 5}, 3)
	if !reflect.DeepEqual(*again.Collection, []int64{1, -1, 4}) {
		t.Fatalf("ownership/repeat %v", *again.Collection)
	}
	actual := []int64{-2, -2, 5}
	in := inputs18(actual, 3)
	owned, err := Execute(prefix, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	(*owned.Collection)[1] = 444
	if !reflect.DeepEqual(actual, []int64{-2, -2, 5}) || !reflect.DeepEqual(in["input"].sequence, []int64{-2, -2, 5}) {
		t.Fatal("returned mutation reached caller input")
	}

	full := execute18(t, prefix, []int64{1, 2, 3}, 0)
	firstReplaceStep := uint64(0)
	for _, e := range full.Trace {
		if e.Kind == "accumulator_replace" {
			firstReplaceStep = e.Step
			break
		}
	}
	if firstReplaceStep == 0 {
		t.Fatal("missing replacement step")
	}
	budgeted, err := Execute(prefix, inputs18([]int64{1, 2, 3}, 0), ExecutionOptions{StepBudget: firstReplaceStep - 1, Trace: true})
	if !errors.As(err, &diag) || diag.Category != "execution_budget" || budgeted.Collection != nil {
		t.Fatalf("budget = %v", err)
	}
	for _, e := range budgeted.Trace {
		if e.Kind == "accumulator_replace" || e.Kind == "insert" {
			t.Fatal("budget failure published state")
		}
	}
	if clean := execute18(t, prefix, []int64{1, 2, 3}, 0); !reflect.DeepEqual(*clean.Collection, []int64{1, 3, 6}) {
		t.Fatal("subsequent execution")
	}

	broken := *prefix
	broken.Body = cloneNodeForTest(t, prefix.Body)
	visitNodes(broken.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Instance.Definition == "running-addition" {
			n.Deferred = true
		}
	})
	empty, err := Execute(&broken, inputs18(nil, 7), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diag) || diag.Category != "execution_deferred" || empty.Steps != 0 {
		t.Fatalf("empty preflight = %v/%d", err, empty.Steps)
	}
}

func TestCheckpoint18FailureIsAtomicAndOrdered(t *testing.T) {
	d := compile18(t, runningPrefix18, nil)
	x, err := Execute(d, inputs18([]int64{1, -1}, math.MaxInt64), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_overflow" || x.Collection != nil {
		t.Fatalf("overflow = %v %#v", err, x.Collection)
	}
	visits, replacements, inserts := 0, 0, 0
	for _, e := range x.Trace {
		if e.Kind == "visit" {
			visits++
		}
		if e.Kind == "accumulator_replace" {
			replacements++
		}
		if e.Kind == "insert" {
			inserts++
		}
	}
	if visits != 1 || replacements != 0 || inserts != 0 {
		t.Fatalf("atomic counts %d/%d/%d", visits, replacements, inserts)
	}
	x, err = Execute(d, inputs18([]int64{1, 1}, math.MaxInt64-1), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diag) || diag.Category != "execution_overflow" || x.Collection != nil {
		t.Fatalf("late overflow = %v", err)
	}
	replacements, inserts = 0, 0
	for _, e := range x.Trace {
		if e.Kind == "accumulator_replace" {
			replacements++
		}
		if e.Kind == "insert" {
			inserts++
		}
	}
	if replacements != 1 || inserts != 1 {
		t.Fatalf("late overflow internal progress %d/%d", replacements, inserts)
	}

	d = compile18(t, doubledPrefix18, nil)
	x, err = Execute(d, inputs18([]int64{-1}, 4611686018427387904), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diag) || diag.Category != "execution_overflow" || x.Collection != nil {
		t.Fatalf("ordered overflow = %v", err)
	}
	for _, e := range x.Trace {
		if e.Kind == "accumulator_replace" || e.Kind == "insert" {
			t.Fatal("state published after nested overflow")
		}
	}
}

func TestCheckpoint18LocalDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, source, category string
		mutate                 func(*Context, *Vocabulary)
	}{
		{"sequence initial", "Accumulate the input values in encounter order, starting from the reference sequence, using running addition. Return the final accumulated value.", "type", nil},
		{"malformed policy", "Accumulate the input values in encounter order, starting from the initial value, using running addition. Return something else.", "syntax", nil},
		{"trailing", runningFinal18 + " Surprise.", "syntax", nil},
		{"bad result", runningFinal18, "definition_type", func(_ *Context, v *Vocabulary) {
			for i := range v.Definitions {
				if v.Definitions[i].ID == "running-addition" {
					v.Definitions[i].Result = "boolean"
				}
			}
		}},
		{"missing role", runningFinal18, "definition_binding", func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "running-addition" {
					v.Terms[i].Realization.Bindings = v.Terms[i].Realization.Bindings[:1]
				}
			}
		}},
		{"duplicate role", runningFinal18, "definition_binding", func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "running-addition" {
					v.Terms[i].Realization.Bindings = []Binding{{Formal: "accumulated", Actual: "accumulated"}, {Formal: "accumulated", Actual: "current"}, {Formal: "input", Actual: "current"}}
				}
			}
		}},
		{"unknown role", runningFinal18, "definition_binding", func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "running-addition" {
					v.Terms[i].Realization.Bindings[1].Actual = "mystery"
				}
			}
		}},
		{"escaping update formal", "Accumulate the input values in encounter order, starting from the accumulated value, using running addition. Return the final accumulated value.", "reference", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := checkpoint18Config(t)
			if tc.mutate != nil {
				tc.mutate(&c, &v)
			}
			_, err := Compile(tc.source, c, v, p)
			var diag *Diagnostic
			if !errors.As(err, &diag) || diag.Category != tc.category {
				t.Fatalf("diagnostic = %#v", err)
			}
		})
	}
}

func TestCheckpoint18UnaryConceptRejectsDeclaredSequenceOperand(t *testing.T) {
	c, v, p := checkpoint18Config(t)
	source := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the doubled value of the reference sequence before appending it."
	_, err := Compile(source, c, v, p)
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "type" || diag.Reference != "the reference sequence" {
		t.Fatalf("operand diagnostic = %#v", err)
	}
}
