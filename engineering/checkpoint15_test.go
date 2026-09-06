package engineering

import (
	"errors"
	"math"
	"reflect"
	"sort"
	"testing"
)

const checkpoint15MixedInteger = "First compute the number of values in the reference sequence. Then if that number is greater than the threshold, first compute the sum of values in the input sequence. Then count the input values in encounter order. Include each value only when it is greater than that sum. Otherwise, first compute the sum of values in the reference sequence. Then count the input values in encounter order. Include each value only when it is greater than that sum."

const checkpoint15MixedSequence = "First compute a copy of the reference sequence. Then if the threshold is greater than the cutoff, first compute the distinct values of that copy. Then collect those values in encounter order into a fresh sequence. Retain every occurrence. Otherwise, collect that copy in encounter order into a fresh sequence. Retain every occurrence."

func TestCheckpoint15OuterAndLocalPreparationsCompose(t *testing.T) {
	d := compile14(t, checkpoint15MixedInteger)
	for _, tc := range []struct {
		threshold int64
		want      int64
		sumSource []int64
	}{{1, 2, []int64{-5, 2, 4}}, {2, 1, []int64{1, 1}}} {
		x, err := Execute(d, conditionalInputs([]int64{-5, 2, 4}, []int64{1, 1}, tc.threshold, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("threshold %d: %v %#v", tc.threshold, err, x.Integer)
		}
		if got := selectedDefinitionOrder(x, "integer-count", "integer-sum"); !reflect.DeepEqual(got, []string{"integer-count", "integer-sum"}) {
			t.Fatalf("producer order %v", got)
		}
		var contributions []int64
		for _, event := range x.Trace {
			if event.Kind == "accumulator_update" && event.Contribution != nil {
				contributions = append(contributions, *event.Contribution)
			}
		}
		wantContributions := append([]int64{1, 1}, tc.sumSource...)
		wantContributions = append(wantContributions, make([]int64, tc.want)...)
		for i := len(wantContributions) - int(tc.want); i < len(wantContributions); i++ {
			wantContributions[i] = 1
		}
		if !reflect.DeepEqual(contributions, wantContributions) {
			t.Fatalf("threshold %d contributions %v want %v", tc.threshold, contributions, wantContributions)
		}
		var localBind TraceEvent
		for _, event := range x.Trace {
			if event.Kind == "result_bind" && event.ResultType == "int64" {
				localBind = event
			}
		}
		comparisons := 0
		for _, event := range x.Trace {
			if event.Kind == "greater_than" && event.Right != nil && event.Right.Reference == localBind.SemanticID {
				comparisons++
				if event.Right.Source != localBind.Source || event.Right.SourceActivation != localBind.SourceActivation {
					t.Fatalf("comparison lost selected sum provenance: bind=%#v comparison=%#v", localBind, event)
				}
			}
		}
		if comparisons != 3 {
			t.Fatalf("selected sum reached %d final comparisons", comparisons)
		}
	}
}

func TestCheckpoint15SequencePreparationThroughConditional(t *testing.T) {
	d := compile14(t, checkpoint15MixedSequence)
	for _, tc := range []struct {
		threshold, cutoff int64
		want              []int64
		distinctCount     int
	}{{2, 1, []int64{4, 7}, 1}, {1, 2, []int64{4, 7, 4}, 0}} {
		input := []int64{9}
		reference := []int64{4, 7, 4}
		x, err := Execute(d, conditionalInputs(input, reference, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatalf("sequence: %v %#v", err, x.Collection)
		}
		if got := len(selectedDefinitionOrder(x, "stable-integer-collection")); got != tc.distinctCount {
			t.Fatalf("distinct activations %d", got)
		}
		if got := selectedDefinitionOrder(x, "integer-sequence-copy"); !reflect.DeepEqual(got, []string{"integer-sequence-copy"}) {
			t.Fatalf("outer copy %v", got)
		}
		var sequenceBinds []TraceEvent
		for _, event := range x.Trace {
			if event.Kind == "result_bind" && event.ResultType == "sequence<int64>" {
				sequenceBinds = append(sequenceBinds, event)
			}
		}
		selectedBind := sequenceBinds[0]
		if tc.distinctCount == 1 {
			selectedBind = sequenceBinds[len(sequenceBinds)-1]
		}
		visits := 0
		for _, event := range x.Trace {
			if event.Kind == "visit" && event.Source == selectedBind.Source && event.SourceActivation == selectedBind.SourceActivation {
				visits++
			}
			if event.Kind == "value_return" && (event.Source == selectedBind.Source || event.SourceActivation == selectedBind.SourceActivation) {
				t.Fatalf("final collection reused prepared storage: %#v", event)
			}
		}
		if visits != len(tc.want) {
			t.Fatalf("selected prepared result provenance has %d visits want %d: %#v", visits, len(tc.want), selectedBind)
		}
		(*x.Collection)[0] = 99
		if !reflect.DeepEqual(reference, []int64{4, 7, 4}) {
			t.Fatal("returned collection aliases caller input")
		}
		again, err := Execute(d, conditionalInputs(input, reference, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget})
		if err != nil || !reflect.DeepEqual(*again.Collection, tc.want) {
			t.Fatalf("subsequent execution: %v %#v", err, again.Collection)
		}
	}
}

func TestCheckpoint15SelectedLocalOverflow(t *testing.T) {
	d := compile14(t, checkpoint15MixedInteger)
	inputs := func(threshold int64) map[string]RuntimeValue {
		return conditionalInputs([]int64{1}, []int64{math.MaxInt64, 1}, threshold, 0)
	}
	safe, err := Execute(d, inputs(1), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || safe.Integer == nil || *safe.Integer != 0 {
		t.Fatalf("safe selected branch: %v %#v", err, safe.Integer)
	}
	x, err := Execute(d, inputs(2), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Integer != nil {
		t.Fatalf("selected overflow: %v %#v", err, x.Integer)
	}
	for _, tc := range []struct {
		execution Execution
		source    string
	}{{safe, "input:input"}, {x, "input:reference"}} {
		inside, seen := false, false
		for _, event := range tc.execution.Trace {
			if event.Kind == "definition_enter" && event.Definition == "integer-sum" {
				inside = true
			}
			if inside && event.Kind == "visit" {
				if event.Source != tc.source {
					t.Fatalf("selected local producer traversed %q want %q", event.Source, tc.source)
				}
				seen = true
			}
			if event.Kind == "definition_return" && event.Definition == "integer-sum" {
				inside = false
			}
		}
		if !seen {
			t.Fatalf("selected local source %q was not observed", tc.source)
		}
	}
}

func TestCheckpoint15ReferenceCardinalityPrecedesType(t *testing.T) {
	c, v, p := conditionalConfig(t)
	for i := range v.Terms {
		if v.Terms[i].ID == "sequence-number" {
			v.Terms[i].ResultForms = append(v.Terms[i].ResultForms, "those values")
		}
	}
	compileError := func(source, category string, candidates int) {
		t.Helper()
		_, err := Compile(source, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != category || len(diagnostic.Candidates) != candidates {
			t.Fatalf("want %s/%d, got %#v (%v)", category, candidates, diagnostic, err)
		}
		for _, candidate := range diagnostic.Candidates {
			if candidate.Declaration.Kind == "source" && candidate.Declaration.Span == nil {
				t.Fatalf("candidate %q lacks its documented declaration span: %#v", candidate.ID, candidate)
			}
		}
		if candidates == 2 {
			if diagnostic.Candidates[0].ID == diagnostic.Candidates[1].ID || diagnostic.Candidates[0].Declaration.Span == nil || diagnostic.Candidates[1].Declaration.Span == nil {
				t.Fatalf("collision needs distinct candidate identities and declaration spans: %#v", diagnostic.Candidates)
			}
		}
	}
	compileError("First compute the number of values in the reference sequence. Then determine whether the candidate belongs to the distinct values of the input sequence by searching those values in encounter order for a value equal to the candidate. Stop at the first matching value.", "reference", 2)
	compileError("First compute the number of values in the reference sequence. Then collect those values in encounter order into a fresh sequence. Retain every occurrence.", "type", 1)
	compileError("Collect those values in encounter order into a fresh sequence. Retain every occurrence.", "reference", 0)

	d, err := Compile("Determine whether the candidate belongs to the distinct values of the input sequence by searching those values in encounter order for a value equal to the candidate. Stop at the first matching value.", c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(d, conditionalInputs([]int64{4, 7, 4}, nil, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || x.Result == nil || !*x.Result {
		t.Fatalf("completed sequence: %v %#v", err, x.Result)
	}
}

func TestCheckpoint15ConditionalMetadataIncludesBothAlternatives(t *testing.T) {
	d := compile14(t, checkpoint15MixedSequence)
	if d.Outcome.Property != "conditional" || len(d.Commitments) == 0 || len(d.Policies) == 0 {
		t.Fatalf("conditional metadata incomplete: outcome=%#v commitments=%#v policies=%#v", d.Outcome, d.Commitments, d.Policies)
	}
	policyIDs := make([]string, 0, len(d.Policies))
	for _, selected := range d.Policies {
		policyIDs = append(policyIDs, selected.Policy.ID)
		if selected.Origin.Kind == "" || selected.Origin.Path == "" {
			t.Fatalf("policy source origin missing: %#v", selected)
		}
	}
	sort.Strings(policyIDs)
	for i := 1; i < len(policyIDs); i++ {
		if policyIDs[i-1] == policyIDs[i] {
			t.Fatalf("branch policy duplicated: %v", policyIDs)
		}
	}
	for _, branch := range []*Node{d.Body.Items[1].Then, d.Body.Items[1].Else} {
		seenSourceOrigin := false
		visitNodes(branch, func(n *Node) {
			for _, origin := range n.Origins {
				if origin.Kind == "source" && origin.Span != nil {
					seenSourceOrigin = true
				}
			}
		})
		if !seenSourceOrigin {
			t.Fatal("alternative lost authored source origins")
		}
	}
}

func TestCheckpoint15OrdinaryDefinitionInstancesRemainDisjoint(t *testing.T) {
	c, v, p := conditionalConfig(t)
	const body = "First compute the number of values in the input. Then if that number is greater than the threshold, first compute the distinct values of the input. Then count those values in encounter order. Include every occurrence. Otherwise, first compute a copy of the input. Then sum that copy in encounter order. Include every occurrence."
	for i := range v.Definitions {
		if v.Definitions[i].ID == "integer-conditional-count" {
			v.Sources[v.Definitions[i].BodyFile] = body
		}
	}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "integer-conditional-count", Bindings: []Binding{{Formal: "items", Actual: "source"}, {Formal: "limit", Actual: "boundary"}}}
	makeInstance := func(source, boundary string) *Node {
		n, err := r.instantiate(realization, map[string]Reference{
			"source":   {ID: "input:" + source, Type: "sequence<int64>"},
			"boundary": {ID: "input:" + boundary, Type: "int64"},
		}, Origin{Kind: "source"})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	first, second := makeInstance("input", "threshold"), makeInstance("reference", "cutoff")
	for _, tc := range []struct {
		root             *Node
		source, boundary string
	}{{first, "input:input", "input:threshold"}, {second, "input:reference", "input:cutoff"}} {
		if tc.root.Instance == nil || tc.root.Instance.Bindings[0].Actual.ID != tc.source || tc.root.Instance.Bindings[1].Actual.ID != tc.boundary {
			t.Fatalf("ordinary formal bindings captured wrong actuals: %#v", tc.root.Instance)
		}
		boundUses := 0
		visitNodes(tc.root, func(n *Node) {
			if n.Kind != "bind_result" || n.Binder == nil || len(n.Items) != 2 {
				return
			}
			uses := 0
			visitNodes(n.Items[1], func(consumer *Node) {
				for _, ref := range []*Reference{consumer.Source, consumer.Left, consumer.Right} {
					if ref != nil && ref.ID == n.Binder.ID {
						uses++
					}
				}
				if consumer.Instance != nil {
					for _, binding := range consumer.Instance.Bindings {
						if binding.Actual.ID == n.Binder.ID {
							uses++
						}
					}
				}
			})
			if uses == 0 {
				t.Fatalf("result binder %q has no corresponding consumer reference", n.Binder.ID)
			}
			boundUses++
		})
		// Reference-only conditional operands retain their historical direct
		// comparison path; only the outer and branch-local results bind here.
		if boundUses != 3 {
			t.Fatalf("missing outer/branch-local result bindings: %d", boundUses)
		}
	}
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
		})
		return out
	}
	firstIDs, secondIDs := ids(first), ids(second)
	for id := range firstIDs {
		if secondIDs[id] {
			t.Fatalf("fresh instances share local identity %q", id)
		}
	}
	actuals := conditionalInputs([]int64{1, 2}, []int64{-5, 2, 4}, 1, 10)
	for _, tc := range []struct {
		root          *Node
		want          int64
		producers     []string
		contributions []int64
	}{{first, 2, []string{"integer-count", "stable-integer-collection"}, []int64{1, 1}}, {second, 1, []string{"integer-count", "integer-sequence-copy"}, []int64{-5, 2, 4}}} {
		x, err := Execute(&Composition{Body: tc.root, Inputs: c.Inputs}, actuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("instance result: %v %#v", err, x.Integer)
		}
		if got := selectedDefinitionOrder(x, "integer-count", "stable-integer-collection", "integer-sequence-copy"); !reflect.DeepEqual(got, tc.producers) {
			t.Fatalf("instance producers %v", got)
		}
		var contributions []int64
		for _, event := range x.Trace {
			if event.Kind == "accumulator_update" && event.Contribution != nil {
				contributions = append(contributions, *event.Contribution)
			}
		}
		// The leading values belong to the shared outer count; the tail proves
		// that opposite resolved branches execute count versus sum semantics.
		if !reflect.DeepEqual(contributions[len(contributions)-len(tc.contributions):], tc.contributions) {
			t.Fatalf("instance branch contributions %v", contributions)
		}
		repeated, err := Execute(&Composition{Body: tc.root, Inputs: c.Inputs}, actuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || repeated.Integer == nil || *repeated.Integer != tc.want || !reflect.DeepEqual(selectedDefinitionOrder(repeated, "integer-count", "stable-integer-collection", "integer-sequence-copy"), tc.producers) {
			t.Fatalf("repeated branch execution: %v %#v", err, repeated.Integer)
		}
	}

	binder := Binder{ID: r.id("callerResult"), Type: "int64", Origin: Origin{Kind: "source"}}
	caller, err := r.instantiate(Realization{Kind: "composed", Definition: "integer-selection", Bindings: []Binding{{Formal: "items", Actual: "source"}, {Formal: "limit", Actual: "boundary"}}}, map[string]Reference{
		"source": {ID: "input:input", Type: "sequence<int64>"}, "boundary": {ID: binder.ID, Type: "int64"},
	}, Origin{Kind: "source"})
	if err != nil {
		t.Fatal(err)
	}
	combined, err := r.consumeResult(first, binder, caller, Origin{Kind: "source"})
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(&Composition{Body: combined, Inputs: c.Inputs}, actuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{}) {
		t.Fatalf("ordinary result consumer: %v %#v", err, x.Collection)
	}
	order := enteredDefinitions(x)
	producerReturn, callerEnter := -1, -1
	for i, event := range x.Trace {
		if event.Kind == "definition_return" && event.Definition == "integer-conditional-count" {
			producerReturn = i
		}
		if event.Kind == "definition_enter" && event.Definition == "integer-selection" {
			callerEnter = i
		}
	}
	if producerReturn < 0 || callerEnter <= producerReturn {
		t.Fatalf("caller did not wait for successful producer: %v", order)
	}
}

func TestCheckpoint15PhaseBoundariesAndPreflight(t *testing.T) {
	d := compile14(t, checkpoint15MixedInteger)
	inputs := conditionalInputs([]int64{-5, 2, 4}, []int64{1, 1}, 1, 0)
	success, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	type boundary struct {
		name  string
		match func(TraceEvent) bool
	}
	boundaries := []boundary{
		{"outer producer", func(e TraceEvent) bool { return e.Kind == "definition_enter" && e.Definition == "integer-count" }},
		{"guard", func(e TraceEvent) bool { return e.Kind == "greater_than" }},
		{"selected local producer", func(e TraceEvent) bool { return e.Kind == "definition_enter" && e.Definition == "integer-sum" }},
	}
	previousStep := uint64(0)
	for _, boundary := range boundaries {
		step := uint64(0)
		for _, event := range success.Trace {
			if boundary.match(event) {
				step = event.Step
				break
			}
		}
		if step == 0 || step <= previousStep {
			t.Fatalf("could not observe ordered %s boundary: step=%d previous=%d", boundary.name, step, previousStep)
		}
		previousStep = step
		x, err := Execute(d, inputs, ExecutionOptions{StepBudget: step - 1, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || x.Integer != nil {
			t.Fatalf("%s budget: %v %#v", boundary.name, err, x.Integer)
		}
		for _, event := range x.Trace {
			if boundary.match(event) {
				t.Fatalf("%s began despite exhaustion: %#v", boundary.name, event)
			}
		}
	}

	empty, err := Execute(d, conditionalInputs(nil, []int64{1, 1}, 1, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || empty.Integer == nil || *empty.Integer != 0 || !reflect.DeepEqual(selectedDefinitionOrder(empty, "integer-count", "integer-sum"), []string{"integer-count", "integer-sum"}) {
		t.Fatalf("empty traversal skipped selected eager preparation: %v %#v", err, empty.Integer)
	}

	broken := *d
	broken.Body = cloneNodeForTest(t, d.Body)
	branch := broken.Body.Items[1]
	marked := false
	visitNodes(branch.Else, func(n *Node) {
		if !marked && n.Kind == "definition_instance" && n.Instance != nil && n.Instance.Definition == "integer-sum" {
			n.Deferred, marked = true, true
		}
	})
	if !marked {
		t.Fatal("unselected local preparation not found")
	}
	x, err := Execute(&broken, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" || x.Steps != 0 {
		t.Fatalf("unselected local preparation preflight: %v steps=%d", err, x.Steps)
	}
	again, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || again.Integer == nil || *again.Integer != 2 {
		t.Fatalf("valid run after failures: %v %#v", err, again.Integer)
	}
}

func TestCheckpoint15ScopedPreparationDiagnostics(t *testing.T) {
	c, v, p := conditionalConfig(t)
	checks := []struct {
		name, source string
		candidates   int
	}{
		{"self reference", "If the threshold is greater than the cutoff, first compute the sum of values in that sum. Then count the input values in encounter order. Include every occurrence. Otherwise, count the input values in encounter order. Include every occurrence.", 0},
		{"two locals", "If the threshold is greater than the cutoff, first compute the sum of values in the reference sequence. Then compute the sum of values in the input sequence. Then count the input values in encounter order. Include each value only when it is greater than that sum. Otherwise, count the input values in encounter order. Include every occurrence.", 2},
		{"outer and local", "First compute the sum of values in the reference sequence. Then if the threshold is greater than the cutoff, first compute the sum of values in the input sequence. Then count the input values in encounter order. Include each value only when it is greater than that sum. Otherwise, count the input values in encounter order. Include every occurrence.", 2},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compile(tc.source, c, v, p)
			var diagnostic *Diagnostic
			if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) != tc.candidates {
				t.Fatalf("diagnostic: %#v %v", diagnostic, err)
			}
			for _, candidate := range diagnostic.Candidates {
				if candidate.ID == "" || candidate.Declaration.Span == nil {
					t.Fatalf("candidate occurrence is not distinguishable: %#v", candidate)
				}
			}
		})
	}
}
