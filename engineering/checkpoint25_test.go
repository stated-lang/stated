package engineering

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const (
	indexedFinal25    = "Iterate from the initial value using indexed advancement in the reference sequence. Before each update, continue only when the limit is greater than the accumulated value. Return the final accumulated value."
	indexedPrefix25   = "Iterate from the initial value using indexed advancement in the reference sequence. Before each update, continue only when the limit is greater than the accumulated value. Collect each updated accumulated value into a fresh sequence."
	preparedPrefix25  = "First compute a copy of the reference sequence. Then iterate from the initial value using indexed advancement in that copy. Before each update, continue only when the limit is greater than the accumulated value. Collect each updated accumulated value into a fresh sequence."
	historicalFinal25 = "Iterate from the initial value using indexed advancement in the reference sequence. After each update, stop if the accumulated value is greater than the limit. Return the final accumulated value."
)

func checkpoint25Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint23Config(t)
	v.Definitions = append(v.Definitions, Definition{
		ID: "indexed-advancement-body", Result: "int64", BodyFile: "indexed-advancement.txt",
		Participants: []Formal{
			{ID: "position-formal", Forms: []string{"the requested position"}, Type: "int64", Access: "read_only"},
			{ID: "sequence-formal", Forms: []string{"the input sequence"}, Type: "sequence<int64>", Access: "read_only"},
		},
	})
	v.Sources["indexed-advancement.txt"] = "Return the value at position the requested position in the input sequence."
	v.Terms = append(v.Terms, Term{
		ID: "indexed-advancement-term", Canonical: "indexed advancement", Forms: []string{"indexed advancement"},
		Category: "integer_concept", Operation: "produce", Definition: "Apply an indexed state advancement.",
		// state/source/result are fixed semantic roles. Their declaration order,
		// definition identity, formal names, and binding order are independent.
		Participants: []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "int64"}, {Name: "state", Type: "int64"}},
		Realization: &Realization{Kind: "composed", Definition: "indexed-advancement-body", Bindings: []Binding{
			{Formal: "position-formal", Actual: "state"}, {Formal: "sequence-formal", Actual: "source"},
		}},
	})
	return c, v, p
}

func compile25(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint25Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func execute25(t *testing.T, d *Composition, reference []int64, initial, limit int64) Execution {
	t.Helper()
	x, err := Execute(d, inputs23(nil, reference, initial, limit, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func positions25(x Execution) []int64 {
	var out []int64
	for _, event := range indexedEvents(x) {
		out = append(out, int64(*event.Position))
	}
	return out
}

func TestCheckpoint25DataDependentFinalPrefixAndAtomicOrder(t *testing.T) {
	for _, tc := range []struct {
		source string
		prefix bool
	}{{indexedFinal25, false}, {indexedPrefix25, true}} {
		x := execute25(t, compile25(t, tc.source, nil), []int64{2, 3, 1}, 0, 3)
		if tc.prefix {
			if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{2, 1, 3}) {
				t.Fatalf("prefix = %#v", x.Collection)
			}
		} else if x.Integer == nil || *x.Integer != 3 {
			t.Fatalf("final = %#v", x.Integer)
		}
		if !reflect.DeepEqual(positions25(x), []int64{0, 2, 1}) || count24(x, "greater_than") != 4 || len(definitionEvents(x, "indexed-advancement-body")) != 6 || count24(x, "accumulator_replace") != 3 {
			t.Fatalf("positions/guards/calls/replacements = %v/%d/%d/%d", positions25(x), count24(x, "greater_than"), len(definitionEvents(x, "indexed-advancement-body"))/2, count24(x, "accumulator_replace"))
		}
		var returned []int64
		for _, read := range indexedEvents(x) {
			returned = append(returned, *read.Value)
		}
		if !reflect.DeepEqual(returned, []int64{2, 1, 3}) {
			t.Fatalf("returned sequence values = %v", returned)
		}
		var stages []string
		for i, event := range x.Trace {
			switch {
			case event.Kind == "greater_than":
				stages = append(stages, "guard")
			case event.Kind == "definition_enter" && event.Definition == "indexed-advancement-body":
				stages = append(stages, "enter")
			case event.Kind == "indexed_read":
				stages = append(stages, "read")
			case event.Kind == "definition_return" && event.Definition == "indexed-advancement-body":
				stages = append(stages, "return")
			case event.Kind == "result_bind" && event.ResultType == "int64" && i > 0 && x.Trace[i-1].Kind == "definition_return" && x.Trace[i-1].Definition == "indexed-advancement-body":
				stages = append(stages, "bind")
			case event.Kind == "accumulator_replace":
				stages = append(stages, "replace")
			case event.Kind == "insert":
				stages = append(stages, "append")
			}
		}
		perUpdate := []string{"guard", "enter", "read", "return", "bind", "replace"}
		if tc.prefix {
			perUpdate = append(perUpdate, "append")
		}
		want := append(append(append([]string{}, perUpdate...), perUpdate...), perUpdate...)
		want = append(want, "guard")
		if !reflect.DeepEqual(stages, want) {
			t.Fatalf("atomic order = %v want %v", stages, want)
		}
	}
}

func TestCheckpoint25PreparedSourceProvenanceAndZeroUpdates(t *testing.T) {
	x := execute25(t, compile25(t, preparedPrefix25, nil), []int64{2, 3, 1}, 0, 3)
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{2, 1, 3}) || !reflect.DeepEqual(selectedDefinitionOrder(x, "integer-sequence-copy", "indexed-advancement-body"), []string{"integer-sequence-copy", "indexed-advancement-body", "indexed-advancement-body", "indexed-advancement-body"}) {
		t.Fatalf("prepared execution = %#v", x)
	}
	reads := indexedEvents(x)
	if len(reads) != 3 || reads[0].Source == "input:reference" || reads[0].SourceActivation == 0 {
		t.Fatalf("prepared read provenance = %#v", reads)
	}
	for _, read := range reads[1:] {
		if read.Source != reads[0].Source || read.SourceActivation != reads[0].SourceActivation {
			t.Fatalf("sequence binding changed across updates: %#v", reads)
		}
	}
	var preparedResult *TraceEvent
	for i := range x.Trace {
		event := &x.Trace[i]
		if event.Kind == "result_bind" && event.ResultType == "sequence<int64>" {
			preparedResult = event
			break
		}
	}
	if preparedResult == nil || preparedResult.Length == nil || *preparedResult.Length != 3 || preparedResult.Source != reads[0].Source || preparedResult.SourceActivation != reads[0].SourceActivation {
		t.Fatalf("prepared result/read identity = bind %#v reads %#v", preparedResult, reads)
	}
	zero := execute25(t, compile25(t, preparedPrefix25, nil), []int64{}, 3, 3)
	if zero.Collection == nil || len(*zero.Collection) != 0 || len(definitionEvents(zero, "integer-sequence-copy")) != 2 || len(indexedEvents(zero)) != 0 || len(definitionEvents(zero, "indexed-advancement-body")) != 0 {
		t.Fatalf("prepared zero update = %#v", zero)
	}
	plainFinal := execute25(t, compile25(t, indexedFinal25, nil), nil, 3, 3)
	plainPrefix := execute25(t, compile25(t, indexedPrefix25, nil), nil, 3, 3)
	if plainFinal.Integer == nil || *plainFinal.Integer != 3 || plainPrefix.Collection == nil || len(*plainPrefix.Collection) != 0 || len(indexedEvents(plainFinal))+len(indexedEvents(plainPrefix)) != 0 {
		t.Fatalf("zero update = %#v/%#v", plainFinal, plainPrefix)
	}
}

func TestCheckpoint25BoundsBudgetStatePublicationAndHistoricalPolicy(t *testing.T) {
	for _, tc := range []struct {
		initial, limit int64
		ref            []int64
	}{{-1, 1, []int64{2}}, {1, 2, []int64{2}}, {0, 2, nil}} {
		x, err := Execute(compile25(t, indexedFinal25, nil), inputs23(nil, tc.ref, tc.initial, tc.limit, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || x.Integer != nil {
			t.Fatalf("bounds = %v/%#v", err, x)
		}
	}
	partial, err := Execute(compile25(t, indexedPrefix25, nil), inputs23(nil, []int64{1, 5}, 0, 6, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || partial.Collection != nil || count24(partial, "accumulator_replace") != 2 || count24(partial, "insert") != 2 || !reflect.DeepEqual(positions25(partial), []int64{0, 1}) {
		t.Fatalf("partial bounds publication = %v/%#v", err, partial)
	}
	failedFinal, err := Execute(compile25(t, indexedFinal25, nil), inputs23(nil, []int64{1, 5}, 0, 6, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || failedFinal.Integer != nil || count24(failedFinal, "accumulator_replace") != 2 {
		t.Fatalf("failed final publication = %v/%#v", err, failedFinal)
	}
	cycle, err := Execute(compile25(t, indexedFinal25, nil), inputs23(nil, []int64{0}, 0, 3, 0), ExecutionOptions{StepBudget: 80, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || cycle.Integer != nil || cycle.Steps != 80 || count24(cycle, "accumulator_replace") == 0 {
		t.Fatalf("cycle budget = %v/%#v", err, cycle)
	}
	historical, err := Execute(compile25(t, historicalFinal25, nil), inputs23(nil, nil, 3, 3, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || historical.Integer != nil || len(definitionEvents(historical, "indexed-advancement-body")) != 2 {
		t.Fatalf("historical mandatory transition = %v/%#v", err, historical)
	}
}

func TestCheckpoint25SourceDerivedBehaviorPreparedDistinctAndPreflight(t *testing.T) {
	identity := compile25(t, indexedFinal25, func(_ *Context, v *Vocabulary) {
		v.Sources["indexed-advancement.txt"] = "Return the requested position."
	})
	x, err := Execute(identity, inputs23(nil, []int64{2, 3, 1}, 0, 3, 0), ExecutionOptions{StepBudget: 60, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || len(indexedEvents(x)) != 0 || x.Integer != nil {
		t.Fatalf("source replacement = %v/%#v", err, x)
	}
	restored := execute25(t, compile25(t, indexedFinal25, nil), []int64{2, 3, 1}, 0, 3)
	if restored.Integer == nil || *restored.Integer != 3 || len(indexedEvents(restored)) != 3 {
		t.Fatalf("restored = %#v", restored)
	}
	distinct := strings.Replace(strings.Replace(preparedPrefix25, "a copy of", "the distinct values of", 1), "that copy", "those values", 1)
	dx := execute25(t, compile25(t, distinct, nil), []int64{2, 3, 1, 2}, 0, 3)
	if dx.Collection == nil || !reflect.DeepEqual(*dx.Collection, []int64{2, 1, 3}) {
		t.Fatalf("prepared distinct = %#v", dx.Collection)
	}
	distinctFailure := compile25(t, distinct, nil)
	df, err := Execute(distinctFailure, inputs23(nil, []int64{2, 3, 1, 2}, 3, 4, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	originalProducerLength := 0
	var originalProducerValues []int64
	insideOriginalProducer := false
	for _, event := range df.Trace {
		if event.Kind == "definition_enter" && event.Definition == "stable-integer-collection" {
			insideOriginalProducer = true
		}
		if insideOriginalProducer && event.Kind == "insert" && event.Value != nil {
			originalProducerValues = append(originalProducerValues, *event.Value)
		}
		if event.Kind == "definition_return" && event.Definition == "stable-integer-collection" && event.Length != nil {
			originalProducerLength = *event.Length
			insideOriginalProducer = false
		}
	}
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || df.Collection != nil || originalProducerLength != 3 || !reflect.DeepEqual(originalProducerValues, []int64{2, 3, 1}) || len(indexedEvents(df)) != 0 {
		t.Fatalf("distinct body bounds = %v/%#v", err, df)
	}
	replacedBody := compile25(t, distinct, func(_ *Context, v *Vocabulary) {
		var distinctBody, copyBody string
		for _, definition := range v.Definitions {
			switch definition.ID {
			case "stable-integer-collection":
				distinctBody = definition.BodyFile
			case "integer-sequence-copy":
				copyBody = definition.BodyFile
			}
		}
		v.Sources[distinctBody] = v.Sources[copyBody]
	})
	copyCycle, err := Execute(replacedBody, inputs23(nil, []int64{2, 3, 1, 2}, 3, 4, 0), ExecutionOptions{StepBudget: 100, Trace: true})
	var producerLength int
	var replacementProducerValues []int64
	insideReplacementProducer := false
	for _, event := range copyCycle.Trace {
		if event.Kind == "definition_enter" && event.Definition == "stable-integer-collection" {
			insideReplacementProducer = true
		}
		if insideReplacementProducer && event.Kind == "insert" && event.Value != nil {
			replacementProducerValues = append(replacementProducerValues, *event.Value)
		}
		if event.Kind == "definition_return" && event.Definition == "stable-integer-collection" && event.Length != nil {
			producerLength = *event.Length
			insideReplacementProducer = false
		}
	}
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || copyCycle.Collection != nil || producerLength != 4 || !reflect.DeepEqual(replacementProducerValues, []int64{2, 3, 1, 2}) || len(indexedEvents(copyCycle)) == 0 || indexedEvents(copyCycle)[0].Position == nil || *indexedEvents(copyCycle)[0].Position != 3 || *indexedEvents(copyCycle)[0].Value != 2 {
		t.Fatalf("same distinct identity with replacement copy body = %v/%#v producer length %d", err, copyCycle, producerLength)
	}
	broken := *compile25(t, indexedFinal25, nil)
	broken.Body = cloneNodeForTest(t, broken.Body)
	marked := false
	visitNodes(broken.Body, func(n *Node) {
		if !marked && n.Kind == "indexed_read" {
			n.Deferred, marked = true, true
		}
	})
	preflight, err := Execute(&broken, inputs23(nil, nil, 3, 3, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("whole-tree preflight = %v/%v/%d", marked, err, preflight.Steps)
	}
}

func TestCheckpoint25NestedOrdinaryDefinitionIsolation(t *testing.T) {
	c, v, p := checkpoint25Config(t)
	v.Definitions = append(v.Definitions, Definition{
		ID: "nested-indexed-prefix", Result: "sequence<int64>", BodyFile: "nested-indexed-prefix.txt",
		Participants: []Formal{
			{ID: "start", Forms: []string{"the starting value"}, Type: "int64", Access: "read_only"},
			{ID: "source", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"},
		},
	})
	v.Sources["nested-indexed-prefix.txt"] = "First compute the number of values in the supplied sequence. Then iterate from the starting value using indexed advancement in the supplied sequence. Before each update, continue only when that number is greater than the accumulated value. Collect each updated accumulated value into a fresh sequence."
	v.Terms = append(v.Terms, Term{
		ID: "nested-indexed-prefix", Canonical: "the indexed prefixes from", Forms: []string{"the indexed prefixes from"}, ResultForms: []string{"those indexed prefixes"},
		Category: "sequence_concept", Operation: "parameterized_produce", Definition: "Apply a nested explicit-source repetition.",
		Participants: []Participant{{Name: "parameter", Type: "int64"}, {Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "sequence<int64>"}},
		Realization:  &Realization{Kind: "composed", Definition: "nested-indexed-prefix", Bindings: []Binding{{Formal: "start", Actual: "parameter"}, {Formal: "source", Actual: "source"}}},
	})
	source := "Determine whether the indexed prefixes from the initial value in the input sequence and the indexed prefixes from the initial value in the reference sequence share a value by collecting the input sequence's values in encounter order, then checking the reference sequence in encounter order for membership in the collected sequence using linear search. Stop at the first matching value."
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(d, inputs23([]int64{2, 3, 1}, []int64{1, 2}, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Result == nil || !*x.Result {
		t.Fatalf("nested execution = %v/%#v", err, x)
	}
	var wrapperEnters, transitionEnters []TraceEvent
	var readSources = map[string]bool{}
	for _, event := range x.Trace {
		if event.Kind == "definition_enter" && event.Definition == "nested-indexed-prefix" {
			wrapperEnters = append(wrapperEnters, event)
		}
		if event.Kind == "definition_enter" && event.Definition == "indexed-advancement-body" {
			transitionEnters = append(transitionEnters, event)
		}
		if event.Kind == "indexed_read" {
			readSources[event.Source] = true
		}
	}
	if len(wrapperEnters) != 2 || wrapperEnters[0].SemanticID == wrapperEnters[1].SemanticID || wrapperEnters[0].Activation == wrapperEnters[1].Activation || len(transitionEnters) != 5 || !readSources["input:input"] || !readSources["input:reference"] {
		t.Fatalf("nested freshness/provenance = wrappers %#v transitions=%d sources=%v", wrapperEnters, len(transitionEnters), readSources)
	}
	var wrappers []*Node
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Instance.Definition == "nested-indexed-prefix" {
			wrappers = append(wrappers, n)
		}
	})
	if len(wrappers) != 2 {
		t.Fatalf("nested instances = %d", len(wrappers))
	}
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
		})
		return ids
	}
	firstLocals, secondLocals := locals(wrappers[0]), locals(wrappers[1])
	for id := range firstLocals {
		if secondLocals[id] {
			t.Fatalf("nested local identity reused: %s", id)
		}
	}
	again, err := Execute(d, inputs23([]int64{2, 3, 1}, []int64{1, 2}, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || again.Result == nil || *again.Result != *x.Result {
		t.Fatalf("nested repeated execution = %v/%#v", err, again)
	}

	returningSource := "First compute the indexed prefixes from the initial value in the reference sequence. Then collect those indexed prefixes in encounter order into a fresh sequence. Retain every occurrence."
	returning, err := Compile(returningSource, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	input := []int64{2, 3, 1}
	returned, err := Execute(returning, inputs23(nil, input, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || returned.Collection == nil || !reflect.DeepEqual(*returned.Collection, []int64{2, 1, 3}) {
		t.Fatalf("nested returned prefix = %v/%#v", err, returned)
	}
	(*returned.Collection)[0] = 99
	if !reflect.DeepEqual(input, []int64{2, 3, 1}) {
		t.Fatalf("nested result mutated input: %v", input)
	}
	returnedAgain, err := Execute(returning, inputs23(nil, input, 0, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || returnedAgain.Collection == nil || !reflect.DeepEqual(*returnedAgain.Collection, []int64{2, 1, 3}) {
		t.Fatalf("nested result shared state: %v/%#v", err, returnedAgain)
	}
}

func TestCheckpoint25LocalDiagnosticsAndMetadataRoles(t *testing.T) {
	cases := []struct {
		source   string
		category string
	}{
		{strings.Replace(indexedFinal25, " in the reference sequence", "", 1), "syntax"},
		{strings.Replace(indexedFinal25, "the reference sequence", "the limit", 1), "type"},
		{strings.Replace(indexedFinal25, "the reference sequence", "the initial pair", 1), "type"},
		{strings.Replace(indexedFinal25, "indexed advancement", "doubling", 1), "type"},
		{strings.Replace(indexedFinal25, "the reference sequence", "a copy of the reference sequence", 1), "type"},
		{indexedFinal25 + " trailing", "syntax"},
	}
	for _, tc := range cases {
		c, v, p := checkpoint25Config(t)
		_, err := Compile(tc.source, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category {
			t.Fatalf("diagnostic %q = %#v want %s", tc.source, err, tc.category)
		}
	}
	c, v, p := checkpoint25Config(t)
	for i := range v.Terms {
		if v.Terms[i].Category == "integer_concept" && v.Terms[i].Realization != nil && v.Terms[i].Realization.Definition == "integer-count" {
			v.Terms[i].ResultForms = append(v.Terms[i].ResultForms, "the reference sequence")
		}
	}
	ambiguous := "First compute the number of values in the reference sequence. Then " + indexedFinal25
	_, err := Compile(ambiguous, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) != 2 {
		t.Fatalf("pre-type ambiguity = %#v", err)
	}
	for _, mutate := range []func(*Vocabulary){
		func(v *Vocabulary) {
			v.Terms[len(v.Terms)-1].Realization.Bindings = v.Terms[len(v.Terms)-1].Realization.Bindings[:1]
		},
		func(v *Vocabulary) {
			v.Terms[len(v.Terms)-1].Realization.Bindings = append(v.Terms[len(v.Terms)-1].Realization.Bindings, Binding{Formal: "position-formal", Actual: "cursor"})
		},
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Realization.Bindings[0].Formal = "unknown-formal" },
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Realization.Bindings[0].Actual = "unknown-role" },
	} {
		c, v, p := checkpoint25Config(t)
		mutate(&v)
		_, err := Compile(indexedFinal25, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "definition_binding" {
			t.Fatalf("role diagnostic = %#v", err)
		}
	}
	for _, mutate := range []func(*Vocabulary){
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Participants[2].Type = "pair<int64,int64>" },
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Participants[1].Type = "sequence<int64>" },
	} {
		c, v, p := checkpoint25Config(t)
		mutate(&v)
		_, err := Compile(indexedFinal25, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "metadata" {
			t.Fatalf("incompatible transition frame = %#v", err)
		}
	}
	c, v, p = checkpoint25Config(t)
	v.Sources["indexed-advancement.txt"] = "Return the value at position the requested position in the reference sequence."
	_, err = Compile(indexedFinal25, c, v, p)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" {
		t.Fatalf("ambient caller capture = %#v", err)
	}

	c, v, p = checkpoint25Config(t)
	last := len(v.Terms) - 1
	v.Terms[last].ID = "renamed-transition-term"
	v.Terms[last].Canonical = "table hopping"
	v.Terms[last].Forms = []string{"table hopping"}
	v.Definitions[len(v.Definitions)-1].ID = "renamed-transition-definition"
	v.Definitions[len(v.Definitions)-1].BodyFile = "renamed-transition.txt"
	v.Definitions[len(v.Definitions)-1].Participants[0].ID = "place"
	v.Definitions[len(v.Definitions)-1].Participants[0].Forms = []string{"the chosen place"}
	v.Definitions[len(v.Definitions)-1].Participants[1].ID = "table-data"
	v.Definitions[len(v.Definitions)-1].Participants[1].Forms = []string{"the table data"}
	v.Terms[last].Realization.Definition = "renamed-transition-definition"
	v.Terms[last].Realization.Bindings = []Binding{{Formal: "place", Actual: "state"}, {Formal: "table-data", Actual: "source"}}
	v.Sources["renamed-transition.txt"] = "Return the value at position the chosen place in the table data."
	delete(v.Sources, "indexed-advancement.txt")
	renamedSource := strings.Replace(indexedFinal25, "indexed advancement", "table hopping", 1)
	d, err := Compile(renamedSource, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := Execute(d, inputs23(nil, []int64{2, 3, 1}, 0, 3, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || renamed.Integer == nil || *renamed.Integer != 3 || !reflect.DeepEqual(positions25(renamed), []int64{0, 2, 1}) {
		t.Fatalf("metadata/source rename = %v/%#v", err, renamed)
	}
}
