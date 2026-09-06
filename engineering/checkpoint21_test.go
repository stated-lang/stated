package engineering

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

const (
	finalFirst21     = "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the first component of the accumulated value."
	finalSecond21    = "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the second component of the accumulated value."
	prefixFirst21    = "Accumulate the input values in encounter order, starting from the initial pair, using Fibonacci advancement. Collect the first component of the accumulated value after each update into a fresh sequence."
	stopped21        = "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. After each update, stop if the second component of the accumulated value is greater than the limit. Collect the first component of the accumulated value after each update into a fresh sequence."
	stoppedFinal21   = "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. After each update, stop if the second component of the accumulated value is greater than the limit. Return the first component of the accumulated value."
	computedPrefix21 = "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Collect the doubled value of the first component of the accumulated value after each update into a fresh sequence."
)

func execute21(t *testing.T, d *Composition, xs []int64, initial Pair, limit int64) Execution {
	t.Helper()
	in := inputs20(xs, initial)
	in["limit"] = RuntimeInt(limit)
	x, err := Execute(d, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint21ApprovedObservationsAndOrder(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   int64
		kind   string
	}{{finalFirst21, 30, "first_component"}, {finalSecond21, 5, "second_component"}} {
		x := execute21(t, compile20(t, tc.source, nil), []int64{4, 7, 4, 8, 7}, Pair{}, 2)
		if x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("final observation = %#v", x.Integer)
		}
		updates, observations := 0, 0
		for _, e := range x.Trace {
			if e.Kind == "accumulator_replace" {
				updates++
			}
			if e.Kind == tc.kind {
				observations++
			}
		}
		// sum-and-count itself projects both components once per update.
		if updates != 5 || observations != 6 {
			t.Fatalf("updates/total %s projections = %d/%d", tc.kind, updates, observations)
		}
	}

	fib := execute21(t, compile20(t, prefixFirst21, nil), []int64{0, 0, 0, 0, 0}, Pair{0, 1}, 0)
	if fib.Collection == nil || !reflect.DeepEqual(*fib.Collection, []int64{1, 1, 2, 3, 5}) {
		t.Fatalf("fibonacci prefix = %#v", fib.Collection)
	}

	stopped := execute21(t, compile20(t, stopped21, nil), []int64{4, 7, 4, 8, 7}, Pair{}, 2)
	if stopped.Collection == nil || !reflect.DeepEqual(*stopped.Collection, []int64{4, 11, 15}) {
		t.Fatalf("stopped prefix = %#v", stopped.Collection)
	}
	var reached []string
	visits := 0
	for _, e := range stopped.Trace {
		switch e.Kind {
		case "visit":
			visits++
		case "accumulator_replace":
			reached = append(reached, "replace")
		case "insert":
			reached = append(reached, "append")
		case "greater_than":
			reached = append(reached, "compare")
		case "traversal_exit":
			reached = append(reached, "exit")
		}
	}
	if visits != 3 || !reflect.DeepEqual(reached, []string{"replace", "append", "compare", "replace", "append", "compare", "replace", "append", "compare", "exit"}) {
		t.Fatalf("stopping order = %d %v", visits, reached)
	}
	final := execute21(t, compile20(t, stoppedFinal21, nil), []int64{4, 7, 4, 8, 7}, Pair{}, 2)
	if final.Integer == nil || *final.Integer != 15 {
		t.Fatalf("final after exit = %#v", final.Integer)
	}
}

func TestCheckpoint21EmptyComputedAndIndependentUses(t *testing.T) {
	emptyFinal := execute21(t, compile20(t, finalFirst21, nil), nil, Pair{10, 7}, 2)
	if emptyFinal.Integer == nil || *emptyFinal.Integer != 10 {
		t.Fatal("empty final")
	}
	emptyPrefix := execute21(t, compile20(t, prefixFirst21, nil), nil, Pair{10, 7}, 2)
	if emptyPrefix.Collection == nil || len(*emptyPrefix.Collection) != 0 {
		t.Fatal("empty prefix")
	}
	for _, e := range emptyPrefix.Trace {
		if e.Kind == "first_component" || e.Kind == "greater_than" {
			t.Fatalf("empty reached observation: %#v", e)
		}
	}

	computed := execute21(t, compile20(t, computedPrefix21, nil), []int64{1, 2}, Pair{}, 99)
	if computed.Collection == nil || !reflect.DeepEqual(*computed.Collection, []int64{2, 6}) {
		t.Fatalf("computed = %#v", computed.Collection)
	}
	entries := 0
	var doubledOperands []int64
	inDouble := false
	var lastBind *TraceEvent
	appendedFromBindings := 0
	for _, e := range computed.Trace {
		if e.Kind == "definition_enter" && e.Definition == "integer-double" {
			entries++
			inDouble = true
		}
		if inDouble && e.Kind == "checked_addition" {
			doubledOperands = append(doubledOperands, e.Left.Value)
		}
		if e.Kind == "definition_return" && e.Definition == "integer-double" {
			inDouble = false
		}
		if e.Kind == "result_bind" && e.ResultType == "int64" {
			copy := e
			lastBind = &copy
		}
		if e.Kind == "insert" {
			if lastBind == nil || e.Left == nil || e.Left.Reference == "" || e.Left.Value != *lastBind.Value || e.Left.Source != lastBind.Source || e.Left.SourceActivation != lastBind.SourceActivation {
				t.Fatalf("append did not consume returned binding provenance: %#v / %#v", lastBind, e)
			}
			appendedFromBindings++
		}
	}
	if entries != 2 || appendedFromBindings != 2 || !reflect.DeepEqual(doubledOperands, []int64{1, 3}) {
		t.Fatalf("doubling entries/appends/operands = %d/%d/%v", entries, appendedFromBindings, doubledOperands)
	}

	both := "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. After each update, stop if the doubled value of the first component of the accumulated value is greater than the limit. Collect the doubled value of the first component of the accumulated value after each update into a fresh sequence."
	x := execute21(t, compile20(t, both, nil), []int64{1, 2}, Pair{}, 99)
	entries = 0
	var order []string
	for _, e := range x.Trace {
		if e.Kind == "definition_enter" && e.Definition == "integer-double" {
			entries++
			order = append(order, "double")
		}
		if e.Kind == "insert" {
			order = append(order, "append")
		}
		if e.Kind == "greater_than" {
			order = append(order, "compare")
		}
	}
	if entries != 4 || !reflect.DeepEqual(order, []string{"double", "append", "double", "compare", "double", "append", "double", "compare"}) {
		t.Fatalf("independent observations = %d %v", entries, order)
	}

	identity := compile20(t, computedPrefix21, func(v *Vocabulary) { v.Sources["double.txt"] = "Return the input value." })
	changed := execute21(t, identity, []int64{1, 2}, Pair{}, 99)
	if !reflect.DeepEqual(*changed.Collection, []int64{1, 3}) {
		t.Fatalf("source replacement = %v", *changed.Collection)
	}
	additions := 0
	for _, e := range changed.Trace {
		if e.Kind == "checked_addition" {
			additions++
		}
	}
	if additions != 4 { // two sum/count update additions per occurrence, none in identity
		t.Fatalf("replacement additions = %d", additions)
	}
}

func TestCheckpoint21ObservationFailuresAndPreflight(t *testing.T) {
	prefixOverflow := "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. After each update, stop if the second component of the accumulated value is greater than the limit. Collect the doubled value of the first component of the accumulated value after each update into a fresh sequence."
	d := compile20(t, prefixOverflow, nil)
	in := inputs20([]int64{math.MaxInt64/2 + 1}, Pair{})
	in["limit"] = RuntimeInt(-1)
	x, err := Execute(d, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_overflow" || x.Collection != nil {
		t.Fatalf("prefix overflow = %v/%#v", err, x.Collection)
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

	finalOverflow := "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the doubled value of the first component of the accumulated value."
	empty := inputs20(nil, Pair{math.MaxInt64, 0})
	failed, err := Execute(compile20(t, finalOverflow, nil), empty, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diag) || diag.Category != "execution_overflow" || failed.Integer != nil {
		t.Fatalf("empty final overflow = %v/%#v", err, failed.Integer)
	}
	emptyComputed := execute21(t, compile20(t, computedPrefix21, nil), nil, Pair{math.MaxInt64, 0}, 0)
	if emptyComputed.Collection == nil || len(*emptyComputed.Collection) != 0 {
		t.Fatal("unreached prefix overflow")
	}

	stopOverflow := "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. After each update, stop if the doubled value of the first component of the accumulated value is greater than the limit. Collect the first component of the accumulated value after each update into a fresh sequence."
	failed, err = Execute(compile20(t, stopOverflow, nil), in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diag) || diag.Category != "execution_overflow" || failed.Collection != nil {
		t.Fatalf("stop overflow = %v/%#v", err, failed.Collection)
	}
	appends = 0
	for _, e := range failed.Trace {
		if e.Kind == "insert" {
			appends++
		}
	}
	if appends != 1 {
		t.Fatalf("internal prefix append before stop failure = %d", appends)
	}

	broken := *compile20(t, finalOverflow, nil)
	broken.Body = cloneNodeForTest(t, broken.Body)
	marked := false
	visitNodes(broken.Body, func(n *Node) {
		if !marked && n.Kind == "definition_instance" && n.Instance.Definition == "integer-double" {
			n.Deferred = true
			marked = true
		}
	})
	preflight, err := Execute(&broken, inputs20([]int64{1}, Pair{math.MaxInt64, 0}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(err, &diag) || diag.Category != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("observation preflight = %v/%v/%d", marked, err, preflight.Steps)
	}

	prefixBroken := *compile20(t, computedPrefix21, nil)
	prefixBroken.Body = cloneNodeForTest(t, prefixBroken.Body)
	marked = false
	visitNodes(prefixBroken.Body, func(n *Node) {
		if !marked && n.Kind == "definition_instance" && n.Instance.Definition == "integer-double" {
			n.Deferred = true
			marked = true
		}
	})
	preflight, err = Execute(&prefixBroken, inputs20(nil, Pair{}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(err, &diag) || diag.Category != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("empty prefix preflight = %v/%v/%d", marked, err, preflight.Steps)
	}
}

func TestCheckpoint21ObservationBudgetStopsLaterWork(t *testing.T) {
	d := compile20(t, stopped21, nil)
	full := execute21(t, d, []int64{1, 2}, Pair{}, 99)
	observationStep := uint64(0)
	replaced := false
	for _, e := range full.Trace {
		if e.Kind == "accumulator_replace" {
			replaced = true
		}
		if replaced && e.Kind == "first_component" {
			observationStep = e.Step
			break
		}
	}
	if observationStep == 0 {
		t.Fatal("missing prefix observation boundary")
	}
	in := inputs20([]int64{1, 2}, Pair{})
	in["limit"] = RuntimeInt(99)
	x, err := Execute(d, in, ExecutionOptions{StepBudget: observationStep - 1, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_budget" || x.Collection != nil {
		t.Fatalf("observation budget = %v/%#v", err, x.Collection)
	}
	replacements, appends, comparisons, laterVisits := 0, 0, 0, 0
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
		if e.Kind == "visit" && e.Position != nil && *e.Position > 0 {
			laterVisits++
		}
	}
	if replacements != 1 || appends != 0 || comparisons != 0 || laterVisits != 0 {
		t.Fatalf("budget later work = %d/%d/%d/%d", replacements, appends, comparisons, laterVisits)
	}
}

func TestCheckpoint21OrdinaryCompositionConditionalAndInstances(t *testing.T) {
	c, v, p := checkpoint20Config(t)
	v.Definitions = append(v.Definitions,
		Definition{ID: "observed-prefix", Result: "sequence<int64>", BodyFile: "observed-prefix.txt", Participants: []Formal{{ID: "source", Forms: []string{"the source input"}, Type: "sequence<int64>", Access: "read_only"}}},
		Definition{ID: "observed-final", Result: "int64", BodyFile: "observed-final.txt", Participants: []Formal{{ID: "source", Forms: []string{"the source input"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "initial", Forms: []string{"the starting pair"}, Type: "pair<int64,int64>", Access: "read_only"}, {ID: "limit", Forms: []string{"the stopping limit"}, Type: "int64", Access: "read_only"}}},
	)
	v.Sources["observed-prefix.txt"] = "First compute the number of values in the source input. Then Accumulate the source input values in encounter order, starting from that number, using running addition. Collect the accumulated value after each update into a fresh sequence."
	v.Sources["observed-final.txt"] = "Accumulate the source input values in encounter order, starting from the starting pair, using sum and count. After each update, stop if the second component of the accumulated value is greater than the stopping limit. Return the first component of the accumulated value."
	v.Terms = append(v.Terms, Term{ID: "observed-prefixes", Canonical: "the observed prefixes of", Forms: []string{"the observed prefixes of"}, ResultForms: []string{"those observed prefixes"}, Category: "sequence_concept", Operation: "produce", Participants: []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "sequence<int64>"}}, Definition: "Use an observing accumulation.", Realization: &Realization{Kind: "composed", Definition: "observed-prefix", Bindings: []Binding{{Formal: "source", Actual: "source"}}}})
	consumer, err := Compile("First compute the observed prefixes of the input. Then sum those observed prefixes in encounter order. Include every occurrence.", c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(consumer, inputs20([]int64{1, 2}, Pair{}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 8 {
		t.Fatalf("sequence composition = %v/%#v", err, x.Integer)
	}
	projections := 0
	for _, e := range x.Trace {
		if e.Kind == "first_component" {
			projections++
		}
	}
	if projections != 0 { // integer state needs no pair projections; consumer does not rerun observations
		t.Fatalf("composed observation executions = %d", projections)
	}

	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "observed-final", Bindings: []Binding{{Formal: "source", Actual: "source"}, {Formal: "initial", Actual: "initial"}, {Formal: "limit", Actual: "limit"}}}
	makeInstance := func(source, initial string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{"source": {ID: "input:" + source, Type: "sequence<int64>"}, "initial": {ID: "input:" + initial, Type: "pair<int64,int64>"}, "limit": {ID: "input:limit", Type: "int64"}}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		binder := Binder{ID: r.id("observedFinalResult"), Type: "int64", Origin: Origin{Kind: "test"}}
		consumer := &Node{Kind: "return_integer", Type: "int64", Source: &Reference{ID: binder.ID, Type: "int64", Origin: Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}}
		bound, e := r.consumeResult(n, binder, consumer, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return bound
	}
	c.Inputs = append(c.Inputs, Input{ID: "alternate-input", Forms: []string{"the alternate input"}, Type: "sequence<int64>"}, Input{ID: "alternate-pair", Forms: []string{"the alternate pair"}, Type: "pair<int64,int64>"})
	a, b := makeInstance("input", "initial-pair"), makeInstance("alternate-input", "alternate-pair")
	if a.Binder.ID == b.Binder.ID || a.Items[0].ID == b.Items[0].ID {
		t.Fatal("instances share identity")
	}
	identities := func(n *Node) map[string]bool {
		out := map[string]bool{}
		visitNodes(n, func(x *Node) {
			if x.ID != "" {
				out[x.ID] = true
			}
			if x.Binder != nil {
				out[x.Binder.ID] = true
			}
			if x.Kind == "exit_traversal" {
				out[x.Target] = true
			}
		})
		return out
	}
	for id := range identities(a) {
		if identities(b)[id] {
			t.Fatalf("shared state/observation/exit identity %q", id)
		}
	}
	in := inputs20([]int64{1, 2}, Pair{})
	in["limit"] = RuntimeInt(99)
	in["alternate-input"] = RuntimeSequence([]int64{5, -1})
	in["alternate-pair"] = RuntimePair(10, 3)
	for _, tc := range []struct {
		root *Node
		want int64
	}{{a, 3}, {b, 14}, {a, 3}} {
		got, e := Execute(&Composition{Body: tc.root, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if e != nil || got.Integer == nil || *got.Integer != tc.want {
			t.Fatalf("instance = %v/%#v", e, got.Integer)
		}
	}

	overflow := "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the doubled value of the first component of the accumulated value."
	choice, err := Compile("If the threshold is greater than the cutoff, "+overflow+" Otherwise, "+runningFinal18, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	choiceInputs := in
	choiceInputs["initial-pair"] = RuntimePair(math.MaxInt64, 0)
	choiceInputs["initial"] = RuntimeInt(7)
	choiceInputs["threshold"] = RuntimeInt(0)
	choiceInputs["cutoff"] = RuntimeInt(1)
	selected, err := Execute(choice, choiceInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || selected.Integer == nil || *selected.Integer != 10 {
		t.Fatalf("conditional = %v/%#v", err, selected.Integer)
	}
	for _, e := range selected.Trace {
		if e.Kind == "definition_enter" && e.Definition == "integer-double" {
			t.Fatal("unselected observation executed")
		}
	}
}

func TestCheckpoint21TypingScopeAndPolicyDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, source, category string
		mutate                 func(*Context, *Vocabulary)
	}{
		{"pair prefix", "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Collect the accumulated value after each update into a fresh sequence.", "type", nil},
		{"pair stop", "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. After each update, stop if the accumulated value is greater than the limit. Return the first component of the accumulated value.", "type", nil},
		{"integer projection", "Accumulate the input values in encounter order, starting from the initial value, using running addition. Return the first component of the accumulated value.", "type", nil},
		{"sequence final", "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the reference sequence.", "type", nil},
		{"unknown", "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the tripled value of the first component of the accumulated value.", "reference", nil},
		{"outside", "Return the first component of the accumulated value.", "reference", nil},
		{"collision", finalFirst21, "reference", func(c *Context, _ *Vocabulary) {
			c.Inputs = append(c.Inputs, Input{ID: "collision", Forms: []string{"the accumulated value"}, Type: "pair<int64,int64>"})
		}},
		{"trailing", finalFirst21 + " Surprise.", "syntax", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := checkpoint20Config(t)
			if tc.mutate != nil {
				tc.mutate(&c, &v)
			}
			_, err := Compile(tc.source, c, v, p)
			var d *Diagnostic
			if !errors.As(err, &d) || d.Category != tc.category {
				t.Fatalf("diagnostic = %#v", err)
			}
		})
	}
}
