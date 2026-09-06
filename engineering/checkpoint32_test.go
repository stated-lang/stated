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
	directLowerBound32   = "First compute the length of the reference sequence. Then iterate from the pair consisting of the difference of one and one using checked subtraction and that computed value using lower-bound narrowing in the reference sequence for the candidate. Before each update, continue only when the second component of the accumulated value is greater than the first component of the accumulated value. Return the first component of the accumulated value."
	preparedLowerBound32 = "First compute a copy of the reference sequence. Then compute the length of that copy. Then iterate from the pair consisting of the difference of one and one using checked subtraction and that computed value using lower-bound narrowing in that copy for the candidate. Before each update, continue only when the second component of the accumulated value is greater than the first component of the accumulated value. Return the first component of the accumulated value."
)

func checkpoint32Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint31Config(t)
	v.Definitions = append(v.Definitions,
		Definition{ID: "direct-full-lower-bound", Result: "int64", BodyFile: "direct-full-lower-bound.txt", Participants: []Formal{
			{ID: "search-sequence", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "search-target", Forms: []string{"the supplied target"}, Type: "int64", Access: "read_only"},
		}},
		Definition{ID: "sequence-length-wrapper", Result: "int64", BodyFile: "sequence-length-wrapper.txt", Participants: []Formal{
			{ID: "source", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"},
		}},
	)
	v.Sources["direct-full-lower-bound.txt"] = strings.NewReplacer("the reference sequence", "the supplied sequence", "the candidate", "the supplied target").Replace(directLowerBound32)
	v.Sources["sequence-length-wrapper.txt"] = "Return the length of the supplied sequence."
	return c, v, p
}

func compile32(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint32Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func run32(t *testing.T, source string, values []int64, target int64) Execution {
	t.Helper()
	x, err := Execute(compile32(t, source, nil), inputs31(values, target), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func lengthEvents32(x Execution) []TraceEvent {
	var out []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "sequence_length" {
			out = append(out, event)
		}
	}
	return out
}

func intervals32(x Execution) []Pair {
	var out []Pair
	for _, event := range pathEvents30(x, "pair_construct", "lower-bound.txt") {
		out = append(out, *event.Pair)
	}
	return out
}

func TestCheckpoint32ApprovedDirectLengthSearch(t *testing.T) {
	x := run32(t, directLowerBound32, []int64{1, 3, 3, 3, 7, 9}, 3)
	lengths := lengthEvents32(x)
	initializers := pathEvents30(x, "pair_construct", "")
	if x.Integer == nil || *x.Integer != 1 || len(lengths) != 1 || lengths[0].Value == nil || *lengths[0].Value != 6 || lengths[0].Length == nil || *lengths[0].Length != 6 || lengths[0].Source != "input:reference" || lengths[0].SourceActivation != 0 {
		t.Fatalf("result/length = %#v/%#v", x.Integer, lengths)
	}
	if len(initializers) != 1 || initializers[0].Pair == nil || *initializers[0].Pair != (Pair{0, 6}) || !reflect.DeepEqual(intervals32(x), []Pair{{0, 3}, {0, 1}, {1, 1}}) || !reflect.DeepEqual(positions25(x), []int64{3, 1, 0}) {
		t.Fatalf("initializer/intervals/reads = %#v/%v/%v", initializers, intervals32(x), positions25(x))
	}
	if len(definitionEvents(x, "integer-count")) != 0 {
		t.Fatal("direct length invoked count definition")
	}
	for _, event := range x.Trace {
		if event.Kind == "visit" {
			t.Fatalf("direct search traversed sequence: %#v", event)
		}
	}
	// Existing binding provenance carries the observation into the pair and the
	// completed pair into accumulator creation.
	var lengthBind *TraceEvent
	for i := range x.Trace {
		e := &x.Trace[i]
		if e.Kind == "result_bind" && e.ResultType == "int64" && e.Source == lengths[0].SemanticID && e.SourceActivation == lengths[0].Activation {
			lengthBind = e
			break
		}
	}
	if lengthBind == nil || initializers[0].Right == nil || initializers[0].Right.Source != lengths[0].SemanticID || initializers[0].Right.SourceActivation != lengths[0].Activation {
		t.Fatalf("length consumer provenance = %#v/%#v", lengthBind, initializers[0])
	}

	empty := run32(t, directLowerBound32, nil, 3)
	if empty.Integer == nil || *empty.Integer != 0 || len(lengthEvents32(empty)) != 1 || *lengthEvents32(empty)[0].Value != 0 || len(pathEvents30(empty, "pair_construct", "")) != 1 || *pathEvents30(empty, "pair_construct", "")[0].Pair != (Pair{}) || len(pathEvents30(empty, "greater_than", "")) != 1 || len(intervals32(empty)) != 0 || len(indexedEvents(empty)) != 0 {
		t.Fatalf("empty search = %#v", empty)
	}
}

func TestCheckpoint32OracleAndLogarithmicOperationCounts(t *testing.T) {
	cases := []struct {
		values []int64
		target int64
	}{{nil, 0}, {[]int64{5}, 5}, {[]int64{5}, 4}, {[]int64{5}, 6}, {[]int64{2, 2, 2}, 2}, {[]int64{1, 3, 3, 3, 7, 9}, 4}, {[]int64{math.MinInt64, 0, math.MaxInt64}, math.MinInt64}, {[]int64{math.MinInt64, 0, math.MaxInt64}, math.MaxInt64}}
	rng := rand.New(rand.NewSource(32))
	for i := 0; i < 50; i++ {
		n := rng.Intn(65)
		values := make([]int64, n)
		for j := range values {
			values[j] = int64(rng.Intn(31) - 15)
		}
		sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
		cases = append(cases, struct {
			values []int64
			target int64
		}{values, int64(rng.Intn(39) - 19)})
	}
	for _, tc := range cases {
		x := run32(t, directLowerBound32, tc.values, tc.target)
		want := linearLowerBound30(tc.values, Pair{0, int64(len(tc.values))}, tc.target)
		if x.Integer == nil || *x.Integer != want || len(lengthEvents32(x)) != 1 || len(indexedEvents(x)) != len(intervals32(x)) || len(indexedEvents(x)) > updateBound30(int64(len(tc.values))) {
			t.Fatalf("n=%d target=%d result=%#v want=%d length/read/update=%d/%d/%d", len(tc.values), tc.target, x.Integer, want, len(lengthEvents32(x)), len(indexedEvents(x)), len(intervals32(x)))
		}
		for _, e := range x.Trace {
			if e.Kind == "visit" {
				t.Fatalf("n=%d traversed source", len(tc.values))
			}
		}
	}
	for _, n := range []int{0, 1, 2, 17, 257, 4096} {
		values := make([]int64, n)
		for i := range values {
			values[i] = int64(i * 2)
		}
		x := run32(t, directLowerBound32, values, int64(n))
		if len(lengthEvents32(x)) != 1 || len(indexedEvents(x)) != len(intervals32(x)) || len(indexedEvents(x)) > updateBound30(int64(n)) {
			t.Fatalf("size %d operation bound: lengths=%d reads=%d updates=%d bound=%d", n, len(lengthEvents32(x)), len(indexedEvents(x)), len(intervals32(x)), updateBound30(int64(n)))
		}
		for _, e := range x.Trace {
			if e.Kind == "visit" {
				t.Fatalf("size %d traversed source", n)
			}
		}
	}
}

func TestCheckpoint32CountAndLengthRemainOperationallyDistinct(t *testing.T) {
	values := []int64{1, 3, 3, 3, 7, 9}
	for _, target := range []int64{math.MinInt64, 3, 4, math.MaxInt64} {
		counted := run32(t, fullLowerBound31, values, target)
		direct := run32(t, directLowerBound32, values, target)
		if *counted.Integer != *direct.Integer || !reflect.DeepEqual(intervals32(counted), intervals32(direct)) {
			t.Fatalf("target %d count/direct = %d/%d intervals=%v/%v", target, *counted.Integer, *direct.Integer, intervals32(counted), intervals32(direct))
		}
		visits := 0
		for _, e := range counted.Trace {
			if e.Kind == "visit" && e.Source == "input:reference" {
				visits++
			}
		}
		if visits != len(values) || len(definitionEvents(counted, "integer-count")) != 2 || len(lengthEvents32(counted)) != 0 || len(lengthEvents32(direct)) != 1 || len(definitionEvents(direct, "integer-count")) != 0 {
			t.Fatalf("different initialization strategies not preserved: visits=%d", visits)
		}
	}
}

func lengthWrapper32(t *testing.T, values []int64) Execution {
	t.Helper()
	c, v, p := checkpoint32Config(t)
	d := instance29(t, c, v, p, "sequence-length-wrapper", map[string]Reference{"source": {ID: "input:reference", Type: "sequence<int64>"}}, []Binding{{Formal: "source", Actual: "source"}})
	x, err := Execute(d, inputs31(values, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint32IsolatedLengthHasConstantCharge(t *testing.T) {
	var charge uint64
	for i, n := range []int{0, 1, 257, 8192} {
		x := lengthWrapper32(t, make([]int64, n))
		if x.Integer == nil || *x.Integer != int64(n) || len(lengthEvents32(x)) != 1 {
			t.Fatalf("length %d = %#v events=%d", n, x.Integer, len(lengthEvents32(x)))
		}
		if i == 0 {
			charge = x.Steps
		} else if x.Steps != charge {
			t.Fatalf("isolated charge changed with length: n=%d steps=%d want=%d", n, x.Steps, charge)
		}
		for _, e := range x.Trace {
			if e.Kind == "visit" || e.Kind == "value_return" {
				t.Fatalf("length %d traversed or copied: %#v", n, e)
			}
		}
	}
}

func TestCheckpoint32PreparedSourceProvenanceAndActualReturnedBody(t *testing.T) {
	check := func(x Execution, want, wantLength int64, producer string) {
		if x.Integer == nil || *x.Integer != want || len(lengthEvents32(x)) != 1 {
			t.Fatalf("prepared result = %#v length=%#v", x.Integer, lengthEvents32(x))
		}
		var returned *TraceEvent
		for i := range x.Trace {
			e := &x.Trace[i]
			if e.Kind == "result_bind" && e.ResultType == "sequence<int64>" {
				returned = e
				break
			}
		}
		length := lengthEvents32(x)[0]
		if returned == nil || length.Step <= returned.Step || length.Source != returned.Source || length.SourceActivation != returned.SourceActivation || length.Value == nil || *length.Value != wantLength || len(definitionEvents(x, producer)) != 2 {
			t.Fatalf("producer/length provenance = %#v/%#v", returned, length)
		}
		for _, read := range indexedEvents(x) {
			if read.Source != returned.Source || read.SourceActivation != returned.SourceActivation {
				t.Fatalf("read source differs: %#v/%#v", read, returned)
			}
		}
	}
	base := run32(t, preparedLowerBound32, []int64{1, 1, 3, 5}, 3)
	check(base, 2, 4, "integer-sequence-copy")

	distinctSource := strings.Replace(strings.Replace(preparedLowerBound32, "a copy of", "the distinct values of", 1), "that copy", "those values", -1)
	distinct := run32(t, distinctSource, []int64{1, 1, 3, 5}, 3)
	check(distinct, 1, 3, "stable-integer-collection")

	replaced := compile32(t, preparedLowerBound32, func(_ *Context, v *Vocabulary) {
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
	check(x, 1, 3, "integer-sequence-copy")
}

func TestCheckpoint32GeneralScalarCompositionAndEvaluationPlacement(t *testing.T) {
	// Scalar preparation and computed initializer.
	prepared := run32(t, directLowerBound32, []int64{1, 2, 4}, 3)
	if *prepared.Integer != 2 || len(lengthEvents32(prepared)) != 1 || *pathEvents30(prepared, "pair_construct", "")[0].Pair != (Pair{0, 3}) {
		t.Fatal("prepared length initializer")
	}
	computedInitializer := "Accumulate the input values in encounter order, starting from the length of the reference sequence, using running addition. Return the final accumulated value."
	initializerDoc := compile32(t, computedInitializer, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "input", Forms: []string{"the input"}, Type: "sequence<int64>"})
	})
	initialized, initializerErr := Execute(initializerDoc, map[string]RuntimeValue{"input": RuntimeSequence([]int64{2, 3}), "reference": RuntimeSequence([]int64{8, 9, 10}), "candidate": RuntimeInt(0)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if initializerErr != nil || initialized.Integer == nil || *initialized.Integer != 8 || len(lengthEvents32(initialized)) != 1 || len(pathEvents30(initialized, "accumulator_initialize", "")) != 1 {
		t.Fatalf("computed initializer = %v/%#v", initializerErr, initialized)
	}

	// Conditional operand: only the test observes length.
	conditional := "If the length of the reference sequence is greater than the candidate, collect the reference sequence values in encounter order into a fresh sequence. Retain every occurrence. Otherwise, collect the reference sequence values in encounter order into a fresh sequence. Retain every occurrence."
	x, err := Execute(compile32(t, conditional, nil), inputs31([]int64{1, 2}, 1), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || len(lengthEvents32(x)) != 1 || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{1, 2}) {
		t.Fatalf("conditional = %v/%#v", err, x.Collection)
	}
	eager := "First compute the length of the reference sequence. Then " + conditional
	x, err = Execute(compile32(t, eager, nil), inputs31([]int64{1, 2}, 9), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || len(lengthEvents32(x)) != 2 { // prepared length plus reached conditional operand
		t.Fatalf("eager preparation = %v lengths=%d", err, len(lengthEvents32(x)))
	}

	// Two reached inline operands execute twice; arithmetic consumes both.
	c, v, p := checkpoint32Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "double-inline-length", Result: "int64", BodyFile: "double-inline-length.txt", Participants: []Formal{{ID: "source", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"}}})
	v.Sources["double-inline-length.txt"] = "Return the sum of the length of the supplied sequence and the length of the supplied sequence using checked addition."
	d := instance29(t, c, v, p, "double-inline-length", map[string]Reference{"source": {ID: "input:reference", Type: "sequence<int64>"}}, []Binding{{Formal: "source", Actual: "source"}})
	x, err = Execute(d, inputs31([]int64{1, 2, 3}, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 6 || len(lengthEvents32(x)) != 2 || len(arithmeticEvents29(x, "checked_addition")) != 1 {
		t.Fatalf("inline = %v/%#v", err, x)
	}

	// Two references reuse one eager preparation.
	v.Definitions[len(v.Definitions)-1].BodyFile = "prepared-length-twice.txt"
	v.Sources["prepared-length-twice.txt"] = "First compute the length of the supplied sequence. Then Return the sum of that computed value and that computed value using checked addition."
	d = instance29(t, c, v, p, "double-inline-length", map[string]Reference{"source": {ID: "input:reference", Type: "sequence<int64>"}}, []Binding{{Formal: "source", Actual: "source"}})
	x, err = Execute(d, inputs31([]int64{1, 2, 3}, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 6 || len(lengthEvents32(x)) != 1 {
		t.Fatalf("prepared reuse = %v/%#v", err, x)
	}

	// Reached collection transformation observes independently per occurrence.
	observation := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the length of the reference sequence before appending it."
	observationDoc := compile32(t, observation, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "input", Forms: []string{"the input"}, Type: "sequence<int64>"})
	})
	x, err = Execute(observationDoc, map[string]RuntimeValue{"input": RuntimeSequence([]int64{7, 8}), "reference": RuntimeSequence([]int64{1, 2, 3, 4}), "candidate": RuntimeInt(0)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{4, 4}) || len(lengthEvents32(x)) != 2 {
		t.Fatalf("reached observations = %v/%#v", err, x.Collection)
	}
	completed := "Collect the distinct values of the input in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the length of those values before appending it."
	completedDoc := compile32(t, completed, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "input", Forms: []string{"the input"}, Type: "sequence<int64>"})
	})
	x, err = Execute(completedDoc, map[string]RuntimeValue{"input": RuntimeSequence([]int64{1, 1, 3}), "reference": RuntimeSequence(nil), "candidate": RuntimeInt(0)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{2, 2}) || len(lengthEvents32(x)) != 2 || len(definitionEvents(x, "stable-integer-collection")) != 2 {
		t.Fatalf("completed-result observations = %v/%#v", err, x.Collection)
	}
}

func TestCheckpoint32DiagnosticsAndScope(t *testing.T) {
	suffix := " Then collect the reference sequence values in encounter order into a fresh sequence. Retain every occurrence."
	cases := []struct{ source, category string }{
		{"First compute the length of the candidate." + suffix, "type"},
		{"First compute the length of the missing sequence." + suffix, "reference"},
		{"First compute the length of the distinct values of the reference sequence." + suffix, "type"},
		{"First compute the length of." + suffix, "reference"},
		{"First compute the length of the reference sequence trailing." + suffix, "syntax"},
	}
	for _, tc := range cases {
		_, err := Compile(tc.source, func() Context { c, _, _ := checkpoint32Config(t); return c }(), func() Vocabulary { _, v, _ := checkpoint32Config(t); return v }(), func() Profile { _, _, p := checkpoint32Config(t); return p }())
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category {
			t.Fatalf("%q = %v want %s", tc.source, err, tc.category)
		}
	}
	for _, typed := range []Input{
		{ID: "pair-source", Forms: []string{"the pair source"}, Type: "pair<int64,int64>"},
		{ID: "boolean-source", Forms: []string{"the boolean source"}, Type: "boolean"},
	} {
		c, v, p := checkpoint32Config(t)
		c.Inputs = append(c.Inputs, typed)
		_, err := Compile("First compute the length of "+typed.Forms[0]+"."+suffix, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || (diagnostic.Category != "type" && diagnostic.Category != "metadata") {
			t.Fatalf("typed source %s = %v", typed.ID, err)
		}
	}
	// Destination-reference vocabulary is deliberately absent from sequenceRef.
	mutable := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the length of the collected sequence before appending it."
	c, v, p := checkpoint32Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "input", Forms: []string{"the input"}, Type: "sequence<int64>"})
	_, err := Compile(mutable, c, v, p)
	var mutableDiagnostic *Diagnostic
	if !errors.As(err, &mutableDiagnostic) || mutableDiagnostic.Category != "reference" {
		t.Fatalf("mutable destination = %v", err)
	}
	// Ambiguity is collected before the selected consumer asks for a sequence.
	c, v, p = checkpoint32Config(t)
	for i := range v.Terms {
		if v.Terms[i].ID == "sequence-copy" {
			v.Terms[i].ResultForms = append(v.Terms[i].ResultForms, "those values")
		}
	}
	ambiguous := "First compute a copy of the reference sequence. Then compute the distinct values of the reference sequence. Then compute the length of those values. Then iterate from the pair consisting of the difference of one and one using checked subtraction and that computed value using lower-bound narrowing in that copy for the candidate. Before each update, continue only when the second component of the accumulated value is greater than the first component of the accumulated value. Return the first component of the accumulated value."
	_, err = Compile(ambiguous, c, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "reference" || len(d.Candidates) < 2 {
		t.Fatalf("ambiguity = %#v", d)
	}

	// A wrapper cannot capture an undeclared caller input.
	_, v, p = checkpoint32Config(t)
	for i := range v.Definitions {
		if v.Definitions[i].ID == "sequence-length-wrapper" {
			v.Sources[v.Definitions[i].BodyFile] = "Return the length of the reference sequence."
		}
	}
	library, err := newDefinitionLibrary(v, p)
	if err == nil {
		err = library.checkAll()
	}
	if err == nil {
		t.Fatal("capturing wrapper unexpectedly validated")
	}
}

func TestCheckpoint32BudgetsPreflightAndSkippedBranch(t *testing.T) {
	doc := compile32(t, directLowerBound32, nil)
	full, err := Execute(doc, inputs31([]int64{1, 3, 5}, 4), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	length := lengthEvents32(full)[0]
	for _, budget := range []uint64{length.Step - 1, length.Step} {
		x, runErr := Execute(doc, inputs31([]int64{1, 3, 5}, 4), ExecutionOptions{StepBudget: budget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_budget" || x.Integer != nil || len(pathEvents30(x, "pair_construct", "")) != 0 || len(indexedEvents(x)) != 0 {
			t.Fatalf("budget %d = %v/%#v", budget, runErr, x)
		}
	}
	// Find the completed length result binding and interrupt before initializer.
	var bindStep uint64
	for _, e := range full.Trace {
		if e.Kind == "result_bind" && e.ResultType == "int64" && e.Source == length.SemanticID {
			bindStep = e.Step
			break
		}
	}
	x, runErr := Execute(doc, inputs31([]int64{1, 3, 5}, 4), ExecutionOptions{StepBudget: bindStep, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_budget" || len(lengthEvents32(x)) != 1 || len(pathEvents30(x, "pair_construct", "")) != 0 || x.Integer != nil {
		t.Fatalf("post-bind budget = %v/%#v", runErr, x)
	}

	// Whole-tree preflight inspects a deferred length node in an untaken branch.
	skipped := "If the candidate is greater than the candidate, collect the reference sequence values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the length of the reference sequence before appending it. Otherwise, collect the reference sequence values in encounter order into a fresh sequence. Retain every occurrence."
	broken := compile32(t, skipped, nil)
	skippedRun, skippedErr := Execute(broken, inputs31([]int64{1}, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if skippedErr != nil || len(lengthEvents32(skippedRun)) != 0 {
		t.Fatalf("skipped inline observation = %v/%#v", skippedErr, lengthEvents32(skippedRun))
	}
	visitNodes(broken.Body, func(n *Node) {
		if n.Kind == "sequence_length" {
			n.Deferred = true
		}
	})
	x, runErr = Execute(broken, inputs31([]int64{1}, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_deferred" || x.Steps != 0 {
		t.Fatalf("whole-tree preflight = %v steps=%d", runErr, x.Steps)
	}
}

func TestCheckpoint32OrdinarySearchInstancesAreIndependent(t *testing.T) {
	c, v, p := checkpoint32Config(t)
	c.Inputs = append(c.Inputs,
		Input{ID: "alternate-reference", Forms: []string{"the alternate reference"}, Type: "sequence<int64>"},
		Input{ID: "alternate-target", Forms: []string{"the alternate target"}, Type: "int64"},
	)
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "direct-full-lower-bound", Bindings: []Binding{{Formal: "search-target", Actual: "target"}, {Formal: "search-sequence", Actual: "source"}}}
	makeInstance := func(source, target string) *Node {
		n, instantiateErr := r.instantiate(realization, map[string]Reference{"source": {ID: "input:" + source, Type: "sequence<int64>"}, "target": {ID: "input:" + target, Type: "int64"}}, Origin{Kind: "test"})
		if instantiateErr != nil {
			t.Fatal(instantiateErr)
		}
		return n
	}
	first, second := makeInstance("reference", "candidate"), makeInstance("alternate-reference", "alternate-target")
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
		if firstIDs[n.ID] && n.ID != "" {
			t.Fatalf("reused node identity %s", n.ID)
		}
		if n.Binder != nil && firstIDs[n.Binder.ID] {
			t.Fatalf("reused binder %s", n.Binder.ID)
		}
	})
	discard := Binder{ID: r.id("discardedSearch"), Type: "int64", Origin: Origin{Kind: "test"}}
	body, err := r.consumeResult(first, discard, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	firstValues, secondValues := []int64{1, 3, 3}, []int64{2, 4, 6, 8}
	in := map[string]RuntimeValue{"reference": RuntimeSequence(firstValues), "candidate": RuntimeInt(3), "alternate-reference": RuntimeSequence(secondValues), "alternate-target": RuntimeInt(7)}
	x, err := Execute(&Composition{Body: body, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 3 || !reflect.DeepEqual(firstValues, []int64{1, 3, 3}) || !reflect.DeepEqual(secondValues, []int64{2, 4, 6, 8}) {
		t.Fatalf("instances = %v/%#v", err, x.Integer)
	}
	lengths := lengthEvents32(x)
	if len(lengths) != 2 || lengths[0].Source != "input:reference" || *lengths[0].Value != 3 || lengths[1].Source != "input:alternate-reference" || *lengths[1].Value != 4 || lengths[0].SemanticID == lengths[1].SemanticID || lengths[0].Activation == lengths[1].Activation {
		t.Fatalf("source/activation isolation = %#v", lengths)
	}
	if again := run32(t, directLowerBound32, firstValues, 3); again.Integer == nil || *again.Integer != 1 || len(lengthEvents32(again)) != 1 {
		t.Fatalf("repeatability = %#v", again)
	}
}
