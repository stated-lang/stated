package engineering

import (
	"errors"
	"math"
	"math/big"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

const (
	halvedBody29        = "Return the quotient of the input value and the sum of one and one using checked addition using checked division."
	midpointBody29      = "Return the sum of the lower bound and the halved value of the difference of the upper bound and the lower bound using checked subtraction using checked addition."
	halvingCollection29 = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the halved value of that value before appending it."
)

func checkpoint29Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint28Config(t, true)
	v.Definitions = append(v.Definitions,
		Definition{ID: "integer-half", Result: "int64", BodyFile: "half.txt", Participants: []Formal{{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}},
		Definition{ID: "integer-midpoint", Result: "int64", BodyFile: "midpoint.txt", Participants: []Formal{{ID: "lower", Forms: []string{"the lower bound"}, Type: "int64", Access: "read_only"}, {ID: "upper", Forms: []string{"the upper bound"}, Type: "int64", Access: "read_only"}}},
	)
	v.Terms = append(v.Terms, Term{ID: "halved-value", Canonical: "the halved value of", Forms: []string{"the halved value of"}, ResultForms: []string{"that halved result"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply the authored halving definition.", Realization: &Realization{Kind: "composed", Definition: "integer-half", Bindings: []Binding{{Formal: "input", Actual: "value"}}}})
	v.Sources["half.txt"] = halvedBody29
	v.Sources["midpoint.txt"] = midpointBody29
	return c, v, p
}

func compile29(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint29Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func instance29(t *testing.T, c Context, v Vocabulary, p Profile, definition string, actuals map[string]Reference, bindings []Binding) *Composition {
	t.Helper()
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	n, err := r.instantiate(Realization{Kind: "composed", Definition: definition, Bindings: bindings}, actuals, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	return &Composition{Body: n, Inputs: c.Inputs}
}

func binary29(t *testing.T, body string, left, right int64) (Execution, error) {
	t.Helper()
	c, v, p := checkpoint29Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "binary-case", Result: "int64", BodyFile: "binary-case.txt", Participants: []Formal{{ID: "left", Forms: []string{"the left value"}, Type: "int64", Access: "read_only"}, {ID: "right", Forms: []string{"the right value"}, Type: "int64", Access: "read_only"}}})
	v.Sources["binary-case.txt"] = body
	d := instance29(t, c, v, p, "binary-case", map[string]Reference{"left": {ID: "input:threshold", Type: "int64"}, "right": {ID: "input:cutoff", Type: "int64"}}, []Binding{{Formal: "left", Actual: "left"}, {Formal: "right", Actual: "right"}})
	return Execute(d, conditionalInputs27(nil, nil, left, right), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
}

func arithmeticEvents29(x Execution, kind string) []TraceEvent {
	var out []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == kind {
			out = append(out, event)
		}
	}
	return out
}

func TestCheckpoint29CheckedSubtractionBoundariesAndOracle(t *testing.T) {
	body := "Return the difference of the left value and the right value using checked subtraction."
	cases := []struct {
		left, right int64
		want        int64
		failure     bool
	}{{math.MinInt64, math.MinInt64, 0, false}, {math.MaxInt64, math.MaxInt64, 0, false}, {0, math.MinInt64, 0, true}, {math.MinInt64, 1, 0, true}, {math.MaxInt64, -1, 0, true}, {-7, 5, -12, false}, {7, -5, 12, false}}
	for _, tc := range cases {
		x, err := binary29(t, body, tc.left, tc.right)
		var diagnostic *Diagnostic
		if tc.failure {
			if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Integer != nil || len(arithmeticEvents29(x, "checked_subtraction")) != 0 {
				t.Fatalf("%d - %d = %v/%#v", tc.left, tc.right, err, x.Integer)
			}
			continue
		}
		if err != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("%d - %d = %v/%#v want %d", tc.left, tc.right, err, x.Integer, tc.want)
		}
		events := arithmeticEvents29(x, "checked_subtraction")
		if len(events) != 1 || events[0].Left == nil || events[0].Right == nil || events[0].Left.Value != tc.left || events[0].Right.Value != tc.right || events[0].Value == nil || *events[0].Value != tc.want {
			t.Fatalf("subtraction trace %#v", events)
		}
	}

	rng := rand.New(rand.NewSource(29))
	for i := 0; i < 40; i++ {
		a, b := int64(rng.Uint64()), int64(rng.Uint64())
		wantBig := new(big.Int).Sub(big.NewInt(a), big.NewInt(b))
		x, err := binary29(t, body, a, b)
		if wantBig.IsInt64() {
			if err != nil || x.Integer == nil || *x.Integer != wantBig.Int64() {
				t.Fatalf("seeded subtraction %d - %d = %v/%#v want %s", a, b, err, x.Integer, wantBig)
			}
		} else {
			var diagnostic *Diagnostic
			if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" {
				t.Fatalf("seeded subtraction overflow %d - %d = %v", a, b, err)
			}
		}
	}
}

func TestCheckpoint29CheckedDivisionBoundariesAndOracle(t *testing.T) {
	body := "Return the quotient of the left value and the right value using checked division."
	cases := []struct {
		left, right int64
		want        int64
		category    string
	}{{7, 3, 2, ""}, {-7, 3, -2, ""}, {7, -3, -2, ""}, {-7, -3, 2, ""}, {0, 3, 0, ""}, {1, 0, 0, "execution_division_by_zero"}, {math.MinInt64, 1, math.MinInt64, ""}, {math.MinInt64, -1, 0, "execution_overflow"}, {math.MinInt64, math.MinInt64, 1, ""}}
	for _, tc := range cases {
		x, err := binary29(t, body, tc.left, tc.right)
		if tc.category != "" {
			var diagnostic *Diagnostic
			if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category || x.Integer != nil || len(arithmeticEvents29(x, "checked_division")) != 0 {
				t.Fatalf("%d / %d = %v/%#v", tc.left, tc.right, err, x.Integer)
			}
			continue
		}
		if err != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("%d / %d = %v/%#v want %d", tc.left, tc.right, err, x.Integer, tc.want)
		}
	}
	rng := rand.New(rand.NewSource(2901))
	for i := 0; i < 40; i++ {
		a, b := int64(rng.Uint64()), int64(rng.Uint64())
		if b == 0 || a == math.MinInt64 && b == -1 {
			b = 1
		}
		want := new(big.Int).Quo(big.NewInt(a), big.NewInt(b)).Int64()
		x, err := binary29(t, body, a, b)
		if err != nil || x.Integer == nil || *x.Integer != want {
			t.Fatalf("seeded division %d / %d = %v/%#v want %d", a, b, err, x.Integer, want)
		}
	}
}

func TestCheckpoint29SourceDefinedHalvingAndMidpoint(t *testing.T) {
	d := compile29(t, halvingCollection29, nil)
	x, err := Execute(d, conditionalInputs27([]int64{-5, -4, -1, 0, 1, 4, 5}, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{-2, -2, 0, 0, 0, 2, 2}) || len(arithmeticEvents29(x, "checked_division")) != 7 || count24(x, "checked_addition") != 7 {
		t.Fatalf("halving = %v/%#v additions=%d divisions=%d", err, x.Collection, count24(x, "checked_addition"), len(arithmeticEvents29(x, "checked_division")))
	}

	c, v, p := checkpoint29Config(t)
	d = instance29(t, c, v, p, "integer-midpoint", map[string]Reference{"lower": {ID: "input:threshold", Type: "int64"}, "upper": {ID: "input:cutoff", Type: "int64"}}, []Binding{{Formal: "lower", Actual: "lower"}, {Formal: "upper", Actual: "upper"}})
	cases := []struct{ lower, upper, want int64 }{{0, 10, 5}, {0, 9, 4}, {7, 8, 7}, {5, 5, 5}, {-5, 0, -3}, {math.MaxInt64 - 4, math.MaxInt64, math.MaxInt64 - 2}}
	for _, tc := range cases {
		x, err = Execute(d, conditionalInputs27(nil, nil, tc.lower, tc.upper), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Integer == nil || *x.Integer != tc.want || tc.lower < tc.upper && (*x.Integer < tc.lower || *x.Integer >= tc.upper) {
			t.Fatalf("midpoint (%d,%d) = %v/%#v", tc.lower, tc.upper, err, x.Integer)
		}
		order := []string{}
		for _, event := range x.Trace {
			if event.Kind == "checked_subtraction" || event.Kind == "checked_division" || event.Kind == "checked_addition" {
				order = append(order, event.Kind)
			}
		}
		if !reflect.DeepEqual(order, []string{"checked_subtraction", "checked_addition", "checked_division", "checked_addition"}) {
			t.Fatalf("midpoint arithmetic order %v", order)
		}
		division := arithmeticEvents29(x, "checked_division")[0]
		finalAddition := arithmeticEvents29(x, "checked_addition")[1]
		if division.Left == nil || division.Right == nil || division.Left.Source == "" || division.Right.Source == "" || finalAddition.Right == nil || finalAddition.Right.Source == "" || finalAddition.Right.SourceActivation == 0 {
			t.Fatalf("arithmetic operand provenance division=%#v addition=%#v", division, finalAddition)
		}
	}
	overflow, runErr := Execute(d, conditionalInputs27(nil, nil, math.MinInt64, math.MaxInt64), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_overflow" || overflow.Integer != nil || len(arithmeticEvents29(overflow, "checked_division")) != 0 {
		t.Fatalf("wide midpoint = %v/%#v", runErr, overflow.Integer)
	}
}

func TestCheckpoint29SourceDerivedReplacementAndIndependentInstances(t *testing.T) {
	c, v, p := checkpoint29Config(t)
	makeMidpoint := func(vv Vocabulary) *Composition {
		return instance29(t, c, vv, p, "integer-midpoint", map[string]Reference{"lower": {ID: "input:threshold", Type: "int64"}, "upper": {ID: "input:cutoff", Type: "int64"}}, []Binding{{Formal: "lower", Actual: "lower"}, {Formal: "upper", Actual: "upper"}})
	}
	original := makeMidpoint(v)
	replacedVocabulary := v
	replacedVocabulary.Sources = map[string]string{}
	for key, value := range v.Sources {
		replacedVocabulary.Sources[key] = value
	}
	replacedVocabulary.Sources["half.txt"] = "Return the input value."
	replaced := makeMidpoint(replacedVocabulary)
	for _, tc := range []struct {
		d    *Composition
		want int64
		divs int
	}{{original, 5, 1}, {replaced, 10, 0}, {original, 5, 1}} {
		x, err := Execute(tc.d, conditionalInputs27(nil, nil, 0, 10), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Integer == nil || *x.Integer != tc.want || len(arithmeticEvents29(x, "checked_division")) != tc.divs {
			t.Fatalf("replacement = %v/%#v divisions=%d", err, x.Integer, len(arithmeticEvents29(x, "checked_division")))
		}
	}
	if original.Body == replaced.Body {
		t.Fatal("independent ordinary instances share root")
	}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "integer-midpoint", Bindings: []Binding{{Formal: "lower", Actual: "lower"}, {Formal: "upper", Actual: "upper"}}}
	actuals := map[string]Reference{"lower": {ID: "input:threshold", Type: "int64"}, "upper": {ID: "input:cutoff", Type: "int64"}}
	first, err := r.instantiate(realization, actuals, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.instantiate(realization, actuals, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	firstIDs := map[string]bool{}
	visitNodes(first, func(n *Node) {
		if n.ID != "" {
			firstIDs[n.ID] = true
		}
		if n.Binder != nil {
			firstIDs[n.Binder.ID] = true
		}
	})
	visitNodes(second, func(n *Node) {
		if n.ID != "" && firstIDs[n.ID] {
			t.Fatalf("midpoint instances share node %s", n.ID)
		}
		if n.Binder != nil && firstIDs[n.Binder.ID] {
			t.Fatalf("midpoint instances share binder %s", n.Binder.ID)
		}
	})
}

func TestCheckpoint29Checkpoint28Repairs(t *testing.T) {
	// Baseline source and commit: conditionalInteger at checkpoint-26 c51cd7d.
	d := compile14(t, conditionalInteger)
	full, err := Execute(d, conditionalInputs([]int64{4, 7, 4}, nil, 5, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || full.Integer == nil || *full.Integer != 3 {
		t.Fatal(err)
	}
	if full.Steps != 15 {
		t.Fatalf("checkpoint-26 c51cd7d reference conditional steps = %d", full.Steps)
	}
	adjacentFailure, budgetErr := Execute(d, conditionalInputs([]int64{4, 7, 4}, nil, 5, 3), ExecutionOptions{StepBudget: 14, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(budgetErr, &diagnostic) || diagnostic.Category != "execution_budget" || adjacentFailure.Integer != nil {
		t.Fatalf("checkpoint-26 adjacent failure = %v/%#v", budgetErr, adjacentFailure.Integer)
	}
	adjacentSuccess, budgetErr := Execute(d, conditionalInputs([]int64{4, 7, 4}, nil, 5, 3), ExecutionOptions{StepBudget: 15, Trace: true})
	if budgetErr != nil || adjacentSuccess.Integer == nil || *adjacentSuccess.Integer != 3 || adjacentSuccess.Steps != 15 {
		t.Fatalf("checkpoint-26 adjacent success = %v/%#v steps=%d", budgetErr, adjacentSuccess.Integer, adjacentSuccess.Steps)
	}

	prepared := run28(t, indexedMaxPrefix27, true, []int64{-3, 7, 4, 8, 7}, Pair{0, -5})
	reads := map[string]map[uint64]bool{}
	for _, read := range indexedEvents(prepared) {
		if reads[read.SemanticID] == nil {
			reads[read.SemanticID] = map[uint64]bool{}
		}
		reads[read.SemanticID][read.Activation] = true
	}
	selectedPrepared := 0
	for _, event := range prepared.Trace {
		if event.Kind == "pair_construct" && event.Right != nil && event.Right.Source != "" {
			if activations, ok := reads[event.Right.Source]; ok && activations[event.Right.SourceActivation] {
				selectedPrepared++
			}
		}
	}
	if selectedPrepared != 3 {
		t.Fatalf("selected prepared pair operands = %d", selectedPrepared)
	}

	c, v, p := checkpoint28Config(t, true)
	c.Inputs = append(c.Inputs, Input{ID: "overlap", Forms: []string{"the count of the input"}, Type: "int64"})
	for i := range v.Terms {
		if v.Terms[i].ID == "sequence-number" {
			v.Terms[i].Forms = append(v.Terms[i].Forms, "the count of")
		}
	}
	_, err = Compile("First compute the count of the input. Then "+conditionalInteger, c, v, p)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) != 2 {
		t.Fatalf("scalar/concept preparation ambiguity = %#v", err)
	}
	candidateIDs := []string{diagnostic.Candidates[0].ID, diagnostic.Candidates[1].ID}
	if !reflect.DeepEqual(candidateIDs, []string{"sequence-number", "overlap"}) {
		t.Fatalf("scalar/concept candidates = %v", candidateIDs)
	}
}

func TestCheckpoint29CompositionPlacementFailuresReuseAndBudgets(t *testing.T) {
	// Conditional selection, eager versus local preparation, and authored reuse.
	c, v, p := checkpoint29Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "placement", Result: "int64", BodyFile: "placement.txt", Participants: []Formal{{ID: "left", Forms: []string{"the left value"}, Type: "int64", Access: "read_only"}, {ID: "right", Forms: []string{"the right value"}, Type: "int64", Access: "read_only"}}})
	runBody := func(body string, left, right int64) (Execution, error) {
		vv := v
		vv.Sources = map[string]string{}
		for key, value := range v.Sources {
			vv.Sources[key] = value
		}
		vv.Sources["placement.txt"] = body
		d := instance29(t, c, vv, p, "placement", map[string]Reference{"left": {ID: "input:threshold", Type: "int64"}, "right": {ID: "input:cutoff", Type: "int64"}}, []Binding{{Formal: "left", Actual: "left"}, {Formal: "right", Actual: "right"}})
		return Execute(d, conditionalInputs27(nil, nil, left, right), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	}
	skipped, err := runBody("If the left value is greater than the right value, Return the left value. Otherwise, Return the quotient of one and the difference of the right value and the right value using checked subtraction using checked division.", 2, 1)
	if err != nil || skipped.Integer == nil || *skipped.Integer != 2 || len(arithmeticEvents29(skipped, "checked_division")) != 0 {
		t.Fatalf("skipped division = %v/%#v", err, skipped.Integer)
	}
	_, err = runBody("If the left value is greater than the right value, Return the left value. Otherwise, Return the quotient of one and the difference of the right value and the right value using checked subtraction using checked division.", 1, 2)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_division_by_zero" {
		t.Fatalf("selected division = %#v", err)
	}
	_, err = runBody("First compute the quotient of one and the difference of the right value and the right value using checked subtraction using checked division. Then Return the left value.", 2, 1)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_division_by_zero" {
		t.Fatalf("eager division = %#v", err)
	}
	local, err := runBody("If the left value is greater than the right value, Return the left value. Otherwise, First compute the quotient of one and the difference of the right value and the right value using checked subtraction using checked division. Then Return that computed value.", 2, 1)
	if err != nil || local.Integer == nil || *local.Integer != 2 {
		t.Fatalf("local preparation = %v/%#v", err, local.Integer)
	}
	reused, err := runBody("First compute the quotient of the left value and the right value using checked division. Then Return the sum of that computed value and that computed value using checked addition.", 9, 2)
	if err != nil || reused.Integer == nil || *reused.Integer != 8 || len(arithmeticEvents29(reused, "checked_division")) != 1 {
		t.Fatalf("prepared reuse = %v/%#v", err, reused.Integer)
	}
	inline, err := runBody("Return the sum of the quotient of the left value and the right value using checked division and the quotient of the left value and the right value using checked division using checked addition.", 9, 2)
	if err != nil || inline.Integer == nil || *inline.Integer != 8 || len(arithmeticEvents29(inline, "checked_division")) != 2 {
		t.Fatalf("inline divisions = %v/%#v", err, inline.Integer)
	}
	guarded, err := runBody("If the difference of the left value and the right value using checked subtraction is greater than the quotient of the left value and the right value using checked division, Return the left value. Otherwise, Return the right value.", 9, 2)
	if err != nil || guarded.Integer == nil || *guarded.Integer != 9 || len(arithmeticEvents29(guarded, "checked_subtraction")) != 1 || len(arithmeticEvents29(guarded, "checked_division")) != 1 || count24(guarded, "greater_than") != 1 {
		t.Fatalf("conditional operands = %v/%#v", err, guarded.Integer)
	}

	// Both operands complete before validation; the extra validation charge can
	// stop execution before a successful arithmetic event is published.
	full, err := binary29(t, "Return the difference of the left value and the right value using checked subtraction.", 9, 2)
	if err != nil {
		t.Fatal(err)
	}
	event := arithmeticEvents29(full, "checked_subtraction")[0]
	doc := func() *Composition {
		cc, vv, pp := checkpoint29Config(t)
		vv.Definitions = append(vv.Definitions, Definition{ID: "budget-case", Result: "int64", BodyFile: "budget.txt", Participants: []Formal{{ID: "left", Forms: []string{"the left value"}, Type: "int64", Access: "read_only"}, {ID: "right", Forms: []string{"the right value"}, Type: "int64", Access: "read_only"}}})
		vv.Sources["budget.txt"] = "Return the difference of the left value and the right value using checked subtraction."
		return instance29(t, cc, vv, pp, "budget-case", map[string]Reference{"left": {ID: "input:threshold", Type: "int64"}, "right": {ID: "input:cutoff", Type: "int64"}}, []Binding{{Formal: "left", Actual: "left"}, {Formal: "right", Actual: "right"}})
	}()
	cut, cutErr := Execute(doc, conditionalInputs27(nil, nil, 9, 2), ExecutionOptions{StepBudget: event.Step - 1, Trace: true})
	if !errors.As(cutErr, &diagnostic) || diagnostic.Category != "execution_budget" || len(arithmeticEvents29(cut, "checked_subtraction")) != 0 || cut.Integer != nil {
		t.Fatalf("arithmetic budget = %v/%#v", cutErr, cut)
	}
	clean, err := Execute(doc, conditionalInputs27(nil, nil, 9, 2), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || clean.Integer == nil || *clean.Integer != 7 {
		t.Fatalf("later execution = %v/%#v", err, clean.Integer)
	}
	broken := *doc
	broken.Body = cloneNodeForTest(t, doc.Body)
	marked := false
	visitNodes(broken.Body, func(n *Node) {
		if !marked && n.Kind == "checked_subtract_value" {
			n.Deferred, marked = true, true
		}
	})
	preflight, preflightErr := Execute(&broken, conditionalInputs27(nil, nil, 9, 2), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(preflightErr, &diagnostic) || diagnostic.Category != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("arithmetic whole-tree preflight = %v steps=%d", preflightErr, preflight.Steps)
	}
}

func TestCheckpoint29ObservationPairAndOperandDefinitionOrder(t *testing.T) {
	// Repetition and accumulation observations use the same bounded scalar tree.
	repetitionSource := strings.Replace(indexedMaxValue27, "the second component of the accumulated value", "the quotient of the second component of the accumulated value and one using checked division", 1)
	repeated, err := Execute(compile29(t, repetitionSource, nil), inputs26([]int64{8}, Pair{0, 0}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || repeated.Integer == nil || *repeated.Integer != 8 || len(arithmeticEvents29(repeated, "checked_division")) != 1 {
		t.Fatalf("repetition observation = %v/%#v", err, repeated.Integer)
	}
	accumulationSource := "Accumulate the input values in encounter order, starting from the initial pair, using sum and count. Return the quotient of the first component of the accumulated value and one using checked division."
	accumulated := run20(t, compile20(t, accumulationSource, nil), []int64{3, 4}, Pair{0, 0})
	if accumulated.Integer == nil || *accumulated.Integer != 7 || len(arithmeticEvents29(accumulated, "checked_division")) != 1 {
		t.Fatalf("accumulation observation = %#v", accumulated.Integer)
	}

	// Subtraction and division compose as pair components. A failed second
	// component publishes neither a pair nor the enclosing state replacement.
	c, v, p := checkpoint29Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "pair-case", Result: "pair<int64,int64>", BodyFile: "pair-case.txt", Participants: []Formal{{ID: "left", Forms: []string{"the left value"}, Type: "int64", Access: "read_only"}, {ID: "right", Forms: []string{"the right value"}, Type: "int64", Access: "read_only"}}})
	v.Sources["pair-case.txt"] = "Return the pair consisting of the difference of the left value and the right value using checked subtraction and the quotient of the left value and the right value using checked division."
	pairDoc := instance29(t, c, v, p, "pair-case", map[string]Reference{"left": {ID: "input:threshold", Type: "int64"}, "right": {ID: "input:cutoff", Type: "int64"}}, []Binding{{Formal: "left", Actual: "left"}, {Formal: "right", Actual: "right"}})
	pairResult, err := Execute(pairDoc, conditionalInputs27(nil, nil, 9, 2), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || pairResult.Pair == nil || *pairResult.Pair != (Pair{7, 4}) || count24(pairResult, "pair_construct") != 1 {
		t.Fatalf("arithmetic pair = %v/%#v", err, pairResult.Pair)
	}
	v.Sources["indexed-maximum.txt"] = "Return the pair consisting of the difference of the first component of the input pair and one using checked subtraction and the quotient of one and the difference of the first component of the input pair and the first component of the input pair using checked subtraction using checked division."
	failingTransition := compile29(t, indexedMaxPrefix27, func(_ *Context, vv *Vocabulary) { vv.Sources["indexed-maximum.txt"] = v.Sources["indexed-maximum.txt"] })
	failed, runErr := Execute(failingTransition, inputs26([]int64{4}, Pair{0, 0}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_division_by_zero" || failed.Collection != nil || count24(failed, "pair_construct") != 0 || count24(failed, "accumulator_replace") != 0 || len(arithmeticEvents29(failed, "checked_subtraction")) != 2 {
		t.Fatalf("failed pair transition = %v pairs=%d replacements=%d", runErr, count24(failed, "pair_construct"), count24(failed, "accumulator_replace"))
	}

	// Distinct authored definitions prove left-to-right completion and suppression.
	c, v, p = checkpoint29Config(t)
	v.Definitions = append(v.Definitions,
		Definition{ID: "left-operand", Result: "int64", BodyFile: "left-operand.txt", Participants: []Formal{{ID: "input", Forms: []string{"the left operand input"}, Type: "int64", Access: "read_only"}}},
		Definition{ID: "right-operand", Result: "int64", BodyFile: "right-operand.txt", Participants: []Formal{{ID: "input", Forms: []string{"the right operand input"}, Type: "int64", Access: "read_only"}}},
		Definition{ID: "ordered-arithmetic", Result: "int64", BodyFile: "ordered-arithmetic.txt", Participants: []Formal{{ID: "left", Forms: []string{"the left value"}, Type: "int64", Access: "read_only"}, {ID: "right", Forms: []string{"the right value"}, Type: "int64", Access: "read_only"}}},
	)
	v.Terms = append(v.Terms,
		Term{ID: "left-operand-term", Canonical: "the left marked value of", Forms: []string{"the left marked value of"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply the left operand definition.", Realization: &Realization{Kind: "composed", Definition: "left-operand", Bindings: []Binding{{Formal: "input", Actual: "value"}}}},
		Term{ID: "right-operand-term", Canonical: "the right marked value of", Forms: []string{"the right marked value of"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply the right operand definition.", Realization: &Realization{Kind: "composed", Definition: "right-operand", Bindings: []Binding{{Formal: "input", Actual: "value"}}}},
	)
	v.Sources["left-operand.txt"], v.Sources["right-operand.txt"] = "Return the left operand input.", "Return the right operand input."
	v.Sources["ordered-arithmetic.txt"] = "Return the difference of the left marked value of the left value and the right marked value of the right value using checked subtraction."
	ordered := instance29(t, c, v, p, "ordered-arithmetic", map[string]Reference{"left": {ID: "input:threshold", Type: "int64"}, "right": {ID: "input:cutoff", Type: "int64"}}, []Binding{{Formal: "left", Actual: "left"}, {Formal: "right", Actual: "right"}})
	orderedResult, err := Execute(ordered, conditionalInputs27(nil, nil, 9, 2), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || orderedResult.Integer == nil || *orderedResult.Integer != 7 || !reflect.DeepEqual(selectedDefinitionOrder(orderedResult, "left-operand", "right-operand"), []string{"left-operand", "right-operand"}) {
		t.Fatalf("operand definition order = %v/%#v/%v", err, orderedResult.Integer, selectedDefinitionOrder(orderedResult, "left-operand", "right-operand"))
	}
	v.Sources["left-operand.txt"] = "Return the quotient of one and the difference of the left operand input and the left operand input using checked subtraction using checked division."
	failingLeft := instance29(t, c, v, p, "ordered-arithmetic", map[string]Reference{"left": {ID: "input:threshold", Type: "int64"}, "right": {ID: "input:cutoff", Type: "int64"}}, []Binding{{Formal: "left", Actual: "left"}, {Formal: "right", Actual: "right"}})
	suppressed, runErr := Execute(failingLeft, conditionalInputs27(nil, nil, 9, 2), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_division_by_zero" || len(definitionEvents(suppressed, "right-operand")) != 0 || len(arithmeticEvents29(suppressed, "checked_subtraction")) != 1 {
		t.Fatalf("failed-left suppression = %v right=%v", runErr, definitionEvents(suppressed, "right-operand"))
	}
}

func TestCheckpoint29DiagnosticsAndMetadataRename(t *testing.T) {
	for _, tc := range []struct{ body, category string }{
		{"Return the difference of the missing value and one using checked subtraction.", "reference"},
		{"Return the difference of the input value and one.", "syntax"},
		{"Return the quotient of the input value and one using checked division trailing.", "syntax"},
	} {
		c, v, p := checkpoint29Config(t)
		v.Sources["half.txt"] = tc.body
		_, err := Compile(halvingCollection29, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category {
			t.Fatalf("diagnostic %q = %#v", tc.body, err)
		}
	}
	c, v, p := checkpoint29Config(t)
	typeSource := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the quotient of that value and the reference sequence using checked division before appending it."
	_, err := Compile(typeSource, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "type" {
		t.Fatalf("division operand type = %#v", err)
	}
	v.Terms[len(v.Terms)-1].Canonical = "the bisected value of"
	v.Terms[len(v.Terms)-1].Forms = []string{"the bisected value of"}
	v.Sources["midpoint.txt"] = strings.Replace(midpointBody29, "the halved value of", "the bisected value of", 1)
	d := instance29(t, c, v, p, "integer-midpoint", map[string]Reference{"lower": {ID: "input:threshold", Type: "int64"}, "upper": {ID: "input:cutoff", Type: "int64"}}, []Binding{{Formal: "lower", Actual: "lower"}, {Formal: "upper", Actual: "upper"}})
	x, err := Execute(d, conditionalInputs27(nil, nil, 0, 10), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 5 {
		t.Fatalf("metadata rename = %v/%#v", err, x.Integer)
	}
}
