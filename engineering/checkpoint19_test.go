package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	stoppingFinal19  = "Accumulate the input values in encounter order, starting from the initial value, using running addition. After each update, stop if the accumulated value is greater than the limit. Return the final accumulated value."
	stoppingPrefix19 = "Accumulate the input values in encounter order, starting from the initial value, using running addition. After each update, stop if the accumulated value is greater than the limit. Collect each updated accumulated value into a fresh sequence."
	stoppingDouble19 = "Accumulate the input values in encounter order, starting from the initial value, using doubled accumulation. After each update, stop if the accumulated value is greater than the limit. Collect each updated accumulated value into a fresh sequence."
)

func checkpoint19Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint18Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "limit", Forms: []string{"the limit"}, Type: "int64"})
	return c, v, p
}

func compile19(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint19Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func execute19(t *testing.T, d *Composition, xs []int64, initial, limit int64) Execution {
	t.Helper()
	in := inputs18(xs, initial)
	in["limit"] = RuntimeInt(limit)
	x, err := Execute(d, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint19StateDependentStoppingResultsAndOrder(t *testing.T) {
	final := compile19(t, stoppingFinal19, nil)
	prefix := compile19(t, stoppingPrefix19, nil)
	if got := execute19(t, final, []int64{3, 4, 100}, 0, 5); got.Integer == nil || *got.Integer != 7 {
		t.Fatalf("final = %#v", got.Integer)
	}
	x := execute19(t, prefix, []int64{3, 4, 100}, 0, 5)
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{3, 7}) {
		t.Fatalf("prefix = %#v", x.Collection)
	}
	var visits, enters, replacements, appends, comparisons, exits int
	var reached []string
	var updateLeft, updateRight, replaced, comparedLeft, comparedRight []int64
	exitAt, returnAt := -1, -1
	for i, e := range x.Trace {
		switch e.Kind {
		case "visit":
			visits++
		case "definition_enter":
			if e.Definition == "running-addition" {
				enters++
			}
		case "accumulator_replace":
			replacements++
			replaced = append(replaced, *e.Value)
			reached = append(reached, "replace")
		case "insert":
			appends++
			reached = append(reached, "append")
		case "greater_than":
			comparisons++
			comparedLeft = append(comparedLeft, e.Left.Value)
			comparedRight = append(comparedRight, e.Right.Value)
			reached = append(reached, "compare")
		case "traversal_exit":
			exits++
			exitAt = i
			reached = append(reached, "exit")
		case "value_return":
			returnAt = i
		}
		if e.Kind == "checked_addition" && e.Left != nil && e.Right != nil {
			updateLeft = append(updateLeft, e.Left.Value)
			updateRight = append(updateRight, e.Right.Value)
		}
	}
	wantOrder := []string{"replace", "append", "compare", "replace", "append", "compare", "exit"}
	if visits != 2 || enters != 2 || replacements != 2 || appends != 2 || comparisons != 2 || exits != 1 ||
		!reflect.DeepEqual(updateLeft, []int64{0, 3}) || !reflect.DeepEqual(updateRight, []int64{3, 4}) ||
		!reflect.DeepEqual(replaced, []int64{3, 7}) || !reflect.DeepEqual(comparedLeft, []int64{3, 7}) || !reflect.DeepEqual(comparedRight, []int64{5, 5}) ||
		!reflect.DeepEqual(reached, wantOrder) || exitAt < 0 || returnAt <= exitAt {
		t.Fatalf("counts/order %d/%d/%d/%d/%d/%d %v", visits, enters, replacements, appends, comparisons, exits, reached)
	}
	root := prefix.Body
	tr := root.Items[2]
	step := tr.Items[0]
	branch := step.Items[2]
	if tr.ID == "" || branch.Kind != "branch" || branch.Test.Kind != "greater_than" || branch.Test.Left.ID != root.Items[0].Binder.ID || branch.Then.Kind != "exit_traversal" || branch.Then.Target != tr.ID || branch.Then.Value != nil {
		t.Fatalf("explicit stopping graph: %#v", tr)
	}
}

func TestCheckpoint19BoundaryCasesAndDoubledState(t *testing.T) {
	prefix := compile19(t, stoppingPrefix19, nil)
	if emptyFinal := execute19(t, compile19(t, stoppingFinal19, nil), nil, 7, 5); emptyFinal.Integer == nil || *emptyFinal.Integer != 7 {
		t.Fatalf("empty final = %#v", emptyFinal.Integer)
	}
	for _, tc := range []struct {
		name           string
		xs             []int64
		initial, limit int64
		want           []int64
	}{
		{"equality", []int64{2, 3, 1, 100}, 0, 5, []int64{2, 5, 6}},
		{"initial above", []int64{-20, 30, 100}, 10, 5, []int64{-10, 20}},
		{"empty", nil, 10, 5, []int64{}},
		{"no match", []int64{1, 2}, 0, 99, []int64{1, 3}},
		{"last", []int64{1, 2}, 0, 2, []int64{1, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := execute19(t, prefix, tc.xs, tc.initial, tc.limit)
			if !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatalf("got %v", *x.Collection)
			}
			comparisons := 0
			for _, e := range x.Trace {
				if e.Kind == "greater_than" {
					comparisons++
				}
			}
			if comparisons != len(tc.want) {
				t.Fatalf("comparisons %d", comparisons)
			}
		})
	}
	doubled := execute19(t, compile19(t, stoppingDouble19, nil), []int64{1, 2, 3, 100}, 0, 5)
	if !reflect.DeepEqual(*doubled.Collection, []int64{1, 4, 11}) {
		t.Fatalf("doubled = %v", *doubled.Collection)
	}
}

func TestCheckpoint19NoStopAccumulationsKeepCheckpoint18Cost(t *testing.T) {
	final := execute18(t, compile18(t, runningFinal18, nil), []int64{3, -2, 3, 0}, 10)
	prefix := execute18(t, compile18(t, runningPrefix18, nil), []int64{3, -2, 3, 0}, 10)
	if final.Steps != 36 || prefix.Steps != 49 {
		t.Fatalf("historical costs changed: %d/%d", final.Steps, prefix.Steps)
	}
	for _, x := range []Execution{final, prefix} {
		for _, e := range x.Trace {
			if e.Kind == "greater_than" || e.Kind == "traversal_exit" {
				t.Fatalf("no-stop graph gained stopping work: %#v", e)
			}
		}
	}
}

func TestCheckpoint19StoppingVersusFailureAndSourceReplacement(t *testing.T) {
	prefix := compile19(t, stoppingPrefix19, nil)
	stopped := execute19(t, prefix, []int64{1, math.MaxInt64}, 0, 0)
	if !reflect.DeepEqual(*stopped.Collection, []int64{1}) {
		t.Fatal(*stopped.Collection)
	}
	in := inputs18([]int64{1, math.MaxInt64}, 0)
	in["limit"] = RuntimeInt(1)
	failed, err := Execute(prefix, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_overflow" || failed.Collection != nil {
		t.Fatalf("reached overflow = %v", err)
	}
	comparisons := 0
	for _, e := range failed.Trace {
		if e.Kind == "greater_than" {
			comparisons++
		}
	}
	if comparisons != 1 {
		t.Fatalf("failed occurrence compared: %d", comparisons)
	}

	identity := compile19(t, stoppingPrefix19, func(_ *Context, v *Vocabulary) {
		v.Sources["running-addition.txt"] = "Return the input value."
	})
	got := execute19(t, identity, []int64{3, 4, 100}, 0, 5)
	if !reflect.DeepEqual(*got.Collection, []int64{3, 4, 100}) {
		t.Fatalf("replacement body = %v", *got.Collection)
	}
	var compared []int64
	for _, e := range got.Trace {
		if e.Kind == "greater_than" {
			compared = append(compared, e.Left.Value)
		}
	}
	if !reflect.DeepEqual(compared, []int64{3, 4, 100}) {
		t.Fatalf("comparisons did not read replaced state: %v", compared)
	}
}

func TestCheckpoint19PreparedLimitAndProducerConsumer(t *testing.T) {
	prepared := "First compute the number of values in the reference sequence. Then Accumulate the input values in encounter order, starting from the initial value, using running addition. After each update, stop if the accumulated value is greater than that number. Collect each updated accumulated value into a fresh sequence."
	d := compile19(t, prepared, nil)
	in := inputs18([]int64{3, 4, 100}, 0)
	in["limit"] = RuntimeInt(999)
	in["reference"] = RuntimeSequence([]int64{9, 8, 7, 6, 5})
	x, err := Execute(d, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{3, 7}) {
		t.Fatalf("prepared limit = %v/%#v", err, x.Collection)
	}
	countReturns, comparisons := 0, 0
	comparisonBinder := ""
	for _, e := range x.Trace {
		if e.Kind == "definition_return" && e.Definition == "integer-count" {
			countReturns++
		}
		if e.Kind == "greater_than" {
			comparisons++
			if comparisonBinder == "" {
				comparisonBinder = e.Right.Reference
			} else if e.Right.Reference != comparisonBinder {
				t.Fatal("prepared limit was not reused")
			}
		}
	}
	if countReturns != 1 || comparisons != 2 || comparisonBinder == "" {
		t.Fatalf("prepared trace %d/%d/%q", countReturns, comparisons, comparisonBinder)
	}
	emptyInputs := inputs18(nil, 0)
	emptyInputs["limit"] = RuntimeInt(999)
	emptyInputs["reference"] = RuntimeSequence([]int64{9, 8, 7, 6, 5})
	empty, err := Execute(d, emptyInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || len(*empty.Collection) != 0 {
		t.Fatalf("empty prepared = %v/%#v", err, empty.Collection)
	}
	countReturns, comparisons = 0, 0
	for _, e := range empty.Trace {
		if e.Kind == "definition_return" && e.Definition == "integer-count" {
			countReturns++
		}
		if e.Kind == "greater_than" {
			comparisons++
		}
	}
	if countReturns != 1 || comparisons != 0 {
		t.Fatalf("empty prepared trace %d/%d", countReturns, comparisons)
	}

	c, v, p := checkpoint19Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "stopping-prefix-producer", Result: "sequence<int64>", BodyFile: "stopping-prefix-producer.txt", Participants: []Formal{{ID: "source", Forms: []string{"the source input"}, Type: "sequence<int64>", Access: "read_only"}}})
	v.Sources["stopping-prefix-producer.txt"] = "First compute the number of values in the source input. Then Accumulate the source input values in encounter order, starting from that number, using running addition. After each update, stop if the accumulated value is greater than that number. Collect each updated accumulated value into a fresh sequence."
	v.Terms = append(v.Terms, Term{ID: "stopping-prefix-values", Canonical: "the stopping prefix values of", Forms: []string{"the stopping prefix values of"}, ResultForms: []string{"those stopping prefixes"}, Category: "sequence_concept", Operation: "produce", Participants: []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "sequence<int64>"}}, Definition: "Apply the stopping prefix producer.", Realization: &Realization{Kind: "composed", Definition: "stopping-prefix-producer", Bindings: []Binding{{Formal: "source", Actual: "source"}}}})
	consumer := "First compute the stopping prefix values of the input. Then sum those stopping prefixes in encounter order. Include every occurrence."
	d, err = Compile(consumer, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	consumerInputs := inputs18([]int64{0, 4, 100}, 0)
	consumerInputs["limit"] = RuntimeInt(999)
	x, err = Execute(d, consumerInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 10 {
		t.Fatalf("producer consumer = %v/%#v", err, x.Integer)
	}
	producerReturns, exits, outerVisits := 0, 0, 0
	for _, e := range x.Trace {
		if e.Kind == "definition_return" && e.Definition == "stopping-prefix-producer" && e.Reason == "" {
			producerReturns++
		}
		if e.Kind == "traversal_exit" {
			exits++
		}
		if e.Kind == "visit" && e.Value != nil && (*e.Value == 3 || *e.Value == 7) {
			outerVisits++
		}
	}
	if producerReturns != 1 || exits != 1 || outerVisits != 2 {
		t.Fatalf("composition trace %d/%d/%d", producerReturns, exits, outerVisits)
	}
}

func TestCheckpoint19BudgetInsideUpdateAndInvalidExitTarget(t *testing.T) {
	d := compile19(t, stoppingPrefix19, nil)
	full := execute19(t, d, []int64{1, 2}, 0, 99)
	var entryStep uint64
	for _, e := range full.Trace {
		if e.Kind == "definition_enter" && e.Definition == "running-addition" {
			entryStep = e.Step
			break
		}
	}
	in := inputs18([]int64{1, 2}, 0)
	in["limit"] = RuntimeInt(99)
	x, err := Execute(d, in, ExecutionOptions{StepBudget: entryStep, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_budget" || x.Collection != nil {
		t.Fatalf("budget = %v", err)
	}
	entered := false
	for _, e := range x.Trace {
		if e.Kind == "definition_enter" {
			entered = true
		}
		if e.Kind == "definition_return" && e.Reason != "error" || e.Kind == "accumulator_replace" || e.Kind == "insert" || e.Kind == "greater_than" || e.Kind == "traversal_exit" || e.Kind == "visit" && e.Position != nil && *e.Position > 0 {
			t.Fatalf("work escaped interrupted update: %#v", e)
		}
	}
	if !entered {
		t.Fatal("budget did not enter update")
	}
	if clean := execute19(t, d, []int64{1, 2}, 0, 99); !reflect.DeepEqual(*clean.Collection, []int64{1, 3}) {
		t.Fatalf("subsequent execution = %v", *clean.Collection)
	}

	deferred := *d
	deferred.Body = cloneNodeForTest(t, d.Body)
	visitNodes(deferred.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Instance.Definition == "running-addition" {
			n.Deferred = true
		}
	})
	deferredRun, err := Execute(&deferred, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diag) || diag.Category != "execution_deferred" || deferredRun.Steps != 0 {
		t.Fatalf("statically unsupported skipped body = %v/%d", err, deferredRun.Steps)
	}

	broken := *d
	broken.Body = cloneNodeForTest(t, d.Body)
	visitNodes(broken.Body, func(n *Node) {
		if n.Kind == "exit_traversal" {
			n.Target = "not-an-enclosing-traversal"
		}
	})
	preflight, err := Execute(&broken, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diag) || diag.Category != "execution_unsupported" || diag.Message != "traversal exit target is not an enclosing traversal" || preflight.Steps != 0 {
		t.Fatalf("invalid target preflight = %v/%d", err, preflight.Steps)
	}
}

func TestCheckpoint19InnerExitDoesNotStopOuterTraversal(t *testing.T) {
	c, v, p := checkpoint19Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "inner-stopping-prefix", Result: "sequence<int64>", BodyFile: "inner-stopping-prefix.txt", Participants: []Formal{
		{ID: "source", Forms: []string{"the inner input"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "initial", Forms: []string{"the starting value"}, Type: "int64", Access: "read_only"},
		{ID: "limit", Forms: []string{"the stopping limit"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["inner-stopping-prefix.txt"] = "Accumulate the inner input values in encounter order, starting from the starting value, using running addition. After each update, stop if the accumulated value is greater than the stopping limit. Collect each updated accumulated value into a fresh sequence."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	out := &Composition{Inputs: c.Inputs, Commitments: map[string]Commitment{}}
	r := &resolver{library: library, v: v, profile: p, context: c, out: out}
	origin := Origin{Kind: "test"}
	root := &Node{Kind: "value_scope", Type: "sequence<int64>", ID: r.id("outer"), Rule: &Commitment{"copy_on_return", origin}, Origins: []Origin{origin}}
	store, create := r.create("sequence", origin)
	store.Owner = root.ID
	store.Lifetime = Commitment{"private_until_scope_returns", origin}
	outer, current := r.traverse(Reference{ID: "input:reference", Type: "sequence<int64>", Origin: origin}, origin, nil)
	instance, err := r.instantiate(Realization{Kind: "composed", Definition: "inner-stopping-prefix", Bindings: []Binding{{Formal: "source", Actual: "source"}, {Formal: "initial", Actual: "initial"}, {Formal: "limit", Actual: "limit"}}}, map[string]Reference{
		"source":  {ID: "input:input", Type: "sequence<int64>", Origin: origin},
		"initial": {ID: "input:initial", Type: "int64", Origin: origin},
		"limit":   {ID: "input:limit", Type: "int64", Origin: origin},
	}, origin)
	if err != nil {
		t.Fatal(err)
	}
	returned := Binder{ID: r.id("innerResult"), Type: "sequence<int64>", Origin: origin}
	continueOuter := r.update(store, current, origin)
	bound, err := r.consumeResult(instance, returned, continueOuter, origin)
	if err != nil {
		t.Fatal(err)
	}
	outer.Items = []*Node{bound}
	ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: store.ID, Type: store.Type, Origin: origin}, Rule: &Commitment{"copy_on_return", origin}, Origins: []Origin{origin}}
	root.Items = []*Node{create, outer, ret}
	out.Body = root
	in := inputs18([]int64{3, 4, 100}, 0)
	in["limit"] = RuntimeInt(5)
	in["reference"] = RuntimeSequence([]int64{10, 20})
	x, err := Execute(out, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{10, 20}) {
		t.Fatalf("nested traversal = %v/%#v", err, x.Collection)
	}
	exits, innerReturns := 0, 0
	for _, e := range x.Trace {
		if e.Kind == "traversal_exit" {
			exits++
		}
		if e.Kind == "definition_return" && e.Definition == "inner-stopping-prefix" && e.Reason == "" {
			innerReturns++
		}
	}
	if exits != 2 || innerReturns != 2 {
		t.Fatalf("nested exits/returns = %d/%d", exits, innerReturns)
	}
	// An existing caller traversal is still not a legal definition-body target.
	crossBoundary := *out
	crossBoundary.Body = cloneNodeForTest(t, out.Body)
	visitNodes(crossBoundary.Body, func(n *Node) {
		if n.Kind == "exit_traversal" {
			n.Target = outer.ID
		}
	})
	rejected, err := Execute(&crossBoundary, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_unsupported" || !strings.Contains(diagnostic.Message, "traversal exit target is not an enclosing traversal") || rejected.Steps != 0 {
		t.Fatalf("caller traversal exit target = %v/%d", err, rejected.Steps)
	}
}

func TestCheckpoint19StoppingInstancesAreIsolated(t *testing.T) {
	c, v, p := checkpoint19Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "isolated-stopping-prefix", Result: "sequence<int64>", BodyFile: "isolated-stopping-prefix.txt", Participants: []Formal{
		{ID: "source", Forms: []string{"the isolated input"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "initial", Forms: []string{"the isolated initial"}, Type: "int64", Access: "read_only"},
		{ID: "limit", Forms: []string{"the isolated limit"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["isolated-stopping-prefix.txt"] = "Accumulate the isolated input values in encounter order, starting from the isolated initial, using running addition. After each update, stop if the accumulated value is greater than the isolated limit. Collect each updated accumulated value into a fresh sequence."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "isolated-stopping-prefix", Bindings: []Binding{{Formal: "source", Actual: "source"}, {Formal: "initial", Actual: "initial"}, {Formal: "limit", Actual: "limit"}}}
	makeInstance := func(source string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{
			"source":  {ID: "input:" + source, Type: "sequence<int64>"},
			"initial": {ID: "input:initial", Type: "int64"},
			"limit":   {ID: "input:limit", Type: "int64"},
		}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	a, b := makeInstance("input"), makeInstance("reference")
	ids := func(n *Node) map[string]bool {
		out := map[string]bool{}
		visitNodes(n, func(x *Node) {
			for _, id := range []string{x.ID, x.Target} {
				if id != "" {
					out[id] = true
				}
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
	in := inputs18([]int64{3, 4, 100}, 0)
	in["reference"] = RuntimeSequence([]int64{2, 4, 100})
	in["limit"] = RuntimeInt(5)
	for _, tc := range []struct {
		root *Node
		want []int64
	}{{a, []int64{3, 7}}, {b, []int64{2, 6}}, {a, []int64{3, 7}}} {
		x, e := Execute(&Composition{Body: tc.root, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if e != nil || !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatalf("isolated run = %v/%#v", e, x.Collection)
		}
	}
}

func TestCheckpoint19LocalDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, source, category string
		mutate                 func(*Context, *Vocabulary)
	}{
		{"sequence limit", "Accumulate the input values in encounter order, starting from the initial value, using running addition. After each update, stop if the accumulated value is greater than the reference sequence. Return the final accumulated value.", "type", nil},
		{"unresolved limit", "Accumulate the input values in encounter order, starting from the initial value, using running addition. After each update, stop if the accumulated value is greater than the missing limit. Return the final accumulated value.", "reference", nil},
		{"ambiguous limit", "First compute the number of values in the reference sequence. Then " + stoppingFinal19, "reference", func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "sequence-number" {
					v.Terms[i].ResultForms = append(v.Terms[i].ResultForms, "the limit")
				}
			}
		}},
		{"accumulator outside scope", "Accumulate the input values in encounter order, starting from the accumulated value, using running addition. Return the final accumulated value.", "reference", nil},
		{"malformed", "Accumulate the input values in encounter order, starting from the initial value, using running addition. After updating, stop if the accumulated value is greater than the limit. Return the final accumulated value.", "syntax", nil},
		{"unsupported comparator material", "Accumulate the input values in encounter order, starting from the initial value, using running addition. After each update, stop if the accumulated value is greater than or equal to the limit. Return the final accumulated value.", "reference", nil},
		{"trailing", stoppingFinal19 + " Surprise.", "syntax", nil},
		{"missing policy", "Accumulate the input values in encounter order, starting from the initial value, using running addition. After each update, stop if the accumulated value is greater than the limit.", "syntax", nil},
		{"accumulator collision", stoppingFinal19, "reference", func(c *Context, _ *Vocabulary) {
			c.Inputs = append(c.Inputs, Input{ID: "collision", Forms: []string{"the accumulated value"}, Type: "int64"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := checkpoint19Config(t)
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
