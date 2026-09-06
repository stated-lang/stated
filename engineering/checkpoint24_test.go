package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	guardedFinal24   = "Iterate from the initial value using doubling. Before each update, continue only when the limit is greater than the accumulated value. Return the final accumulated value."
	guardedPrefix24  = "Iterate from the initial value using doubling. Before each update, continue only when the limit is greater than the accumulated value. Collect each updated accumulated value into a fresh sequence."
	guardedIndexed24 = "Iterate from the initial value using advancing. Before each update, continue only when the limit is greater than the sum of the accumulated value and one using checked addition. Collect the value at position the accumulated value in the reference sequence after each update into a fresh sequence."
)

func compile24(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint23Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func execute24(t *testing.T, d *Composition, reference []int64, initial, limit int64) Execution {
	t.Helper()
	x, err := Execute(d, inputs23(nil, reference, initial, limit, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func count24(x Execution, kind string) int {
	n := 0
	for _, event := range x.Trace {
		if event.Kind == kind {
			n++
		}
	}
	return n
}

func TestCheckpoint24GuardedResultsOrderAndPostUpdateContrast(t *testing.T) {
	final := execute24(t, compile24(t, guardedFinal24, nil), nil, 1, 5)
	if final.Integer == nil || *final.Integer != 8 || count24(final, "greater_than") != 4 || count24(final, "accumulator_replace") != 3 {
		t.Fatalf("guarded final = %#v guards/replacements=%d/%d", final.Integer, count24(final, "greater_than"), count24(final, "accumulator_replace"))
	}
	prefix := execute24(t, compile24(t, guardedPrefix24, nil), nil, 1, 5)
	if prefix.Collection == nil || !reflect.DeepEqual(*prefix.Collection, []int64{2, 4, 8}) {
		t.Fatalf("guarded prefix = %#v", prefix.Collection)
	}
	var order []string
	for _, event := range prefix.Trace {
		switch event.Kind {
		case "greater_than":
			order = append(order, "guard")
		case "accumulator_replace":
			order = append(order, "replace")
		case "insert":
			order = append(order, "append")
		case "iteration_exit":
			order = append(order, "exit")
		}
	}
	want := []string{"guard", "replace", "append", "guard", "replace", "append", "guard", "replace", "append", "guard", "exit"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("guard order = %v", order)
	}
	var guardOperands [][2]int64
	for _, event := range prefix.Trace {
		if event.Kind == "greater_than" {
			guardOperands = append(guardOperands, [2]int64{event.Left.Value, event.Right.Value})
		}
	}
	if !reflect.DeepEqual(guardOperands, [][2]int64{{5, 1}, {5, 2}, {5, 4}, {5, 8}}) {
		t.Fatalf("guard operands = %v", guardOperands)
	}
	for _, initial := range []int64{5, 10} {
		zeroFinal := execute24(t, compile24(t, guardedFinal24, nil), nil, initial, 5)
		zeroPrefix := execute24(t, compile24(t, guardedPrefix24, nil), nil, initial, 5)
		if zeroFinal.Integer == nil || *zeroFinal.Integer != initial || zeroPrefix.Collection == nil || !reflect.DeepEqual(*zeroPrefix.Collection, []int64{}) || count24(zeroFinal, "greater_than") != 1 || count24(zeroFinal, "accumulator_replace") != 0 || count24(zeroPrefix, "insert") != 0 {
			t.Fatalf("zero transition %d = %#v/%#v", initial, zeroFinal, zeroPrefix)
		}
	}
	post := execute24(t, compile24(t, doublingFinal22, nil), nil, 5, 5)
	if post.Integer == nil || *post.Integer != 10 || count24(post, "accumulator_replace") != 1 {
		t.Fatalf("post-update contrast = %#v", post)
	}
}

func TestCheckpoint24GuardedIndexedOutputPreparationAndBounds(t *testing.T) {
	x := execute24(t, compile24(t, guardedIndexed24, nil), []int64{10, 20, 30}, -1, 3)
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{10, 20, 30}) || count24(x, "greater_than") != 4 || count24(x, "accumulator_replace") != 3 || len(indexedEvents(x)) != 3 {
		t.Fatalf("indexed output = %#v", x)
	}
	empty := execute24(t, compile24(t, guardedIndexed24, nil), nil, -1, 0)
	if empty.Collection == nil || !reflect.DeepEqual(*empty.Collection, []int64{}) || count24(empty, "accumulator_replace") != 0 || len(indexedEvents(empty)) != 0 || count24(empty, "insert") != 0 {
		t.Fatalf("empty indexed = %#v", empty)
	}
	prepared := "First compute the number of values in the reference sequence. Then iterate from the initial value using advancing. Before each update, continue only when that number is greater than the sum of the accumulated value and one using checked addition. Collect the value at position the accumulated value in the reference sequence after each update into a fresh sequence."
	preparedEmpty := execute24(t, compile24(t, prepared, nil), nil, -1, 99)
	if preparedEmpty.Collection == nil || len(*preparedEmpty.Collection) != 0 || len(definitionEvents(preparedEmpty, "integer-count")) != 2 || count24(preparedEmpty, "greater_than") != 1 {
		t.Fatalf("prepared empty = %#v", preparedEmpty)
	}
	for _, tc := range []struct {
		initial, limit int64
		ref            []int64
	}{{-2, 3, []int64{10, 20, 30}}, {-1, 4, []int64{10, 20, 30}}} {
		failed, err := Execute(compile24(t, guardedIndexed24, nil), inputs23(nil, tc.ref, tc.initial, tc.limit, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || failed.Collection != nil {
			t.Fatalf("bounds %d/%d = %v/%#v", tc.initial, tc.limit, err, failed)
		}
	}
}

func TestCheckpoint24FailurePlacementOperandOrderAndIndependentUses(t *testing.T) {
	for _, tc := range []struct {
		source         string
		initial, limit int64
		category       string
	}{{guardedFinal24, math.MaxInt64, math.MaxInt64, ""}, {guardedPrefix24, math.MaxInt64/2 + 1, math.MaxInt64, "execution_overflow"}, {guardedIndexed24, math.MaxInt64, math.MaxInt64, "execution_overflow"}} {
		x, err := Execute(compile24(t, tc.source, nil), inputs23(nil, nil, tc.initial, tc.limit, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if tc.category == "" {
			if err != nil || x.Integer == nil || *x.Integer != math.MaxInt64 || count24(x, "accumulator_replace") != 0 {
				t.Fatalf("skipped overflow = %v/%#v", err, x)
			}
			continue
		}
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category || x.Integer != nil || x.Collection != nil || count24(x, "accumulator_replace") != 0 || len(indexedEvents(x)) != 0 {
			t.Fatalf("failure placement = %v/%#v", err, x)
		}
	}

	indexedGuard := "Iterate from the initial value using advancing. Before each update, continue only when the value at position the accumulated value in the reference sequence is greater than the doubled value of the limit. Return the final accumulated value."
	failed, err := Execute(compile24(t, indexedGuard, nil), inputs23(nil, []int64{1}, -1, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || failed.Integer != nil || len(definitionEvents(failed, "integer-double")) != 0 || count24(failed, "accumulator_replace") != 0 {
		t.Fatalf("left failure/right suppression = %v/%#v", err, failed)
	}

	orderedGuard := "Iterate from the initial value using advancing. Before each update, continue only when the doubled value of the limit is greater than advancing the accumulated value. Return the final accumulated value."
	ordered := execute24(t, compile24(t, orderedGuard, nil), nil, 0, 1)
	var definitions []string
	for _, event := range ordered.Trace {
		if event.Kind == "definition_enter" && (event.Definition == "integer-double" || event.Definition == "advancing-transition") {
			definitions = append(definitions, event.Definition)
		}
	}
	if !reflect.DeepEqual(definitions, []string{"integer-double", "advancing-transition", "advancing-transition", "integer-double", "advancing-transition"}) {
		t.Fatalf("left/right/transition order = %v", definitions)
	}
	type completedProducer struct {
		definition string
		binding    TraceEvent
	}
	var completed []completedProducer
	comparisons := 0
	for i, event := range ordered.Trace {
		if event.Kind == "definition_return" && (event.Definition == "integer-double" || event.Definition == "advancing-transition") {
			if i+1 >= len(ordered.Trace) || ordered.Trace[i+1].Kind != "result_bind" || ordered.Trace[i+1].Value == nil || event.Value == nil || *ordered.Trace[i+1].Value != *event.Value {
				t.Fatalf("producer did not complete and bind before its consumer: %#v", ordered.Trace[i:])
			}
			completed = append(completed, completedProducer{event.Definition, ordered.Trace[i+1]})
		}
		if event.Kind != "greater_than" {
			continue
		}
		comparisons++
		if len(completed) < 2 {
			t.Fatalf("comparison preceded its producers: %#v", event)
		}
		left, right := completed[len(completed)-2], completed[len(completed)-1]
		if left.definition != "integer-double" || right.definition != "advancing-transition" || event.Left == nil || event.Right == nil || event.Left.Source != left.binding.Source || event.Left.SourceActivation != left.binding.SourceActivation || event.Left.Value != *left.binding.Value || event.Right.Source != right.binding.Source || event.Right.SourceActivation != right.binding.SourceActivation || event.Right.Value != *right.binding.Value {
			t.Fatalf("comparison operands lost returned identities/activations: %#v after %#v/%#v", event, left, right)
		}
	}
	// The second comparison is terminal, proving that both producers execute,
	// complete, and bind independently even when the guard will exit.
	if comparisons != 2 {
		t.Fatalf("guard comparisons = %d", comparisons)
	}

	independent := "Iterate from the initial value using advancing. Before each update, continue only when the limit is greater than the doubled value of the accumulated value. Collect the doubled value of the accumulated value after each update into a fresh sequence."
	ind := execute24(t, compile24(t, independent, nil), nil, 0, 3)
	if ind.Collection == nil || !reflect.DeepEqual(*ind.Collection, []int64{2, 4}) || len(definitionEvents(ind, "integer-double"))/2 != 5 {
		t.Fatalf("independent guard/prefix = %#v doubles=%d", ind.Collection, len(definitionEvents(ind, "integer-double"))/2)
	}

	finalOverflow := "Iterate from the initial value using advancing. Before each update, continue only when the limit is greater than the accumulated value. Return the doubled value of the accumulated value."
	zero, zeroErr := Execute(compile24(t, finalOverflow, nil), inputs23(nil, nil, math.MaxInt64, math.MaxInt64, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(zeroErr, &diagnostic) || diagnostic.Category != "execution_overflow" || zero.Integer != nil || count24(zero, "accumulator_replace") != 0 {
		t.Fatalf("zero-transition final failure = %v/%#v", zeroErr, zero)
	}
}

func TestCheckpoint24PoliciesPreflightBudgetAndSourceReplacement(t *testing.T) {
	cases := []struct{ source, category string }{
		{strings.Replace(guardedFinal24, "greater than", "greater than or equal to", 1), "reference"},
		{"Iterate from the initial value using doubling. Before each update, continue only when the reference sequence is greater than the accumulated value. Return the final accumulated value.", "type"},
		{guardedFinal24 + " After each update, stop if the accumulated value is greater than the limit.", "syntax"},
		{doublingFinal22 + " Before each update, continue only when the limit is greater than the accumulated value.", "syntax"},
	}
	for _, tc := range cases {
		c, v, p := checkpoint23Config(t)
		_, err := Compile(tc.source, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category {
			t.Fatalf("diagnostic %q = %#v", tc.source, err)
		}
	}

	broken := *compile24(t, guardedPrefix24, nil)
	broken.Body = cloneNodeForTest(t, broken.Body)
	marked := false
	visitNodes(broken.Body, func(n *Node) {
		if !marked && n.Kind == "definition_instance" && n.Instance.Definition == "doubling-transition" {
			n.Deferred, marked = true, true
		}
	})
	x, err := Execute(&broken, inputs23(nil, nil, 5, 5, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !marked || !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" || x.Steps != 0 {
		t.Fatalf("skipped transition preflight = %v/%v/%d", marked, err, x.Steps)
	}
	observed := *compile24(t, "Iterate from the initial value using advancing. Before each update, continue only when the limit is greater than the accumulated value. Collect the doubled value of the accumulated value after each update into a fresh sequence.", nil)
	observed.Body = cloneNodeForTest(t, observed.Body)
	marked = false
	visitNodes(observed.Body, func(n *Node) {
		if !marked && n.Kind == "definition_instance" && n.Instance.Definition == "integer-double" {
			n.Deferred, marked = true, true
		}
	})
	x, err = Execute(&observed, inputs23(nil, nil, 5, 5, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" || x.Steps != 0 {
		t.Fatalf("skipped observation preflight = %v/%v/%d", marked, err, x.Steps)
	}

	nonterminating := compile24(t, guardedFinal24, func(_ *Context, v *Vocabulary) { v.Sources["double.txt"] = "Return the input value." })
	x, err = Execute(nonterminating, inputs23(nil, nil, -1, 5, 0), ExecutionOptions{StepBudget: 80, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || x.Integer != nil || x.Steps != 80 || count24(x, "greater_than") == 0 {
		t.Fatalf("identity budget = %v/%#v", err, x)
	}
	valid := execute24(t, compile24(t, guardedFinal24, nil), nil, 1, 5)
	if valid.Integer == nil || *valid.Integer != 8 {
		t.Fatal("execution isolation")
	}
}

func TestCheckpoint24BudgetBoundaries(t *testing.T) {
	observedPrefix := "Iterate from the initial value using advancing. Before each update, continue only when the limit is greater than the accumulated value. Collect the doubled value of the accumulated value after each update into a fresh sequence."
	d := compile24(t, observedPrefix, nil)
	full := execute24(t, d, nil, 0, 2)
	firstGuard, firstTransitionReturn, prefixReturn, terminalGuard := uint64(0), uint64(0), uint64(0), uint64(0)
	for _, event := range full.Trace {
		switch {
		case event.Kind == "greater_than" && firstGuard == 0:
			firstGuard = event.Step
		case event.Kind == "greater_than":
			terminalGuard = event.Step
		case event.Kind == "definition_return" && event.Definition == "advancing-transition" && firstTransitionReturn == 0:
			firstTransitionReturn = event.Step
		case event.Kind == "definition_return" && event.Definition == "integer-double" && prefixReturn == 0:
			prefixReturn = event.Step
		}
	}
	if firstGuard == 0 || firstTransitionReturn == 0 || prefixReturn == 0 || terminalGuard == 0 {
		t.Fatalf("missing budget landmarks: %#v", full.Trace)
	}
	for _, tc := range []struct {
		name   string
		budget uint64
	}{{"initial guard", firstGuard - 1}, {"transition", firstTransitionReturn - 1}, {"prefix", prefixReturn - 1}, {"terminal guard", terminalGuard - 1}} {
		x, err := Execute(d, inputs23(nil, nil, 0, 2, 0), ExecutionOptions{StepBudget: tc.budget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || x.Collection != nil || x.Steps != tc.budget {
			t.Fatalf("%s budget = %v/%#v", tc.name, err, x)
		}
		if tc.name == "transition" && count24(x, "accumulator_replace") != 0 {
			t.Fatal("replacement after incomplete transition")
		}
		if tc.name == "terminal guard" && count24(x, "accumulator_replace") != 2 {
			t.Fatalf("terminal guard lost completed updates: %d", count24(x, "accumulator_replace"))
		}
	}
	valid := execute24(t, d, nil, 0, 2)
	if valid.Collection == nil || !reflect.DeepEqual(*valid.Collection, []int64{2, 4}) {
		t.Fatal("execution after budget failures is not independent")
	}
}

func TestCheckpoint24OrdinaryCompositionAndFreshInstances(t *testing.T) {
	c, v, p := checkpoint23Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "guarded-integer", Result: "int64", BodyFile: "guarded-integer.txt", Participants: []Formal{
		{ID: "start", Forms: []string{"the starting value"}, Type: "int64", Access: "read_only"},
		{ID: "limit", Forms: []string{"the stopping limit"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["guarded-integer.txt"] = "Iterate from the starting value using doubling. Before each update, continue only when the stopping limit is greater than the accumulated value. Return the final accumulated value."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "guarded-integer", Bindings: []Binding{{Formal: "start", Actual: "initial"}, {Formal: "limit", Actual: "limit"}}}
	makeInstance := func(initial Reference) *Node {
		n, instantiateErr := r.instantiate(realization, map[string]Reference{"initial": initial, "limit": {ID: "input:limit", Type: "int64", Origin: Origin{Kind: "test"}}}, Origin{Kind: "test"})
		if instantiateErr != nil {
			t.Fatal(instantiateErr)
		}
		return n
	}
	a := makeInstance(Reference{ID: "input:initial", Type: "int64", Origin: Origin{Kind: "test"}})
	b := makeInstance(Reference{ID: "input:threshold", Type: "int64", Origin: Origin{Kind: "test"}})
	ids := func(n *Node) map[string]bool {
		out := map[string]bool{}
		visitNodes(n, func(child *Node) {
			if child.ID != "" {
				out[child.ID] = true
			}
			if child.Binder != nil {
				out[child.Binder.ID] = true
			}
		})
		return out
	}
	for id := range ids(a) {
		if ids(b)[id] {
			t.Fatalf("fresh instances share %q", id)
		}
	}
	in := inputs23([]int64{5, 1}, nil, 5, 5, 0)
	in["threshold"] = RuntimeInt(1)
	for _, tc := range []struct {
		node *Node
		want int64
	}{{a, 5}, {b, 8}, {a, 5}} {
		x, executeErr := Execute(&Composition{Body: tc.node, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if executeErr != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("ordinary instance = %v/%#v", executeErr, x.Integer)
		}
	}

	root := &Node{Kind: "value_scope", Type: "sequence<int64>", ID: r.id("outer"), Rule: &Commitment{"copy_on_return", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}}
	store, create := r.create("sequence", Origin{Kind: "test"})
	store.Owner, store.Lifetime = root.ID, Commitment{"private_until_scope_returns", Origin{Kind: "test"}}
	traversal, current := r.traverse(Reference{ID: "input:input", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, Origin{Kind: "test"}, nil)
	inner := makeInstance(current)
	binder := Binder{ID: r.id("innerResult"), Type: "int64", Origin: Origin{Kind: "test"}}
	insert := r.update(store, Reference{ID: binder.ID, Type: "int64", Origin: Origin{Kind: "test"}}, Origin{Kind: "test"})
	bound, err := r.consumeResult(inner, binder, insert, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	traversal.Items = []*Node{bound}
	ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: store.ID, Type: store.Type, Origin: Origin{Kind: "test"}}, Rule: &Commitment{"copy_on_return", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}}
	root.Items = []*Node{create, traversal, ret}
	x, err := Execute(&Composition{Body: root, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{5, 8}) || count24(x, "iteration_exit") != 2 {
		t.Fatalf("outer continuation = %v/%#v", err, x.Collection)
	}
}

func TestCheckpoint24PreparedSequenceDefinitionFreshness(t *testing.T) {
	c, v, p := checkpoint23Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "alternate", Forms: []string{"the alternate sequence"}, Type: "sequence<int64>"})
	v.Definitions = append(v.Definitions, Definition{ID: "guarded-selection", Result: "sequence<int64>", BodyFile: "guarded-selection.txt", Participants: []Formal{
		{ID: "start", Forms: []string{"the starting value"}, Type: "int64", Access: "read_only"},
		{ID: "source", Forms: []string{"the source sequence"}, Type: "sequence<int64>", Access: "read_only"},
	}})
	v.Sources["guarded-selection.txt"] = "First compute the number of values in the source sequence. Then iterate from the starting value using advancing. Before each update, continue only when that number is greater than the sum of the accumulated value and one using checked addition. Collect the value at position the accumulated value in the source sequence after each update into a fresh sequence."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "guarded-selection", Bindings: []Binding{{Formal: "start", Actual: "initial"}, {Formal: "source", Actual: "source"}}}
	makeInstance := func(initial, source string) *Node {
		n, instantiateErr := r.instantiate(realization, map[string]Reference{
			"initial": {ID: "input:" + initial, Type: "int64", Origin: Origin{Kind: "test"}},
			"source":  {ID: "input:" + source, Type: "sequence<int64>", Origin: Origin{Kind: "test"}},
		}, Origin{Kind: "test"})
		if instantiateErr != nil {
			t.Fatal(instantiateErr)
		}
		return n
	}
	a := makeInstance("initial", "reference")
	b := makeInstance("threshold", "alternate")
	identities := func(n *Node) map[string]string {
		out := map[string]string{}
		visitNodes(n, func(child *Node) {
			if child.ID != "" {
				out[child.ID] = child.Kind
			}
			if child.Binder != nil {
				out[child.Binder.ID] = "binder:" + child.Binder.Type
			}
			if child.Store != nil {
				out[child.Store.ID] = "store:" + child.Store.Type
			}
		})
		return out
	}
	aIDs, bIDs := identities(a), identities(b)
	for id := range aIDs {
		if _, shared := bIDs[id]; shared {
			t.Fatalf("fresh sequence instances share %q", id)
		}
	}
	for _, identities := range []map[string]string{aIDs, bIDs} {
		found := map[string]bool{}
		for _, kind := range identities {
			if kind == "repeat" || kind == "binder:int64" || kind == "store:sequence<int64>" || kind == "definition_instance" {
				found[kind] = true
			}
		}
		if !found["repeat"] || !found["binder:int64"] || !found["store:sequence<int64>"] || !found["definition_instance"] {
			t.Fatalf("missing fresh semantic identities: %v", found)
		}
	}
	in := inputs23(nil, []int64{10, 20, 30}, -1, 0, 0)
	in["threshold"] = RuntimeInt(-1)
	in["alternate"] = RuntimeSequence([]int64{7, 8})
	for _, tc := range []struct {
		node *Node
		want []int64
	}{{a, []int64{10, 20, 30}}, {b, []int64{7, 8}}, {a, []int64{10, 20, 30}}} {
		x, executeErr := Execute(&Composition{Body: tc.node, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if executeErr != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) || len(definitionEvents(x, "integer-count")) != 2 {
			t.Fatalf("prepared sequence instance = %v/%#v", executeErr, x.Collection)
		}
		if tc.node == a {
			(*x.Collection)[0] = 99
		}
	}
	last, lastErr := Execute(&Composition{Body: a, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: false})
	if lastErr != nil || last.Collection == nil || !reflect.DeepEqual(*last.Collection, []int64{10, 20, 30}) {
		t.Fatal("prepared sequence prefix mutation leaked")
	}
}
