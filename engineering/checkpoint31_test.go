package engineering

import (
	"errors"
	"math"
	"math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const (
	fullLowerBound31     = "First compute the number of values in the reference sequence. Then iterate from the pair consisting of the difference of one and one using checked subtraction and that number using lower-bound narrowing in the reference sequence for the candidate. Before each update, continue only when the second component of the accumulated value is greater than the first component of the accumulated value. Return the first component of the accumulated value."
	preparedLowerBound31 = "First compute a copy of the reference sequence. Then compute the number of values in that copy. Then iterate from the pair consisting of the difference of one and one using checked subtraction and that number using lower-bound narrowing in that copy for the candidate. Before each update, continue only when the second component of the accumulated value is greater than the first component of the accumulated value. Return the first component of the accumulated value."
)

func checkpoint31Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, v, p := checkpoint30Config(t)
	c := Context{Inputs: []Input{
		{ID: "reference", Forms: []string{"the reference sequence"}, Type: "sequence<int64>"},
		{ID: "candidate", Forms: []string{"the candidate"}, Type: "int64"},
	}}
	v.Definitions = append(v.Definitions, Definition{
		ID: "full-lower-bound", Result: "int64", BodyFile: "full-lower-bound.txt",
		Participants: []Formal{
			{ID: "search-sequence", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "search-target", Forms: []string{"the supplied target"}, Type: "int64", Access: "read_only"},
		},
	})
	v.Sources["full-lower-bound.txt"] = strings.NewReplacer("the reference sequence", "the supplied sequence", "the candidate", "the supplied target").Replace(fullLowerBound31)
	return c, v, p
}

func compile31(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint31Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func inputs31(values []int64, target int64) map[string]RuntimeValue {
	return map[string]RuntimeValue{"reference": RuntimeSequence(values), "candidate": RuntimeInt(target)}
}

func generalInputs31(values, reference []int64, initial, limit, requested int64) map[string]RuntimeValue {
	in := inputs30(reference, Pair{}, 0)
	in["input"] = RuntimeSequence(values)
	in["initial"] = RuntimeInt(initial)
	in["limit"] = RuntimeInt(limit)
	in["requested-position"] = RuntimeInt(requested)
	return in
}

func run31(t *testing.T, source string, values []int64, target int64) Execution {
	t.Helper()
	x, err := Execute(compile31(t, source, nil), inputs31(values, target), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint31ApprovedFullSequenceSearchAndInitializationOrder(t *testing.T) {
	x := run31(t, fullLowerBound31, []int64{1, 3, 3, 3, 7, 9}, 3)
	if x.Integer == nil || *x.Integer != 1 || !reflect.DeepEqual(positions25(x), []int64{3, 1, 0}) {
		t.Fatalf("full lower bound = %#v reads=%v", x.Integer, positions25(x))
	}
	counts := definitionEvents(x, "integer-count")
	initializerPairs := pathEvents30(x, "pair_construct", "")
	transitionPairs := pathEvents30(x, "pair_construct", "lower-bound.txt")
	if len(counts) != 2 || counts[1].Value == nil || *counts[1].Value != 6 || len(initializerPairs) != 1 || *initializerPairs[0].Pair != (Pair{0, 6}) || !reflect.DeepEqual(func() []Pair {
		var p []Pair
		for _, e := range transitionPairs {
			p = append(p, *e.Pair)
		}
		return p
	}(), []Pair{{0, 3}, {0, 1}, {1, 1}}) {
		t.Fatalf("count/initializer/intervals = %#v/%#v/%#v", counts, initializerPairs, transitionPairs)
	}
	var initializerBind, initialize *TraceEvent
	for i := range x.Trace {
		e := &x.Trace[i]
		if e.Kind == "result_bind" && e.ResultType == "pair<int64,int64>" {
			initializerBind = e
		}
		if e.Kind == "accumulator_initialize" && e.Pair != nil {
			initialize = e
			break
		}
	}
	if initializerBind == nil || initialize == nil || initialize.Step <= initializerBind.Step || initialize.Pair == nil || *initialize.Pair != (Pair{0, 6}) || initialize.Left == nil || initialize.Left.Reference != initializerBind.SemanticID || initialize.Left.ReferenceActivation != initializerBind.Activation || initialize.Left.Source != initializerBind.Source || initialize.Left.SourceActivation != initializerBind.SourceActivation {
		t.Fatalf("initializer bind/create provenance = %#v / %#v", initializerBind, initialize)
	}
	firstGuard := pathEvents30(x, "greater_than", "")[0]
	if firstGuard.Step <= initialize.Step {
		t.Fatal("guard preceded accumulator initialization")
	}

	empty := run31(t, fullLowerBound31, nil, 3)
	if empty.Integer == nil || *empty.Integer != 0 || len(definitionEvents(empty, "integer-count")) != 2 || len(pathEvents30(empty, "pair_construct", "")) != 1 || len(indexedEvents(empty)) != 0 || len(definitionEvents(empty, "lower-bound-body")) != 0 || len(pathEvents30(empty, "greater_than", "")) != 1 {
		t.Fatalf("empty full search = %#v", empty)
	}
	initializations := pathEvents30(empty, "accumulator_initialize", "")
	if len(initializations) != 1 || initializations[0].Pair == nil || *initializations[0].Pair != (Pair{}) {
		t.Fatalf("empty accumulator initialization = %#v", initializations)
	}
}

func TestCheckpoint31Checkpoint30InvocationSpecificProvenance(t *testing.T) {
	x := run31(t, fullLowerBound31, []int64{1, 3, 3, 3, 7, 9}, 3)
	reads := indexedEvents(x)
	replacements := pathEvents30(x, "accumulator_replace", "")
	if len(reads) != 3 || len(replacements) != 3 {
		t.Fatal("unexpected search event counts")
	}
	for i, read := range reads {
		var matches []TraceEvent
		for _, e := range x.Trace {
			if e.Kind == "result_bind" && e.ResultType == "int64" && e.SemanticID == read.Left.Reference && e.Activation == read.Left.ReferenceActivation && e.Source == read.Left.Source && e.SourceActivation == read.Left.SourceActivation && e.Step < read.Step {
				matches = append(matches, e)
			}
		}
		if len(matches) != 1 {
			var sameID []TraceEvent
			for _, e := range x.Trace {
				if e.Kind == "result_bind" && e.SemanticID == read.Left.Reference {
					sameID = append(sameID, e)
				}
			}
			t.Fatalf("read %d midpoint binding matches = %#v operand=%#v same-id=%#v", i, matches, *read.Left, sameID)
		}
		var resultBinds []TraceEvent
		for _, e := range x.Trace {
			if e.Kind == "result_bind" && e.ResultType == "pair<int64,int64>" && e.SemanticID == replacements[i].Target && e.Activation == replacements[i].TargetActivation && e.Pair != nil && replacements[i].Pair != nil && *e.Pair == *replacements[i].Pair {
				resultBinds = append(resultBinds, e)
			}
		}
		if len(resultBinds) != 1 || resultBinds[0].Step >= replacements[i].Step {
			t.Fatalf("replacement %d completed-result link = %#v/%#v", i, replacements[i], resultBinds)
		}
	}
	last := replacements[len(replacements)-1]
	var terminalComponents []TraceEvent
	for _, e := range x.Trace {
		if e.Step > last.Step && e.Origin.Path == "" && (e.Kind == "first_component" || e.Kind == "second_component") {
			terminalComponents = append(terminalComponents, e)
		}
	}
	if len(terminalComponents) < 2 {
		t.Fatalf("terminal guard components = %#v", terminalComponents)
	}
	for _, e := range terminalComponents[:2] {
		if e.Pair == nil || *e.Pair != *last.Pair || e.Source != last.Source || e.SourceActivation != last.SourceActivation {
			t.Fatalf("terminal guard/final replacement = %#v/%#v", e, last)
		}
	}
}

func TestCheckpoint31DerivedBoundaryDuplicateAbsentAndSeededOracle(t *testing.T) {
	cases := []struct {
		values []int64
		target int64
	}{{nil, 0}, {[]int64{5}, 5}, {[]int64{5}, 4}, {[]int64{5}, 6}, {[]int64{2, 2, 2}, 2}, {[]int64{1, 3, 3, 3, 7, 9}, 0}, {[]int64{1, 3, 3, 3, 7, 9}, 10}, {[]int64{math.MinInt64, 0, math.MaxInt64}, math.MinInt64}, {[]int64{math.MinInt64, 0, math.MaxInt64}, math.MaxInt64}}
	rng := rand.New(rand.NewSource(31))
	for i := 0; i < 40; i++ {
		n := rng.Intn(20)
		values := make([]int64, n)
		for j := range values {
			values[j] = int64(rng.Intn(17) - 8)
		}
		sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
		cases = append(cases, struct {
			values []int64
			target int64
		}{values, int64(rng.Intn(21) - 10)})
	}
	for _, tc := range cases {
		x := run31(t, fullLowerBound31, tc.values, tc.target)
		want := linearLowerBound30(tc.values, Pair{0, int64(len(tc.values))}, tc.target)
		if x.Integer == nil || *x.Integer != want {
			t.Fatalf("%v target %d = %#v want %d", tc.values, tc.target, x.Integer, want)
		}
		if len(indexedEvents(x)) > updateBound30(int64(len(tc.values))) {
			t.Fatal("derived search exceeded logarithmic update bound")
		}
	}
}

func TestCheckpoint31PreparedSequenceConsistencyAndBodyReplacement(t *testing.T) {
	check := func(x Execution, want int64, wantLength int) {
		if x.Integer == nil || *x.Integer != want {
			t.Fatalf("prepared result = %#v want %d", x.Integer, want)
		}
		var sequenceBind, countReturn *TraceEvent
		for i := range x.Trace {
			e := &x.Trace[i]
			if e.Kind == "result_bind" && e.ResultType == "sequence<int64>" {
				sequenceBind = e
			}
			if e.Kind == "definition_return" && e.Definition == "integer-count" {
				countReturn = e
			}
		}
		if sequenceBind == nil || countReturn == nil || countReturn.Value == nil || *countReturn.Value != int64(wantLength) {
			t.Fatalf("prepared/count binding = %#v/%#v", sequenceBind, countReturn)
		}
		visits := 0
		for _, e := range x.Trace {
			if e.Kind == "visit" && e.Source == sequenceBind.Source && e.SourceActivation == sequenceBind.SourceActivation {
				visits++
			}
		}
		if visits != wantLength {
			t.Fatalf("count visits = %d want %d", visits, wantLength)
		}
		for _, read := range indexedEvents(x) {
			if read.Source != sequenceBind.Source || read.SourceActivation != sequenceBind.SourceActivation {
				t.Fatalf("search read different sequence: %#v/%#v", read, sequenceBind)
			}
		}
	}
	base := run31(t, preparedLowerBound31, []int64{1, 1, 3, 5}, 3)
	check(base, 2, 4)
	replaced := compile31(t, preparedLowerBound31, func(_ *Context, v *Vocabulary) {
		var copyBody, distinctBody string
		for _, d := range v.Definitions {
			if d.ID == "integer-sequence-copy" {
				copyBody = d.BodyFile
			}
			if d.ID == "stable-integer-collection" {
				distinctBody = d.BodyFile
			}
		}
		v.Sources[copyBody] = v.Sources[distinctBody]
	})
	x, err := Execute(replaced, inputs31([]int64{1, 1, 3, 5}, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	check(x, 1, 3)
}

func TestCheckpoint31GeneralComputedInitializationSchedules(t *testing.T) {
	c, v, p := checkpoint30Config(t)
	compile := func(source string) *Composition {
		d, err := Compile(source, c, v, p)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	repetition := "Iterate from the doubled value of the initial value using advancing. Before each update, continue only when the limit is greater than the accumulated value. Return the final accumulated value."
	x, err := Execute(compile(repetition), generalInputs31(nil, nil, 2, 5, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 5 || len(definitionEvents(x, "integer-double")) != 2 || count24(x, "accumulator_replace") != 1 {
		t.Fatalf("unary repetition initializer = %v/%#v", err, x)
	}
	falseGuard, err := Execute(compile(repetition), generalInputs31(nil, nil, 2, 4, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || *falseGuard.Integer != 4 || len(definitionEvents(falseGuard, "integer-double")) != 2 || count24(falseGuard, "accumulator_replace") != 0 {
		t.Fatalf("false-guard initializer = %v/%#v", err, falseGuard)
	}
	integerAccum := "Accumulate the input values in encounter order, starting from the sum of the initial value and one using checked addition, using running addition. Return the final accumulated value."
	a, err := Execute(compile(integerAccum), generalInputs31([]int64{2, 3}, nil, 4, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || a.Integer == nil || *a.Integer != 10 || len(pathEvents30(a, "checked_addition", "")) != 1 {
		t.Fatalf("integer accumulation initializer = %v/%#v", err, a)
	}
	empty, err := Execute(compile(integerAccum), generalInputs31(nil, nil, 4, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || *empty.Integer != 5 || len(pathEvents30(empty, "checked_addition", "")) != 1 || len(pathEvents30(empty, "accumulator_initialize", "")) != 1 {
		t.Fatalf("empty accumulation initializer = %v/%#v", err, empty)
	}
	pairAccum := "Accumulate the input values in encounter order, starting from the pair consisting of the initial value and the limit, using sum and count. Return the final accumulated value."
	pa, err := Execute(compile(pairAccum), generalInputs31([]int64{2, 3}, nil, 1, 4, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || pa.Pair == nil || *pa.Pair != (Pair{6, 6}) || len(pathEvents30(pa, "pair_construct", "")) != 1 {
		t.Fatalf("pair accumulation initializer = %v/%#v", err, pa)
	}
	post := "Iterate from the sum of the initial value and one using checked addition using advancing. After each update, stop if the accumulated value is greater than the limit. Return the final accumulated value."
	postRun, err := Execute(compile(post), generalInputs31(nil, nil, 1, 2, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || postRun.Integer == nil || *postRun.Integer != 3 || count24(postRun, "accumulator_replace") != 1 {
		t.Fatalf("post-update schedule = %v/%#v", err, postRun)
	}
}

func TestCheckpoint31InitializationFailuresBudgetsPreflightAndDiagnostics(t *testing.T) {
	c, v, p := checkpoint30Config(t)
	compile := func(source string) *Composition {
		d, err := Compile(source, c, v, p)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	overflowSource := "Accumulate the input values in encounter order, starting from the sum of the initial value and one using checked addition, using running addition. Return the final accumulated value."
	overflow, err := Execute(compile(overflowSource), generalInputs31([]int64{1}, nil, math.MaxInt64, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "execution_overflow" || overflow.Integer != nil || len(pathEvents30(overflow, "accumulator_initialize", "")) != 0 || len(definitionEvents(overflow, "running-addition")) != 0 {
		t.Fatalf("overflow initializer = %v/%#v", err, overflow)
	}
	overflowPrefixSource := strings.Replace(overflowSource, "Return the final accumulated value", "Collect each updated accumulated value into a fresh sequence", 1)
	overflowPrefix, prefixErr := Execute(compile(overflowPrefixSource), generalInputs31([]int64{1}, nil, math.MaxInt64, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(prefixErr, &d) || d.Category != "execution_overflow" || overflowPrefix.Collection != nil || count24(overflowPrefix, "insert") != 0 || len(pathEvents30(overflowPrefix, "accumulator_initialize", "")) != 0 {
		t.Fatalf("initializer failure prefix isolation = %v/%#v", prefixErr, overflowPrefix)
	}
	firstFailure := "Accumulate the input values in encounter order, starting from the pair consisting of the value at position the requested position in the reference sequence and the doubled value of the initial value, using sum and count. Return the final accumulated value."
	f, err := Execute(compile(firstFailure), generalInputs31([]int64{1}, []int64{1}, 2, 0, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &d) || d.Category != "execution_bounds" || f.Pair != nil || len(definitionEvents(f, "integer-double")) != 0 || len(pathEvents30(f, "pair_construct", "")) != 0 || len(pathEvents30(f, "accumulator_initialize", "")) != 0 {
		t.Fatalf("first component failure = %v/%#v", err, f)
	}
	secondFailure := "Accumulate the input values in encounter order, starting from the pair consisting of the difference of one and one using checked subtraction and the value at position the requested position in the reference sequence, using sum and count. Return the final accumulated value."
	s, err := Execute(compile(secondFailure), generalInputs31([]int64{1}, []int64{1}, 0, 0, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &d) || d.Category != "execution_bounds" || s.Pair != nil || len(pathEvents30(s, "pair_construct", "")) != 0 || len(pathEvents30(s, "accumulator_initialize", "")) != 0 || len(arithmeticEvents29(s, "checked_subtraction")) != 1 {
		t.Fatalf("second component failure = %v/%#v", err, s)
	}
	success, err := Execute(compile(strings.Replace(secondFailure, "the requested position", "the initial value", 1)), generalInputs31(nil, []int64{7}, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || success.Pair == nil {
		t.Fatalf("independent execution after failure = %v/%#v", err, success.Pair)
	}
	full := run31(t, fullLowerBound31, []int64{1, 3}, 3)
	var initBindStep, initStep uint64
	for _, e := range full.Trace {
		if e.Kind == "result_bind" && e.ResultType == "pair<int64,int64>" {
			initBindStep = e.Step
		}
		if e.Kind == "accumulator_initialize" && e.Pair != nil {
			initStep = e.Step
			break
		}
	}
	if initBindStep == 0 || initStep <= initBindStep {
		t.Fatal("missing initializer budget boundary")
	}
	cut, cutErr := Execute(compile31(t, fullLowerBound31, nil), inputs31([]int64{1, 3}, 3), ExecutionOptions{StepBudget: initStep - 1, Trace: true})
	if !errors.As(cutErr, &d) || d.Category != "execution_budget" || cut.Integer != nil || len(pathEvents30(cut, "pair_construct", "")) != 1 || len(pathEvents30(cut, "accumulator_initialize", "")) != 0 || len(pathEvents30(cut, "greater_than", "")) != 0 {
		t.Fatalf("post-initializer interruption = %v/%#v", cutErr, cut)
	}
	for _, kind := range []string{"initializer", "continuation"} {
		broken := *compile31(t, fullLowerBound31, nil)
		broken.Body = cloneNodeForTest(t, broken.Body)
		marked := false
		visitNodes(broken.Body, func(n *Node) {
			if marked {
				return
			}
			if kind == "initializer" && n.Kind == "construct_pair" && n.Origins[0].Path == "" || kind == "continuation" && n.Kind == "indexed_read" {
				n.Deferred, marked = true, true
			}
		})
		pre, preErr := Execute(&broken, inputs31(nil, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if !marked || !errors.As(preErr, &d) || d.Category != "execution_deferred" || pre.Steps != 0 {
			t.Fatalf("%s whole-tree preflight = %v/%v/%d", kind, marked, preErr, pre.Steps)
		}
	}

	for _, tc := range []struct{ source, category string }{
		{"Iterate from the initial value using lower-bound narrowing in the reference sequence for the candidate. Before each update, continue only when the limit is greater than the accumulated value. Return the final accumulated value.", "type"},
		{"Iterate from the reference sequence using advancing. Before each update, continue only when the limit is greater than the accumulated value. Return the final accumulated value.", "type"},
		{"Iterate from . Before each update, continue only when the limit is greater than the accumulated value. Return the final accumulated value.", "reference"},
		{"Iterate from the accumulated value using advancing. Before each update, continue only when the limit is greater than the accumulated value. Return the final accumulated value.", "reference"},
		{"Iterate from that value using advancing. Before each update, continue only when the limit is greater than the accumulated value. Return the final accumulated value.", "reference"},
	} {
		_, compileErr := Compile(tc.source, c, v, p)
		if !errors.As(compileErr, &d) || d.Category != tc.category {
			t.Fatalf("initializer diagnostic %s = %#v", tc.category, compileErr)
		}
	}
	c.Inputs = append(c.Inputs, Input{ID: "flag", Forms: []string{"the flag"}, Type: "boolean"})
	_, boolErr := Compile(strings.Replace(guardedFinal24, "the initial value", "the flag", 1), c, v, p)
	if !errors.As(boolErr, &d) || d.Category != "type" {
		t.Fatalf("boolean initializer = %#v", boolErr)
	}
	c, v, p = checkpoint30Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "ambiguous-initializer-body", Result: "int64", BodyFile: "ambiguous-initializer.txt", Participants: []Formal{{ID: "input", Forms: []string{"the ambiguous input"}, Type: "int64", Access: "read_only"}}})
	v.Sources["ambiguous-initializer.txt"] = "Return the ambiguous input."
	v.Terms = append(v.Terms, Term{ID: "ambiguous-initializer", Canonical: "the initial value", Forms: []string{"the initial value"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Ambiguity probe.", Realization: &Realization{Kind: "composed", Definition: "ambiguous-initializer-body", Bindings: []Binding{{Formal: "input", Actual: "value"}}}})
	_, ambErr := Compile(guardedFinal24, c, v, p)
	if !errors.As(ambErr, &d) || d.Category != "reference" || len(d.Candidates) != 2 {
		t.Fatalf("initializer ambiguity = %#v", ambErr)
	}
	c31, v31, p31 := checkpoint31Config(t)
	v31.Definitions = append(v31.Definitions, Definition{ID: "escaped-initializer", Result: "int64", BodyFile: "escaped.txt", Participants: []Formal{{ID: "source", Forms: []string{"the local sequence"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "target", Forms: []string{"the local target"}, Type: "int64", Access: "read_only"}}})
	v31.Sources["escaped.txt"] = fullLowerBound31
	library, libraryErr := newDefinitionLibrary(v31, p31)
	if libraryErr == nil {
		libraryErr = library.checkAll()
	}
	if !errors.As(libraryErr, &d) || d.Category != "reference" {
		t.Fatalf("escaped definition-local initializer = %#v context=%#v", libraryErr, c31)
	}
}

func TestCheckpoint31ReusableDefinitionTwiceAndIsolation(t *testing.T) {
	c, v, p := checkpoint31Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "alternate-reference", Forms: []string{"the alternate reference"}, Type: "sequence<int64>"}, Input{ID: "alternate-target", Forms: []string{"the alternate target"}, Type: "int64"})
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "full-lower-bound", Bindings: []Binding{{Formal: "search-target", Actual: "target"}, {Formal: "search-sequence", Actual: "source"}}}
	makeInstance := func(source, target string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{"source": {ID: "input:" + source, Type: "sequence<int64>"}, "target": {ID: "input:" + target, Type: "int64"}}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	first, second := makeInstance("reference", "candidate"), makeInstance("alternate-reference", "alternate-target")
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
			t.Fatalf("reused nested identity %s", id)
		}
	}
	discard := Binder{ID: r.id("discardedSearch"), Type: "int64", Origin: Origin{Kind: "test"}}
	body, err := r.consumeResult(first, discard, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	firstValues, secondValues := []int64{1, 3, 3}, []int64{2, 4, 6, 8}
	in := inputs31(firstValues, 3)
	in["alternate-reference"] = RuntimeSequence(secondValues)
	in["alternate-target"] = RuntimeInt(7)
	x, err := Execute(&Composition{Body: body, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 3 {
		t.Fatalf("nested reusable search = %v/%#v", err, x.Integer)
	}
	if !reflect.DeepEqual(firstValues, []int64{1, 3, 3}) || !reflect.DeepEqual(secondValues, []int64{2, 4, 6, 8}) {
		t.Fatal("nested search mutated inputs")
	}
	counts := definitionEvents(x, "integer-count")
	var returns []int64
	for _, e := range counts {
		if e.Kind == "definition_return" && e.Value != nil {
			returns = append(returns, *e.Value)
		}
	}
	if !reflect.DeepEqual(returns, []int64{3, 4}) {
		t.Fatalf("independent counts = %v", returns)
	}
	visitsBySource := map[string]int{}
	for _, e := range x.Trace {
		if e.Kind == "visit" {
			visitsBySource[e.Source]++
		}
	}
	if visitsBySource["input:reference"] != 3 || visitsBySource["input:alternate-reference"] != 4 {
		t.Fatalf("count/search source isolation = %v", visitsBySource)
	}
	wrappers := definitionEvents(x, "full-lower-bound")
	if len(wrappers) != 4 || wrappers[0].SemanticID == wrappers[2].SemanticID || wrappers[0].Activation == wrappers[2].Activation {
		t.Fatalf("wrapper isolation = %#v", wrappers)
	}
	again := run31(t, fullLowerBound31, []int64{1, 3, 3}, 3)
	if again.Integer == nil || *again.Integer != 1 {
		t.Fatalf("independent repeated run = %#v", again.Integer)
	}
}
