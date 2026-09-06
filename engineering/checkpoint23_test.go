package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	gather23          = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the reference sequence before appending it."
	guardedGather23   = "Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold. Replace each retained value with the value at position that value in the reference sequence before appending it."
	computedGather23  = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position the doubled value of that value in the reference sequence before appending it."
	preparedGather23  = "First compute the distinct values of the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in those values before appending it."
	iterationGather23 = "Iterate from the initial value using advancing. After each update, stop if the accumulated value is greater than the limit. Collect the value at position the accumulated value in the reference sequence after each update into a fresh sequence."
)

func checkpoint23Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint22Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "requested-position", Forms: []string{"the requested position"}, Type: "int64"})
	v.Definitions = append(v.Definitions,
		Definition{ID: "advancing-transition", Result: "int64", BodyFile: "advancing.txt", Participants: []Formal{{ID: "input", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}},
		Definition{ID: "indexed-selection", Result: "int64", BodyFile: "indexed-selection.txt", Participants: []Formal{
			{ID: "source", Forms: []string{"the input sequence"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "position", Forms: []string{"the requested position"}, Type: "int64", Access: "read_only"},
		}},
	)
	v.Sources["advancing.txt"] = "Return the sum of the input value and one using checked addition."
	v.Sources["indexed-selection.txt"] = "Return the value at position the requested position in the input sequence."
	v.Terms = append(v.Terms, Term{ID: "advancing-transition", Canonical: "advancing", Forms: []string{"advancing"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "state", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Apply an ordinary advancing transition.", Realization: &Realization{Kind: "composed", Definition: "advancing-transition", Bindings: []Binding{{Formal: "input", Actual: "state"}}}})
	return c, v, p
}

func compile23(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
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

func inputs23(input, reference []int64, initial, limit, requested int64) map[string]RuntimeValue {
	in := inputs22(initial, Pair{}, limit)
	in["input"] = RuntimeSequence(input)
	in["reference"] = RuntimeSequence(reference)
	in["requested-position"] = RuntimeInt(requested)
	return in
}

func run23(t *testing.T, d *Composition, input, reference []int64, initial, limit, requested int64) Execution {
	t.Helper()
	x, err := Execute(d, inputs23(input, reference, initial, limit, requested), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func indexedEvents(x Execution) []TraceEvent {
	var out []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "indexed_read" {
			out = append(out, event)
		}
	}
	return out
}

func TestCheckpoint23GatherGuardComputedAndEmpty(t *testing.T) {
	for _, tc := range []struct {
		source           string
		input, reference []int64
		want, positions  []int64
		doublings        int
	}{
		{gather23, []int64{2, 0, 2}, []int64{10, 20, 30}, []int64{30, 10, 30}, []int64{2, 0, 2}, 0},
		{guardedGather23, []int64{-1, 1}, []int64{10, 20, 30}, []int64{20}, []int64{1}, 0},
		{computedGather23, []int64{0, 1, 2}, []int64{10, 20, 30, 40, 50}, []int64{10, 30, 50}, []int64{0, 2, 4}, 3},
	} {
		x := run23(t, compile23(t, tc.source, nil), tc.input, tc.reference, 0, 0, 0)
		if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatalf("result = %#v want %v", x.Collection, tc.want)
		}
		reads := indexedEvents(x)
		var positions []int64
		lastRead := -1
		appends := 0
		for i, event := range x.Trace {
			if event.Kind == "visit" && event.Source == "input:reference" {
				t.Fatal("indexed read scanned the reference sequence")
			}
			if event.Kind == "indexed_read" {
				positions = append(positions, int64(*event.Position))
				lastRead = i
			}
			if event.Kind == "insert" {
				if lastRead < 0 || i != lastRead+2 { // bind_result is the ordinary provenance edge
					t.Fatalf("append is not immediately downstream of read/binding: %d/%d", lastRead, i)
				}
				if event.Left == nil || event.Left.Source != x.Trace[lastRead].SemanticID || event.Left.SourceActivation != x.Trace[lastRead].Activation || event.Value == nil || *event.Value != *x.Trace[lastRead].Value {
					t.Fatalf("append provenance = %#v after %#v", event, x.Trace[lastRead])
				}
				appends++
			}
		}
		if len(reads) != len(tc.positions) || !reflect.DeepEqual(positions, tc.positions) || appends != len(tc.want) || len(definitionEvents(x, "integer-double"))/2 != tc.doublings {
			t.Fatalf("reads/positions/appends/doublings = %d/%v/%d/%d", len(reads), positions, appends, len(definitionEvents(x, "integer-double"))/2)
		}
	}
	empty := run23(t, compile23(t, gather23, nil), nil, nil, 0, 0, 0)
	if empty.Collection == nil || !reflect.DeepEqual(*empty.Collection, []int64{}) || len(indexedEvents(empty)) != 0 {
		t.Fatalf("empty = %#v", empty)
	}
	completedSource := "Collect the distinct values of the input sequence in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in those values before appending it."
	completed := run23(t, compile23(t, completedSource, nil), []int64{1, 0, 1}, nil, 0, 0, 0)
	if completed.Collection == nil || !reflect.DeepEqual(*completed.Collection, []int64{0, 1}) || len(indexedEvents(completed)) != 2 || !reflect.DeepEqual(selectedDefinitionOrder(completed, "stable-integer-collection"), []string{"stable-integer-collection"}) {
		t.Fatalf("completed-result source = %#v", completed)
	}
}

func TestCheckpoint23BoundsOverflowBudgetAndIsolation(t *testing.T) {
	d := compile23(t, gather23, nil)
	valid := run23(t, d, []int64{0, 2}, []int64{10, 20, 30}, 0, 0, 0)
	if !reflect.DeepEqual(*valid.Collection, []int64{10, 30}) {
		t.Fatal(*valid.Collection)
	}
	for _, attempted := range []int64{3, -1, math.MinInt64, math.MaxInt64} {
		x, err := Execute(d, inputs23([]int64{attempted}, []int64{10, 20, 30}, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || x.Collection != nil || !strings.Contains(diagnostic.Message, "position "+formatInt23(attempted)) || !strings.Contains(diagnostic.Message, "length 3") || diagnostic.At.Span == nil {
			t.Fatalf("bounds %d = %#v/%#v", attempted, diagnostic, x)
		}
	}
	empty, err := Execute(d, inputs23([]int64{0}, nil, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || empty.Collection != nil || !strings.Contains(diagnostic.Message, "length 0") {
		t.Fatalf("empty source = %v/%#v", err, empty)
	}

	partial, err := Execute(d, inputs23([]int64{0, 3, 1}, []int64{10, 20, 30}, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || partial.Collection != nil || len(indexedEvents(partial)) != 1 {
		t.Fatalf("partial = %v/%#v", err, partial)
	}
	visits, inserts := 0, 0
	for _, event := range partial.Trace {
		if event.Kind == "visit" {
			visits++
		}
		if event.Kind == "insert" {
			inserts++
		}
	}
	if visits != 2 || inserts != 1 {
		t.Fatalf("partial visits/inserts = %d/%d", visits, inserts)
	}

	overflow := compile23(t, computedGather23, nil)
	x, err := Execute(overflow, inputs23([]int64{math.MaxInt64}, []int64{1}, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Collection != nil || len(indexedEvents(x)) != 0 {
		t.Fatalf("position overflow = %v/%#v", err, x)
	}
	additionOverflow := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position the sum of that value and one using checked addition in the reference sequence before appending it."
	x, err = Execute(compile23(t, additionOverflow, nil), inputs23([]int64{math.MaxInt64}, []int64{1}, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Collection != nil || len(indexedEvents(x)) != 0 {
		t.Fatalf("checked-add position overflow = %v/%#v", err, x)
	}

	full := run23(t, d, []int64{0}, []int64{10}, 0, 0, 0)
	readStep := indexedEvents(full)[0].Step
	cut, cutErr := Execute(d, inputs23([]int64{0}, []int64{10}, 0, 0, 0), ExecutionOptions{StepBudget: readStep - 1, Trace: true})
	if !errors.As(cutErr, &diagnostic) || diagnostic.Category != "execution_budget" || cut.Collection != nil || len(indexedEvents(cut)) != 0 {
		t.Fatalf("pre-read budget = %v/%#v", cutErr, cut)
	}
	positionCompleted := false
	for _, event := range cut.Trace {
		if event.Kind == "integer_return" && event.Value != nil && *event.Value == 0 {
			positionCompleted = true
		}
	}
	if !positionCompleted {
		t.Fatal("budget boundary did not occur after position evaluation")
	}

	sharedSource := []int64{10}
	sharedInputs := inputs23([]int64{0}, sharedSource, 0, 0, 0)
	again, againErr := Execute(d, sharedInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if againErr != nil {
		t.Fatal(againErr)
	}
	(*again.Collection)[0] = 99
	last, lastErr := Execute(d, sharedInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if lastErr != nil || !reflect.DeepEqual(*last.Collection, []int64{10}) || !reflect.DeepEqual(sharedSource, []int64{10}) {
		t.Fatal("execution/source ownership isolation")
	}
}

func formatInt23(n int64) string {
	if n == math.MinInt64 {
		return "-9223372036854775808"
	}
	if n == math.MaxInt64 {
		return "9223372036854775807"
	}
	if n < 0 {
		return "-1"
	}
	return "3"
}

func TestCheckpoint23PreparedSourceAndIterationObservations(t *testing.T) {
	prepared := run23(t, compile23(t, preparedGather23, nil), []int64{1, 0}, []int64{9, 9, 2}, 0, 0, 0)
	if !reflect.DeepEqual(*prepared.Collection, []int64{2, 9}) || !reflect.DeepEqual(selectedDefinitionOrder(prepared, "stable-integer-collection"), []string{"stable-integer-collection"}) {
		t.Fatalf("prepared = %#v/%v", prepared.Collection, selectedDefinitionOrder(prepared, "stable-integer-collection"))
	}
	reads := indexedEvents(prepared)
	if len(reads) != 2 || reads[0].Source != reads[1].Source || reads[0].SourceActivation == 0 || reads[0].SourceActivation != reads[1].SourceActivation {
		t.Fatalf("prepared source identity = %#v", reads)
	}
	replaced := run23(t, compile23(t, preparedGather23, func(_ *Context, v *Vocabulary) {
		for i := range v.Definitions {
			if v.Definitions[i].ID == "stable-integer-collection" {
				v.Sources[v.Definitions[i].BodyFile] = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence."
			}
		}
	}), []int64{1, 0}, []int64{9, 9, 2}, 0, 0, 0)
	if !reflect.DeepEqual(*replaced.Collection, []int64{9, 9}) {
		t.Fatalf("replacement body = %v", *replaced.Collection)
	}

	iteration := run23(t, compile23(t, iterationGather23, nil), nil, []int64{10, 20, 30}, -1, 1, 0)
	if !reflect.DeepEqual(*iteration.Collection, []int64{10, 20, 30}) {
		t.Fatalf("iteration = %v", *iteration.Collection)
	}
	var order []string
	for _, event := range iteration.Trace {
		switch event.Kind {
		case "accumulator_replace", "indexed_read", "insert", "greater_than":
			order = append(order, event.Kind)
		}
	}
	wantOrder := []string{"accumulator_replace", "indexed_read", "insert", "greater_than", "accumulator_replace", "indexed_read", "insert", "greater_than", "accumulator_replace", "indexed_read", "insert", "greater_than"}
	if !reflect.DeepEqual(order, wantOrder) {
		t.Fatalf("iteration order = %v", order)
	}
	failing, failErr := Execute(compile23(t, iterationGather23, nil), inputs23(nil, []int64{10, 20}, -1, 1, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(failErr, &diagnostic) || diagnostic.Category != "execution_bounds" || failing.Collection != nil {
		t.Fatalf("iteration bounds = %v/%#v", failErr, failing)
	}
	comparisons := 0
	for _, event := range failing.Trace {
		if event.Kind == "greater_than" {
			comparisons++
		}
	}
	if comparisons != 2 || len(indexedEvents(failing)) != 2 {
		t.Fatalf("prefix-before-stop evidence = %d/%d", len(indexedEvents(failing)), comparisons)
	}

	final := "Iterate from the initial value using advancing. After each update, stop if the accumulated value is greater than the limit. Return the value at position the accumulated value in the reference sequence."
	if got := run23(t, compile23(t, final, nil), nil, []int64{10, 20, 30}, -1, 1, 0); got.Integer == nil || *got.Integer != 30 || len(indexedEvents(got)) != 1 {
		t.Fatalf("final observation = %#v", got)
	}
	stopping := "Iterate from the initial value using advancing. After each update, stop if the value at position the accumulated value in the reference sequence is greater than the limit. Return the final accumulated value."
	if got := run23(t, compile23(t, stopping, nil), nil, []int64{0, 2}, -1, 0, 0); got.Integer == nil || *got.Integer != 1 || len(indexedEvents(got)) != 2 {
		t.Fatalf("stopping observation = %#v", got)
	}
}

func TestCheckpoint23OrdinaryDefinitionScopeAndPreflight(t *testing.T) {
	c, v, p := checkpoint23Config(t)
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "indexed-selection", Bindings: []Binding{{Formal: "source", Actual: "source"}, {Formal: "position", Actual: "position"}}}
	makeInstance := func(source, position string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{
			"source":   {ID: "input:" + source, Type: "sequence<int64>", Origin: Origin{Kind: "test"}},
			"position": {ID: "input:" + position, Type: "int64", Origin: Origin{Kind: "test"}},
		}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	c.Inputs = append(c.Inputs, Input{ID: "alternate", Type: "sequence<int64>"}, Input{ID: "alternate-position", Type: "int64"})
	in := inputs23(nil, []int64{10, 20, 30}, 0, 0, 2)
	in["alternate"] = RuntimeSequence([]int64{7, 8})
	in["alternate-position"] = RuntimeInt(0)
	a := makeInstance("reference", "requested-position")
	b := makeInstance("alternate", "alternate-position")
	if a.ID == b.ID || a.Instance == nil || b.Instance == nil || len(a.Instance.Bindings) != 2 || len(b.Instance.Bindings) != 2 ||
		a.Instance.Bindings[0].Formal != "source" || a.Instance.Bindings[0].Actual.ID != "input:reference" || a.Instance.Bindings[1].Formal != "position" || a.Instance.Bindings[1].Actual.ID != "input:requested-position" ||
		b.Instance.Bindings[0].Actual.ID != "input:alternate" || b.Instance.Bindings[1].Actual.ID != "input:alternate-position" {
		t.Fatalf("ordinary actual/formal bindings = %#v/%#v", a.Instance, b.Instance)
	}
	for _, tc := range []struct {
		node     *Node
		want     int64
		source   string
		position int
	}{{a, 30, "input:reference", 2}, {b, 7, "input:alternate", 0}, {a, 30, "input:reference", 2}} {
		x, e := Execute(&Composition{Body: tc.node, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		reads := indexedEvents(x)
		if e != nil || x.Integer == nil || *x.Integer != tc.want || len(reads) != 1 || reads[0].Source != tc.source || reads[0].Position == nil || *reads[0].Position != tc.position || reads[0].Value == nil || *reads[0].Value != tc.want {
			t.Fatalf("ordinary selection = %v/%#v", e, x)
		}
	}

	badV := v
	badV.Definitions = append(append([]Definition{}, v.Definitions...), Definition{ID: "capturing", Result: "int64", BodyFile: "capturing.txt", Participants: []Formal{{ID: "position", Forms: []string{"the local position"}, Type: "int64", Access: "read_only"}}})
	badV.Sources = cloneSources23(v.Sources)
	badV.Sources["capturing.txt"] = "Return the value at position the local position in the reference sequence."
	badLibrary, captureErr := newDefinitionLibrary(badV, p)
	if captureErr == nil {
		captureErr = badLibrary.checkAll()
	}
	if captureErr == nil {
		t.Fatal("scalar-only definition implicitly captured a caller sequence")
	}

	conditional := "If the threshold is greater than the cutoff, Return one. Otherwise, Return the value at position the requested position in the reference sequence."
	v.Definitions = append(v.Definitions, Definition{ID: "conditional-index", Result: "int64", BodyFile: "conditional-index.txt", Participants: []Formal{
		{ID: "threshold", Forms: []string{"the threshold"}, Type: "int64", Access: "read_only"}, {ID: "cutoff", Forms: []string{"the cutoff"}, Type: "int64", Access: "read_only"},
		{ID: "position", Forms: []string{"the requested position"}, Type: "int64", Access: "read_only"}, {ID: "source", Forms: []string{"the reference sequence"}, Type: "sequence<int64>", Access: "read_only"},
	}})
	v.Sources["conditional-index.txt"] = conditional
	library, err = newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r = &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	instance, err := r.instantiate(Realization{Kind: "composed", Definition: "conditional-index", Bindings: []Binding{{"threshold", "threshold"}, {"cutoff", "cutoff"}, {"position", "position"}, {"source", "source"}}}, map[string]Reference{
		"threshold": {ID: "input:threshold", Type: "int64"}, "cutoff": {ID: "input:cutoff", Type: "int64"}, "position": {ID: "input:requested-position", Type: "int64"}, "source": {ID: "input:reference", Type: "sequence<int64>"},
	}, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	conditionalInputs := inputs23(nil, nil, 0, 0, math.MaxInt64)
	conditionalInputs["threshold"] = RuntimeInt(1)
	conditionalInputs["cutoff"] = RuntimeInt(0)
	conditionalInputs["alternate"] = RuntimeSequence(nil)
	conditionalInputs["alternate-position"] = RuntimeInt(0)
	selected, selectedErr := Execute(&Composition{Body: instance, Inputs: c.Inputs}, conditionalInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if selectedErr != nil || selected.Integer == nil || *selected.Integer != 1 || len(indexedEvents(selected)) != 0 {
		t.Fatalf("unselected bounds = %v/%#v", selectedErr, selected)
	}
	broken := cloneNodeForTest(t, instance)
	visitNodes(broken, func(n *Node) {
		if n.Kind == "indexed_read" {
			n.Items[0].Deferred = true
		}
	})
	preflight, preflightErr := Execute(&Composition{Body: broken, Inputs: c.Inputs}, conditionalInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(preflightErr, &diagnostic) || diagnostic.Category != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("whole-tree preflight = %v/%d", preflightErr, preflight.Steps)
	}
}

func cloneSources23(in map[string]string) map[string]string {
	out := make(map[string]string, len(in)+1)
	for key, value := range in {
		out[key] = value
	}
	return out
}

func TestCheckpoint23LocalDiagnostics(t *testing.T) {
	cases := []struct{ source, category string }{
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position the initial pair in the reference sequence before appending it.", "type"},
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position the input in the reference sequence before appending it.", "type"},
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the threshold before appending it.", "type"},
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the initial pair before appending it.", "type"},
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the distinct values of the reference sequence before appending it.", "type"},
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the missing sequence before appending it.", "reference"},
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position in the reference sequence before appending it.", "reference"},
		{"Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in before appending it.", "reference"},
		{gather23 + " Surprise.", "syntax"},
	}
	for _, tc := range cases {
		c, v, p := checkpoint23Config(t)
		_, err := Compile(tc.source, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category {
			t.Fatalf("%s: %#v", tc.source, err)
		}
	}
	c, v, p := checkpoint23Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "context-values", Forms: []string{"those values"}, Type: "int64"})
	_, err := Compile(preparedGather23, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) < 2 {
		t.Fatalf("ambiguous source/cardinality before type = %#v", err)
	}
}
