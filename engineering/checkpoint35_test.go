package engineering

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const (
	fifoAdmission35 = "Process the seed values using a first-in, first-out worklist. Admit a value only when it is absent from the discovered values, using linear search. Record each admitted value before adding it to the worklist. After removing each value, append it to a fresh result sequence. Add the values above that value in the reference sequence to the worklist in encounter order. Continue until the worklist is empty."
	lifoAdmission35 = "Process the seed values using a last-in, first-out worklist. Admit a value only when it is absent from the discovered values, using linear search. Record each admitted value before adding it to the worklist. After removing each value, append it to a fresh result sequence. Add the values above that value in the reference sequence to the worklist in encounter order. Continue until the worklist is empty."
)

func compile35(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	return compile34(t, source, mutate)
}

func run35(t *testing.T, source string, seeds, reference []int64) Execution {
	t.Helper()
	x, err := Execute(compile35(t, source, nil), map[string]RuntimeValue{"seeds": RuntimeSequence(seeds), "reference": RuntimeSequence(reference)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func discoveredEvents35(x Execution) []TraceEvent {
	var out []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "insert" && event.Contents != nil {
			out = append(out, event)
		}
	}
	return out
}

func TestCheckpoint35ApprovedAdmissionSchedulesAndEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         []int64
		pending      [][]int64
	}{
		{"fifo", fifoAdmission35, []int64{1, 2, 3}, [][]int64{{1}, nil, {2}, {2, 3}, {3}, nil}},
		{"lifo", lifoAdmission35, []int64{1, 3, 2}, [][]int64{{1}, nil, {2}, {2, 3}, {2}, nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := run35(t, tc.source, []int64{1}, []int64{2, 3})
			if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatalf("result = %#v", x.Collection)
			}
			var pending [][]int64
			for _, event := range x.Trace {
				if event.Kind == "worklist_insert" || event.Kind == "worklist_remove" {
					pending = append(pending, append([]int64(nil), (*event.Pending)...))
				}
			}
			if !reflect.DeepEqual(pending, tc.pending) {
				t.Fatalf("pending = %v want %v", pending, tc.pending)
			}
			records := discoveredEvents35(x)
			if len(records) != 3 || !reflect.DeepEqual(*records[0].Contents, []int64{1}) || !reflect.DeepEqual(*records[1].Contents, []int64{1, 2}) || !reflect.DeepEqual(*records[2].Contents, []int64{1, 2, 3}) {
				t.Fatalf("discovered snapshots = %#v", records)
			}
			if len(workEvents34(x, "worklist_insert")) != 3 || len(workEvents34(x, "worklist_remove")) != 3 || len(definitionEvents(x, "integer-selection")) != 6 || len(definitionEvents(x, "integer-sequence-membership")) != 8 {
				t.Fatalf("insert/remove/expand/member calls = %d/%d/%d/%d", len(workEvents34(x, "worklist_insert")), len(workEvents34(x, "worklist_remove")), len(definitionEvents(x, "integer-selection"))/2, len(definitionEvents(x, "integer-sequence-membership"))/2)
			}

			// Each admitted candidate has one exact source occurrence flowing through
			// membership, discovery, enqueue, and eventual removal. The duplicate 3
			// has membership evidence only.
			for _, insert := range workEvents34(x, "worklist_insert") {
				if insert.Left == nil || insert.Occurrence == 0 {
					t.Fatalf("enqueue lacks candidate/occurrence: %#v", insert)
				}
				member, record, remove := false, false, false
				for _, event := range x.Trace {
					if event.Kind == "search_complete" && event.Left != nil && sameOperand35(*event.Left, *insert.Left) && event.Result != nil && !*event.Result && event.Step < insert.Step {
						member = true
					}
					if event.Kind == "insert" && event.Contents != nil && event.Left != nil && sameOperand35(*event.Left, *insert.Left) && event.Step < insert.Step {
						record = true
					}
					if event.Kind == "worklist_remove" && event.Occurrence == insert.Occurrence && event.Source == insert.Source && event.SourceActivation == insert.SourceActivation {
						remove = true
					}
				}
				if !member || !record || !remove {
					t.Fatalf("candidate chain membership/record/removal = %v/%v/%v for %#v", member, record, remove, insert)
				}
			}
			var rejected *TraceEvent
			for i := range x.Trace {
				event := &x.Trace[i]
				if event.Kind == "search_complete" && event.Result != nil && *event.Result && event.Left != nil && event.Left.Value == 3 {
					rejected = event
				}
			}
			if rejected == nil {
				t.Fatal("pending duplicate 3 was not rejected by membership")
			}
			if len(workEvents34(x, "worklist_remove")) != 3 || len(workEvents34(x, "worklist_empty")) != 4 || workEvents34(x, "worklist_empty")[3].Step <= rejected.Step {
				t.Fatal("membership success escaped its own search or stopped processing")
			}
			for _, event := range x.Trace {
				if event.Step > rejected.Step && event.Left != nil && sameOperand35(*event.Left, *rejected.Left) && (event.Kind == "insert" && event.Contents != nil || event.Kind == "worklist_insert") {
					t.Fatalf("rejected candidate was recorded or enqueued: %#v", event)
				}
			}
			var compared [][2]int64
			for _, event := range x.Trace {
				if event.Kind == "equality" && event.Origin.Path == "../../../engineering/definitions/linear-membership.txt" {
					compared = append(compared, [2]int64{event.Left.Value, event.Right.Value})
				}
			}
			if !reflect.DeepEqual(compared, [][2]int64{{1, 2}, {1, 3}, {2, 3}, {1, 3}, {2, 3}, {3, 3}}) {
				t.Fatalf("membership comparisons = %v", compared)
			}
			for _, enqueue := range workEvents34(x, "worklist_insert") {
				var decision, record *TraceEvent
				for i := range x.Trace {
					event := &x.Trace[i]
					if event.Left != nil && enqueue.Left != nil && sameOperand35(*event.Left, *enqueue.Left) {
						if event.Kind == "search_complete" && event.Result != nil && !*event.Result {
							decision = event
						}
						if event.Kind == "insert" && event.Contents != nil {
							record = event
						}
					}
				}
				if decision == nil || record == nil || !(decision.Step < record.Step && record.Step < enqueue.Step) {
					t.Fatalf("membership-record-enqueue order = %#v/%#v/%#v", decision, record, enqueue)
				}
			}
		})
	}
}

func sameOperand35(a, b TraceOperand) bool {
	return a.Reference == b.Reference && a.ReferenceActivation == b.ReferenceActivation && a.Source == b.Source && a.SourceActivation == b.SourceActivation && a.Occurrence == b.Occurrence && reflect.DeepEqual(a.Position, b.Position) && a.Value == b.Value
}

func TestCheckpoint35SeedsEmptyExpansionAndLegacyDuplicates(t *testing.T) {
	duplicate := run35(t, fifoAdmission35, []int64{1, 1}, nil)
	if duplicate.Collection == nil || !reflect.DeepEqual(*duplicate.Collection, []int64{1}) || len(workEvents34(duplicate, "worklist_insert")) != 1 || len(discoveredEvents35(duplicate)) != 1 || len(definitionEvents(duplicate, "integer-sequence-membership")) != 4 {
		t.Fatalf("duplicate seeds = %#v", duplicate.Collection)
	}
	firstRemoval := workEvents34(duplicate, "worklist_remove")[0]
	secondMembershipReturn := definitionEvents(duplicate, "integer-sequence-membership")[3]
	if secondMembershipReturn.Step >= firstRemoval.Step || secondMembershipReturn.Result == nil || !*secondMembershipReturn.Result {
		t.Fatalf("second seed was not rejected before processing: %#v / %#v", secondMembershipReturn, firstRemoval)
	}
	for _, tc := range []struct {
		source string
		want   []int64
	}{{fifoAdmission35, []int64{1, 2}}, {lifoAdmission35, []int64{2, 1}}} {
		x := run35(t, tc.source, []int64{1, 2}, nil)
		if !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatalf("empty expansion = %v", *x.Collection)
		}
	}
	empty := run35(t, fifoAdmission35, nil, []int64{2, 3})
	if empty.Collection == nil || len(*empty.Collection) != 0 || len(definitionEvents(empty, "integer-sequence-membership")) != 0 || len(definitionEvents(empty, "integer-selection")) != 0 {
		t.Fatalf("empty input = %#v", empty)
	}
	legacy := run34(t, fifoWorklist34, []int64{1, 1}, nil)
	if !reflect.DeepEqual(*legacy.Collection, []int64{1, 1}) {
		t.Fatalf("checkpoint 34 duplicate semantics changed: %v", *legacy.Collection)
	}
}

func TestCheckpoint35CyclicExpansionDependsOnAuthoredAdmission(t *testing.T) {
	copyBody := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	for _, tc := range []struct{ source string }{{fifoAdmission35}, {lifoAdmission35}} {
		d := compile35(t, tc.source, func(_ *Context, v *Vocabulary) { v.Sources["collection.txt"] = copyBody })
		visitNodes(d.Body, func(n *Node) {
			if n.Kind == "definition_instance" && n.Instance.Definition == "integer-selection" {
				if n.Instance.BodyFile != "collection.txt" || n.Type != "sequence<int64>" || len(n.Instance.Bindings) != 2 {
					t.Fatalf("expansion identity/signature changed: %#v", n.Instance)
				}
			}
		})
		x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1}), "reference": RuntimeSequence([]int64{1, 2, 2})}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{1, 2}) || len(workEvents34(x, "worklist_insert")) != 2 || len(workEvents34(x, "worklist_remove")) != 2 {
			t.Fatalf("admitted cyclic result = %v/%#v", err, x.Collection)
		}
		if len(definitionEvents(x, "integer-selection")) != 4 || len(definitionEvents(x, "integer-sequence-membership")) != 14 {
			t.Fatalf("expansion/membership calls = %d/%d", len(definitionEvents(x, "integer-selection"))/2, len(definitionEvents(x, "integer-sequence-membership"))/2)
		}
		accepted, rejected := 0, 0
		var decisions []struct {
			value   int64
			present bool
		}
		for _, event := range x.Trace {
			if event.Kind == "search_complete" && event.Result != nil && event.Left != nil {
				decisions = append(decisions, struct {
					value   int64
					present bool
				}{event.Left.Value, *event.Result})
				if *event.Result {
					rejected++
				} else {
					accepted++
				}
			}
		}
		wantDecisions := []struct {
			value   int64
			present bool
		}{{1, false}, {1, true}, {2, false}, {2, true}, {1, true}, {2, true}, {2, true}}
		if accepted != 2 || rejected != 5 || !reflect.DeepEqual(decisions, wantDecisions) {
			t.Fatalf("cyclic admission decisions = %d accepted/%d rejected: %#v", accepted, rejected, decisions)
		}
	}
	legacy := compile35(t, fifoWorklist34, func(_ *Context, v *Vocabulary) { v.Sources["collection.txt"] = copyBody })
	x, err := Execute(legacy, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1}), "reference": RuntimeSequence([]int64{1, 2, 2})}, ExecutionOptions{StepBudget: 250, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || x.Collection != nil || len(workEvents34(x, "worklist_insert")) < 4 {
		t.Fatalf("legacy cyclic execution = %v/%#v", err, x.Collection)
	}
}

func TestCheckpoint35MembershipIsSourceDefinedAndRestorable(t *testing.T) {
	// This existing boolean computation ignores the candidate and detects
	// duplicates in discovered state. Since discovered state is kept unique, it
	// returns false and therefore admits the duplicate seed. This demonstrates
	// source-derived execution, not conformance to the membership contract.
	replacement := "Check for duplicates in the input sequence by comparing each element with every later element. Stop at the first equal pair."
	d := compile35(t, fifoAdmission35, func(_ *Context, v *Vocabulary) {
		v.Sources["../../../engineering/definitions/linear-membership.txt"] = replacement
	})
	x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1, 1}), "reference": RuntimeSequence(nil)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{1, 1}) {
		t.Fatalf("replacement membership = %v/%#v", err, x.Collection)
	}
	for _, call := range x.Trace {
		if call.Kind != "definition_enter" || call.Definition != "integer-sequence-membership" {
			continue
		}
		if len(call.Bindings) != 2 || call.Bindings[0].Value == nil || call.Bindings[1].Source == "" || call.Bindings[1].SourceActivation == 0 {
			t.Fatalf("membership actual/formal bindings = %#v", call.Bindings)
		}
	}
	restored := run35(t, fifoAdmission35, []int64{1, 1}, nil)
	if !reflect.DeepEqual(*restored.Collection, []int64{1}) {
		t.Fatalf("restored membership = %v", *restored.Collection)
	}
}

func TestCheckpoint35TraceOffDoesNotBuildWorklistSnapshots(t *testing.T) {
	d := compile35(t, fifoAdmission35, nil)
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1}), "reference": RuntimeSequence([]int64{2, 3})}
	observed := 0
	pendingSnapshotObserved = func() { observed++ }
	t.Cleanup(func() { pendingSnapshotObserved = nil })
	untraced, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: false})
	if err != nil || observed != 0 || untraced.Collection == nil || !reflect.DeepEqual(*untraced.Collection, []int64{1, 2, 3}) {
		t.Fatalf("untraced snapshots/result = %d/%v/%#v", observed, err, untraced.Collection)
	}
	traced, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || observed == 0 || traced.Steps != untraced.Steps || !reflect.DeepEqual(*traced.Collection, *untraced.Collection) {
		t.Fatalf("traced seam/steps/result = %d/%d/%d/%v", observed, traced.Steps, untraced.Steps, err)
	}
	legacy := compile35(t, fifoWorklist34, nil)
	legacyOff, _ := Execute(legacy, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: false})
	legacyOn, _ := Execute(legacy, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if legacyOff.Steps != 117 || legacyOn.Steps != 117 || !reflect.DeepEqual(*legacyOff.Collection, []int64{1, 2, 3, 3}) {
		t.Fatalf("historical charges = %d/%d", legacyOff.Steps, legacyOn.Steps)
	}
}

func TestCheckpoint35LoweringKeepsAdmissionRelationshipsExplicit(t *testing.T) {
	d := compile35(t, fifoAdmission35, nil)
	counts := map[string]int{}
	var stores []*Store
	resultSource := ""
	visitNodes(d.Body, func(n *Node) {
		counts[n.Kind]++
		if n.Kind == "bfs" || n.Kind == "dfs" || n.Kind == "reachability" || n.Kind == "enqueue_if_unseen" {
			t.Fatalf("algorithm-specific evaluator node leaked: %s", n.Kind)
		}
		if n.Store != nil {
			stores = append(stores, n.Store)
		}
		if n.Kind == "return_value" {
			resultSource = n.Source.ID
		}
	})
	for kind, minimum := range map[string]int{"membership": 2, "bind_result": 4, "boolean_value": 2, "branch": 3, "insert": 3, "worklist_insert": 2} {
		if counts[kind] < minimum {
			t.Fatalf("missing explicit %s relationships: %#v", kind, counts)
		}
	}
	if len(d.Body.Items) != 6 || d.Body.Items[0].Kind != "create_worklist" || d.Body.Items[1].Kind != "create_store" || d.Body.Items[2].Kind != "create_store" || d.Body.Items[3].Kind != "traverse" || d.Body.Items[4].Kind != "repeat" || d.Body.Items[5].Kind != "return_value" {
		t.Fatalf("scope initialization/order = %#v", d.Body.Items)
	}
	if len(stores) < 2 || stores[0].ID == stores[1].ID || stores[0].Owner != d.Body.ID || stores[1].Owner != d.Body.ID || resultSource != stores[0].ID {
		t.Fatalf("result/discovered ownership or publication = %#v result=%s", stores, resultSource)
	}
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "membership" && n.Source.ID != stores[1].ID {
			t.Fatalf("membership does not use private discovered store: %#v", n.Source)
		}
	})
}

func TestCheckpoint35FailureOrderingPreflightAndDiagnostics(t *testing.T) {
	complete := run35(t, fifoAdmission35, []int64{1}, []int64{2, 3})
	boundary := func(kind string, occurrence int, predicate func(TraceEvent) bool) uint64 {
		seen := 0
		for _, event := range complete.Trace {
			if event.Kind == kind && (predicate == nil || predicate(event)) {
				seen++
				if seen == occurrence {
					return event.Step
				}
			}
		}
		t.Fatalf("missing boundary %s %d", kind, occurrence)
		return 0
	}
	cases := []struct {
		name string
		step uint64
	}{
		{"during membership before recording", boundary("definition_return", 1, func(e TraceEvent) bool { return e.Definition == "integer-sequence-membership" }) - 1},
		{"after recording before enqueue", boundary("worklist_insert", 1, nil) - 1},
		{"later expansion admission", boundary("definition_return", 4, func(e TraceEvent) bool { return e.Definition == "integer-sequence-membership" }) - 1},
	}
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1}), "reference": RuntimeSequence([]int64{2, 3})}
	for _, tc := range cases {
		x, err := Execute(compile35(t, fifoAdmission35, nil), inputs, ExecutionOptions{StepBudget: tc.step, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || x.Collection != nil || len(workEvents34(x, "worklist_release")) != 1 || len(workEvents34(x, "store_release")) < 2 {
			t.Fatalf("%s = %v/%#v", tc.name, err, x)
		}
		switch tc.name {
		case "during membership before recording":
			if len(discoveredEvents35(x)) != 0 || len(workEvents34(x, "worklist_insert")) != 0 || len(workEvents34(x, "worklist_remove")) != 0 {
				t.Fatalf("membership failure leaked later work: %#v", x.Trace)
			}
		case "after recording before enqueue":
			if len(discoveredEvents35(x)) != 1 || len(workEvents34(x, "worklist_insert")) != 0 || len(workEvents34(x, "worklist_remove")) != 0 {
				t.Fatalf("record/enqueue was treated transactionally: %#v", x.Trace)
			}
		case "later expansion admission":
			if len(workEvents34(x, "worklist_remove")) != 2 {
				t.Fatalf("next removal started after later admission interruption: %#v", x.Trace)
			}
		}
	}
	if again := run35(t, fifoAdmission35, []int64{1}, []int64{2, 3}); again.Collection == nil || !reflect.DeepEqual(*again.Collection, []int64{1, 2, 3}) {
		t.Fatal("private failed execution affected a later run")
	}
	failing := compile35(t, fifoAdmission35, func(_ *Context, v *Vocabulary) {
		v.Sources["collection.txt"] = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the quotient of that value and the difference of one and one using checked subtraction using checked division before appending it."
	})
	x, err := Execute(failing, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1}), "reference": RuntimeSequence([]int64{2})}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	resultAppends := 0
	for _, event := range x.Trace {
		if event.Kind == "insert" && event.Contents == nil {
			resultAppends++
		}
	}
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_division_by_zero" || x.Collection != nil || len(workEvents34(x, "worklist_remove")) != 1 || len(discoveredEvents35(x)) != 1 || resultAppends != 1 || len(definitionEvents(x, "integer-sequence-membership")) != 2 {
		t.Fatalf("expansion failure = %v/%#v", err, x)
	}

	invalid := compile35(t, fifoAdmission35, nil)
	visitNodes(invalid.Body, func(n *Node) {
		if n.Kind == "membership" {
			n.Items[0].Kind = "invalid_membership_body"
		}
	})
	x, err = Execute(invalid, map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "reference": RuntimeSequence(nil)}, ExecutionOptions{StepBudget: 100, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_unsupported" || x.Steps != 0 {
		t.Fatalf("empty preflight = %v/%d", err, x.Steps)
	}
	invalid = compile35(t, fifoAdmission35, nil)
	visitNodes(invalid.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Instance.Definition == "integer-selection" {
			n.Items[0].Kind = "invalid_expansion_body"
		}
	})
	x, err = Execute(invalid, map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "reference": RuntimeSequence(nil)}, ExecutionOptions{StepBudget: 100, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_unsupported" || x.Steps != 0 {
		t.Fatalf("empty expansion preflight = %v/%d", err, x.Steps)
	}

	c, v, p := checkpoint34Config(t)
	for _, tc := range []struct {
		source, category string
	}{
		{strings.Replace(fifoAdmission35, "discovered values", "outside values", 1), "reference"},
		{strings.Replace(fifoAdmission35, "discovered values", "the reference sequence", 1), "reference"},
		{strings.Replace(fifoAdmission35, "linear search", "mystery search", 1), "reference"},
		{strings.Replace(fifoAdmission35, "Record each admitted value before adding it to the worklist.", "", 1), "syntax"},
		{fifoAdmission35 + " trailing", "syntax"},
		{strings.Replace(fifoAdmission35, "Admit a value only when it is absent from the discovered values, using linear search. Record each admitted value before adding it to the worklist. ", "Admit unique values. ", 1), "syntax"},
	} {
		_, err := Compile(tc.source, c, v, p)
		if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category {
			t.Fatalf("diagnostic %q = %v", tc.source, err)
		}
	}
	bad := v
	bad.Terms = append([]Term(nil), v.Terms...)
	for i := range bad.Terms {
		if bad.Terms[i].ID == "linear" {
			bad.Terms = append(bad.Terms, bad.Terms[i])
			bad.Terms[len(bad.Terms)-1].ID = "ambiguous-linear"
			bad.Terms[len(bad.Terms)-1].Forms = []string{"linear"}
			break
		}
	}
	_, err = Compile(fifoAdmission35, c, bad, p)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "metadata" {
		t.Fatalf("ambiguous strategy = %#v", err)
	}
	unsupported := v
	unsupported.Terms = append([]Term(nil), v.Terms...)
	for _, term := range v.Terms {
		if term.ID == "linear" {
			term.ID, term.Canonical, term.Forms, term.Operation = "hash-search", "hash search", []string{"hash search"}, "hash"
			unsupported.Terms = append(unsupported.Terms, term)
			break
		}
	}
	_, err = Compile(strings.Replace(fifoAdmission35, "linear search", "hash search", 1), c, unsupported, p)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "metadata" {
		t.Fatalf("unsupported strategy = %#v", err)
	}
	incompatible := v
	incompatible.Terms = append([]Term(nil), v.Terms...)
	for i := range incompatible.Terms {
		if incompatible.Terms[i].ID == "linear" {
			x := *incompatible.Terms[i].Realization
			x.Bindings = []Binding{{Formal: "candidate", Actual: "store"}, {Formal: "input", Actual: "value"}}
			incompatible.Terms[i].Realization = &x
		}
	}
	_, err = Compile(fifoAdmission35, c, incompatible, p)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "definition_binding" {
		t.Fatalf("incompatible strategy binding = %#v", err)
	}
}

func TestCheckpoint35NestedWorklistOwnershipAndIsolation(t *testing.T) {
	c, v, p := checkpoint34Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "admitted-worklist-wrapper", Result: "sequence<int64>", BodyFile: "admitted-worklist-wrapper.txt", Participants: []Formal{{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "wrapper-reference", Forms: []string{"the reference sequence"}, Type: "sequence<int64>", Access: "read_only"}}})
	v.Sources["admitted-worklist-wrapper.txt"] = fifoAdmission35
	c.Inputs = []Input{{ID: "first-seeds", Forms: []string{"the first seeds"}, Type: "sequence<int64>"}, {ID: "first-reference", Forms: []string{"the first reference"}, Type: "sequence<int64>"}, {ID: "second-seeds", Forms: []string{"the second seeds"}, Type: "sequence<int64>"}, {ID: "second-reference", Forms: []string{"the second reference"}, Type: "sequence<int64>"}}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Inputs: c.Inputs, Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "admitted-worklist-wrapper", Bindings: []Binding{{Formal: "wrapper-seeds", Actual: "seeds"}, {Formal: "wrapper-reference", Actual: "reference"}}}
	makeInstance := func(seed, reference string) *Node {
		n, instantiateErr := r.instantiate(realization, map[string]Reference{"seeds": {ID: "input:" + seed, Type: "sequence<int64>"}, "reference": {ID: "input:" + reference, Type: "sequence<int64>"}}, Origin{Kind: "test"})
		if instantiateErr != nil {
			t.Fatal(instantiateErr)
		}
		return n
	}
	first, second := makeInstance("first-seeds", "first-reference"), makeInstance("second-seeds", "second-reference")
	joined, err := r.consumeResult(first, Binder{ID: "first-result", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: c.Inputs, Body: joined, Commitments: map[string]Commitment{}}
	all := map[string]bool{}
	for _, instance := range []*Node{first, second} {
		local := map[string]bool{}
		visitNodes(instance, func(n *Node) {
			for _, id := range []string{n.ID, n.Target} {
				if id != "" {
					local[id] = true
				}
			}
			if n.Binder != nil {
				local[n.Binder.ID] = true
			}
			if n.Store != nil {
				local[n.Store.ID], local[n.Store.Owner] = true, true
			}
			if n.Worklist != nil {
				local[n.Worklist.ID], local[n.Worklist.Owner] = true, true
			}
		})
		for id := range local {
			if all[id] {
				t.Fatalf("nested scope/declaration/control identity reused: %s", id)
			}
			all[id] = true
		}
	}
	inputs := map[string]RuntimeValue{"first-seeds": RuntimeSequence([]int64{1, 1}), "first-reference": RuntimeSequence([]int64{2}), "second-seeds": RuntimeSequence([]int64{5}), "second-reference": RuntimeSequence([]int64{6})}
	run, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || run.Collection == nil || !reflect.DeepEqual(*run.Collection, []int64{5, 6}) {
		t.Fatalf("nested execution = %v/%#v", err, run.Collection)
	}
	creates := workEvents34(run, "worklist_create")
	if len(creates) != 2 || creates[0].Source == creates[1].Source || creates[0].SourceActivation == creates[1].SourceActivation {
		t.Fatalf("worklist instances = %#v", creates)
	}
	schedules := map[string][]int64{}
	for _, event := range workEvents34(run, "worklist_remove") {
		schedules[event.Source] = append(schedules[event.Source], *event.Value)
	}
	if !reflect.DeepEqual(schedules[creates[0].Source], []int64{1, 2}) || !reflect.DeepEqual(schedules[creates[1].Source], []int64{5, 6}) {
		t.Fatalf("nested schedules = %#v", schedules)
	}
	discoveredByCall := map[string]bool{}
	for _, event := range run.Trace {
		if event.Kind == "definition_enter" && event.Definition == "integer-sequence-membership" {
			if len(event.Bindings) != 2 || event.Bindings[1].SourceActivation == 0 {
				t.Fatalf("membership store activation = %#v", event)
			}
			discoveredByCall[event.Bindings[1].Source] = true
		}
		if event.Kind == "definition_enter" && event.Definition == "integer-selection" {
			var source, parameter *TraceBinding
			for i := range event.Bindings {
				if event.Bindings[i].Type == "sequence<int64>" {
					source = &event.Bindings[i]
				} else if event.Bindings[i].Type == "int64" {
					parameter = &event.Bindings[i]
				}
			}
			if source == nil || parameter == nil || source.Source != "input:first-reference" && source.Source != "input:second-reference" || parameter.Occurrence == 0 {
				t.Fatalf("expansion bindings = %#v", event)
			}
		}
	}
	if len(discoveredByCall) != 2 {
		t.Fatalf("membership crossed discovered stores: %#v", discoveredByCall)
	}
	again, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(run, again) {
		t.Fatal("nested execution is not repeatable")
	}
	if !reflect.DeepEqual(inputs["first-seeds"].sequence, []int64{1, 1}) || !reflect.DeepEqual(inputs["second-reference"].sequence, []int64{6}) {
		t.Fatal("nested execution mutated input")
	}
	(*run.Collection)[0] = 99
	isolated, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: false})
	if err != nil || isolated.Collection == nil || !reflect.DeepEqual(*isolated.Collection, []int64{5, 6}) {
		t.Fatal("returned result aliases later execution")
	}
}
