package engineering

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const (
	fifoWorklist34 = "Process the seed values using a first-in, first-out worklist. After removing each value, append it to a fresh result sequence. Add the values above that value in the reference sequence to the worklist in encounter order. Continue until the worklist is empty."
	lifoWorklist34 = "Process the seed values using a last-in, first-out worklist. After removing each value, append it to a fresh result sequence. Add the values above that value in the reference sequence to the worklist in encounter order. Continue until the worklist is empty."
)

func checkpoint34Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, v, p := parameterConfig(t)
	c := Context{Inputs: []Input{
		{ID: "seeds", Forms: []string{"the seed"}, Type: "sequence<int64>"},
		{ID: "reference", Forms: []string{"the reference sequence"}, Type: "sequence<int64>"},
	}}
	return c, v, p
}

func compile34(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint34Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatalf("%#v", err)
	}
	return d
}

func run34(t *testing.T, source string, seeds, reference []int64) Execution {
	t.Helper()
	x, err := Execute(compile34(t, source, nil), map[string]RuntimeValue{"seeds": RuntimeSequence(seeds), "reference": RuntimeSequence(reference)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func workEvents34(x Execution, kind string) []TraceEvent {
	var out []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == kind {
			out = append(out, event)
		}
	}
	return out
}

func TestCheckpoint34ApprovedPoliciesAndExactScheduling(t *testing.T) {
	for _, tc := range []struct {
		name, source, policy string
		want                 []int64
		pending              [][]int64
	}{
		{"fifo", fifoWorklist34, "fifo", []int64{1, 2, 3, 3}, [][]int64{{1}, {}, {2}, {2, 3}, {3}, {3, 3}, {3}, {}}},
		{"lifo", lifoWorklist34, "lifo", []int64{1, 3, 2, 3}, [][]int64{{1}, {}, {2}, {2, 3}, {2}, {}, {3}, {}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := compile34(t, tc.source, nil)
			x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1}), "reference": RuntimeSequence([]int64{2, 3})}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
			if err != nil {
				t.Fatal(err)
			}
			if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatalf("result = %#v", x.Collection)
			}
			inserts, removes := workEvents34(x, "worklist_insert"), workEvents34(x, "worklist_remove")
			if len(inserts) != 4 || len(removes) != 4 || len(workEvents34(x, "worklist_empty")) != 5 || len(definitionEvents(x, "integer-selection")) != 8 {
				t.Fatalf("insert/remove/empty/call events = %d/%d/%d/%d", len(inserts), len(removes), len(workEvents34(x, "worklist_empty")), len(definitionEvents(x, "integer-selection")))
			}
			var resultStore string
			visitNodes(d.Body, func(n *Node) {
				if n.Kind == "return_value" {
					resultStore = n.Source.ID
				}
			})
			var appends []int64
			for _, event := range x.Trace {
				if event.Kind == "insert" && event.Source == resultStore {
					appends = append(appends, *event.Value)
				}
			}
			if !reflect.DeepEqual(appends, tc.want) {
				t.Fatalf("result appends = %v", appends)
			}
			var actual [][]int64
			for _, event := range x.Trace {
				if event.Kind == "worklist_insert" || event.Kind == "worklist_remove" {
					if event.Pending == nil {
						t.Fatalf("missing pending snapshot: %#v", event)
					}
					actual = append(actual, *event.Pending)
					if event.Policy != tc.policy || event.Occurrence == 0 {
						t.Fatalf("missing policy/occurrence: %#v", event)
					}
				}
			}
			if !reflect.DeepEqual(actual, tc.pending) {
				t.Fatalf("pending schedule = %v want %v", actual, tc.pending)
			}
			seen := map[uint64]bool{}
			for _, event := range inserts {
				if seen[event.Occurrence] {
					t.Fatal("pending occurrence identity reused")
				}
				seen[event.Occurrence] = true
			}
			for _, event := range removes {
				if !seen[event.Occurrence] {
					t.Fatalf("removed unknown occurrence %#v", event)
				}
			}
		})
	}
}

func TestCheckpoint34InitialOrderDuplicatesEmptyAndPreservation(t *testing.T) {
	seeds := []int64{1, 2}
	for _, tc := range []struct {
		source string
		want   []int64
	}{{fifoWorklist34, []int64{1, 2}}, {lifoWorklist34, []int64{2, 1}}} {
		x := run34(t, tc.source, seeds, nil)
		if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) || len(definitionEvents(x, "integer-selection")) != 4 {
			t.Fatalf("empty expansion = %#v", x.Collection)
		}
	}
	duplicate := run34(t, fifoWorklist34, []int64{1, 1}, nil)
	if duplicate.Collection == nil || !reflect.DeepEqual(*duplicate.Collection, []int64{1, 1}) || workEvents34(duplicate, "worklist_remove")[0].Occurrence == workEvents34(duplicate, "worklist_remove")[1].Occurrence {
		t.Fatalf("duplicate occurrences = %#v", duplicate.Collection)
	}
	empty := run34(t, fifoWorklist34, nil, []int64{2, 3})
	if empty.Collection == nil || len(*empty.Collection) != 0 || len(definitionEvents(empty, "integer-selection")) != 0 || len(workEvents34(empty, "worklist_remove")) != 0 {
		t.Fatalf("empty seeds = %#v", empty)
	}
	if !reflect.DeepEqual(seeds, []int64{1, 2}) {
		t.Fatal("input mutated")
	}
	(*duplicate.Collection)[0] = 99
	again := run34(t, fifoWorklist34, []int64{1, 1}, nil)
	if !reflect.DeepEqual(*again.Collection, []int64{1, 1}) {
		t.Fatal("returned result aliases later execution")
	}
}

func TestCheckpoint34SourceDefinedReplacementAndRestoration(t *testing.T) {
	compileWithBody := func(body string) *Composition {
		return compile34(t, fifoWorklist34, func(_ *Context, v *Vocabulary) { v.Sources["collection.txt"] = body })
	}
	copyBody := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	d := compileWithBody(copyBody)
	x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1}), "reference": RuntimeSequence([]int64{2, 3})}, ExecutionOptions{StepBudget: 180, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || x.Collection != nil || len(workEvents34(x, "worklist_insert")) <= 4 || len(definitionEvents(x, "integer-selection")) < 2 {
		t.Fatalf("unbounded source replacement = %v %#v", err, x.Collection)
	}
	returns := 0
	for _, event := range x.Trace {
		if event.Kind == "definition_return" && event.Definition == "integer-selection" {
			if event.Length == nil || *event.Length != 2 {
				t.Fatalf("copy expansion result = %#v", event)
			}
			returns++
		}
	}
	if returns < 2 {
		t.Fatalf("completed copy expansions = %d", returns)
	}
	emptyReference, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1, 2}), "reference": RuntimeSequence(nil)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || emptyReference.Collection == nil || !reflect.DeepEqual(*emptyReference.Collection, []int64{1, 2}) {
		t.Fatalf("copy with empty reference = %v/%#v", err, emptyReference.Collection)
	}
	restored := run34(t, fifoWorklist34, []int64{1}, []int64{2, 3})
	if !reflect.DeepEqual(*restored.Collection, []int64{1, 2, 3, 3}) {
		t.Fatalf("restored = %#v", restored.Collection)
	}
}

func TestCheckpoint34DiagnosticsAndMalformedRemoval(t *testing.T) {
	c, v, p := checkpoint34Config(t)
	for _, tc := range []struct{ source, category string }{
		{strings.Replace(fifoWorklist34, "first-in, first-out", "random", 1), "policy"},
		{strings.Replace(fifoWorklist34, "Continue until", "Continue rapidly until", 1), "syntax"},
		{fifoWorklist34 + " trailing", "syntax"},
	} {
		_, err := Compile(tc.source, c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category {
			t.Fatalf("diagnostic %q = %v", tc.source, err)
		}
	}
	for _, tc := range []struct {
		name     string
		source   string
		mutate   func(*Context, *Vocabulary)
		category string
	}{
		{"seed type", fifoWorklist34, func(c *Context, _ *Vocabulary) { c.Inputs[0].Type = "int64" }, "type"},
		{"source type", fifoWorklist34, func(c *Context, _ *Vocabulary) { c.Inputs[1].Type = "int64" }, "type"},
		{"ambiguous seed before type filtering", strings.Replace(fifoWorklist34, "the seed", "the values above", 1), func(c *Context, _ *Vocabulary) {
			c.Inputs[0].Forms = []string{"the values above"}
		}, "reference"},
		{"bad expansion result", fifoWorklist34, func(_ *Context, v *Vocabulary) {
			for i := range v.Definitions {
				if v.Definitions[i].ID == "integer-selection" {
					v.Definitions[i].Result = "int64"
					v.Sources[v.Definitions[i].BodyFile] = "Return the threshold."
				}
			}
		}, "definition_type"},
		{"invalid realization binding", fifoWorklist34, func(_ *Context, v *Vocabulary) {
			parameterTerm(v).Realization.Bindings = []Binding{{Formal: "limit", Actual: "parameter"}}
		}, "definition_binding"},
	} {
		cc, vv := c, v
		cc.Inputs = append([]Input(nil), c.Inputs...)
		vv.Terms = append([]Term(nil), v.Terms...)
		vv.Definitions = append([]Definition(nil), v.Definitions...)
		vv.Sources = map[string]string{}
		for name, body := range v.Sources {
			vv.Sources[name] = body
		}
		tc.mutate(&cc, &vv)
		_, err := Compile(tc.source, cc, vv, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category {
			t.Fatalf("%s diagnostic = %#v", tc.name, err)
		}
		if tc.name == "ambiguous seed before type filtering" && len(d.Candidates) < 2 {
			t.Fatalf("ambiguity candidates = %#v", d.Candidates)
		}
	}
	graph := compile34(t, fifoWorklist34, nil)
	var remove *Node
	visitNodes(graph.Body, func(n *Node) {
		if n.Kind == "worklist_remove" {
			remove = n
		}
	})
	if remove == nil {
		t.Fatal("missing remove node")
	}
	// Reaching removal directly is malformed; the evaluator must reject the
	// empty state rather than manufacturing a value.
	var scope *Node
	visitNodes(graph.Body, func(n *Node) {
		if n.Kind == "value_scope" && scope == nil {
			scope = n
		}
	})
	scope.Items = []*Node{scope.Items[0], remove}
	x, err := Execute(graph, map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "reference": RuntimeSequence(nil)}, ExecutionOptions{StepBudget: 100, Trace: true})
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "execution_state" || !strings.Contains(d.Message, "empty worklist") || x.Collection != nil {
		t.Fatalf("malformed removal = %v", err)
	}
}

func TestCheckpoint34ExecutableRepresentationIsExplicit(t *testing.T) {
	d := compile34(t, fifoWorklist34, nil)
	wants := map[string]bool{"create_worklist": false, "traverse": false, "worklist_insert": false, "worklist_empty": false, "worklist_remove": false, "bind_result": false, "insert": false, "definition_instance": false, "repeat": false, "return_value": false}
	var work *Worklist
	visitNodes(d.Body, func(n *Node) {
		if _, ok := wants[n.Kind]; ok {
			wants[n.Kind] = true
		}
		if n.Worklist != nil {
			work = n.Worklist
		}
		if n.Kind == "bfs" || n.Kind == "dfs" || n.Kind == "reachability" {
			t.Fatalf("algorithm node leaked: %s", n.Kind)
		}
	})
	for kind, found := range wants {
		if !found {
			t.Fatalf("missing explicit relationship %s", kind)
		}
	}
	if work == nil || work.Policy != "fifo" || work.Representation.Value != "append_array_with_fifo_head_index" || work.Lifetime.Value != "private_until_scope_returns" {
		t.Fatalf("worklist representation = %#v", work)
	}
	if d.Body.Kind != "value_scope" || len(d.Body.Items) != 5 || d.Body.Items[0].Kind != "create_worklist" || d.Body.Items[1].Kind != "create_store" || d.Body.Items[2].Kind != "traverse" || d.Body.Items[3].Kind != "repeat" || d.Body.Items[4].Kind != "return_value" {
		t.Fatalf("initialization/publication order = %#v", d.Body.Items)
	}
}

func TestCheckpoint34FailureScheduleAndBudgetBoundaries(t *testing.T) {
	failing := compile34(t, fifoWorklist34, func(_ *Context, v *Vocabulary) {
		v.Sources["collection.txt"] = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the quotient of that value and the difference of one and one using checked subtraction using checked division before appending it."
	})
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1, 2}), "reference": RuntimeSequence([]int64{3})}
	x, err := Execute(failing, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_division_by_zero" || x.Collection != nil || len(workEvents34(x, "worklist_remove")) != 1 || len(workEvents34(x, "insert")) != 1 || len(workEvents34(x, "worklist_insert")) != 2 || len(workEvents34(x, "worklist_empty")) != 1 {
		t.Fatalf("failure schedule = %v removals/appends/work inserts/observations %d/%d/%d/%d", err, len(workEvents34(x, "worklist_remove")), len(workEvents34(x, "insert")), len(workEvents34(x, "worklist_insert")), len(workEvents34(x, "worklist_empty")))
	}
	if len(workEvents34(x, "worklist_release")) != 1 {
		t.Fatal("failed private worklist was not discarded")
	}
	if again := run34(t, fifoWorklist34, []int64{1}, []int64{2, 3}); again.Collection == nil || !reflect.DeepEqual(*again.Collection, []int64{1, 2, 3, 3}) {
		t.Fatal("later execution affected by failure")
	}

	complete := run34(t, fifoWorklist34, []int64{1, 2}, []int64{3})
	boundaries := []struct {
		name, kind string
		occurrence int
	}{
		{"seed loading", "worklist_insert", 2},
		{"expansion evaluation", "definition_return", 1},
		{"expansion insertion", "worklist_insert", 3},
	}
	for _, boundary := range boundaries {
		seen := 0
		var step uint64
		for _, event := range complete.Trace {
			if event.Kind == boundary.kind {
				seen++
				if seen == boundary.occurrence {
					step = event.Step
					break
				}
			}
		}
		if step == 0 {
			t.Fatalf("missing %s boundary", boundary.name)
		}
		interrupted, err := Execute(compile34(t, fifoWorklist34, nil), inputs, ExecutionOptions{StepBudget: step - 1, Trace: true})
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || interrupted.Collection != nil {
			t.Fatalf("%s budget = %v/%#v", boundary.name, err, interrupted.Collection)
		}
		if boundary.name == "expansion insertion" && len(workEvents34(interrupted, "worklist_remove")) != 1 {
			t.Fatal("next cycle began before expansion insertion completed")
		}
	}
}

func TestCheckpoint34ExpansionBindingsProvenanceAndRenaming(t *testing.T) {
	x := run34(t, fifoWorklist34, []int64{1}, []int64{2, 3})
	removals := workEvents34(x, "worklist_remove")
	var calls []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "definition_enter" && event.Definition == "integer-selection" {
			calls = append(calls, event)
		}
	}
	if len(calls) != len(removals) {
		t.Fatalf("calls/removals = %d/%d", len(calls), len(removals))
	}
	for i, call := range calls {
		var parameter, source *TraceBinding
		for j := range call.Bindings {
			binding := &call.Bindings[j]
			if binding.Formal == "limit" {
				parameter = binding
			}
			if binding.Formal == "items" {
				source = binding
			}
		}
		if parameter == nil || source == nil || parameter.Value == nil || removals[i].Value == nil || *parameter.Value != *removals[i].Value || parameter.Source != removals[i].Source || parameter.SourceActivation != removals[i].SourceActivation || parameter.Occurrence != removals[i].Occurrence || source.Source != "input:reference" {
			t.Fatalf("expansion binding %d = remove %#v call %#v", i, removals[i], call)
		}
	}
	for _, insertion := range workEvents34(x, "worklist_insert")[1:] {
		if insertion.Left == nil || !strings.HasSuffix(insertion.Left.Source, "/returned") || insertion.Left.Position == nil {
			t.Fatalf("expansion insertion lacks returned-result provenance: %#v", insertion)
		}
		bound := false
		for _, event := range x.Trace {
			if event.Kind == "result_bind" && strings.Contains(event.SemanticID, "expansionResult") && event.Source == insertion.Left.Source && event.SourceActivation == insertion.Left.SourceActivation && event.Step <= insertion.Step {
				bound = true
				break
			}
		}
		if !bound {
			t.Fatalf("expansion insertion is not connected to its completed result binding: %#v", insertion)
		}
	}

	renamedSource := strings.Replace(fifoWorklist34, "the values above", "the entries exceeding", 1)
	renamed := compile34(t, renamedSource, func(_ *Context, v *Vocabulary) {
		term := parameterTerm(v)
		term.ID, term.Canonical, term.Forms = "renamed-expansion", "the entries exceeding", []string{"the entries exceeding"}
		term.Realization.Bindings = []Binding{{Formal: "renamed-source", Actual: "source"}, {Formal: "renamed-limit", Actual: "parameter"}}
		for name, body := range v.Sources {
			v.Sources[name] = strings.ReplaceAll(body, "the values above", "the entries exceeding")
		}
		for i := range v.Definitions {
			if v.Definitions[i].ID == "integer-selection" {
				v.Definitions[i].Participants = []Formal{{ID: "renamed-source", Forms: []string{"the renamed source"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "renamed-limit", Forms: []string{"the renamed limit"}, Type: "int64", Access: "read_only"}}
				v.Sources[v.Definitions[i].BodyFile] = strings.NewReplacer("the input", "the renamed source", "the threshold", "the renamed limit").Replace(v.Sources[v.Definitions[i].BodyFile])
			}
		}
	})
	r, err := Execute(renamed, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1}), "reference": RuntimeSequence([]int64{2, 3})}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || r.Collection == nil || !reflect.DeepEqual(*r.Collection, []int64{1, 2, 3, 3}) {
		t.Fatalf("renamed expansion = %v/%#v", err, r.Collection)
	}
}

func TestCheckpoint34WholeTreePreflightAndNestedFreshness(t *testing.T) {
	invalid := compile34(t, fifoWorklist34, nil)
	visitNodes(invalid.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Instance.Definition == "integer-selection" {
			n.Items[0].Kind = "invalid_expansion_body"
		}
	})
	x, err := Execute(invalid, map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "reference": RuntimeSequence(nil)}, ExecutionOptions{StepBudget: 100, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_unsupported" || x.Steps != 0 {
		t.Fatalf("skipped expansion preflight = %v/%d", err, x.Steps)
	}

	c, v, p := checkpoint34Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "worklist-wrapper", Result: "sequence<int64>", BodyFile: "worklist-wrapper.txt", Participants: []Formal{{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "wrapper-reference", Forms: []string{"the reference sequence"}, Type: "sequence<int64>", Access: "read_only"}}})
	v.Sources["worklist-wrapper.txt"] = fifoWorklist34
	c.Inputs = []Input{{ID: "first-seeds", Forms: []string{"the first seeds"}, Type: "sequence<int64>"}, {ID: "first-reference", Forms: []string{"the first reference"}, Type: "sequence<int64>"}, {ID: "second-seeds", Forms: []string{"the second seeds"}, Type: "sequence<int64>"}, {ID: "second-reference", Forms: []string{"the second reference"}, Type: "sequence<int64>"}}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Inputs: c.Inputs, Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "worklist-wrapper", Bindings: []Binding{{Formal: "wrapper-seeds", Actual: "seeds"}, {Formal: "wrapper-reference", Actual: "reference"}}}
	makeInstance := func(seed, reference string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{"seeds": {ID: "input:" + seed, Type: "sequence<int64>"}, "reference": {ID: "input:" + reference, Type: "sequence<int64>"}}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	first, second := makeInstance("first-seeds", "first-reference"), makeInstance("second-seeds", "second-reference")
	joined, err := r.consumeResult(first, Binder{ID: "first-result", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: c.Inputs, Body: joined, Commitments: map[string]Commitment{}}
	ids := map[string]bool{}
	for _, instance := range []*Node{first, second} {
		local := map[string]bool{}
		visitNodes(instance, func(n *Node) {
			if n.ID != "" {
				local[n.ID] = true
			}
			if n.Binder != nil {
				local[n.Binder.ID] = true
			}
			if n.Store != nil {
				local[n.Store.ID] = true
			}
			if n.Worklist != nil {
				local[n.Worklist.ID] = true
			}
		})
		for id := range local {
			if ids[id] {
				t.Fatalf("nested declaration reused: %s", id)
			}
			ids[id] = true
		}
	}
	inputs := map[string]RuntimeValue{"first-seeds": RuntimeSequence([]int64{1}), "first-reference": RuntimeSequence([]int64{2}), "second-seeds": RuntimeSequence([]int64{5}), "second-reference": RuntimeSequence([]int64{6})}
	executed, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || executed.Collection == nil || !reflect.DeepEqual(*executed.Collection, []int64{5, 6}) {
		t.Fatalf("nested execution = %v/%#v", err, executed.Collection)
	}
	creates := workEvents34(executed, "worklist_create")
	if len(creates) != 2 || creates[0].Source == creates[1].Source || creates[0].SourceActivation == creates[1].SourceActivation {
		t.Fatalf("nested activations = %#v", creates)
	}
	removedByWorklist := map[string][]int64{}
	for _, event := range workEvents34(executed, "worklist_remove") {
		removedByWorklist[event.Source] = append(removedByWorklist[event.Source], *event.Value)
	}
	if !reflect.DeepEqual(removedByWorklist[creates[0].Source], []int64{1, 2}) || !reflect.DeepEqual(removedByWorklist[creates[1].Source], []int64{5, 6}) {
		t.Fatalf("nested schedules = %#v", removedByWorklist)
	}
	var wrapperCalls []TraceEvent
	for _, event := range executed.Trace {
		if event.Kind == "definition_enter" && event.Definition == "worklist-wrapper" {
			wrapperCalls = append(wrapperCalls, event)
		}
	}
	if len(wrapperCalls) != 2 || len(wrapperCalls[0].Bindings) != 2 || len(wrapperCalls[1].Bindings) != 2 || wrapperCalls[0].Bindings[0].Source != "input:first-seeds" || wrapperCalls[0].Bindings[1].Source != "input:first-reference" || wrapperCalls[1].Bindings[0].Source != "input:second-seeds" || wrapperCalls[1].Bindings[1].Source != "input:second-reference" {
		t.Fatalf("nested actual/formal bindings = %#v", wrapperCalls)
	}
	again, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(executed, again) {
		t.Fatal("nested repeatability")
	}
	(*executed.Collection)[0] = 99
	isolated, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: false})
	if err != nil || isolated.Collection == nil || !reflect.DeepEqual(*isolated.Collection, []int64{5, 6}) {
		t.Fatal("nested returned-result mutation isolation")
	}
}
