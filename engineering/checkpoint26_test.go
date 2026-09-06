package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	indexedSumFinal26  = "First compute the number of values in the reference sequence. Then iterate from the initial pair using indexed summation in the reference sequence. Before each update, continue only when that number is greater than the first component of the accumulated value. Return the final accumulated value."
	indexedSumTotal26  = "First compute the number of values in the reference sequence. Then iterate from the initial pair using indexed summation in the reference sequence. Before each update, continue only when that number is greater than the first component of the accumulated value. Return the second component of the accumulated value."
	indexedSumPrefix26 = "First compute the number of values in the reference sequence. Then iterate from the initial pair using indexed summation in the reference sequence. Before each update, continue only when that number is greater than the first component of the accumulated value. Collect the second component of the accumulated value after each update into a fresh sequence."
	indexedSumPost26   = "Iterate from the initial pair using indexed summation in the reference sequence. After each update, stop if the first component of the accumulated value is greater than the limit. Return the final accumulated value."
	preparedSum26      = "First compute a copy of the reference sequence. Then compute the number of values in that copy. Then iterate from the initial pair using indexed summation in that copy. Before each update, continue only when that number is greater than the first component of the accumulated value. Collect the second component of the accumulated value after each update into a fresh sequence."
)

func checkpoint26Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint25Config(t)
	v.Definitions = append(v.Definitions, Definition{
		ID: "indexed-summation-body", Result: "pair<int64,int64>", BodyFile: "indexed-summation.txt",
		Participants: []Formal{
			{ID: "pair-formal", Forms: []string{"the input pair"}, Type: "pair<int64,int64>", Access: "read_only"},
			{ID: "sequence-formal-26", Forms: []string{"the input sequence"}, Type: "sequence<int64>", Access: "read_only"},
		},
	})
	v.Sources["indexed-summation.txt"] = "Return the pair consisting of the sum of the first component of the input pair and one using checked addition and the sum of the second component of the input pair and the value at position the first component of the input pair in the input sequence using checked addition."
	v.Terms = append(v.Terms, Term{
		ID: "indexed-summation-term", Canonical: "indexed summation", Forms: []string{"indexed summation"},
		Category: "integer_concept", Operation: "produce", Definition: "Apply indexed summation.",
		Participants: []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "pair<int64,int64>"}, {Name: "state", Type: "pair<int64,int64>"}},
		Realization: &Realization{Kind: "composed", Definition: "indexed-summation-body", Bindings: []Binding{
			{Formal: "pair-formal", Actual: "state"}, {Formal: "sequence-formal-26", Actual: "source"},
		}},
	})
	return c, v, p
}

func directTransition26(t *testing.T) *Composition {
	t.Helper()
	c, v, p := checkpoint26Config(t)
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	n, err := r.instantiate(*v.Terms[len(v.Terms)-1].Realization, map[string]Reference{
		"state":  {ID: "input:initial-pair", Type: "pair<int64,int64>"},
		"source": {ID: "input:reference", Type: "sequence<int64>"},
	}, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	return &Composition{Body: n, Inputs: c.Inputs}
}

func compile26(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint26Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func inputs26(reference []int64, initial Pair) map[string]RuntimeValue {
	in := inputs23(nil, reference, 0, 0, 0)
	in["initial-pair"] = RuntimePair(initial.First, initial.Second)
	return in
}

func run26(t *testing.T, source string, reference []int64, initial Pair) Execution {
	t.Helper()
	x, err := Execute(compile26(t, source, nil), inputs26(reference, initial), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func successfulDefinitionReturns26(x Execution, definition string) int {
	n := 0
	for _, event := range definitionEvents(x, definition) {
		if event.Kind == "definition_return" && event.Reason == "" {
			n++
		}
	}
	return n
}

func TestCheckpoint26ApprovedApplicationsAndResults(t *testing.T) {
	reference := []int64{4, 7, 4, 8, 7}
	final := run26(t, indexedSumFinal26, reference, Pair{0, 0})
	total := run26(t, indexedSumTotal26, reference, Pair{0, 0})
	prefix := run26(t, indexedSumPrefix26, reference, Pair{0, 0})
	if final.Pair == nil || *final.Pair != (Pair{5, 30}) || total.Integer == nil || *total.Integer != 30 || prefix.Collection == nil || !reflect.DeepEqual(*prefix.Collection, []int64{4, 11, 15, 23, 30}) {
		t.Fatalf("approved results = final %#v total %#v prefix %#v", final.Pair, total.Integer, prefix.Collection)
	}
	reads := indexedEvents(final)
	var positions, values []int64
	for _, read := range reads {
		positions, values = append(positions, int64(*read.Position)), append(values, *read.Value)
	}
	if !reflect.DeepEqual(positions, []int64{0, 1, 2, 3, 4}) || !reflect.DeepEqual(values, reference) || len(definitionEvents(final, "integer-count")) != 2 || count24(final, "greater_than") != 6 || len(definitionEvents(final, "indexed-summation-body")) != 10 || count24(final, "accumulator_replace") != 5 || count24(final, "pair_construct") != 5 {
		t.Fatalf("operational counts positions=%v values=%v count=%d guards=%d calls=%d replacements=%d pairs=%d", positions, values, len(definitionEvents(final, "integer-count"))/2, count24(final, "greater_than"), len(definitionEvents(final, "indexed-summation-body"))/2, count24(final, "accumulator_replace"), count24(final, "pair_construct"))
	}
	var pairs []Pair
	for _, event := range final.Trace {
		if event.Kind == "pair_construct" {
			pairs = append(pairs, *event.Pair)
		}
	}
	if !reflect.DeepEqual(pairs, []Pair{{1, 4}, {2, 11}, {3, 15}, {4, 23}, {5, 30}}) {
		t.Fatalf("state evolution = %v", pairs)
	}
	countEvents := definitionEvents(final, "integer-count")
	if countEvents[1].Value == nil || *countEvents[1].Value != 5 {
		t.Fatalf("count preparation result = %#v", countEvents)
	}
	oldPairs := []Pair{{0, 0}, {1, 4}, {2, 11}, {3, 15}, {4, 23}}
	var firstProjections, secondProjections []TraceEvent
	for _, event := range final.Trace {
		if event.Kind == "first_component" && event.Origin.Path == "indexed-summation.txt" {
			firstProjections = append(firstProjections, event)
		}
		if event.Kind == "second_component" && event.Origin.Path == "indexed-summation.txt" {
			secondProjections = append(secondProjections, event)
		}
	}
	if len(firstProjections) != 10 || len(secondProjections) != 5 {
		t.Fatalf("pair operand projections = first %d second %d", len(firstProjections), len(secondProjections))
	}
	for i, old := range oldPairs {
		// Each update has one first projection for advancement and a second one
		// for the indexed-read position; both, plus the total projection, carry
		// the same old immutable pair and accumulator activation.
		firstA, second, firstB := firstProjections[i*2], secondProjections[i], firstProjections[i*2+1]
		if firstA.Pair == nil || *firstA.Pair != old || second.Pair == nil || *second.Pair != old || firstB.Pair == nil || *firstB.Pair != old || firstA.Source != second.Source || second.Source != firstB.Source || firstA.SourceActivation != second.SourceActivation || second.SourceActivation != firstB.SourceActivation {
			t.Fatalf("update %d pair operands = %#v/%#v/%#v", i, firstA, second, firstB)
		}
	}
	// The read position comes from the invocation's immutable input pair, not
	// from the independently completed next-position expression.
	firstRead := reads[0]
	if *firstRead.Position != 0 {
		t.Fatalf("first read position = %d", *firstRead.Position)
	}
	var beforeRead []TraceEvent
	for _, event := range final.Trace {
		if event.Step >= firstRead.Step {
			break
		}
		if event.Kind == "checked_addition" {
			beforeRead = append(beforeRead, event)
		}
	}
	if len(beforeRead) != 1 || *beforeRead[0].Value != 1 || beforeRead[0].Left.Value != 0 || beforeRead[0].Right.Value != 1 {
		t.Fatalf("first-component provenance before read = %#v", beforeRead)
	}
	order := map[string]int{}
	inside := false
	for i, event := range prefix.Trace {
		if event.Kind == "definition_enter" && event.Definition == "indexed-summation-body" && !inside {
			inside, order["enter"] = true, i
		}
		if !inside {
			continue
		}
		switch {
		case event.Kind == "checked_addition" && order["first-add"] == 0:
			order["first-add"] = i
		case event.Kind == "indexed_read" && order["read"] == 0:
			order["read"] = i
		case event.Kind == "checked_addition" && order["first-add"] != 0 && order["second-add"] == 0:
			order["second-add"] = i
		case event.Kind == "pair_construct" && order["construct"] == 0:
			order["construct"] = i
		case event.Kind == "definition_return" && event.Definition == "indexed-summation-body" && event.Reason == "":
			order["return"] = i
		case event.Kind == "result_bind" && event.ResultType == "pair<int64,int64>":
			order["bind"] = i
		case event.Kind == "accumulator_replace":
			order["replace"] = i
		case event.Kind == "insert":
			order["append"] = i
		}
		if order["append"] != 0 {
			break
		}
	}
	last := order["enter"]
	for _, stage := range []string{"first-add", "read", "second-add", "construct", "return", "bind", "replace", "append"} {
		if order[stage] <= last {
			t.Fatalf("atomic order stage %s = %v", stage, order)
		}
		last = order[stage]
	}
}

func TestCheckpoint26InitialOffsetsNegativeAndZeroUpdates(t *testing.T) {
	offset := run26(t, indexedSumPrefix26, []int64{4, 7, 4, 8, 7}, Pair{2, 10})
	if offset.Collection == nil || !reflect.DeepEqual(*offset.Collection, []int64{14, 22, 29}) {
		t.Fatalf("offset prefixes = %#v", offset.Collection)
	}
	var offsetPairs []Pair
	for _, event := range offset.Trace {
		if event.Kind == "pair_construct" {
			offsetPairs = append(offsetPairs, *event.Pair)
		}
	}
	if !reflect.DeepEqual(offsetPairs, []Pair{{3, 14}, {4, 22}, {5, 29}}) {
		t.Fatalf("offset pairs = %v", offsetPairs)
	}
	negative := run26(t, indexedSumPrefix26, []int64{-4, 7, -3}, Pair{0, 0})
	if negative.Collection == nil || !reflect.DeepEqual(*negative.Collection, []int64{-4, 3, 0}) {
		t.Fatalf("negative/cancellation = %#v", negative.Collection)
	}
	for _, source := range []string{indexedSumFinal26, indexedSumTotal26, indexedSumPrefix26} {
		x := run26(t, source, nil, Pair{0, 10})
		if count24(x, "greater_than") != 1 || len(indexedEvents(x)) != 0 || len(definitionEvents(x, "indexed-summation-body")) != 0 || count24(x, "accumulator_replace") != 0 {
			t.Fatalf("empty operational behavior = %#v", x)
		}
		if strings.Contains(source, "final accumulated") && (x.Pair == nil || *x.Pair != (Pair{0, 10})) || strings.Contains(source, "second component") && !strings.Contains(source, "Collect") && (x.Integer == nil || *x.Integer != 10) || strings.Contains(source, "Collect") && (x.Collection == nil || len(*x.Collection) != 0) {
			t.Fatalf("empty result = %#v", x)
		}
	}
	equal := run26(t, indexedSumFinal26, []int64{1, 2}, Pair{2, 9})
	if equal.Pair == nil || *equal.Pair != (Pair{2, 9}) || len(indexedEvents(equal)) != 0 {
		t.Fatalf("equal-length zero update = %#v", equal)
	}
	failed, err := Execute(compile26(t, indexedSumFinal26, nil), inputs26([]int64{1}, Pair{-1, 10}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || failed.Pair != nil || count24(failed, "checked_addition") != 1 || count24(failed, "pair_construct") != 0 || count24(failed, "accumulator_replace") != 0 {
		t.Fatalf("negative position ordinary bounds = %v/%#v", err, failed)
	}
}

func TestCheckpoint26FailureOrderingAtomicityAndBudgets(t *testing.T) {
	secondOverflow, err := Execute(compile26(t, indexedSumPrefix26, nil), inputs26([]int64{1}, Pair{0, math.MaxInt64}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || secondOverflow.Collection != nil || count24(secondOverflow, "checked_addition") != 1 || len(indexedEvents(secondOverflow)) != 1 || count24(secondOverflow, "pair_construct") != 0 || successfulDefinitionReturns26(secondOverflow, "indexed-summation-body") != 0 || count24(secondOverflow, "accumulator_replace") != 0 || count24(secondOverflow, "insert") != 0 {
		t.Fatalf("second overflow ordering = %v/%#v", err, secondOverflow)
	}
	firstOverflow, err := Execute(directTransition26(t), inputs26([]int64{1}, Pair{math.MaxInt64, 0}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || firstOverflow.Pair != nil || len(indexedEvents(firstOverflow)) != 0 || count24(firstOverflow, "checked_addition") != 0 || count24(firstOverflow, "pair_construct") != 0 {
		t.Fatalf("first overflow ordering = %v/%#v", err, firstOverflow)
	}
	bounds, err := Execute(compile26(t, indexedSumPost26, nil), inputs26(nil, Pair{0, 8}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || bounds.Pair != nil || count24(bounds, "checked_addition") != 1 || count24(bounds, "pair_construct") != 0 || count24(bounds, "accumulator_replace") != 0 {
		t.Fatalf("bounds atomicity = %v/%#v", err, bounds)
	}

	d := compile26(t, indexedSumPrefix26, nil)
	full := run26(t, indexedSumPrefix26, []int64{4}, Pair{})
	var additions []uint64
	var replacement uint64
	for _, event := range full.Trace {
		if event.Kind == "checked_addition" {
			additions = append(additions, event.Step)
		}
		if event.Kind == "accumulator_replace" && replacement == 0 {
			replacement = event.Step
		}
	}
	for _, tc := range []struct {
		name                               string
		budget                             uint64
		adds, reads, pairs, returns, binds int
	}{
		{"first component", additions[0] - 1, 0, 0, 0, 0, 0},
		{"second component", additions[1] - 1, 1, 0, 0, 0, 0},
		{"before replacement", replacement - 1, 2, 1, 1, 1, 1},
	} {
		cut, cutErr := Execute(d, inputs26([]int64{4}, Pair{}), ExecutionOptions{StepBudget: tc.budget, Trace: true})
		if !errors.As(cutErr, &diagnostic) || diagnostic.Category != "execution_budget" || cut.Collection != nil || cut.Steps != tc.budget || count24(cut, "checked_addition") != tc.adds || len(indexedEvents(cut)) != tc.reads || count24(cut, "pair_construct") != tc.pairs || count24(cut, "accumulator_replace") != 0 || count24(cut, "insert") != 0 {
			t.Fatalf("%s interruption = %v/%#v", tc.name, cutErr, cut)
		}
		returns := successfulDefinitionReturns26(cut, "indexed-summation-body")
		if returns != tc.returns {
			t.Fatalf("%s completed returns = %d", tc.name, returns)
		}
		pairBinds := 0
		for _, event := range cut.Trace {
			if event.Kind == "result_bind" && event.ResultType == "pair<int64,int64>" {
				pairBinds++
			}
		}
		if pairBinds != tc.binds {
			t.Fatalf("%s completed result bindings = %d", tc.name, pairBinds)
		}
	}
	clean := run26(t, indexedSumFinal26, []int64{4}, Pair{})
	if clean.Pair == nil || *clean.Pair != (Pair{1, 4}) {
		t.Fatal("failure leaked into later execution")
	}
}

func TestCheckpoint26SourceDefinedPreparedAndHistoricalBehavior(t *testing.T) {
	replaced := compile26(t, indexedSumPrefix26, func(_ *Context, v *Vocabulary) {
		v.Sources["indexed-summation.txt"] = "Return the pair consisting of the sum of the first component of the input pair and one using checked addition and the value at position the first component of the input pair in the input sequence."
	})
	x, err := Execute(replaced, inputs26([]int64{4, 7, 4, 8, 7}, Pair{}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{4, 7, 4, 8, 7}) {
		t.Fatalf("source replacement = %v/%#v", err, x.Collection)
	}
	if count24(x, "checked_addition") != 5 || !reflect.DeepEqual(positions25(x), []int64{0, 1, 2, 3, 4}) {
		t.Fatalf("source-derived operations = adds %d positions %v", count24(x, "checked_addition"), positions25(x))
	}
	finalChanged, err := Execute(compile26(t, strings.Replace(indexedSumFinal26, "indexed summation", "indexed summation", 1), func(_ *Context, v *Vocabulary) {
		v.Sources["indexed-summation.txt"] = "Return the pair consisting of the sum of the first component of the input pair and one using checked addition and the value at position the first component of the input pair in the input sequence."
	}), inputs26([]int64{4, 7, 4, 8, 7}, Pair{}), ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || finalChanged.Pair == nil || *finalChanged.Pair != (Pair{5, 7}) {
		t.Fatalf("source replacement final = %v/%#v", err, finalChanged.Pair)
	}
	postInputs := inputs26([]int64{4, 7, 4, 8, 7}, Pair{})
	postInputs["limit"] = RuntimeInt(4)
	post, err := Execute(compile26(t, indexedSumPost26, nil), postInputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || post.Pair == nil || *post.Pair != (Pair{5, 30}) || len(indexedEvents(post)) != 5 || count24(post, "accumulator_replace") != 5 || count24(post, "greater_than") != 5 {
		t.Fatalf("historical schedule = %v/%#v", err, post)
	}
	prepared := run26(t, preparedSum26, []int64{4, 7, 4, 8, 7}, Pair{})
	if prepared.Collection == nil || !reflect.DeepEqual(*prepared.Collection, []int64{4, 11, 15, 23, 30}) || !reflect.DeepEqual(selectedDefinitionOrder(prepared, "integer-sequence-copy", "integer-count", "indexed-summation-body"), []string{"integer-sequence-copy", "integer-count", "indexed-summation-body", "indexed-summation-body", "indexed-summation-body", "indexed-summation-body", "indexed-summation-body"}) {
		t.Fatalf("prepared execution = %#v", prepared)
	}
	var preparedBinding *TraceEvent
	for i := range prepared.Trace {
		event := &prepared.Trace[i]
		if event.Kind == "result_bind" && event.ResultType == "sequence<int64>" {
			preparedBinding = event
			break
		}
	}
	if preparedBinding == nil {
		t.Fatal("missing completed preparation binding")
	}
	preparedCountVisits := 0
	for _, event := range prepared.Trace {
		if event.Kind == "visit" && event.Source == preparedBinding.Source && event.SourceActivation == preparedBinding.SourceActivation {
			preparedCountVisits++
		}
	}
	if preparedBinding.Length == nil || *preparedBinding.Length != 5 || preparedCountVisits != 5 {
		t.Fatalf("prepared count source/result = bind %#v visits %d", preparedBinding, preparedCountVisits)
	}
	for _, read := range indexedEvents(prepared) {
		if read.Source != preparedBinding.Source || read.SourceActivation != preparedBinding.SourceActivation {
			t.Fatalf("prepared read not connected to returned sequence: bind=%#v read=%#v", preparedBinding, read)
		}
	}
}

func TestCheckpoint26DiagnosticsMetadataRenameAndPreflight(t *testing.T) {
	for _, tc := range []struct{ source, category string }{
		{strings.Replace(indexedSumFinal26, "indexed summation", "indexed advancement", 1), "type"},
		{strings.Replace(indexedSumFinal26, "the initial pair", "the initial value", 1), "type"},
		{strings.Replace(indexedSumFinal26, "using indexed summation in the reference sequence", "using indexed summation", 1), "syntax"},
		{strings.Replace(indexedSumFinal26, "using indexed summation in the reference sequence", "using indexed summation in the limit", 1), "type"},
		{strings.Replace(indexedSumFinal26, "Collect", "Collect", 1) + " trailing", "syntax"},
		{strings.Replace(indexedSumPrefix26, "the second component of the accumulated value", "the accumulated value", 1), "type"},
	} {
		c, v, p := checkpoint26Config(t)
		_, err := Compile(tc.source, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category {
			t.Fatalf("diagnostic %q = %#v want %s", tc.source, err, tc.category)
		}
	}
	for _, mutate := range []func(*Vocabulary){
		func(v *Vocabulary) {
			v.Terms[len(v.Terms)-1].Realization.Bindings = v.Terms[len(v.Terms)-1].Realization.Bindings[:1]
		},
		func(v *Vocabulary) {
			v.Terms[len(v.Terms)-1].Realization.Bindings = append(v.Terms[len(v.Terms)-1].Realization.Bindings, Binding{Formal: "pair-formal", Actual: "state"})
		},
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Realization.Bindings[0].Formal = "unknown" },
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Realization.Bindings[0].Actual = "unknown" },
		func(v *Vocabulary) {
			v.Terms[len(v.Terms)-1].Realization.Bindings[0].Actual = "source"
			v.Terms[len(v.Terms)-1].Realization.Bindings[1].Actual = "state"
		},
	} {
		c, v, p := checkpoint26Config(t)
		mutate(&v)
		_, err := Compile(indexedSumFinal26, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "definition_binding" {
			t.Fatalf("realization role diagnostic = %#v", err)
		}
	}
	for _, mutate := range []func(*Vocabulary){
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Participants[1].Type = "int64" },
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Participants[2].Name = "cursor" },
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Participants[0].Type = "int64" },
	} {
		c, v, p := checkpoint26Config(t)
		mutate(&v)
		_, err := Compile(indexedSumFinal26, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "metadata" {
			t.Fatalf("frame diagnostic = %#v", err)
		}
	}
	c, v, p := checkpoint26Config(t)
	v.Sources["indexed-summation.txt"] = strings.Replace(v.Sources["indexed-summation.txt"], "the input sequence", "the reference sequence", 1)
	_, err := Compile(indexedSumFinal26, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" {
		t.Fatalf("ambient capture = %#v", err)
	}
	c, v, p = checkpoint26Config(t)
	for i := range v.Terms {
		if v.Terms[i].Category == "integer_concept" && v.Terms[i].Realization != nil && v.Terms[i].Realization.Definition == "integer-count" {
			v.Terms[i].ResultForms = append(v.Terms[i].ResultForms, "the initial pair")
		}
	}
	_, err = Compile(indexedSumFinal26, c, v, p)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) != 2 {
		t.Fatalf("ambiguity before type filtering = %#v", err)
	}

	c, v, p = checkpoint26Config(t)
	last := len(v.Terms) - 1
	v.Terms[last].ID, v.Terms[last].Canonical, v.Terms[last].Forms = "renamed-pair-transition", "table totaling", []string{"table totaling"}
	v.Terms[last].Participants = []Participant{{Name: "result", Type: "pair<int64,int64>"}, {Name: "state", Type: "pair<int64,int64>"}, {Name: "source", Type: "sequence<int64>"}}
	di := len(v.Definitions) - 1
	v.Definitions[di].ID, v.Definitions[di].BodyFile = "renamed-pair-body", "renamed-pair.txt"
	v.Definitions[di].Participants[0].ID, v.Definitions[di].Participants[0].Forms = "old-pair", []string{"the old pair"}
	v.Definitions[di].Participants[1].ID, v.Definitions[di].Participants[1].Forms = "table", []string{"the table"}
	v.Terms[last].Realization.Definition = "renamed-pair-body"
	v.Terms[last].Realization.Bindings = []Binding{{Formal: "table", Actual: "source"}, {Formal: "old-pair", Actual: "state"}}
	v.Sources["renamed-pair.txt"] = strings.NewReplacer("the input pair", "the old pair", "the input sequence", "the table").Replace(v.Sources["indexed-summation.txt"])
	delete(v.Sources, "indexed-summation.txt")
	d, err := Compile(strings.Replace(indexedSumFinal26, "indexed summation", "table totaling", 1), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := Execute(d, inputs26([]int64{4, 7}, Pair{}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || renamed.Pair == nil || *renamed.Pair != (Pair{2, 11}) {
		t.Fatalf("independent metadata/definition rename = %v/%#v", err, renamed.Pair)
	}

	base := compile26(t, indexedSumFinal26, nil)
	for _, kind := range []string{"checked_add_value", "indexed_read"} {
		broken := *base
		broken.Body = cloneNodeForTest(t, base.Body)
		marked := false
		visitNodes(broken.Body, func(n *Node) {
			if !marked && n.Kind == kind {
				n.Deferred, marked = true, true
			}
		})
		x, preflightErr := Execute(&broken, inputs26(nil, Pair{}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if !marked || !errors.As(preflightErr, &diagnostic) || diagnostic.Category != "execution_deferred" || x.Steps != 0 {
			t.Fatalf("whole-tree preflight %s = %v/%v/%d", kind, marked, preflightErr, x.Steps)
		}
	}
}

func TestCheckpoint26NestedOrdinaryInstancesAndIsolation(t *testing.T) {
	c, v, p := checkpoint26Config(t)
	c.Inputs = append(c.Inputs,
		Input{ID: "alternate-reference", Forms: []string{"the alternate reference"}, Type: "sequence<int64>"},
		Input{ID: "alternate-pair", Forms: []string{"the alternate pair"}, Type: "pair<int64,int64>"},
	)
	v.Definitions = append(v.Definitions, Definition{
		ID: "nested-pair-prefix", Result: "sequence<int64>", BodyFile: "nested-pair-prefix.txt",
		Participants: []Formal{
			{ID: "source", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "initial", Forms: []string{"the supplied pair"}, Type: "pair<int64,int64>", Access: "read_only"},
		},
	})
	v.Sources["nested-pair-prefix.txt"] = "First compute the number of values in the supplied sequence. Then iterate from the supplied pair using indexed summation in the supplied sequence. Before each update, continue only when that number is greater than the first component of the accumulated value. Collect the second component of the accumulated value after each update into a fresh sequence."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "nested-pair-prefix", Bindings: []Binding{{Formal: "source", Actual: "source"}, {Formal: "initial", Actual: "initial"}}}
	makeInstance := func(source, initial string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{
			"source":  {ID: "input:" + source, Type: "sequence<int64>"},
			"initial": {ID: "input:" + initial, Type: "pair<int64,int64>"},
		}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	first, second := makeInstance("reference", "initial-pair"), makeInstance("alternate-reference", "alternate-pair")
	locals := func(root *Node) map[string]bool {
		ids := map[string]bool{}
		visitNodes(root, func(n *Node) {
			if n.ID != "" {
				ids[n.ID] = true
			}
			if n.Binder != nil {
				ids[n.Binder.ID] = true
			}
			if n.Store != nil {
				ids[n.Store.ID] = true
			}
			if n.Kind == "exit_iteration" && n.Target != "" {
				ids[n.Target] = true
			}
		})
		return ids
	}
	for id := range locals(first) {
		if locals(second)[id] {
			t.Fatalf("nested local scope/binder/store/exit reused: %s", id)
		}
	}
	binder := Binder{ID: r.id("discardedFirstPrefix"), Type: "sequence<int64>", Origin: Origin{Kind: "test"}}
	body, err := r.consumeResult(first, binder, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	in := inputs26([]int64{4, 7}, Pair{})
	in["alternate-reference"] = RuntimeSequence([]int64{3, -2, 5})
	in["alternate-pair"] = RuntimePair(1, 10)
	composition := &Composition{Body: body, Inputs: c.Inputs}
	x, err := Execute(composition, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{8, 13}) {
		t.Fatalf("nested caller continuation/result = %v/%#v", err, x.Collection)
	}
	var wrappers []TraceEvent
	readSources := map[string]bool{}
	for _, event := range x.Trace {
		if event.Kind == "definition_enter" && event.Definition == "nested-pair-prefix" {
			wrappers = append(wrappers, event)
		}
		if event.Kind == "indexed_read" {
			readSources[event.Source] = true
		}
	}
	if len(wrappers) != 2 || wrappers[0].SemanticID == wrappers[1].SemanticID || wrappers[0].Activation == wrappers[1].Activation || !readSources["input:reference"] || !readSources["input:alternate-reference"] {
		t.Fatalf("nested scopes/provenance = %#v/%v", wrappers, readSources)
	}
	(*x.Collection)[0] = 99
	again, err := Execute(composition, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || again.Collection == nil || !reflect.DeepEqual(*again.Collection, []int64{8, 13}) || !reflect.DeepEqual(in["alternate-reference"].sequence, []int64{3, -2, 5}) {
		t.Fatalf("nested repeated/mutation isolation = %v/%#v", err, again.Collection)
	}
}
