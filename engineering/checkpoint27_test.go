package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	indexedMaxFinal27  = "First compute the number of values in the reference sequence. Then iterate from the initial pair using indexed maximum in the reference sequence. Before each update, continue only when that number is greater than the first component of the accumulated value. Return the final accumulated value."
	indexedMaxValue27  = "First compute the number of values in the reference sequence. Then iterate from the initial pair using indexed maximum in the reference sequence. Before each update, continue only when that number is greater than the first component of the accumulated value. Return the second component of the accumulated value."
	indexedMaxPrefix27 = "First compute the number of values in the reference sequence. Then iterate from the initial pair using indexed maximum in the reference sequence. Before each update, continue only when that number is greater than the first component of the accumulated value. Collect the second component of the accumulated value after each update into a fresh sequence."
	preparedMax27      = "First compute a copy of the reference sequence. Then compute the number of values in that copy. Then iterate from the initial pair using indexed maximum in that copy. Before each update, continue only when that number is greater than the first component of the accumulated value. Collect the second component of the accumulated value after each update into a fresh sequence."
)

func checkpoint27Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint26Config(t)
	v.Definitions = append(v.Definitions, Definition{
		ID: "indexed-maximum-body", Result: "pair<int64,int64>", BodyFile: "indexed-maximum.txt",
		Participants: []Formal{
			{ID: "pair", Forms: []string{"the input pair"}, Type: "pair<int64,int64>", Access: "read_only"},
			{ID: "source", Forms: []string{"the input sequence"}, Type: "sequence<int64>", Access: "read_only"},
		},
	})
	v.Sources["indexed-maximum.txt"] = "If the value at position the first component of the input pair in the input sequence is greater than the second component of the input pair, Return the pair consisting of the sum of the first component of the input pair and one using checked addition and the value at position the first component of the input pair in the input sequence. Otherwise, Return the pair consisting of the sum of the first component of the input pair and one using checked addition and the second component of the input pair."
	v.Terms = append(v.Terms, Term{
		ID: "indexed-maximum-term", Canonical: "indexed maximum", Forms: []string{"indexed maximum"}, Category: "integer_concept", Operation: "produce", Definition: "Apply indexed maximum.",
		Participants: []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "pair<int64,int64>"}, {Name: "state", Type: "pair<int64,int64>"}},
		Realization:  &Realization{Kind: "composed", Definition: "indexed-maximum-body", Bindings: []Binding{{Formal: "pair", Actual: "state"}, {Formal: "source", Actual: "source"}}},
	})
	return c, v, p
}

func conditional27Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	return checkpoint27Config(t)
}

func conditionalInputs27(input, reference []int64, threshold, cutoff int64) map[string]RuntimeValue {
	in := inputs26(reference, Pair{})
	in["input"] = RuntimeSequence(input)
	in["candidate"] = RuntimeInt(7)
	in["threshold"] = RuntimeInt(threshold)
	in["cutoff"] = RuntimeInt(cutoff)
	return in
}

func TestCheckpoint27ComputedConditionalAlternativeTypesAndOrder(t *testing.T) {
	computedCondition := "If the doubled value of the threshold is greater than the quadrupled value of the cutoff, "
	for _, tc := range []struct {
		name, source string
		assert       func(*testing.T, Execution)
	}{
		{"integer", conditionalInteger, func(t *testing.T, x Execution) {
			if x.Integer == nil || *x.Integer != 3 {
				t.Fatalf("integer result = %#v", x.Integer)
			}
		}},
		{"sequence", conditionalSequence, func(t *testing.T, x Execution) {
			if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{4, 7}) {
				t.Fatalf("sequence result = %#v", x.Collection)
			}
		}},
		{"boolean", conditionalBoolean, func(t *testing.T, x Execution) {
			if x.Result == nil || !*x.Result {
				t.Fatalf("boolean result = %#v", x.Result)
			}
		}},
	} {
		for _, branch := range []struct {
			name              string
			threshold, cutoff int64
			assert            func(*testing.T, Execution)
		}{
			{"then", 5, 1, tc.assert},
			{"else", 0, 1, map[string]func(*testing.T, Execution){
				"integer": func(t *testing.T, x Execution) {
					if x.Integer == nil || *x.Integer != 15 {
						t.Fatalf("integer else = %#v", x.Integer)
					}
				},
				"sequence": func(t *testing.T, x Execution) {
					if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{4, 7, 4}) {
						t.Fatalf("sequence else = %#v", x.Collection)
					}
				},
				"boolean": func(t *testing.T, x Execution) {
					if x.Result == nil || *x.Result {
						t.Fatalf("boolean else = %#v", x.Result)
					}
				},
			}[tc.name]},
		} {
			t.Run(tc.name+"/"+branch.name, func(t *testing.T) {
				c, v, p := conditional27Config(t)
				d, err := Compile(computedCondition+strings.SplitN(tc.source, ", ", 2)[1], c, v, p)
				if err != nil {
					t.Fatal(err)
				}
				x, err := Execute(d, conditionalInputs27([]int64{4, 7, 4}, []int64{9, 2}, branch.threshold, branch.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
				if err != nil {
					t.Fatal(err)
				}
				branch.assert(t, x)
				order := selectedDefinitionOrder(x, "integer-double", "integer-quadruple")
				if !reflect.DeepEqual(order, []string{"integer-double", "integer-quadruple", "integer-double", "integer-double"}) || count24(x, "greater_than") != 1 {
					t.Fatalf("computed operands/order = %v", order)
				}
				comparisonIndex, binds := -1, []int{}
				for i, event := range x.Trace {
					if event.Kind == "result_bind" && event.ResultType == "int64" {
						binds = append(binds, i)
					}
					if event.Kind == "greater_than" {
						comparisonIndex = i
					}
				}
				if len(binds) < 4 || binds[len(binds)-2] >= binds[len(binds)-1] || binds[len(binds)-1] >= comparisonIndex {
					t.Fatalf("operand bindings/comparison = %v/%d", binds, comparisonIndex)
				}
			})
		}
	}

	// The left failure prevents right entry; the right failure occurs only after
	// the left has returned and bound. Neither reaches comparison or a branch.
	base := computedCondition + strings.SplitN(conditionalInteger, ", ", 2)[1]
	for _, tc := range []struct {
		threshold, cutoff int64
		wantOrder         []string
	}{
		{math.MaxInt64, 1, []string{"integer-double"}},
		{1, math.MaxInt64, []string{"integer-double", "integer-quadruple", "integer-double"}},
	} {
		c, v, p := conditional27Config(t)
		d, err := Compile(base, c, v, p)
		if err != nil {
			t.Fatal(err)
		}
		x, runErr := Execute(d, conditionalInputs27([]int64{1}, nil, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Integer != nil || !reflect.DeepEqual(selectedDefinitionOrder(x, "integer-double", "integer-quadruple"), tc.wantOrder) || count24(x, "greater_than") != 0 {
			t.Fatalf("operand failure suppression = %v/%#v/%v", runErr, x, selectedDefinitionOrder(x, "integer-double", "integer-quadruple"))
		}
	}
}

func TestCheckpoint27ComputedConditionalPreparationPlacement(t *testing.T) {
	source := "First compute the number of values in the reference sequence. Then if the doubled value of the threshold is greater than the quadrupled value of the cutoff, first compute the sum of values in the reference sequence. Then count the input values in encounter order. Include each value only when it is greater than that sum. Otherwise, first compute a copy of the reference sequence. Then sum the input values in encounter order. Include every occurrence."
	for _, tc := range []struct {
		threshold, cutoff int64
		want              []string
	}{{5, 1, []string{"integer-count", "integer-double", "integer-quadruple", "integer-double", "integer-double", "integer-sum"}}, {0, 1, []string{"integer-count", "integer-double", "integer-quadruple", "integer-double", "integer-double", "integer-sequence-copy"}}} {
		c, v, p := conditional27Config(t)
		d, err := Compile(source, c, v, p)
		if err != nil {
			t.Fatal(err)
		}
		x, err := Execute(d, conditionalInputs27([]int64{4, 7}, []int64{1, 2}, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil {
			t.Fatal(err)
		}
		got := selectedDefinitionOrder(x, "integer-count", "integer-double", "integer-quadruple", "integer-sum", "integer-sequence-copy")
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("eager/branch-local producer placement = %v want %v", got, tc.want)
		}
	}
	repeatedSource := "If the doubled value of the threshold is greater than the doubled value of the cutoff, " + strings.SplitN(conditionalInteger, ", ", 2)[1]
	c, v, p := conditional27Config(t)
	d, err := Compile(repeatedSource, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(d, conditionalInputs27([]int64{1}, nil, 2, 1), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(selectedDefinitionOrder(x, "integer-double"), []string{"integer-double", "integer-double"}) {
		t.Fatalf("repeated expression independence = %v/%v", err, selectedDefinitionOrder(x, "integer-double"))
	}
}

func TestCheckpoint27ConditionalBranchFailureSkippingAndPreflight(t *testing.T) {
	c, v, p := conditional27Config(t)
	v.Definitions = append(v.Definitions, Definition{
		ID: "conditional-overflow", Result: "int64", BodyFile: "conditional-overflow.txt",
		Participants: []Formal{
			{ID: "high", Forms: []string{"the high value"}, Type: "int64", Access: "read_only"},
			{ID: "low", Forms: []string{"the low value"}, Type: "int64", Access: "read_only"},
		},
	})
	v.Sources["conditional-overflow.txt"] = "If the high value is greater than the low value, Return the sum of the high value and one using checked addition. Otherwise, Return the low value."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	makeInstance := func() *Composition {
		r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
		n, e := r.instantiate(Realization{Kind: "composed", Definition: "conditional-overflow", Bindings: []Binding{{Formal: "high", Actual: "high"}, {Formal: "low", Actual: "low"}}}, map[string]Reference{
			"high": {ID: "input:threshold", Type: "int64"}, "low": {ID: "input:cutoff", Type: "int64"},
		}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return &Composition{Body: n, Inputs: c.Inputs}
	}
	skipped, err := Execute(makeInstance(), conditionalInputs27(nil, nil, math.MaxInt64, math.MaxInt64), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || skipped.Integer == nil || *skipped.Integer != math.MaxInt64 || count24(skipped, "checked_addition") != 0 {
		t.Fatalf("unselected overflow = %v/%#v", err, skipped)
	}
	reached, err := Execute(makeInstance(), conditionalInputs27(nil, nil, math.MaxInt64, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || reached.Integer != nil || count24(reached, "greater_than") != 1 {
		t.Fatalf("selected overflow = %v/%#v", err, reached)
	}
	broken := *makeInstance()
	broken.Body = cloneNodeForTest(t, broken.Body)
	marked := false
	visitNodes(broken.Body, func(n *Node) {
		if !marked && n.Kind == "checked_add_value" {
			n.Deferred, marked = true, true
		}
	})
	preflight, err := Execute(&broken, conditionalInputs27(nil, nil, 0, 1), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("unselected branch preflight = %v/%v/%d", marked, err, preflight.Steps)
	}
}

func compile27(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint27Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func run27(t *testing.T, source string, reference []int64, initial Pair) Execution {
	t.Helper()
	x, err := Execute(compile27(t, source, nil), inputs26(reference, initial), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint27IndexedMaximumApprovedResultsAndOperations(t *testing.T) {
	reference := []int64{-3, 7, 4, 8, 7}
	final := run27(t, indexedMaxFinal27, reference, Pair{0, -5})
	value := run27(t, indexedMaxValue27, reference, Pair{0, -5})
	prefix := run27(t, indexedMaxPrefix27, reference, Pair{0, -5})
	if final.Pair == nil || *final.Pair != (Pair{5, 8}) || value.Integer == nil || *value.Integer != 8 || prefix.Collection == nil || !reflect.DeepEqual(*prefix.Collection, []int64{-3, 7, 7, 8, 8}) {
		t.Fatalf("approved results = %#v/%#v/%#v", final.Pair, value.Integer, prefix.Collection)
	}
	if len(definitionEvents(final, "integer-count")) != 2 || len(definitionEvents(final, "indexed-maximum-body")) != 10 || count24(final, "accumulator_replace") != 5 || count24(final, "checked_addition") != 5 {
		t.Fatalf("count/transition/replacement/increment = %d/%d/%d/%d", len(definitionEvents(final, "integer-count"))/2, len(definitionEvents(final, "indexed-maximum-body"))/2, count24(final, "accumulator_replace"), count24(final, "checked_addition"))
	}
	var positions, values []int64
	var outer, inner []TraceEvent
	for _, event := range final.Trace {
		if event.Kind == "indexed_read" {
			positions, values = append(positions, int64(*event.Position)), append(values, *event.Value)
		}
		if event.Kind == "greater_than" {
			if event.Origin.Path == "indexed-maximum.txt" {
				inner = append(inner, event)
			} else {
				outer = append(outer, event)
			}
		}
	}
	if !reflect.DeepEqual(positions, []int64{0, 0, 1, 1, 2, 3, 3, 4}) || !reflect.DeepEqual(values, []int64{-3, -3, 7, 7, 4, 8, 8, 7}) || len(outer) != 6 || len(inner) != 5 {
		t.Fatalf("reads/comparisons = %v/%v outer=%d inner=%d", positions, values, len(outer), len(inner))
	}
	if outer[0].SemanticID == "" || inner[0].SemanticID == "" || outer[0].SemanticID == inner[0].SemanticID || outer[0].Activation == 0 || inner[0].Activation == 0 {
		t.Fatalf("comparison identities/activations = %#v/%#v", outer[0], inner[0])
	}
	var pairs []Pair
	for _, event := range final.Trace {
		if event.Kind == "pair_construct" {
			pairs = append(pairs, *event.Pair)
		}
	}
	if !reflect.DeepEqual(pairs, []Pair{{1, -3}, {2, 7}, {3, 7}, {4, 8}, {5, 8}}) {
		t.Fatalf("states = %v", pairs)
	}
	oldStates := []Pair{{0, -5}, {1, -3}, {2, 7}, {3, 7}, {4, 8}}
	invocation := -1
	for _, event := range final.Trace {
		if event.Kind == "definition_enter" && event.Definition == "indexed-maximum-body" {
			invocation++
		}
		if invocation >= 0 && invocation < len(oldStates) && (event.Kind == "first_component" || event.Kind == "second_component") && event.Origin.Path == "indexed-maximum.txt" {
			if event.Pair == nil || *event.Pair != oldStates[invocation] {
				t.Fatalf("invocation %d observed non-immutable input pair: %#v", invocation, event)
			}
		}
	}
}

func TestCheckpoint27MaximumCasesAndEmpty(t *testing.T) {
	for _, tc := range []struct {
		values  []int64
		initial Pair
		want    []int64
	}{
		{[]int64{-9, -7, -8}, Pair{0, -10}, []int64{-9, -7, -7}},
		{[]int64{4, 4, 3, 4}, Pair{0, 4}, []int64{4, 4, 4, 4}},
		{[]int64{1, 2, 3}, Pair{0, 10}, []int64{10, 10, 10}},
		{[]int64{-3, 7, 4, 8, 7}, Pair{2, 0}, []int64{4, 8, 8}},
	} {
		x := run27(t, indexedMaxPrefix27, tc.values, tc.initial)
		if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatalf("maximum case %v/%v = %#v", tc.values, tc.initial, x.Collection)
		}
	}
	for _, source := range []string{indexedMaxFinal27, indexedMaxValue27, indexedMaxPrefix27} {
		x := run27(t, source, nil, Pair{0, -5})
		if count24(x, "greater_than") != 1 || len(indexedEvents(x)) != 0 || len(definitionEvents(x, "indexed-maximum-body")) != 0 {
			t.Fatalf("empty operations = %#v", x)
		}
		if strings.Contains(source, "final accumulated") && (x.Pair == nil || *x.Pair != (Pair{0, -5})) || strings.Contains(source, "Return the second") && (x.Integer == nil || *x.Integer != -5) || strings.Contains(source, "Collect") && (x.Collection == nil || len(*x.Collection) != 0) {
			t.Fatalf("empty result = %#v", x)
		}
	}
}

func TestCheckpoint27TransitionFailuresAtomicityAndBudget(t *testing.T) {
	bounds, err := Execute(compile27(t, indexedMaxPrefix27, nil), inputs26([]int64{1}, Pair{-1, -5}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || bounds.Collection != nil || count24(bounds, "accumulator_replace") != 0 || count24(bounds, "pair_construct") != 0 {
		t.Fatalf("condition read failure = %v/%#v", err, bounds)
	}
	selectedOverflow := compile27(t, indexedMaxPrefix27, func(_ *Context, v *Vocabulary) {
		v.Sources["indexed-maximum.txt"] = "If the second component of the input pair is greater than one, Return the pair consisting of the sum of the second component of the input pair and one using checked addition and the second component of the input pair. Otherwise, Return the pair consisting of the sum of the first component of the input pair and one using checked addition and the second component of the input pair."
	})
	failed, err := Execute(selectedOverflow, inputs26([]int64{1}, Pair{0, math.MaxInt64}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || failed.Collection != nil || count24(failed, "greater_than") != 2 || count24(failed, "pair_construct") != 0 || count24(failed, "accumulator_replace") != 0 || count24(failed, "insert") != 0 {
		t.Fatalf("selected alternative failure = %v/%#v", err, failed)
	}

	d := compile27(t, indexedMaxPrefix27, nil)
	full := run27(t, indexedMaxPrefix27, []int64{-3}, Pair{0, -5})
	conditionRead, alternativeAdd, replacement := uint64(0), uint64(0), uint64(0)
	for _, event := range full.Trace {
		if event.Kind == "indexed_read" && conditionRead == 0 {
			conditionRead = event.Step
		}
		if event.Kind == "checked_addition" && alternativeAdd == 0 {
			alternativeAdd = event.Step
		}
		if event.Kind == "accumulator_replace" && replacement == 0 {
			replacement = event.Step
		}
	}
	for _, tc := range []struct {
		name                         string
		budget                       uint64
		comparisons, pairs, bindings int
	}{
		{"condition", conditionRead - 1, 1, 0, 0}, // outer guard completed
		{"selected alternative", alternativeAdd - 1, 2, 0, 0},
		{"before replacement", replacement - 1, 2, 1, 1},
	} {
		cut, cutErr := Execute(d, inputs26([]int64{-3}, Pair{0, -5}), ExecutionOptions{StepBudget: tc.budget, Trace: true})
		if !errors.As(cutErr, &diagnostic) || diagnostic.Category != "execution_budget" || cut.Collection != nil || count24(cut, "greater_than") != tc.comparisons || count24(cut, "pair_construct") != tc.pairs || count24(cut, "accumulator_replace") != 0 || count24(cut, "insert") != 0 {
			t.Fatalf("%s budget interruption = %v/%#v", tc.name, cutErr, cut)
		}
		bindings := 0
		for _, event := range cut.Trace {
			if event.Kind == "result_bind" && event.ResultType == "pair<int64,int64>" {
				bindings++
			}
		}
		if bindings != tc.bindings {
			t.Fatalf("%s pair result bindings = %d", tc.name, bindings)
		}
	}
	clean := run27(t, indexedMaxFinal27, []int64{-3}, Pair{0, -5})
	if clean.Pair == nil || *clean.Pair != (Pair{1, -3}) {
		t.Fatal("failed execution leaked state")
	}
}

func TestCheckpoint27SourceReplacementPreparedAndRename(t *testing.T) {
	replacement := compile27(t, indexedMaxPrefix27, func(_ *Context, v *Vocabulary) {
		v.Sources["indexed-maximum.txt"] = v.Sources["indexed-summation.txt"]
	})
	x, err := Execute(replacement, inputs26([]int64{-3, 7, 4, 8, 7}, Pair{0, -5}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{-8, -1, 3, 11, 18}) || len(indexedEvents(x)) != 5 || count24(x, "greater_than") != 6 || count24(x, "checked_addition") != 10 {
		t.Fatalf("summation body replacement = %v/%#v", err, x)
	}
	restored := run27(t, indexedMaxPrefix27, []int64{-3, 7, 4, 8, 7}, Pair{0, -5})
	if restored.Collection == nil || !reflect.DeepEqual(*restored.Collection, []int64{-3, 7, 7, 8, 8}) {
		t.Fatalf("restored maximum = %#v", restored.Collection)
	}
	prepared := run27(t, preparedMax27, []int64{-3, 7, 4, 8, 7}, Pair{0, -5})
	if prepared.Collection == nil || !reflect.DeepEqual(*prepared.Collection, []int64{-3, 7, 7, 8, 8}) || len(definitionEvents(prepared, "integer-sequence-copy")) != 2 {
		t.Fatalf("prepared maximum = %#v", prepared)
	}
	var binding *TraceEvent
	for i := range prepared.Trace {
		event := &prepared.Trace[i]
		if event.Kind == "result_bind" && event.ResultType == "sequence<int64>" {
			binding = event
			break
		}
	}
	if binding == nil {
		t.Fatal("missing preparation result binding")
	}
	for _, read := range indexedEvents(prepared) {
		if read.Source != binding.Source || read.SourceActivation != binding.SourceActivation {
			t.Fatalf("prepared read provenance = bind %#v read %#v", binding, read)
		}
	}

	c, v, p := checkpoint27Config(t)
	last, definition := len(v.Terms)-1, len(v.Definitions)-1
	v.Terms[last].ID, v.Terms[last].Canonical, v.Terms[last].Forms = "renamed-max-term", "table maximum", []string{"table maximum"}
	v.Terms[last].Participants = []Participant{{Name: "result", Type: "pair<int64,int64>"}, {Name: "state", Type: "pair<int64,int64>"}, {Name: "source", Type: "sequence<int64>"}}
	v.Definitions[definition].ID, v.Definitions[definition].BodyFile = "renamed-max-body", "renamed-max.txt"
	v.Definitions[definition].Participants[0].ID, v.Definitions[definition].Participants[0].Forms = "old", []string{"the old pair"}
	v.Definitions[definition].Participants[1].ID, v.Definitions[definition].Participants[1].Forms = "table", []string{"the table"}
	v.Terms[last].Realization.Definition = "renamed-max-body"
	v.Terms[last].Realization.Bindings = []Binding{{Formal: "table", Actual: "source"}, {Formal: "old", Actual: "state"}}
	v.Sources["renamed-max.txt"] = strings.NewReplacer("the input pair", "the old pair", "the input sequence", "the table").Replace(v.Sources["indexed-maximum.txt"])
	delete(v.Sources, "indexed-maximum.txt")
	d, err := Compile(strings.Replace(indexedMaxFinal27, "indexed maximum", "table maximum", 1), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := Execute(d, inputs26([]int64{-3, 7}, Pair{0, -5}), ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || renamed.Pair == nil || *renamed.Pair != (Pair{2, 7}) {
		t.Fatalf("rename/reorder = %v/%#v", err, renamed.Pair)
	}
}

func TestCheckpoint27DiagnosticsAndConditionalScope(t *testing.T) {
	bad := []struct{ source, category string }{
		{strings.Replace(conditionalInteger, "the threshold", "the initial pair", 1), "type"},
		{strings.Replace(conditionalInteger, "the threshold", "the reference sequence", 1), "type"},
		{"If the missing value is greater than the cutoff, " + strings.SplitN(conditionalInteger, ", ", 2)[1], "reference"},
		{"If the value at position one in a copy of the reference sequence is greater than the cutoff, " + strings.SplitN(conditionalInteger, ", ", 2)[1], "type"},
		{"If the threshold is greater than, " + strings.SplitN(conditionalInteger, ", ", 2)[1], "reference"},
		{conditionalInteger + " trailing", "syntax"},
		{"If the threshold is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, collect the input values in encounter order into a fresh sequence. Retain every occurrence.", "type"},
	}
	for _, tc := range bad {
		c, v, p := conditional27Config(t)
		_, err := Compile(tc.source, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category {
			t.Fatalf("diagnostic %q = %#v want %s", tc.source, err, tc.category)
		}
	}
	c, v, p := conditional27Config(t)
	for i := range v.Terms {
		if v.Terms[i].ID == "integer-greater" {
			continue
		}
		if v.Terms[i].Category == "integer_concept" && v.Terms[i].Realization != nil && v.Terms[i].Realization.Definition == "integer-count" {
			v.Terms[i].ResultForms = append(v.Terms[i].ResultForms, "the threshold")
		}
	}
	_, err := Compile("First compute the number of values in the reference sequence. Then "+conditionalInteger, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) != 2 {
		t.Fatalf("ambiguity before type filtering = %#v", err)
	}
	// Existing scope rules still forbid a branch result from escaping and a
	// definition from capturing an undeclared caller input.
	c, v, p = checkpoint27Config(t)
	v.Sources["indexed-maximum.txt"] = strings.Replace(v.Sources["indexed-maximum.txt"], "the input sequence", "the reference sequence", 1)
	_, err = Compile(indexedMaxFinal27, c, v, p)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" {
		t.Fatalf("implicit caller capture = %#v", err)
	}
}

func TestCheckpoint27NestedOrdinaryInstancesIsolation(t *testing.T) {
	c, v, p := checkpoint27Config(t)
	c.Inputs = append(c.Inputs,
		Input{ID: "alternate-reference", Forms: []string{"the alternate reference"}, Type: "sequence<int64>"},
		Input{ID: "alternate-pair", Forms: []string{"the alternate pair"}, Type: "pair<int64,int64>"},
	)
	v.Definitions = append(v.Definitions, Definition{
		ID: "nested-maximum-prefix", Result: "sequence<int64>", BodyFile: "nested-maximum-prefix.txt",
		Participants: []Formal{
			{ID: "source", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "initial", Forms: []string{"the supplied pair"}, Type: "pair<int64,int64>", Access: "read_only"},
		},
	})
	v.Sources["nested-maximum-prefix.txt"] = "First compute the number of values in the supplied sequence. Then iterate from the supplied pair using indexed maximum in the supplied sequence. Before each update, continue only when that number is greater than the first component of the accumulated value. Collect the second component of the accumulated value after each update into a fresh sequence."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "nested-maximum-prefix", Bindings: []Binding{{Formal: "source", Actual: "source"}, {Formal: "initial", Actual: "initial"}}}
	makeInstance := func(source, initial string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{
			"source": {ID: "input:" + source, Type: "sequence<int64>"}, "initial": {ID: "input:" + initial, Type: "pair<int64,int64>"},
		}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	first, second := makeInstance("reference", "initial-pair"), makeInstance("alternate-reference", "alternate-pair")
	ids := func(root *Node) map[string]bool {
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
			if n.Kind == "exit_iteration" {
				out[n.Target] = true
			}
		})
		return out
	}
	secondIDs := ids(second)
	for id := range ids(first) {
		if secondIDs[id] {
			t.Fatalf("nested guard/branch binder or scope reused: %s", id)
		}
	}
	binder := Binder{ID: r.id("discardedMaximum"), Type: "sequence<int64>", Origin: Origin{Kind: "test"}}
	body, err := r.consumeResult(first, binder, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	composition := &Composition{Body: body, Inputs: c.Inputs}
	in := inputs26([]int64{-3, 7}, Pair{0, -5})
	in["alternate-reference"] = RuntimeSequence([]int64{3, -2, 5})
	in["alternate-pair"] = RuntimePair(1, 0)
	x, err := Execute(composition, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{0, 5}) {
		t.Fatalf("nested caller continuation/result = %v/%#v", err, x.Collection)
	}
	readSources := map[string]bool{}
	var wrappers []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "indexed_read" {
			readSources[event.Source] = true
		}
		if event.Kind == "definition_enter" && event.Definition == "nested-maximum-prefix" {
			wrappers = append(wrappers, event)
		}
	}
	if len(wrappers) != 2 || wrappers[0].SemanticID == wrappers[1].SemanticID || wrappers[0].Activation == wrappers[1].Activation || !readSources["input:reference"] || !readSources["input:alternate-reference"] {
		t.Fatalf("nested runtime isolation/provenance = %#v/%v", wrappers, readSources)
	}
	(*x.Collection)[0] = 99
	again, err := Execute(composition, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || again.Collection == nil || !reflect.DeepEqual(*again.Collection, []int64{0, 5}) || !reflect.DeepEqual(in["alternate-reference"].sequence, []int64{3, -2, 5}) {
		t.Fatalf("nested repeat/mutation isolation = %v/%#v", err, again.Collection)
	}
}
