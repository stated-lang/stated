package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

func category33(err error) string {
	var diagnostic *Diagnostic
	if errors.As(err, &diagnostic) {
		return diagnostic.Category
	}
	return ""
}

const (
	batchLowerBound33   = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the lower-bound position of that value in the reference sequence before appending it."
	computedTargets33   = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the lower-bound position of the doubled value of that value in the reference sequence before appending it."
	guardedLowerBound33 = "Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold. Replace each retained value with the lower-bound position of that value in the reference sequence before appending it."
	preparedPosition33  = "First compute the lower-bound position of the candidate in the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than that position."
)

func checkpoint33Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, v, p := checkpoint32Config(t)
	c := Context{Inputs: []Input{
		{ID: "input", Forms: []string{"the input"}, Type: "sequence<int64>"},
		{ID: "reference", Forms: []string{"the reference sequence"}, Type: "sequence<int64>"},
		{ID: "candidate", Forms: []string{"the candidate"}, Type: "int64"},
		{ID: "threshold", Forms: []string{"the threshold"}, Type: "int64"},
	}}
	v.Terms = append(v.Terms, Term{
		ID: "lower-bound-position", Canonical: "the lower-bound position of", Forms: []string{"the lower-bound position of"}, ResultForms: []string{"that position"},
		Category: "integer_concept", Operation: "parameterized_produce", Definition: "Apply the declared full-sequence lower-bound definition.",
		Participants: []Participant{{Name: "parameter", Type: "int64"}, {Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "int64"}},
		Realization:  &Realization{Kind: "composed", Definition: "direct-full-lower-bound", Bindings: []Binding{{Formal: "search-target", Actual: "parameter"}, {Formal: "search-sequence", Actual: "source"}}},
	})
	return c, v, p
}

func compile33(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint33Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func inputs33(input, reference []int64, candidate, threshold int64) map[string]RuntimeValue {
	return map[string]RuntimeValue{
		"input": RuntimeSequence(input), "reference": RuntimeSequence(reference),
		"candidate": RuntimeInt(candidate), "threshold": RuntimeInt(threshold),
	}
}

func run33(t *testing.T, source string, input, reference []int64, candidate, threshold int64) Execution {
	t.Helper()
	x, err := Execute(compile33(t, source, nil), inputs33(input, reference, candidate, threshold), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func searchInvocations33(x Execution) []TraceEvent {
	var out []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "definition_enter" && event.Definition == "direct-full-lower-bound" {
			out = append(out, event)
		}
	}
	return out
}

func TestCheckpoint33ApprovedBatchPlacementAndReads(t *testing.T) {
	x := run33(t, batchLowerBound33, []int64{0, 3, 4, 10}, []int64{1, 3, 3, 3, 7, 9}, 3, 3)
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{0, 1, 4, 6}) {
		t.Fatalf("batch result = %#v", x.Collection)
	}
	if len(searchInvocations33(x)) != 4 || len(lengthEvents32(x)) != 4 || !reflect.DeepEqual(positions25(x), []int64{3, 1, 0, 3, 1, 0, 3, 5, 4, 3, 5}) {
		t.Fatalf("calls/lengths/reads = %d/%d/%v", len(searchInvocations33(x)), len(lengthEvents32(x)), positions25(x))
	}
	for _, event := range x.Trace {
		if event.Kind == "visit" && event.Source == "input:reference" {
			t.Fatalf("search source traversed: %#v", event)
		}
	}
	returns := definitionEvents(x, "direct-full-lower-bound")
	if len(returns) != 8 {
		t.Fatalf("definition enter/return events = %d", len(returns))
	}
	wants := []int64{0, 1, 4, 6}
	var parameters []int64
	var transformed []TraceEvent
	var inserts []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "result_bind" && strings.Contains(event.SemanticID, "integerParameter") && event.Value != nil {
			parameters = append(parameters, *event.Value)
		}
		if event.Kind == "result_bind" && strings.Contains(event.SemanticID, "transformedResult") {
			transformed = append(transformed, event)
		}
		if event.Kind == "insert" {
			inserts = append(inserts, event)
		}
	}
	if !reflect.DeepEqual(parameters, []int64{0, 3, 4, 10}) || len(transformed) != 4 || len(inserts) != 4 {
		t.Fatalf("parameter/result/insert evidence = %v/%d/%d", parameters, len(transformed), len(inserts))
	}
	for i := range wants {
		returned := returns[i*2+1]
		if returned.Value == nil || *returned.Value != wants[i] {
			t.Fatalf("return %d = %#v", i, returned)
		}
		if inserts[i].Left == nil || inserts[i].Left.Source != transformed[i].Source || inserts[i].Left.SourceActivation != transformed[i].SourceActivation || inserts[i].Value == nil || *inserts[i].Value != wants[i] {
			t.Fatalf("append provenance %d = %#v/%#v", i, transformed[i], inserts[i])
		}
	}
}

func TestCheckpoint33ComputedTargetsRetentionAndEmptyBoundaries(t *testing.T) {
	x := run33(t, computedTargets33, []int64{0, 1, 2, 5}, []int64{1, 3, 3, 3, 7, 9}, 3, 3)
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{0, 1, 4, 6}) || len(searchInvocations33(x)) != 4 || len(definitionEvents(x, "integer-double")) != 8 {
		t.Fatalf("computed batch = %#v calls=%d doubles=%d", x.Collection, len(searchInvocations33(x)), len(definitionEvents(x, "integer-double")))
	}
	var parameters []int64
	for _, event := range x.Trace {
		if event.Kind == "result_bind" && strings.Contains(event.SemanticID, "integerParameter") && event.Value != nil {
			parameters = append(parameters, *event.Value)
		}
	}
	if !reflect.DeepEqual(parameters, []int64{0, 2, 4, 10}) {
		t.Fatalf("computed parameter bindings = %v", parameters)
	}
	var doubles, parameterBindings []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "definition_return" && event.Definition == "integer-double" {
			doubles = append(doubles, event)
		}
		if event.Kind == "result_bind" && strings.Contains(event.SemanticID, "integerParameter") {
			parameterBindings = append(parameterBindings, event)
		}
	}
	searches := searchInvocations33(x)
	if len(doubles) != 4 || len(parameterBindings) != 4 || len(searches) != 4 {
		t.Fatalf("computed evidence cardinality = %d/%d/%d", len(doubles), len(parameterBindings), len(searches))
	}
	for i, search := range searches {
		doubled, bound := doubles[i], parameterBindings[i]
		var actual *TraceBinding
		for j := range search.Bindings {
			if search.Bindings[j].Formal == "search-target" {
				actual = &search.Bindings[j]
				break
			}
		}
		if actual == nil || doubled.Value == nil || bound.Value == nil || actual.Value == nil ||
			doubled.Step > bound.Step || bound.Step >= search.Step ||
			doubled.Source != bound.Source || doubled.SourceActivation != bound.SourceActivation ||
			bound.Source != actual.Source || bound.SourceActivation != actual.SourceActivation ||
			*doubled.Value != *bound.Value || *bound.Value != *actual.Value || *actual.Value != parameters[i] ||
			actual.Actual != bound.SemanticID {
			t.Fatalf("computed invocation %d lacks its own producer/binding/actual chain: double=%#v bind=%#v search=%#v actual=%#v", i, doubled, bound, search, actual)
		}
	}

	guarded := run33(t, guardedLowerBound33, []int64{0, 3, 4, 10}, []int64{1, 3, 3, 3, 7, 9}, 3, 3)
	if guarded.Collection == nil || !reflect.DeepEqual(*guarded.Collection, []int64{4, 6}) || len(searchInvocations33(guarded)) != 2 || len(lengthEvents32(guarded)) != 2 || !reflect.DeepEqual(positions25(guarded), []int64{3, 5, 4, 3, 5}) {
		t.Fatalf("guarded = %#v calls=%d lengths=%d reads=%v", guarded.Collection, len(searchInvocations33(guarded)), len(lengthEvents32(guarded)), positions25(guarded))
	}
	emptyInput := run33(t, guardedLowerBound33, nil, []int64{1, 3}, 3, 3)
	if emptyInput.Collection == nil || len(*emptyInput.Collection) != 0 || len(searchInvocations33(emptyInput)) != 0 {
		t.Fatalf("empty input = %#v", emptyInput)
	}
	emptyReference := run33(t, batchLowerBound33, []int64{0, 3, 4, 10}, nil, 3, 3)
	if emptyReference.Collection == nil || !reflect.DeepEqual(*emptyReference.Collection, []int64{0, 0, 0, 0}) || len(searchInvocations33(emptyReference)) != 4 || len(lengthEvents32(emptyReference)) != 4 || len(indexedEvents(emptyReference)) != 0 {
		t.Fatalf("empty reference = %#v", emptyReference)
	}
}

func TestCheckpoint33ExplicitPreparationAndTypedComposition(t *testing.T) {
	x := run33(t, preparedPosition33, []int64{0, 1, 2, 4}, []int64{1, 3, 3, 3, 7, 9}, 3, 0)
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{2, 4}) || len(searchInvocations33(x)) != 1 || len(lengthEvents32(x)) != 1 {
		t.Fatalf("prepared position = %#v", x)
	}
	empty := run33(t, preparedPosition33, nil, []int64{1, 3, 3, 3, 7, 9}, 3, 0)
	if empty.Collection == nil || len(*empty.Collection) != 0 || len(searchInvocations33(empty)) != 1 {
		t.Fatalf("eager preparation on empty input = %#v", empty)
	}

	conditional := "If the lower-bound position of the candidate in the reference sequence is greater than the threshold, collect the input values in encounter order into a fresh sequence. Retain every occurrence. Otherwise, collect the reference sequence values in encounter order into a fresh sequence. Retain every occurrence."
	selected := run33(t, conditional, []int64{8}, []int64{1, 3, 3, 3, 7, 9}, 10, 3)
	if selected.Collection == nil || !reflect.DeepEqual(*selected.Collection, []int64{8}) || len(searchInvocations33(selected)) != 1 {
		t.Fatalf("conditional composition = %#v", selected)
	}
	initializer := "Accumulate the input values in encounter order, starting from the lower-bound position of the candidate in the reference sequence, using running addition. Return the final accumulated value."
	initialized := run33(t, initializer, []int64{2, 3}, []int64{1, 3, 3, 3, 7, 9}, 4, 0)
	if initialized.Integer == nil || *initialized.Integer != 9 || len(searchInvocations33(initialized)) != 1 {
		t.Fatalf("computed initializer = %#v", initialized)
	}

	c, v, p := checkpoint33Config(t)
	v.Definitions = append(v.Definitions,
		Definition{ID: "position-return", Result: "int64", BodyFile: "position-return.txt", Participants: []Formal{{ID: "sequence", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "target", Forms: []string{"the supplied target"}, Type: "int64", Access: "read_only"}}},
		Definition{ID: "position-plus-one", Result: "int64", BodyFile: "position-plus-one.txt", Participants: []Formal{{ID: "sequence", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "target", Forms: []string{"the supplied target"}, Type: "int64", Access: "read_only"}}},
	)
	v.Sources["position-return.txt"] = "Return the lower-bound position of the supplied target in the supplied sequence."
	v.Sources["position-plus-one.txt"] = "Return the sum of the lower-bound position of the supplied target in the supplied sequence and one using checked addition."
	for _, id := range []string{"position-return", "position-plus-one"} {
		realization := Realization{Kind: "composed", Definition: id, Bindings: []Binding{{Formal: "sequence", Actual: "source"}, {Formal: "target", Actual: "parameter"}}}
		r := &resolver{library: mustLibrary(t, v, p), v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
		n, err := r.instantiate(realization, map[string]Reference{"source": {ID: "input:reference", Type: "sequence<int64>"}, "parameter": {ID: "input:candidate", Type: "int64"}}, Origin{Kind: "test"})
		if err != nil || n.Type != "int64" {
			t.Fatalf("ordinary scalar composition %s = %#v/%v", id, n, err)
		}
	}
}

func TestCheckpoint33MetadataDrivenRenamingAndDefinitionReplacement(t *testing.T) {
	direct := run33(t, batchLowerBound33, []int64{0, 3, 4, 10}, []int64{1, 3, 3, 3, 7, 9}, 3, 3)
	counted := compile33(t, batchLowerBound33, func(_ *Context, v *Vocabulary) {
		v.Sources["direct-full-lower-bound.txt"] = strings.NewReplacer("the reference sequence", "the supplied sequence", "the candidate", "the supplied target").Replace(fullLowerBound31)
	})
	countRun, err := Execute(counted, inputs33([]int64{0, 3, 4, 10}, []int64{1, 3, 3, 3, 7, 9}, 3, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(countRun.Collection, direct.Collection) || len(lengthEvents32(countRun)) != 0 || len(definitionEvents(countRun, "integer-count")) != 8 || count24(countRun, "visit") != 28 {
		t.Fatalf("source replacement = %#v/%v counts=%d", countRun.Collection, err, len(definitionEvents(countRun, "integer-count")))
	}
	if len(lengthEvents32(direct)) != 4 || len(definitionEvents(direct, "integer-count")) != 0 || count24(direct, "visit") != 4 {
		t.Fatalf("restored direct operation counts = lengths %d counts %d visits %d", len(lengthEvents32(direct)), len(definitionEvents(direct, "integer-count")), count24(direct, "visit"))
	}

	renamedSource := strings.ReplaceAll(batchLowerBound33, "the lower-bound position of", "the insertion index for")
	renamed := compile33(t, renamedSource, func(_ *Context, v *Vocabulary) {
		for i := range v.Terms {
			if v.Terms[i].ID == "lower-bound-position" {
				v.Terms[i].ID = "renamed-position-concept"
				v.Terms[i].Canonical = "the insertion index for"
				v.Terms[i].Forms = []string{"the insertion index for"}
				v.Terms[i].ResultForms = []string{"that insertion index"}
				v.Terms[i].Participants = []Participant{{Name: "result", Type: "int64"}, {Name: "source", Type: "sequence<int64>"}, {Name: "parameter", Type: "int64"}}
				v.Terms[i].Realization.Definition = "renamed-search-definition"
				v.Terms[i].Realization.Bindings = []Binding{{Formal: "renamed-sequence-formal", Actual: "source"}, {Formal: "renamed-target-formal", Actual: "parameter"}}
			}
		}
		for i := range v.Definitions {
			if v.Definitions[i].ID == "direct-full-lower-bound" {
				v.Definitions[i].ID = "renamed-search-definition"
				v.Definitions[i].Participants = []Formal{
					{ID: "renamed-target-formal", Forms: []string{"the renamed target"}, Type: "int64", Access: "read_only"},
					{ID: "renamed-sequence-formal", Forms: []string{"the renamed sequence"}, Type: "sequence<int64>", Access: "read_only"},
				}
				v.Sources[v.Definitions[i].BodyFile] = strings.NewReplacer("the supplied target", "the renamed target", "the supplied sequence", "the renamed sequence").Replace(v.Sources[v.Definitions[i].BodyFile])
			}
		}
	})
	renamedRun, err := Execute(renamed, inputs33([]int64{0, 3, 4, 10}, []int64{1, 3, 3, 3, 7, 9}, 3, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(renamedRun.Collection, direct.Collection) {
		t.Fatalf("metadata renaming = %#v/%v", renamedRun.Collection, err)
	}
}

func mustLibrary(t *testing.T, v Vocabulary, p Profile) *definitionLibrary {
	t.Helper()
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	return library
}

func TestCheckpoint33Diagnostics(t *testing.T) {
	suffix := " Then collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	for _, tc := range []struct{ source, category string }{
		{"First compute the lower-bound position of in the reference sequence." + suffix, "reference"},
		{"First compute the lower-bound position of the candidate in." + suffix, "reference"},
		{"First compute the lower-bound position of the reference sequence in the reference sequence." + suffix, "type"},
		{"First compute the lower-bound position of the candidate in the candidate." + suffix, "type"},
		{"First compute the lower-bound position of the candidate in the distinct values of the reference sequence." + suffix, "type"},
		{"First compute the lower-bound position of the candidate in the reference sequence trailing." + suffix, "syntax"},
	} {
		c, v, p := checkpoint33Config(t)
		_, err := Compile(tc.source, c, v, p)
		if category33(err) != tc.category {
			t.Fatalf("%q category = %v", tc.source, err)
		}
	}
	for _, mutate := range []func(*Vocabulary){
		func(v *Vocabulary) {
			v.Terms[len(v.Terms)-1].Realization.Bindings = v.Terms[len(v.Terms)-1].Realization.Bindings[:1]
		},
		func(v *Vocabulary) {
			v.Terms[len(v.Terms)-1].Realization.Bindings = append(v.Terms[len(v.Terms)-1].Realization.Bindings, v.Terms[len(v.Terms)-1].Realization.Bindings[0])
		},
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Realization.Bindings[0].Actual = "unknown" },
		func(v *Vocabulary) { v.Definitions[len(v.Definitions)-2].Result = "pair<int64,int64>" },
	} {
		c, v, p := checkpoint33Config(t)
		mutate(&v)
		if _, err := Compile(batchLowerBound33, c, v, p); err == nil {
			t.Fatal("invalid parameterized realization accepted")
		}
	}

	// The new scalar frame does not win by parser priority over an otherwise
	// valid sequence-concept interpretation at a preparation boundary.
	c, v, p := checkpoint33Config(t)
	var competing Term
	for _, term := range v.Terms {
		if term.Category == "sequence_concept" && term.Operation == "parameterized_produce" {
			competing = term
			break
		}
	}
	if competing.ID == "" {
		t.Fatal("missing parameterized sequence-concept ambiguity fixture")
	}
	competing.ID = "competing-position-sequence"
	competing.Canonical = "the lower-bound position of"
	competing.Forms = []string{"the lower-bound position of"}
	competing.ResultForms = []string{"that competing sequence"}
	v.Terms = append(v.Terms, competing)
	_, err := Compile("First compute the lower-bound position of the candidate in the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence.", c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) < 2 {
		t.Fatalf("cross-family ambiguity = %#v", err)
	}
}

func TestCheckpoint33PreparedSourceProvenanceAndIndependentCalls(t *testing.T) {
	source := "First compute a copy of the reference sequence. Then " + strings.ReplaceAll(batchLowerBound33, "the reference sequence", "that copy")
	x := run33(t, source, []int64{0, 3, 4, 10}, []int64{1, 3, 3, 3, 7, 9}, 3, 3)
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{0, 1, 4, 6}) || len(definitionEvents(x, "integer-sequence-copy")) != 2 || len(searchInvocations33(x)) != 4 {
		t.Fatalf("prepared-source batch = %#v copy=%d calls=%d", x.Collection, len(definitionEvents(x, "integer-sequence-copy")), len(searchInvocations33(x)))
	}
	lengths := lengthEvents32(x)
	if len(lengths) != 4 || lengths[0].Source == "input:reference" || lengths[0].SourceActivation == 0 {
		t.Fatalf("prepared source identity = %#v", lengths)
	}
	for _, event := range lengths[1:] {
		if event.Source != lengths[0].Source || event.SourceActivation != lengths[0].SourceActivation {
			t.Fatalf("producer identity changed across calls: %#v", lengths)
		}
	}
	activation := map[uint64]bool{}
	for _, event := range x.Trace {
		if event.Kind == "accumulator_initialize" {
			activation[event.Activation] = true
		}
	}
	if len(activation) != 4 {
		t.Fatalf("search interval activations were not independent: %v", activation)
	}
	if !reflect.DeepEqual(positions25(x), []int64{3, 1, 0, 3, 1, 0, 3, 5, 4, 3, 5}) {
		t.Fatalf("prepared-source reads = %v", positions25(x))
	}
}

func TestCheckpoint33EligibleCompletedSequenceSource(t *testing.T) {
	source := "Collect the distinct values of the input in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the lower-bound position of that value in those values before appending it."
	x := run33(t, source, []int64{1, 3, 3, 7}, []int64{99}, 0, 0)
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{0, 1, 2}) || len(searchInvocations33(x)) != 3 || len(lengthEvents32(x)) != 3 || !reflect.DeepEqual(positions25(x), []int64{1, 0, 1, 0, 1, 2}) {
		t.Fatalf("completed-result source = %#v calls=%d lengths=%d reads=%v", x.Collection, len(searchInvocations33(x)), len(lengthEvents32(x)), positions25(x))
	}
	lengths := lengthEvents32(x)
	if lengths[0].Source == "input:input" || lengths[0].SourceActivation == 0 {
		t.Fatalf("completed source provenance = %#v", lengths)
	}
	for _, event := range lengths[1:] {
		if event.Source != lengths[0].Source || event.SourceActivation != lengths[0].SourceActivation {
			t.Fatalf("completed source identity changed: %#v", lengths)
		}
	}
}

func TestCheckpoint33FailuresBudgetSkippingAndPreflight(t *testing.T) {
	// The first occurrence completes, but doubling the second overflows before
	// that occurrence can enter search or append. Failed execution publishes no
	// partial collection.
	overflowDoc := compile33(t, computedTargets33, nil)
	overflow, err := Execute(overflowDoc, inputs33([]int64{0, math.MaxInt64}, []int64{1, 3}, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || overflow.Collection != nil || len(searchInvocations33(overflow)) != 1 || count24(overflow, "insert") != 1 {
		t.Fatalf("parameter overflow = %v/%#v", err, overflow)
	}

	// Replace only the selected ordinary body's source with a valid body that
	// fails at runtime. Entry occurs, but neither an integer nor collection is
	// successfully published.
	brokenBody := "Return the quotient of the supplied target and the difference of one and one using checked subtraction using checked division."
	broken := compile33(t, batchLowerBound33, func(_ *Context, v *Vocabulary) { v.Sources["direct-full-lower-bound.txt"] = brokenBody })
	failed, err := Execute(broken, inputs33([]int64{3}, []int64{1, 3}, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_division_by_zero" || failed.Collection != nil || len(searchInvocations33(failed)) != 1 || count24(failed, "insert") != 0 {
		t.Fatalf("failure inside search = %v/%#v", err, failed)
	}
	eager := compile33(t, preparedPosition33, func(_ *Context, v *Vocabulary) { v.Sources["direct-full-lower-bound.txt"] = brokenBody })
	eagerFailure, err := Execute(eager, inputs33([]int64{1}, []int64{1, 3}, 3, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || eagerFailure.Collection != nil || len(searchInvocations33(eagerFailure)) != 1 || count24(eagerFailure, "visit") != 0 {
		t.Fatalf("eager prepared-call failure = %v/%#v", err, eagerFailure)
	}

	one := run33(t, batchLowerBound33, []int64{3}, []int64{1, 3, 3}, 0, 0)
	var completionStep uint64
	for _, event := range definitionEvents(one, "direct-full-lower-bound") {
		if event.Kind == "definition_return" {
			completionStep = event.Step
		}
	}
	cut, err := Execute(compile33(t, batchLowerBound33, nil), inputs33([]int64{3}, []int64{1, 3, 3}, 0, 0), ExecutionOptions{StepBudget: completionStep, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || cut.Collection != nil || len(searchInvocations33(cut)) != 1 || len(definitionEvents(cut, "direct-full-lower-bound")) != 2 || count24(cut, "insert") != 0 {
		t.Fatalf("post-search budget = %v/%#v", err, cut)
	}

	skippedSource := "If the candidate is greater than the candidate, " + batchLowerBound33 + " Otherwise, collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	skippedDoc := compile33(t, skippedSource, nil)
	skipped, err := Execute(skippedDoc, inputs33([]int64{3}, []int64{1, 3}, 3, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || skipped.Collection == nil || !reflect.DeepEqual(*skipped.Collection, []int64{3}) || len(searchInvocations33(skipped)) != 0 {
		t.Fatalf("skipped expression call = %v/%#v", err, skipped)
	}
	marked := false
	visitNodes(skippedDoc.Body, func(n *Node) {
		if !marked && n.Kind == "definition_instance" && n.Instance != nil && n.Instance.Definition == "direct-full-lower-bound" {
			n.Deferred, marked = true, true
		}
	})
	preflight, err := Execute(skippedDoc, inputs33([]int64{3}, []int64{1, 3}, 3, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !marked || !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" || preflight.Steps != 0 || preflight.Collection != nil {
		t.Fatalf("whole-tree call preflight = %v/%v/%#v", marked, err, preflight)
	}
}

func TestCheckpoint33EnclosingOrdinaryInstancesAreFreshAndIsolated(t *testing.T) {
	c, v, p := checkpoint33Config(t)
	c.Inputs = append(c.Inputs,
		Input{ID: "first-targets", Forms: []string{"the first targets"}, Type: "sequence<int64>"},
		Input{ID: "first-reference", Forms: []string{"the first reference"}, Type: "sequence<int64>"},
		Input{ID: "second-targets", Forms: []string{"the second targets"}, Type: "sequence<int64>"},
		Input{ID: "second-reference", Forms: []string{"the second reference"}, Type: "sequence<int64>"},
	)
	v.Definitions = append(v.Definitions, Definition{
		ID: "batch-search-wrapper", Result: "sequence<int64>", BodyFile: "batch-search-wrapper.txt",
		Participants: []Formal{
			{ID: "wrapper-targets", Forms: []string{"the wrapper targets"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "wrapper-reference", Forms: []string{"the wrapper reference"}, Type: "sequence<int64>", Access: "read_only"},
		},
	})
	v.Sources["batch-search-wrapper.txt"] = strings.NewReplacer("the input", "the wrapper targets", "the reference sequence", "the wrapper reference").Replace(batchLowerBound33)
	library := mustLibrary(t, v, p)
	if err := library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "batch-search-wrapper", Bindings: []Binding{{Formal: "wrapper-reference", Actual: "reference"}, {Formal: "wrapper-targets", Actual: "targets"}}}
	makeInstance := func(targets, reference string) *Node {
		n, err := r.instantiate(realization, map[string]Reference{
			"targets": {ID: "input:" + targets, Type: "sequence<int64>"}, "reference": {ID: "input:" + reference, Type: "sequence<int64>"},
		}, Origin{Kind: "test"})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	first := makeInstance("first-targets", "first-reference")
	second := makeInstance("second-targets", "second-reference")
	firstIDs := map[string]bool{}
	visitNodes(first, func(n *Node) {
		if n.ID != "" {
			firstIDs[n.ID] = true
		}
		if n.Binder != nil {
			firstIDs[n.Binder.ID] = true
		}
		if n.Store != nil {
			firstIDs[n.Store.ID] = true
		}
		if n.Target != "" {
			firstIDs[n.Target] = true
		}
	})
	visitNodes(second, func(n *Node) {
		for _, id := range []string{n.ID, n.Target} {
			if id != "" && firstIDs[id] {
				t.Fatalf("instance-local ID reused: %s", id)
			}
		}
		if n.Binder != nil && firstIDs[n.Binder.ID] {
			t.Fatalf("instance binder reused: %s", n.Binder.ID)
		}
		if n.Store != nil && firstIDs[n.Store.ID] {
			t.Fatalf("instance store reused: %s", n.Store.ID)
		}
	})
	continued, err := r.consumeResult(first, Binder{ID: "first-wrapper-result", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	composition := &Composition{Version: "checkpoint-33-test", Inputs: c.Inputs, Body: continued, Commitments: map[string]Commitment{}}
	firstTargets, firstReference := []int64{0, 4}, []int64{1, 3, 3, 7}
	secondTargets, secondReference := []int64{3, 10}, []int64{1, 3, 3, 3, 7, 9}
	inputs := inputs33(nil, nil, 0, 0)
	inputs["first-targets"], inputs["first-reference"] = RuntimeSequence(firstTargets), RuntimeSequence(firstReference)
	inputs["second-targets"], inputs["second-reference"] = RuntimeSequence(secondTargets), RuntimeSequence(secondReference)
	for run := 0; run < 2; run++ {
		x, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{1, 6}) || len(searchInvocations33(x)) != 4 || len(lengthEvents32(x)) != 4 {
			t.Fatalf("independent run %d = %v/%#v", run, err, x.Collection)
		}
		wrappers := definitionEvents(x, "batch-search-wrapper")
		if len(wrappers) != 4 || wrappers[0].Kind != "definition_enter" || wrappers[1].Kind != "definition_return" || wrappers[2].Step <= wrappers[1].Step {
			t.Fatalf("caller continuation = %#v", wrappers)
		}
		if !reflect.DeepEqual(positions25(x), []int64{2, 1, 0, 2, 3, 3, 1, 0, 3, 5}) {
			t.Fatalf("independent reads = %v", positions25(x))
		}
	}
	if !reflect.DeepEqual(firstTargets, []int64{0, 4}) || !reflect.DeepEqual(firstReference, []int64{1, 3, 3, 7}) || !reflect.DeepEqual(secondTargets, []int64{3, 10}) || !reflect.DeepEqual(secondReference, []int64{1, 3, 3, 3, 7, 9}) {
		t.Fatal("runtime mutated caller-owned inputs")
	}
}
