package engineering

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

const (
	fibonacci20 = "Accumulate the input values in encounter order, starting from the initial pair, using Fibonacci advancement. Return the final accumulated value."
	sumCount20  = "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the final accumulated value."
)

func checkpoint20Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint19Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "initial-pair", Forms: []string{"the initial pair"}, Type: "pair<int64,int64>"})
	v.Definitions = append(v.Definitions,
		Definition{ID: "fibonacci-advancement", Result: "pair<int64,int64>", BodyFile: "fibonacci-advancement.txt", Participants: []Formal{{ID: "accumulated", Forms: []string{"the accumulated value"}, Type: "pair<int64,int64>", Access: "read_only"}, {ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}},
		Definition{ID: "sum-and-count", Result: "pair<int64,int64>", BodyFile: "sum-and-count.txt", Participants: []Formal{{ID: "accumulated", Forms: []string{"the accumulated value"}, Type: "pair<int64,int64>", Access: "read_only"}, {ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}},
	)
	v.Sources["fibonacci-advancement.txt"] = "Return the pair consisting of the second component of the accumulated value and the sum of the first component of the accumulated value and the second component of the accumulated value using checked addition."
	v.Sources["sum-and-count.txt"] = "Return the pair consisting of the sum of the first component of the accumulated value and the input value using checked addition and the sum of the second component of the accumulated value and one using checked addition."
	v.Terms = append(v.Terms,
		Term{ID: "fibonacci-advancement", Canonical: "Fibonacci advancement", Forms: []string{"Fibonacci advancement"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "accumulated", Type: "pair<int64,int64>"}, {Name: "current", Type: "int64"}, {Name: "result", Type: "pair<int64,int64>"}}, Definition: "Apply an ordinary pair update.", Realization: &Realization{Kind: "composed", Definition: "fibonacci-advancement", Bindings: []Binding{{Formal: "accumulated", Actual: "accumulated"}, {Formal: "input", Actual: "current"}}}},
		Term{ID: "sum-and-count", Canonical: "sum and count", Forms: []string{"sum and count"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "accumulated", Type: "pair<int64,int64>"}, {Name: "current", Type: "int64"}, {Name: "result", Type: "pair<int64,int64>"}}, Definition: "Apply an ordinary pair update.", Realization: &Realization{Kind: "composed", Definition: "sum-and-count", Bindings: []Binding{{Formal: "accumulated", Actual: "accumulated"}, {Formal: "input", Actual: "current"}}}},
	)
	return c, v, p
}

func compile20(t *testing.T, source string, mutate func(*Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint20Config(t)
	if mutate != nil {
		mutate(&v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func inputs20(xs []int64, pair Pair) map[string]RuntimeValue {
	in := inputs18(xs, 0)
	in["limit"] = RuntimeInt(0)
	in["initial-pair"] = RuntimePair(pair.First, pair.Second)
	return in
}

func run20(t *testing.T, d *Composition, xs []int64, pair Pair) Execution {
	t.Helper()
	x, err := Execute(d, inputs20(xs, pair), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint20FibonacciAndSumCount(t *testing.T) {
	fib := run20(t, compile20(t, fibonacci20, nil), []int64{0, 0, 0, 0, 0}, Pair{0, 1})
	if fib.Pair == nil || *fib.Pair != (Pair{5, 8}) {
		t.Fatalf("fibonacci = %#v", fib.Pair)
	}
	var fibTransitions []Pair
	for _, e := range fib.Trace {
		if e.Kind == "accumulator_replace" {
			fibTransitions = append(fibTransitions, *e.Pair)
		}
	}
	if !reflect.DeepEqual(fibTransitions, []Pair{{1, 1}, {1, 2}, {2, 3}, {3, 5}, {5, 8}}) {
		t.Fatalf("fibonacci transitions = %v", fibTransitions)
	}
	changed := run20(t, compile20(t, fibonacci20, nil), []int64{9, -3, 7, 7, 100}, Pair{0, 1})
	if changed.Pair == nil || *changed.Pair != (Pair{5, 8}) {
		t.Fatalf("occurrence-independent fibonacci = %#v", changed.Pair)
	}
	sum := run20(t, compile20(t, sumCount20, nil), []int64{4, 7, 4, 8, 7}, Pair{0, 0})
	if sum.Pair == nil || *sum.Pair != (Pair{30, 5}) {
		t.Fatalf("sum/count = %#v", sum.Pair)
	}
	if empty := run20(t, compile20(t, sumCount20, nil), nil, Pair{9, -2}); empty.Pair == nil || *empty.Pair != (Pair{9, -2}) {
		t.Fatalf("empty = %#v", empty.Pair)
	} else if events := definitionEvents(empty, "sum-and-count"); len(events) != 0 {
		t.Fatalf("empty update activations = %d", len(events))
	}
	other := run20(t, compile20(t, sumCount20, nil), []int64{-4, -4, 9}, Pair{10, 3})
	if *other.Pair != (Pair{11, 6}) {
		t.Fatalf("negative/nonzero = %#v", other.Pair)
	}
	constructs, replacements := 0, 0
	var returned, prior, next []Pair
	var definitionReturns []Pair
	var addLeft, addRight []int64
	updateEntries := 0
	for _, e := range sum.Trace {
		if e.Kind == "definition_enter" && e.Definition == "sum-and-count" {
			updateEntries++
		}
		if e.Kind == "definition_return" && e.Definition == "sum-and-count" && e.Pair != nil {
			definitionReturns = append(definitionReturns, *e.Pair)
		}
		if e.Kind == "checked_addition" {
			addLeft = append(addLeft, e.Left.Value)
			addRight = append(addRight, e.Right.Value)
		}
		if e.Kind == "pair_construct" {
			constructs++
			returned = append(returned, *e.Pair)
		}
		if e.Kind == "accumulator_replace" {
			replacements++
			prior = append(prior, *e.PriorPair)
			next = append(next, *e.Pair)
		}
	}
	if updateEntries != 5 || constructs != 5 || replacements != 5 || !reflect.DeepEqual(returned, []Pair{{4, 1}, {11, 2}, {15, 3}, {23, 4}, {30, 5}}) || !reflect.DeepEqual(definitionReturns, returned) || !reflect.DeepEqual(prior, []Pair{{0, 0}, {4, 1}, {11, 2}, {15, 3}, {23, 4}}) || !reflect.DeepEqual(next, returned) ||
		!reflect.DeepEqual(addLeft, []int64{0, 0, 4, 1, 11, 2, 15, 3, 23, 4}) || !reflect.DeepEqual(addRight, []int64{4, 1, 7, 1, 4, 1, 8, 1, 7, 1}) {
		t.Fatalf("pair trace %d/%d %v %v %v", constructs, replacements, returned, prior, next)
	}
}

func TestCheckpoint20AtomicFailureAndSourceReplacement(t *testing.T) {
	d := compile20(t, sumCount20, nil)
	for _, tc := range []struct {
		initial Pair
		adds    int
	}{{Pair{0, math.MaxInt64}, 1}, {Pair{math.MaxInt64, 0}, 0}} {
		x, err := Execute(d, inputs20([]int64{1}, tc.initial), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diag *Diagnostic
		if !errors.As(err, &diag) || diag.Category != "execution_overflow" || x.Pair != nil {
			t.Fatalf("overflow = %v/%#v", err, x.Pair)
		}
		adds, replacements, constructs := 0, 0, 0
		for _, e := range x.Trace {
			if e.Kind == "checked_addition" {
				adds++
			}
			if e.Kind == "accumulator_replace" {
				replacements++
			}
			if e.Kind == "pair_construct" {
				constructs++
			}
		}
		if adds != tc.adds || replacements != 0 || constructs != 0 {
			t.Fatalf("failure order %d/%d/%d", adds, replacements, constructs)
		}
	}
	fib := compile20(t, fibonacci20, nil)
	if x, err := Execute(fib, inputs20([]int64{0}, Pair{math.MaxInt64, 1}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true}); err == nil || x.Pair != nil {
		t.Fatalf("fibonacci overflow = %v/%#v", err, x.Pair)
	} else {
		projections, replacements, constructions := 0, 0, 0
		for _, e := range x.Trace {
			if e.Kind == "first_component" || e.Kind == "second_component" {
				projections++
			}
			if e.Kind == "accumulator_replace" {
				replacements++
			}
			if e.Kind == "pair_construct" {
				constructions++
			}
		}
		if projections != 3 || replacements != 0 || constructions != 0 {
			t.Fatalf("fibonacci failure order = %d/%d/%d", projections, replacements, constructions)
		}
	}
	identity := compile20(t, sumCount20, func(v *Vocabulary) { v.Sources["sum-and-count.txt"] = "Return the accumulated value." })
	if x := run20(t, identity, []int64{4, 7, 4}, Pair{9, 2}); *x.Pair != (Pair{9, 2}) {
		t.Fatalf("identity update = %#v", x.Pair)
	} else {
		entries := 0
		for _, e := range x.Trace {
			if e.Kind == "definition_enter" && e.Definition == "sum-and-count" {
				entries++
			}
			if e.Kind == "checked_addition" || e.Kind == "pair_construct" {
				t.Fatalf("identity body retained computation: %#v", e)
			}
		}
		if entries != 3 {
			t.Fatalf("identity entries = %d", entries)
		}
	}
	swap := compile20(t, fibonacci20, func(v *Vocabulary) {
		v.Sources["fibonacci-advancement.txt"] = "Return the pair consisting of the second component of the accumulated value and the first component of the accumulated value."
	})
	if x := run20(t, swap, []int64{1, 2, 3}, Pair{2, 9}); *x.Pair != (Pair{9, 2}) {
		t.Fatalf("swap = %#v", x.Pair)
	}
}

func TestCheckpoint20ProjectionCompositionAndIdentity(t *testing.T) {
	c, v, p := checkpoint20Config(t)
	v.Definitions = append(v.Definitions,
		Definition{ID: "pair-first", Result: "int64", BodyFile: "pair-first.txt", Participants: []Formal{{ID: "pair", Forms: []string{"the input pair"}, Type: "pair<int64,int64>", Access: "read_only"}}},
		Definition{ID: "pair-second", Result: "int64", BodyFile: "pair-second.txt", Participants: []Formal{{ID: "pair", Forms: []string{"the input pair"}, Type: "pair<int64,int64>", Access: "read_only"}}},
		Definition{ID: "pair-identity", Result: "pair<int64,int64>", BodyFile: "pair-identity.txt", Participants: []Formal{{ID: "pair", Forms: []string{"the input pair"}, Type: "pair<int64,int64>", Access: "read_only"}}},
	)
	v.Sources["pair-first.txt"] = "Return the first component of the input pair."
	v.Sources["pair-second.txt"] = "Return the second component of the input pair."
	v.Sources["pair-identity.txt"] = "Return the input pair."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	producer, err := Compile(sumCount20, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		definition string
		want       int64
	}{{"pair-first", 30}, {"pair-second", 5}} {
		r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
		binder := Binder{ID: r.id("pairResult"), Type: "pair<int64,int64>", Origin: Origin{Kind: "test"}}
		projection, e := r.instantiate(Realization{Kind: "composed", Definition: tc.definition, Bindings: []Binding{{Formal: "pair", Actual: "pair"}}}, map[string]Reference{"pair": {ID: binder.ID, Type: binder.Type}}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		body, e := r.consumeResult(producer.Body, binder, projection, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		x, e := Execute(&Composition{Body: body, Inputs: c.Inputs}, inputs20([]int64{4, 7, 4, 8, 7}, Pair{}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if e != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("projection = %v/%#v", e, x.Integer)
		}
		updates := 0
		for _, event := range x.Trace {
			if event.Kind == "accumulator_replace" {
				updates++
			}
		}
		if updates != 5 {
			t.Fatalf("producer recomputed: %d", updates)
		}
	}

	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	makeIdentity := func(actual string) *Node {
		n, e := r.instantiate(Realization{Kind: "composed", Definition: "pair-identity", Bindings: []Binding{{Formal: "pair", Actual: "pair"}}}, map[string]Reference{"pair": {ID: "input:" + actual, Type: "pair<int64,int64>"}}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	a, b := makeIdentity("initial-pair"), makeIdentity("initial-pair")
	if a.ID == b.ID {
		t.Fatal("identity instances share identity")
	}
	for _, root := range []*Node{a, b, a} {
		x, e := Execute(&Composition{Body: root, Inputs: c.Inputs}, inputs20(nil, Pair{7, -3}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if e != nil || x.Pair == nil || *x.Pair != (Pair{7, -3}) {
			t.Fatalf("identity = %v/%#v", e, x.Pair)
		}
	}
}

func TestCheckpoint20BudgetPreflightAndRuntimePairValidation(t *testing.T) {
	d := compile20(t, sumCount20, nil)
	full := run20(t, d, []int64{1, 2}, Pair{})
	firstAddStep, secondAddStep := uint64(0), uint64(0)
	for _, e := range full.Trace {
		if e.Kind == "checked_addition" {
			if firstAddStep == 0 {
				firstAddStep = e.Step
			} else {
				secondAddStep = e.Step
				break
			}
		}
	}
	for _, tc := range []struct {
		name          string
		budget        uint64
		completedAdds int
	}{
		{"first component", firstAddStep - 1, 0},
		{"second component", secondAddStep - 1, 1},
	} {
		x, err := Execute(d, inputs20([]int64{1, 2}, Pair{}), ExecutionOptions{StepBudget: tc.budget, Trace: true})
		var diag *Diagnostic
		if !errors.As(err, &diag) || diag.Category != "execution_budget" || x.Pair != nil {
			t.Fatalf("budget = %v/%#v", err, x.Pair)
		}
		adds := 0
		for _, e := range x.Trace {
			if e.Kind == "checked_addition" {
				adds++
			}
			if e.Kind == "accumulator_replace" || e.Kind == "pair_construct" || e.Kind == "visit" && e.Position != nil && *e.Position > 0 {
				t.Fatalf("budget leaked work: %#v", e)
			}
		}
		if adds != tc.completedAdds {
			t.Fatalf("%s interruption completed additions = %d", tc.name, adds)
		}
	}
	if clean := run20(t, d, []int64{1}, Pair{}); *clean.Pair != (Pair{1, 1}) {
		t.Fatal("subsequent run")
	}

	for _, kind := range []string{"first_component", "second_component"} {
		broken := *d
		broken.Body = cloneNodeForTest(t, d.Body)
		marked := false
		visitNodes(broken.Body, func(n *Node) {
			if !marked && n.Kind == kind {
				n.Deferred = true
				marked = true
			}
		})
		empty, err := Execute(&broken, inputs20(nil, Pair{}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diag *Diagnostic
		if !marked || !errors.As(err, &diag) || diag.Category != "execution_deferred" || empty.Steps != 0 {
			t.Fatalf("%s preflight = %v/%v/%d", kind, marked, err, empty.Steps)
		}
	}

	c, _, _ := checkpoint20Config(t)
	for _, raw := range []string{`{"initial-pair":[1]}`, `{"initial-pair":[1,2,3]}`, `{"initial-pair":[1,null]}`, `{"initial-pair":[1,9223372036854775808]}`} {
		_, err := DecodeRuntimeInputs([]byte(raw), []Input{c.Inputs[len(c.Inputs)-1]})
		if err == nil {
			t.Fatalf("accepted invalid pair %s", raw)
		}
	}
	decoded, err := DecodeRuntimeInputs([]byte(`{"initial-pair":[-9223372036854775808,9223372036854775807]}`), []Input{c.Inputs[len(c.Inputs)-1]})
	if err != nil || decoded["initial-pair"].pair != (Pair{math.MinInt64, math.MaxInt64}) {
		t.Fatalf("pair decode = %v/%#v", err, decoded)
	}
	wrongRuntimeType := inputs20(nil, Pair{})
	wrongRuntimeType["initial-pair"] = RuntimeSequence([]int64{0, 0})
	if _, err := Execute(d, wrongRuntimeType, ExecutionOptions{StepBudget: DefaultStepBudget}); err == nil {
		t.Fatal("two-element sequence accepted as pair")
	}
}

func TestCheckpoint20TypingAndPolicyDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, source, category string
		mutate                 func(*Context, *Vocabulary)
	}{
		{"sequence for pair", "Accumulate the input values in encounter order, starting from the reference sequence, using Fibonacci advancement. Return the final accumulated value.", "type", nil},
		{"pair for integer", "Accumulate the input values in encounter order, starting from the initial pair, using running addition. Return the final accumulated value.", "type", nil},
		{"projection scalar", fibonacci20, "type", func(_ *Context, v *Vocabulary) {
			v.Sources["fibonacci-advancement.txt"] = "Return the first component of the input value."
		}},
		{"pair component pair", fibonacci20, "type", func(_ *Context, v *Vocabulary) {
			v.Sources["fibonacci-advancement.txt"] = "Return the pair consisting of the accumulated value and one."
		}},
		{"missing component", fibonacci20, "syntax", func(_ *Context, v *Vocabulary) {
			v.Sources["fibonacci-advancement.txt"] = "Return the pair consisting of one."
		}},
		{"incompatible update result", fibonacci20, "definition_type", func(_ *Context, v *Vocabulary) {
			for i := range v.Definitions {
				if v.Definitions[i].ID == "fibonacci-advancement" {
					v.Definitions[i].Result = "int64"
				}
			}
		}},
		{"missing role", fibonacci20, "definition_binding", func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "fibonacci-advancement" {
					v.Terms[i].Realization.Bindings = v.Terms[i].Realization.Bindings[:1]
				}
			}
		}},
		{"incorrect role", fibonacci20, "definition_binding", func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "fibonacci-advancement" {
					v.Terms[i].Realization.Bindings[1].Actual = "unknown"
				}
			}
		}},
		{"pair preparation", "First compute Fibonacci advancement the input. Then " + fibonacci20, "type", nil},
		{"pair prefix", "Accumulate the input values in encounter order, starting from the initial pair, using Fibonacci advancement. Collect each updated accumulated value into a fresh sequence.", "type", nil},
		{"pair stopping", "Accumulate the input values in encounter order, starting from the initial pair, using Fibonacci advancement. After each update, stop if the accumulated value is greater than the limit. Return the final accumulated value.", "type", nil},
		{"ambiguous initial", "First compute the number of values in the reference sequence. Then " + fibonacci20, "reference", func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "sequence-number" {
					v.Terms[i].ResultForms = append(v.Terms[i].ResultForms, "the initial pair")
				}
			}
		}},
		{"trailing", fibonacci20 + " Surprise.", "syntax", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := checkpoint20Config(t)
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

func TestCheckpoint20PairAccumulationInstancesAreIsolated(t *testing.T) {
	c, v, p := checkpoint20Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "alternate-pair", Forms: []string{"the alternate pair"}, Type: "pair<int64,int64>"})
	v.Definitions = append(v.Definitions, Definition{ID: "pair-accumulator", Result: "pair<int64,int64>", BodyFile: "pair-accumulator.txt", Participants: []Formal{
		{ID: "source", Forms: []string{"the source input"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "initial", Forms: []string{"the starting pair"}, Type: "pair<int64,int64>", Access: "read_only"},
	}})
	v.Sources["pair-accumulator.txt"] = "Accumulate the source input values in encounter order, starting from the starting pair, using sum and count. Return the final accumulated value."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "pair-accumulator", Bindings: []Binding{{Formal: "source", Actual: "source"}, {Formal: "initial", Actual: "initial"}}}
	makeInstance := func(source, initial string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{
			"source": {ID: "input:" + source, Type: "sequence<int64>"}, "initial": {ID: "input:" + initial, Type: "pair<int64,int64>"},
		}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	a, b := makeInstance("input", "initial-pair"), makeInstance("reference", "alternate-pair")
	ids := func(n *Node) map[string]bool {
		out := map[string]bool{}
		visitNodes(n, func(x *Node) {
			if x.ID != "" {
				out[x.ID] = true
			}
			if x.Binder != nil {
				out[x.Binder.ID] = true
			}
		})
		return out
	}
	for id := range ids(a) {
		if ids(b)[id] {
			t.Fatalf("shared pair identity %q", id)
		}
	}
	if a.Instance.Bindings[0].Actual.ID == b.Instance.Bindings[0].Actual.ID || a.Instance.Bindings[1].Actual.ID == b.Instance.Bindings[1].Actual.ID {
		t.Fatal("formal bindings not instance-local")
	}
	in := inputs20([]int64{1, 2}, Pair{})
	in["reference"] = RuntimeSequence([]int64{-1, 4})
	in["alternate-pair"] = RuntimePair(10, 5)
	for _, tc := range []struct {
		root *Node
		want Pair
	}{{a, Pair{3, 2}}, {b, Pair{13, 7}}, {a, Pair{3, 2}}} {
		x, e := Execute(&Composition{Body: tc.root, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if e != nil || x.Pair == nil || *x.Pair != tc.want {
			t.Fatalf("isolated = %v/%#v", e, x.Pair)
		}
	}
	first, err := Execute(&Composition{Body: a, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil {
		t.Fatal(err)
	}
	first.Pair.First = 999
	again, err := Execute(&Composition{Body: a, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || *again.Pair != (Pair{3, 2}) {
		t.Fatal("pair result mutation leaked")
	}
}
