package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	preparedDistinct = "First compute the distinct values of the reference sequence. Then compute the number of values in those values. Then collect those values in encounter order into a fresh sequence. Retain each value only when it is greater than that number."
	preparedTwice    = "First compute the distinct values of the reference sequence. Then compute the number of values in those values. Then compute the sum of values in those values. Then collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than that number and it is greater than that sum."
	preparedSelect   = "First compute the number of values in the reference sequence. Then compute the values above that number in the input sequence. Then sum those values in encounter order. Include every occurrence."
	preparedSearch   = "First compute a copy of the reference sequence. Then determine whether the candidate belongs to that copy by searching that copy in encounter order for a value equal to the candidate. Stop at the first matching value."
)

func checkpoint13Config(t *testing.T, candidate bool) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := preparationConfig(t, false)
	if candidate {
		c.Inputs = append(c.Inputs, Input{ID: "candidate", Forms: []string{"the candidate"}, Type: "int64"})
	}
	return c, v, p
}

func compile13(t *testing.T, source string, candidate bool) *Composition {
	t.Helper()
	c, v, p := checkpoint13Config(t, candidate)
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func sequenceBinderChain(t *testing.T, d *Composition) []Binder {
	t.Helper()
	var out []Binder
	for n := d.Body; n != nil && n.Kind == "bind_result"; n = n.Items[1] {
		if n.Binder == nil {
			t.Fatal("result binder missing")
		}
		out = append(out, *n.Binder)
	}
	return out
}

func selectedDefinitionOrder(x Execution, selected ...string) []string {
	wanted := map[string]bool{}
	for _, id := range selected {
		wanted[id] = true
	}
	var out []string
	for _, id := range enteredDefinitions(x) {
		if wanted[id] {
			out = append(out, id)
		}
	}
	return out
}

func TestPreparedSequenceApprovedDescriptions(t *testing.T) {
	inputs := integerInputs([]int64{1, 3, 11, 12}, []int64{9, 9, 2})
	for _, tc := range []struct {
		name, source string
		want         []int64
		order        []string
	}{
		{"shared final", preparedDistinct, []int64{9}, []string{"stable-integer-collection", "integer-count"}},
		{"two scalars", preparedTwice, []int64{12}, []string{"stable-integer-collection", "integer-count", "integer-sum"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := compile13(t, tc.source, false)
			x, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
			if err != nil || !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatalf("result %v: %v", x.Collection, err)
			}
			if got := selectedDefinitionOrder(x, "stable-integer-collection", "integer-count", "integer-sum"); !reflect.DeepEqual(got, tc.order) {
				t.Fatalf("producer order %v", got)
			}
			binders := sequenceBinderChain(t, d)
			if len(binders) < 2 || binders[0].Type != "sequence<int64>" {
				t.Fatalf("typed binders %#v", binders)
			}
			seqID := binders[0].ID
			uses := 0
			visitNodes(d.Body, func(n *Node) {
				for _, ref := range []*Reference{n.Source, n.Left, n.Right} {
					if ref != nil && ref.ID == seqID {
						uses++
					}
				}
				if n.Instance != nil {
					for _, b := range n.Instance.Bindings {
						if b.Actual.ID == seqID {
							uses++
						}
					}
				}
			})
			if uses < 2 {
				t.Fatalf("prepared sequence has only %d consumers", uses)
			}
			var sequenceBind TraceEvent
			for _, event := range x.Trace {
				if event.Kind == "result_bind" && event.SemanticID == seqID {
					sequenceBind = event
				}
			}
			visits := 0
			for _, event := range x.Trace {
				if event.Kind == "visit" && event.Source == sequenceBind.Source {
					visits++
					if event.SourceActivation != sequenceBind.SourceActivation {
						t.Fatalf("consumer did not use returned sequence provenance: %#v", event)
					}
				}
			}
			if visits != 4 {
				t.Fatalf("prepared sequence consumer visits %d", visits)
			}
		})
	}

	d := compile13(t, preparedSelect, false)
	x, err := Execute(d, integerInputs([]int64{1, 3, 4, 5}, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 9 || !reflect.DeepEqual(selectedDefinitionOrder(x, "integer-count", "integer-selection"), []string{"integer-count", "integer-selection"}) {
		t.Fatalf("prepared selection: %v %#v %v", err, x.Integer, enteredDefinitions(x))
	}
}

func TestPreparedSequenceSearchAndNestedComposition(t *testing.T) {
	d := compile13(t, preparedSearch, true)
	binders := sequenceBinderChain(t, d)
	if len(binders) != 1 || binders[0].Type != "sequence<int64>" || len(d.Outcome.Participants) != 2 || d.Outcome.Participants[1].ID != binders[0].ID {
		t.Fatalf("requested source binding %#v %#v", binders, d.Outcome.Participants)
	}
	traversalUses := 0
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "traverse" && n.Source != nil && n.Source.ID == binders[0].ID {
			traversalUses++
		}
	})
	if traversalUses != 1 {
		t.Fatalf("executed search source uses prepared binder %d times", traversalUses)
	}
	for _, tc := range []struct {
		candidate int64
		want      bool
		seen      []int64
	}{{7, true, []int64{4, 7}}, {8, false, []int64{4, 7, 4}}} {
		x, err := Execute(d, map[string]RuntimeValue{"input": RuntimeSequence(nil), "reference": RuntimeSequence([]int64{4, 7, 4}), "candidate": RuntimeInt(tc.candidate)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Result == nil || *x.Result != tc.want || !reflect.DeepEqual(selectedDefinitionOrder(x, "integer-sequence-copy"), []string{"integer-sequence-copy"}) {
			t.Fatalf("candidate %d: %v %#v", tc.candidate, err, x.Result)
		}
		var sequenceBind TraceEvent
		for _, e := range x.Trace {
			if e.Kind == "result_bind" && e.SemanticID == binders[0].ID {
				sequenceBind = e
			}
		}
		if sequenceBind.Source == "" {
			t.Fatal("prepared sequence result was not bound")
		}
		var seen []int64
		for _, e := range x.Trace {
			if e.Kind == "equality" && e.Left != nil && e.Left.Reference != "" {
				seen = append(seen, e.Left.Value)
				if e.Left.Source != sequenceBind.Source || e.Left.SourceActivation != sequenceBind.SourceActivation {
					t.Fatalf("comparison lost prepared returned-source provenance: %#v bind %#v", e.Left, sequenceBind)
				}
			}
		}
		if !reflect.DeepEqual(seen, tc.seen) {
			t.Fatalf("comparisons %v", seen)
		}
	}

	nested := "First compute a copy of the distinct values of the reference sequence. Then count that copy in encounter order. Include every occurrence."
	n := compile13(t, nested, false)
	x, err := Execute(n, integerInputs(nil, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 2 || !reflect.DeepEqual(selectedDefinitionOrder(x, "stable-integer-collection", "integer-sequence-copy"), []string{"stable-integer-collection", "integer-sequence-copy"}) {
		t.Fatalf("nested preparation: %v %#v %v", err, x.Integer, enteredDefinitions(x))
	}
	if len(sequenceBinderChain(t, n)) != 1 {
		t.Fatal("nested intermediate escaped as a preparation declaration")
	}

	preparedIntoConcept := "First compute the distinct values of the reference sequence. Then compute a copy of those values. Then count that copy in encounter order. Include every occurrence."
	n = compile13(t, preparedIntoConcept, false)
	x, err = Execute(n, integerInputs(nil, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 2 || !reflect.DeepEqual(selectedDefinitionOrder(x, "stable-integer-collection", "integer-sequence-copy"), []string{"stable-integer-collection", "integer-sequence-copy"}) {
		t.Fatalf("prepared sequence formal/result composition: %v %#v", err, x.Integer)
	}
}

func TestPreparedSequenceOwnershipFailureAndScope(t *testing.T) {
	d := compile13(t, preparedDistinct, false)
	input := []int64{1, 3, 11, 12}
	reference := []int64{9, 9, 2}
	x, err := Execute(d, integerInputs(input, reference), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{9}) || !reflect.DeepEqual(input, []int64{1, 3, 11, 12}) || !reflect.DeepEqual(reference, []int64{9, 9, 2}) {
		t.Fatalf("ownership result: %v %#v", err, x.Collection)
	}
	(*x.Collection)[0] = 100
	*x.Collection = append(*x.Collection, 101)
	if !reflect.DeepEqual(input, []int64{1, 3, 11, 12}) || !reflect.DeepEqual(reference, []int64{9, 9, 2}) {
		t.Fatal("fresh returned collection aliased caller-owned input")
	}
	x2, err := Execute(d, integerInputs(input, reference), ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*x2.Collection, []int64{9}) {
		t.Fatal("result/runtime state aliased across runs")
	}

	failure := "First compute a copy of the reference sequence. Then compute the sum of values in that copy. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	f := compile13(t, failure, false)
	final := f.Body
	for final.Kind == "bind_result" {
		final = final.Items[1]
	}
	var finalStore string
	visitNodes(final, func(n *Node) {
		if n.Store != nil {
			finalStore = n.Store.ID
		}
	})
	fx, err := Execute(f, integerInputs([]int64{1}, []int64{math.MaxInt64, 1}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || fx.Collection != nil {
		t.Fatalf("overflow: %v %#v", err, fx.Collection)
	}
	if got := selectedDefinitionOrder(fx, "integer-sequence-copy", "integer-sum"); !reflect.DeepEqual(got, []string{"integer-sequence-copy", "integer-sum"}) {
		t.Fatalf("failure order %v", got)
	}
	for _, e := range fx.Trace {
		if e.Kind == "store_create" && e.Source == finalStore {
			t.Fatal("final collection began after failure")
		}
	}
	valid, err := Execute(f, integerInputs([]int64{1}, []int64{2, 3}), ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*valid.Collection, []int64{1}) {
		t.Fatal("valid execution affected by prior failure")
	}

	for _, source := range []string{
		"First compute the distinct values of the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than those values.",
		"First compute the number of values in the reference sequence. Then collect that number in encounter order into a fresh sequence. Retain every occurrence.",
		"First compute the number of values in those values. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence.",
		"First compute the distinct values of the reference sequence. Then compute the distinct values of the input. Then count those values in encounter order. Include every occurrence.",
	} {
		_, err := Compile(source, func() Context { c, _, _ := checkpoint13Config(t, false); return c }(), func() Vocabulary { _, v, _ := checkpoint13Config(t, false); return v }(), func() Profile { _, _, p := checkpoint13Config(t, false); return p }())
		if !errors.As(err, &diagnostic) {
			t.Fatalf("expected local diagnostic: %s", source)
		}
	}
}

func TestPreparedSequenceLifetimeEmptyBudgetAndPreflight(t *testing.T) {
	d := compile13(t, preparedTwice, false)
	x, err := Execute(d, integerInputs(nil, nil), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{}) || !reflect.DeepEqual(selectedDefinitionOrder(x, "stable-integer-collection", "integer-count", "integer-sum"), []string{"stable-integer-collection", "integer-count", "integer-sum"}) {
		t.Fatalf("empty eager execution: %v %#v %v", err, x.Collection, enteredDefinitions(x))
	}
	seqBinder := sequenceBinderChain(t, d)[0]
	var bound TraceEvent
	bindIndex, releaseIndex := -1, -1
	consumerActivations := map[uint64]bool{}
	for i, e := range x.Trace {
		if e.Kind == "result_bind" && e.SemanticID == seqBinder.ID {
			bound = e
			bindIndex = i
		}
		if e.Kind == "store_release" && releaseIndex < 0 {
			releaseIndex = i
		}
	}
	for _, e := range x.Trace {
		if e.Kind == "visit" && e.Source == bound.Source {
			consumerActivations[e.SourceActivation] = true
		}
	}
	if bound.SourceActivation == 0 || releaseIndex < 0 || bindIndex < 0 || releaseIndex >= bindIndex {
		t.Fatalf("prepared return lifetime: release index=%d bind index=%d bind=%#v", releaseIndex, bindIndex, bound)
	}
	for activation := range consumerActivations {
		if activation != bound.SourceActivation {
			t.Fatalf("consumer reconstructed prepared sequence: %d != %d", activation, bound.SourceActivation)
		}
	}

	inputs := integerInputs([]int64{1}, []int64{math.MaxInt64, 1})
	failure := compile13(t, "First compute a copy of the reference sequence. Then compute the sum of values in that copy. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence.", false)
	foundPreparationBudget, foundConsumerBudget := false, false
	for budget := uint64(1); budget < 200; budget++ {
		bx, e := Execute(failure, inputs, ExecutionOptions{StepBudget: budget, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(e, &diagnostic) || diagnostic.Category != "execution_budget" {
			continue
		}
		order := selectedDefinitionOrder(bx, "integer-sequence-copy", "integer-sum")
		returned := map[string]bool{}
		for _, event := range bx.Trace {
			if event.Kind == "definition_return" && event.Reason == "" {
				returned[event.Definition] = true
			}
		}
		if reflect.DeepEqual(order, []string{"integer-sequence-copy"}) && !returned["integer-sequence-copy"] {
			foundPreparationBudget = true
		}
		if reflect.DeepEqual(order, []string{"integer-sequence-copy", "integer-sum"}) && returned["integer-sequence-copy"] && !returned["integer-sum"] && bx.Collection == nil {
			foundConsumerBudget = true
		}
	}
	if !foundPreparationBudget || !foundConsumerBudget {
		t.Fatalf("missing budget phases: preparation=%v consumer=%v", foundPreparationBudget, foundConsumerBudget)
	}

	preflight := compile13(t, "First compute a copy of the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence.", false)
	preflight.Body.Items[0].Deferred = true
	_, err = Execute(preflight, integerInputs(nil, nil), ExecutionOptions{StepBudget: DefaultStepBudget})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" {
		t.Fatalf("unused sequence preparation preflight: %v", err)
	}
}

func TestPreparedSequenceSourceReplacement(t *testing.T) {
	c, original, p := checkpoint13Config(t, false)
	run := func(v Vocabulary) (*Composition, Execution) {
		d, err := Compile(preparedDistinct, c, v, p)
		if err != nil {
			t.Fatal(err)
		}
		x, err := Execute(d, integerInputs(nil, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil {
			t.Fatal(err)
		}
		return d, x
	}
	_, before := run(original)
	replaced := original
	replaced.Sources = make(map[string]string, len(original.Sources))
	for path, source := range original.Sources {
		replaced.Sources[path] = source
	}
	var distinctBody, copyBody string
	for _, definition := range replaced.Definitions {
		if definition.ID == "stable-integer-collection" {
			distinctBody = definition.BodyFile
		}
		if definition.ID == "integer-sequence-copy" {
			copyBody = definition.BodyFile
		}
	}
	replaced.Sources[distinctBody] = replaced.Sources[copyBody]
	_, after := run(replaced)
	if !reflect.DeepEqual(*before.Collection, []int64{9}) || !reflect.DeepEqual(*after.Collection, []int64{9, 9}) {
		t.Fatalf("source replacement results before=%v after=%v", *before.Collection, *after.Collection)
	}
	for _, x := range []Execution{before, after} {
		if got := selectedDefinitionOrder(x, "stable-integer-collection", "integer-count"); !reflect.DeepEqual(got, []string{"stable-integer-collection", "integer-count"}) {
			t.Fatalf("replacement producer count/order %v", got)
		}
	}
}

func TestSequenceNounAndPreparationAmbiguity(t *testing.T) {
	c, v, p := checkpoint13Config(t, false)
	for _, source := range []string{
		"Collect the input values in encounter order into a fresh sequence. Retain every occurrence.",
		"Collect the input sequence values in encounter order into a fresh sequence. Retain every occurrence.",
	} {
		if _, err := Compile(source, c, v, p); err != nil {
			t.Fatalf("optional sequence noun: %v", err)
		}
	}
	for _, source := range []string{
		"Collect the input sequence sequence values in encounter order into a fresh sequence. Retain every occurrence.",
	} {
		if _, err := Compile(source, c, v, p); err == nil {
			t.Fatal("repeated sequence noun accepted")
		}
	}
	overlap := c
	overlap.Inputs[0].Forms = append(overlap.Inputs[0].Forms, "the input sequence")
	_, err := Compile("Collect the input sequence values in encounter order into a fresh sequence. Retain every occurrence.", overlap, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" {
		t.Fatalf("overlapping form ambiguity: %v", err)
	}

	conflict := c
	conflict.Inputs = append(conflict.Inputs, Input{ID: "context-values", Forms: []string{"those values"}, Type: "sequence<int64>"})
	_, err = Compile(preparedDistinct, conflict, v, p)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" {
		t.Fatalf("context/preparation ambiguity: %v", err)
	}

	repeated := "First compute the distinct values of the reference sequence. Then compute the distinct values of the input. Then count those values in encounter order. Include every occurrence."
	_, err = Compile(repeated, c, v, p)
	if !errors.As(err, &diagnostic) || len(diagnostic.Candidates) != 2 || diagnostic.Candidates[0].ID == diagnostic.Candidates[1].ID || reflect.DeepEqual(diagnostic.Candidates[0].Declaration, diagnostic.Candidates[1].Declaration) {
		t.Fatalf("prepared declaration diagnostics: %#v", diagnostic)
	}
}

func TestPreparedSequenceDoesNotReplaceCollectedDestination(t *testing.T) {
	source := "First compute the distinct values of the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain each value only when it is absent from the collected sequence, using linear search."
	d := compile13(t, source, false)
	prepared := sequenceBinderChain(t, d)[0].ID
	var finalStore string
	visitNodes(d.Body, func(n *Node) {
		if n.Store != nil && n.Store.Owner != "" {
			finalStore = n.Store.ID
		}
	})
	if finalStore == "" || finalStore == prepared {
		t.Fatalf("mutable destination and prepared result not distinct: %q %q", finalStore, prepared)
	}
	memberships := 0
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "membership" && n.Source != nil && n.Source.ID == finalStore {
			memberships++
		}
	})
	if memberships != 1 {
		t.Fatalf("retention did not resolve collected destination: %d", memberships)
	}
	x, err := Execute(d, integerInputs([]int64{1, 1, 2}, []int64{9, 9, 2}), ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{1, 2}) {
		t.Fatalf("collected destination result: %v %#v", err, x.Collection)
	}
}

func TestPreparedSequenceInsideOrdinaryDefinition(t *testing.T) {
	_, v, p := checkpoint13Config(t, false)
	v.Definitions = append(v.Definitions, Definition{ID: "prepared-sequence-filter", Result: "sequence<int64>", BodyFile: "prepared-sequence-filter.txt", Participants: []Formal{{ID: "reference", Forms: []string{"the local reference"}, Type: "sequence<int64>", Access: "read_only"}}})
	v.Sources = func() map[string]string {
		out := make(map[string]string, len(v.Sources)+1)
		for k, source := range v.Sources {
			out[k] = source
		}
		out["prepared-sequence-filter.txt"] = strings.ReplaceAll(preparedDistinct, "the reference sequence", "the local reference")
		return out
	}()
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "prepared-sequence-filter", Bindings: []Binding{{Formal: "reference", Actual: "source"}}}
	instantiate := func(id string) *Node {
		n, err := r.instantiate(realization, map[string]Reference{"source": {ID: "input:" + id, Type: "sequence<int64>"}}, Origin{Kind: "test"})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	a, b := instantiate("a"), instantiate("b")
	identities := func(root *Node) map[string]bool {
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
		})
		return out
	}
	aIDs, bIDs := identities(a), identities(b)
	for id := range aIDs {
		if bIDs[id] {
			t.Fatalf("nested local identity shared: %s", id)
		}
	}
	preparedIDs := func(root *Node) map[string]bool {
		out := map[string]bool{}
		for n := root.Items[0]; n != nil && n.Kind == "bind_result"; n = n.Items[1] {
			out[n.Binder.ID] = true
		}
		return out
	}
	aPrepared, bPrepared := preparedIDs(a), preparedIDs(b)
	allPrepared := map[string]bool{}
	for id := range aPrepared {
		allPrepared[id] = true
	}
	for id := range bPrepared {
		allPrepared[id] = true
	}
	for i, root := range []*Node{a, b} {
		declared := []map[string]bool{aPrepared, bPrepared}[i]
		if len(declared) != 2 {
			t.Fatalf("nested preparations %#v", declared)
		}
		visitNodes(root, func(n *Node) {
			if n.Instance == nil {
				return
			}
			for _, binding := range n.Instance.Bindings {
				if allPrepared[binding.Actual.ID] && !declared[binding.Actual.ID] {
					t.Fatalf("reference escaped corresponding declarations: %s", binding.Actual.ID)
				}
			}
		})
	}
	execute := func(root *Node, inputs map[string]RuntimeValue) Execution {
		x, err := Execute(&Composition{Inputs: []Input{{ID: "a", Type: "sequence<int64>"}, {ID: "b", Type: "sequence<int64>"}}, Body: root}, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	inputs := map[string]RuntimeValue{"a": RuntimeSequence([]int64{9, 9, 2}), "b": RuntimeSequence([]int64{7, 7, 1, 3})}
	ax, bx := execute(a, inputs), execute(b, inputs)
	if !reflect.DeepEqual(*ax.Collection, []int64{9}) || !reflect.DeepEqual(*bx.Collection, []int64{7}) {
		t.Fatalf("nested results A=%v B=%v", *ax.Collection, *bx.Collection)
	}
	ax2 := execute(a, inputs)
	if !reflect.DeepEqual(*ax.Collection, *ax2.Collection) {
		t.Fatal("nested repeated execution shared state")
	}

	escaping := v
	escaping.Definitions = append(append([]Definition{}, v.Definitions...), Definition{ID: "sequence-escape", Result: "int64", BodyFile: "sequence-escape.txt", Participants: []Formal{{ID: "input", Forms: []string{"the escape input"}, Type: "sequence<int64>", Access: "read_only"}}})
	escaping.Sources = func() map[string]string {
		out := make(map[string]string, len(v.Sources)+1)
		for k, source := range v.Sources {
			out[k] = source
		}
		out["sequence-escape.txt"] = "Count those values in encounter order. Include every occurrence."
		return out
	}()
	bad, err := newDefinitionLibrary(escaping, p)
	if err != nil {
		t.Fatal(err)
	}
	var diagnostic *Diagnostic
	if err := bad.checkAll(); !errors.As(err, &diagnostic) || diagnostic.Category != "reference" {
		t.Fatalf("escaping sequence preparation: %v", err)
	}
}
