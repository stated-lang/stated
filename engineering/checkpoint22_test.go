package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	doublingFinal22   = "Iterate from the initial value using doubling. After each update, stop if the accumulated value is greater than the limit. Return the final accumulated value."
	doublingPrefix22  = "Iterate from the initial value using doubling. After each update, stop if the accumulated value is greater than the limit. Collect each updated accumulated value into a fresh sequence."
	fibonacciPrefix22 = "Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Collect the first component of the accumulated value after each update into a fresh sequence."
	fibonacciFinal22  = "Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Return the final accumulated value."
)

func checkpoint22Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint20Config(t)
	v.Definitions = append(v.Definitions,
		Definition{ID: "doubling-transition", Result: "int64", BodyFile: "double.txt", Participants: []Formal{{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}},
		Definition{ID: "fibonacci-progression", Result: "pair<int64,int64>", BodyFile: "fibonacci-progression.txt", Participants: []Formal{{ID: "input", Forms: []string{"the input pair"}, Type: "pair<int64,int64>", Access: "read_only"}}},
	)
	v.Sources["fibonacci-progression.txt"] = "Return the pair consisting of the second component of the input pair and the sum of the first component of the input pair and the second component of the input pair using checked addition."
	v.Terms = append(v.Terms,
		Term{ID: "doubling-transition", Canonical: "doubling", Forms: []string{"doubling"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "state", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply an ordinary unary transition.", Realization: &Realization{Kind: "composed", Definition: "doubling-transition", Bindings: []Binding{{Formal: "input", Actual: "state"}}}},
		Term{ID: "fibonacci-progression", Canonical: "Fibonacci progression", Forms: []string{"Fibonacci progression"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "state", Type: "pair<int64,int64>"}, {Name: "result", Type: "pair<int64,int64>"}}, Definition: "Apply an ordinary unary pair transition.", Realization: &Realization{Kind: "composed", Definition: "fibonacci-progression", Bindings: []Binding{{Formal: "input", Actual: "state"}}}},
	)
	return c, v, p
}

func compile22(t *testing.T, source string, mutate func(*Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint22Config(t)
	if mutate != nil {
		mutate(&v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func inputs22(initial int64, pair Pair, limit int64) map[string]RuntimeValue {
	in := inputs20(nil, pair)
	in["initial"] = RuntimeInt(initial)
	in["limit"] = RuntimeInt(limit)
	return in
}

func run22(t *testing.T, d *Composition, initial int64, pair Pair, limit int64) Execution {
	t.Helper()
	x, err := Execute(d, inputs22(initial, pair, limit), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint22ApprovedResultsAndOrder(t *testing.T) {
	x := run22(t, compile22(t, doublingFinal22, nil), 1, Pair{}, 5)
	if x.Integer == nil || *x.Integer != 8 {
		t.Fatalf("doubling = %#v", x.Integer)
	}
	visitNodes(compile22(t, doublingFinal22, nil).Body, func(n *Node) {
		if n.Kind == "traverse" || n.Binder != nil && n.Binder.Type == "occurrence<int64>" {
			t.Fatal("iteration contains a manufactured traversal occurrence")
		}
	})
	p := run22(t, compile22(t, doublingPrefix22, nil), 1, Pair{}, 5)
	if p.Collection == nil || !reflect.DeepEqual(*p.Collection, []int64{2, 4, 8}) {
		t.Fatalf("prefix = %#v", p.Collection)
	}
	var order []string
	for _, e := range p.Trace {
		switch e.Kind {
		case "definition_enter":
			if e.Definition == "doubling-transition" {
				order = append(order, "transition")
			}
		case "accumulator_replace":
			order = append(order, "replace")
		case "insert":
			order = append(order, "append")
		case "greater_than":
			order = append(order, "compare")
		case "iteration_exit":
			order = append(order, "exit")
		}
	}
	want := []string{"transition", "replace", "append", "compare", "transition", "replace", "append", "compare", "transition", "replace", "append", "compare", "exit"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %v", order)
	}

	fib := run22(t, compile22(t, fibonacciPrefix22, nil), 0, Pair{0, 1}, 13)
	if fib.Collection == nil || !reflect.DeepEqual(*fib.Collection, []int64{1, 1, 2, 3, 5, 8, 13, 21}) {
		t.Fatalf("fib prefix = %#v", fib.Collection)
	}
	fibEntries, fibReplacements := 0, 0
	for _, e := range fib.Trace {
		if e.Kind == "definition_enter" && e.Definition == "fibonacci-progression" {
			fibEntries++
		}
		if e.Kind == "accumulator_replace" {
			fibReplacements++
		}
	}
	if fibEntries != 8 || fibReplacements != 8 {
		t.Fatalf("fib transitions/replacements = %d/%d", fibEntries, fibReplacements)
	}
	final := run22(t, compile22(t, fibonacciFinal22, nil), 0, Pair{0, 1}, 13)
	if final.Pair == nil || *final.Pair != (Pair{21, 34}) {
		t.Fatalf("fib final = %#v", final.Pair)
	}
	above := run22(t, compile22(t, fibonacciPrefix22, nil), 0, Pair{10, 20}, 5)
	if !reflect.DeepEqual(*above.Collection, []int64{20}) {
		t.Fatalf("above = %v", *above.Collection)
	}
	aboveFinal := run22(t, compile22(t, fibonacciFinal22, nil), 0, Pair{10, 20}, 5)
	if aboveFinal.Pair == nil || *aboveFinal.Pair != (Pair{20, 30}) {
		t.Fatalf("above final = %#v", aboveFinal.Pair)
	}
	second := "Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Return the second component of the accumulated value."
	observed := run22(t, compile22(t, second, nil), 0, Pair{0, 1}, 13)
	if observed.Integer == nil || *observed.Integer != 34 {
		t.Fatalf("final observation = %#v", observed.Integer)
	}
	afterExitObservations, exited := 0, false
	for _, e := range observed.Trace {
		if e.Kind == "iteration_exit" {
			exited = true
		}
		if exited && e.Kind == "second_component" {
			afterExitObservations++
		}
	}
	if afterExitObservations != 1 {
		t.Fatalf("final observations after exit = %d", afterExitObservations)
	}
}

func TestCheckpoint22FailuresBudgetReplacementAndIsolation(t *testing.T) {
	for _, tc := range []struct {
		source  string
		initial int64
		pair    Pair
	}{{doublingFinal22, 4611686018427387904, Pair{}}, {fibonacciFinal22, 0, Pair{math.MaxInt64, 1}}} {
		x, err := Execute(compile22(t, tc.source, nil), inputs22(tc.initial, tc.pair, 5), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != "execution_overflow" || x.Integer != nil || x.Pair != nil {
			t.Fatalf("overflow = %v/%#v", err, x)
		}
		projections := 0
		var projectionOrder []string
		for _, e := range x.Trace {
			if e.Kind == "accumulator_replace" || e.Kind == "insert" || e.Kind == "greater_than" {
				t.Fatalf("post-failure event: %s", e.Kind)
			}
			if e.Kind == "first_component" || e.Kind == "second_component" {
				projections++
				projectionOrder = append(projectionOrder, e.Kind)
			}
		}
		if tc.source == fibonacciFinal22 && projections != 3 {
			t.Fatalf("fibonacci overflow projections = %d", projections)
		}
		if tc.source == fibonacciFinal22 && !reflect.DeepEqual(projectionOrder, []string{"second_component", "first_component", "second_component"}) {
			t.Fatalf("fibonacci overflow evaluation order = %v", projectionOrder)
		}
	}

	nonterminating := compile22(t, doublingFinal22, func(v *Vocabulary) { v.Sources["double.txt"] = "Return the input value." })
	x, err := Execute(nonterminating, inputs22(1, Pair{}, 5), ExecutionOptions{StepBudget: 80, Trace: true})
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "execution_budget" || x.Integer != nil || x.Steps != 80 {
		t.Fatalf("budget = %v/%#v", err, x.Integer)
	}
	for _, e := range x.Trace {
		if e.Step > 80 {
			t.Fatalf("event after exhaustion: %#v", e)
		}
	}
	zero, zeroErr := Execute(compile22(t, doublingFinal22, nil), inputs22(0, Pair{}, 5), ExecutionOptions{StepBudget: 80, Trace: true})
	if !errors.As(zeroErr, &d) || d.Category != "execution_budget" || zero.Integer != nil || zero.Steps != 80 {
		t.Fatalf("zero nontermination = %v/%#v", zeroErr, zero.Integer)
	}
	valid := run22(t, compile22(t, doublingFinal22, nil), 1, Pair{}, 5)
	if *valid.Integer != 8 {
		t.Fatal("execution isolation")
	}

	replaced := compile22(t, fibonacciFinal22, func(v *Vocabulary) {
		v.Sources["fibonacci-progression.txt"] = "Return the pair consisting of the second component of the input pair and the first component of the input pair."
	})
	changed := run22(t, replaced, 0, Pair{2, 3}, 2)
	if changed.Pair == nil || *changed.Pair != (Pair{3, 2}) {
		t.Fatalf("source replacement = %#v", changed.Pair)
	}
	changedAdds := 0
	for _, e := range changed.Trace {
		if e.Kind == "checked_addition" {
			changedAdds++
		}
	}
	if changedAdds != 0 {
		t.Fatalf("replacement executed additions = %d", changedAdds)
	}
	original := run22(t, compile22(t, fibonacciFinal22, nil), 0, Pair{2, 3}, 2)
	if original.Pair == nil || *original.Pair != (Pair{3, 5}) {
		t.Fatalf("original source = %#v", original.Pair)
	}
	originalAdds := 0
	for _, e := range original.Trace {
		if e.Kind == "checked_addition" {
			originalAdds++
		}
	}
	if originalAdds != 1 {
		t.Fatalf("original executed additions = %d", originalAdds)
	}

	prefix := compile22(t, fibonacciPrefix22, nil)
	in := inputs22(0, Pair{0, 1}, 2)
	a, err := Execute(prefix, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	(*a.Collection)[0] = 99
	b, err := Execute(prefix, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: false})
	if err != nil || !reflect.DeepEqual(*b.Collection, []int64{1, 1, 2, 3}) || in["initial-pair"].pair != (Pair{0, 1}) {
		t.Fatal("mutation/input isolation")
	}
}

func TestCheckpoint22DiagnosticsAndPreflight(t *testing.T) {
	cases := []struct{ source, category string }{
		{"Iterate from the initial pair using doubling. After each update, stop if the first component of the accumulated value is greater than the limit. Return the final accumulated value.", "type"},
		{"Iterate from the initial value using running addition. After each update, stop if the accumulated value is greater than the limit. Return the final accumulated value.", "reference"},
		{"Iterate from the initial pair using Fibonacci progression. Return the final accumulated value.", "syntax"},
		{"Iterate from the initial pair using Fibonacci progression. After each update, stop if the accumulated value is greater than the limit. Return the final accumulated value.", "type"},
		{"Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Collect each updated accumulated value into a fresh sequence.", "type"},
		{"Iterate from the initial value using doubling. After each update, stop if the accumulated value is greater than the limit. Return something else.", "syntax"},
		{fibonacciFinal22 + " Surprise.", "syntax"},
	}
	for _, tc := range cases {
		c, v, p := checkpoint22Config(t)
		_, err := Compile(tc.source, c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category {
			t.Fatalf("%s: %#v", tc.source, err)
		}
	}
	c, v, p := checkpoint22Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "collision", Forms: []string{"the accumulated value"}, Type: "int64"})
	_, ambiguous := Compile(doublingFinal22, c, v, p)
	var ambiguousDiagnostic *Diagnostic
	if !errors.As(ambiguous, &ambiguousDiagnostic) || ambiguousDiagnostic.Category != "reference" {
		t.Fatalf("ambiguous state = %#v", ambiguous)
	}

	broken := *compile22(t, fibonacciFinal22, nil)
	broken.Body = cloneNodeForTest(t, broken.Body)
	marked := false
	visitNodes(broken.Body, func(n *Node) {
		if !marked && n.Kind == "definition_instance" && n.Instance.Definition == "fibonacci-progression" {
			n.Deferred, marked = true, true
		}
	})
	x, err := Execute(&broken, inputs22(0, Pair{10, 20}, 5), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var d *Diagnostic
	if !marked || !errors.As(err, &d) || d.Category != "execution_deferred" || x.Steps != 0 {
		t.Fatalf("preflight = %v/%v/%d", marked, err, x.Steps)
	}
	for _, source := range []string{
		"Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Collect the doubled value of the first component of the accumulated value after each update into a fresh sequence.",
		"Iterate from the initial pair using Fibonacci progression. After each update, stop if the doubled value of the first component of the accumulated value is greater than the limit. Return the final accumulated value.",
		"Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Return the doubled value of the second component of the accumulated value.",
	} {
		candidate := *compile22(t, source, nil)
		candidate.Body = cloneNodeForTest(t, candidate.Body)
		marked = false
		visitNodes(candidate.Body, func(n *Node) {
			if !marked && n.Kind == "definition_instance" && n.Instance.Definition == "integer-double" {
				n.Deferred, marked = true, true
			}
		})
		preflight, preflightErr := Execute(&candidate, inputs22(0, Pair{10, 20}, 5), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if !marked || !errors.As(preflightErr, &d) || d.Category != "execution_deferred" || preflight.Steps != 0 {
			t.Fatalf("observation preflight = %v/%v/%d", marked, preflightErr, preflight.Steps)
		}
	}
}

func TestCheckpoint22OrdinaryCompositionAndFreshInstances(t *testing.T) {
	c, v, p := checkpoint22Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "iterated-integer", Result: "int64", BodyFile: "iterated-integer.txt", Participants: []Formal{
		{ID: "start", Forms: []string{"the starting value"}, Type: "int64", Access: "read_only"},
		{ID: "limit", Forms: []string{"the stopping limit"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["iterated-integer.txt"] = "Iterate from the starting value using doubling. After each update, stop if the accumulated value is greater than the stopping limit. Return the final accumulated value."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "iterated-integer", Bindings: []Binding{{Formal: "start", Actual: "initial"}, {Formal: "limit", Actual: "limit"}}}
	makeInstance := func(initial Reference) *Node {
		n, e := r.instantiate(realization, map[string]Reference{"initial": initial, "limit": {ID: "input:limit", Type: "int64", Origin: Origin{Kind: "test"}}}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	a := makeInstance(Reference{ID: "input:initial", Type: "int64", Origin: Origin{Kind: "test"}})
	b := makeInstance(Reference{ID: "input:threshold", Type: "int64", Origin: Origin{Kind: "test"}})
	ids := func(n *Node) map[string]bool {
		out := map[string]bool{}
		visitNodes(n, func(x *Node) {
			if x.ID != "" {
				out[x.ID] = true
			}
			if x.Binder != nil {
				out[x.Binder.ID] = true
			}
			if x.Kind == "exit_iteration" {
				out[x.Target] = true
			}
		})
		return out
	}
	for id := range ids(a) {
		if ids(b)[id] {
			t.Fatalf("fresh instances share %q", id)
		}
	}
	independentInputs := inputs22(1, Pair{}, 5)
	independentInputs["threshold"] = RuntimeInt(3)
	for _, tc := range []struct {
		instance *Node
		want     int64
	}{{a, 8}, {b, 6}, {a, 8}} {
		run, runErr := Execute(&Composition{Body: tc.instance, Inputs: c.Inputs}, independentInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if runErr != nil || run.Integer == nil || *run.Integer != tc.want {
			t.Fatalf("fresh execution = %v/%#v", runErr, run.Integer)
		}
	}

	root := &Node{Kind: "value_scope", Type: "sequence<int64>", ID: r.id("outer"), Rule: &Commitment{"copy_on_return", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}}
	store, create := r.create("sequence", Origin{Kind: "test"})
	store.Owner, store.Lifetime = root.ID, Commitment{"private_until_scope_returns", Origin{Kind: "test"}}
	tr, current := r.traverse(Reference{ID: "input:input", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, Origin{Kind: "test"}, nil)
	inner := makeInstance(current)
	binder := Binder{ID: r.id("innerResult"), Type: "int64", Origin: Origin{Kind: "test"}}
	insert := r.update(store, Reference{ID: binder.ID, Type: "int64", Origin: Origin{Kind: "test"}}, Origin{Kind: "test"})
	bound, err := r.consumeResult(inner, binder, insert, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	tr.Items = []*Node{bound}
	ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: store.ID, Type: store.Type, Origin: Origin{Kind: "test"}}, Rule: &Commitment{"copy_on_return", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}}
	root.Items = []*Node{create, tr, ret}
	in := inputs22(1, Pair{}, 5)
	in["input"] = RuntimeSequence([]int64{1, 3})
	x, err := Execute(&Composition{Body: root, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{8, 6}) {
		t.Fatalf("outer composition = %v/%#v", err, x.Collection)
	}
	visits, exits, appends := 0, 0, 0
	for _, e := range x.Trace {
		if e.Kind == "visit" {
			visits++
		}
		if e.Kind == "iteration_exit" {
			exits++
		}
		if e.Kind == "insert" {
			appends++
		}
	}
	if visits != 2 || exits != 2 || appends != 2 {
		t.Fatalf("caller continuation = %d/%d/%d", visits, exits, appends)
	}
}

func TestCheckpoint22ObservationFailuresAndBudgetBoundaries(t *testing.T) {
	prefixFailure := "Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Collect the doubled value of the first component of the accumulated value after each update into a fresh sequence."
	in := inputs22(0, Pair{0, math.MaxInt64/2 + 1}, -1)
	x, err := Execute(compile22(t, prefixFailure, nil), in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "execution_overflow" || x.Collection != nil {
		t.Fatalf("prefix observation = %v/%#v", err, x.Collection)
	}
	replacements, appends, comparisons := 0, 0, 0
	for _, e := range x.Trace {
		if e.Kind == "accumulator_replace" {
			replacements++
		}
		if e.Kind == "insert" {
			appends++
		}
		if e.Kind == "greater_than" {
			comparisons++
		}
	}
	if replacements != 1 || appends != 0 || comparisons != 0 {
		t.Fatalf("prefix failure order = %d/%d/%d", replacements, appends, comparisons)
	}

	stopFailure := "Iterate from the initial pair using Fibonacci progression. After each update, stop if the doubled value of the first component of the accumulated value is greater than the limit. Collect the first component of the accumulated value after each update into a fresh sequence."
	x, err = Execute(compile22(t, stopFailure, nil), in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &d) || d.Category != "execution_overflow" || x.Collection != nil {
		t.Fatalf("stop observation = %v/%#v", err, x.Collection)
	}
	appends = 0
	for _, e := range x.Trace {
		if e.Kind == "insert" {
			appends++
		}
	}
	if appends != 1 {
		t.Fatalf("internal append before failed stop = %d", appends)
	}

	finalFailure := "Iterate from the initial pair using Fibonacci progression. After each update, stop if the first component of the accumulated value is greater than the limit. Return the doubled value of the second component of the accumulated value."
	x, err = Execute(compile22(t, finalFailure, nil), in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &d) || d.Category != "execution_overflow" || x.Integer != nil {
		t.Fatalf("final observation = %v/%#v", err, x.Integer)
	}
	exits := 0
	for _, e := range x.Trace {
		if e.Kind == "iteration_exit" {
			exits++
		}
	}
	if exits != 1 {
		t.Fatalf("final observation preceded by exits = %d", exits)
	}

	bounded := compile22(t, fibonacciPrefix22, nil)
	full := run22(t, bounded, 0, Pair{0, 1}, 2)
	steps := map[string]uint64{}
	for _, e := range full.Trace {
		if _, ok := steps[e.Kind]; !ok && (e.Kind == "checked_addition" || e.Kind == "accumulator_replace" || e.Kind == "insert") {
			steps[e.Kind] = e.Step
		}
	}
	for _, tc := range []struct {
		phase  string
		budget uint64
	}{{"transition", steps["checked_addition"] - 1}, {"after replacement", steps["accumulator_replace"]}, {"after append", steps["insert"]}} {
		cut, cutErr := Execute(bounded, inputs22(0, Pair{0, 1}, 2), ExecutionOptions{StepBudget: tc.budget, Trace: true})
		if !errors.As(cutErr, &d) || d.Category != "execution_budget" || cut.Collection != nil || cut.Steps != tc.budget {
			t.Fatalf("%s budget = %v/%#v/%d", tc.phase, cutErr, cut.Collection, cut.Steps)
		}
		if tc.phase == "transition" {
			for _, e := range cut.Trace {
				if e.Kind == "accumulator_replace" {
					t.Fatal("replacement after transition exhaustion")
				}
			}
		}
	}
}

func TestCheckpoint22ControlTargetsMetadataAndRename(t *testing.T) {
	base := compile22(t, doublingFinal22, nil)
	broken := *base
	broken.Body = cloneNodeForTest(t, base.Body)
	visitNodes(broken.Body, func(n *Node) {
		if n.Kind == "exit_iteration" {
			n.Target = "missing"
		}
	})
	x, err := Execute(&broken, inputs22(1, Pair{}, 5), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "execution_unsupported" || d.Message != "iteration exit target is not an enclosing iteration" || x.Steps != 0 {
		t.Fatalf("missing target = %v/%d", err, x.Steps)
	}
	siblingExit := &Node{Kind: "exit_iteration", Type: "unit", Target: "sibling", Origins: []Origin{{Kind: "test"}}}
	orderedUnit := func() *Node {
		return &Node{Kind: "sequence", Type: "unit", Rule: &Commitment{"complete_before_next", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}}
	}
	siblingGraph := &Node{Kind: "sequence", Type: "unit", Rule: &Commitment{"complete_before_next", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}, Items: []*Node{
		{Kind: "repeat", Type: "unit", ID: "first", Rule: &Commitment{"post_update_targeted_exit", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}, Items: []*Node{orderedUnit(), siblingExit}},
		{Kind: "repeat", Type: "unit", ID: "sibling", Rule: &Commitment{"post_update_targeted_exit", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}, Items: []*Node{orderedUnit(), orderedUnit()}},
	}}
	x, err = Execute(&Composition{Body: siblingGraph}, map[string]RuntimeValue{}, ExecutionOptions{StepBudget: 10, Trace: true})
	if !errors.As(err, &d) || d.Category != "execution_unsupported" || !strings.Contains(d.Message, "iteration exit target is not an enclosing iteration") || x.Steps != 0 {
		t.Fatalf("sibling target = %v/%d", err, x.Steps)
	}

	caller := *base
	caller.Body = cloneNodeForTest(t, base.Body)
	var repeatID string
	visitNodes(caller.Body, func(n *Node) {
		if n.Kind == "repeat" {
			repeatID = n.ID
		}
	})
	marked := false
	visitNodes(caller.Body, func(n *Node) {
		if !marked && n.Kind == "definition_instance" {
			n.Items[0].Items = append([]*Node{{Kind: "exit_iteration", Type: "unit", Target: repeatID, Origins: []Origin{{Kind: "test"}}}}, n.Items[0].Items...)
			marked = true
		}
	})
	x, err = Execute(&caller, inputs22(1, Pair{}, 5), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(err, &d) || d.Category != "execution_unsupported" || !strings.Contains(d.Message, "iteration exit target is not an enclosing iteration") || x.Steps != 0 {
		t.Fatalf("caller target = %v/%d", err, x.Steps)
	}

	for _, mutate := range []func(*Vocabulary){
		func(v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "doubling-transition" {
					v.Terms[i].Realization.Bindings = nil
				}
			}
		},
		func(v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "doubling-transition" {
					v.Terms[i].Realization.Bindings = []Binding{{Formal: "input", Actual: "unknown"}}
				}
			}
		},
		func(v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "doubling-transition" {
					v.Terms[i].Realization.Bindings = []Binding{{Formal: "input", Actual: "state"}, {Formal: "input", Actual: "state"}}
				}
			}
		},
	} {
		c, v, p := checkpoint22Config(t)
		mutate(&v)
		_, compileErr := Compile(doublingFinal22, c, v, p)
		if !errors.As(compileErr, &d) || d.Category != "definition_binding" {
			t.Fatalf("binding diagnostic = %#v", compileErr)
		}
	}

	renamed := compile22(t, "Iterate from the initial value using state doubling. After each update, stop if the accumulated value is greater than the limit. Return the final accumulated value.", func(v *Vocabulary) {
		for i := range v.Definitions {
			if v.Definitions[i].ID == "doubling-transition" {
				v.Definitions[i].ID = "renamed-transition"
			}
		}
		for i := range v.Terms {
			if v.Terms[i].ID == "doubling-transition" {
				v.Terms[i].ID, v.Terms[i].Canonical, v.Terms[i].Forms, v.Terms[i].Realization.Definition = "renamed-concept", "state doubling", []string{"state doubling"}, "renamed-transition"
			}
		}
	})
	if got := run22(t, renamed, 1, Pair{}, 5); got.Integer == nil || *got.Integer != 8 {
		t.Fatal("metadata rename")
	}

	c, v, p := checkpoint22Config(t)
	v.Sources["double.txt"] = "Return doubling the input value."
	_, cycleErr := Compile(doublingFinal22, c, v, p)
	if !errors.As(cycleErr, &d) || d.Category != "definition_cycle" {
		t.Fatalf("cycle = %#v", cycleErr)
	}
}
