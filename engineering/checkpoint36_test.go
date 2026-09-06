package engineering

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	fifoGraph36    = "Process the seed values using a first-in, first-out worklist. Admit a value only when it is absent from the discovered values, using linear search. Record each admitted value before adding it to the worklist. After removing each value, append it to a fresh result sequence. Add the neighbors of that value in the adjacency sequences to the worklist in encounter order. Continue until the worklist is empty."
	lifoGraph36    = "Process the seed values using a last-in, first-out worklist. Admit a value only when it is absent from the discovered values, using linear search. Record each admitted value before adding it to the worklist. After removing each value, append it to a fresh result sequence. Add the neighbors of that value in the adjacency sequences to the worklist in encounter order. Continue until the worklist is empty."
	neighborBody36 = "Collect the values in the sequence at position the requested vertex in the adjacency sequences in encounter order into a fresh sequence. Retain every occurrence."
)

func checkpoint36Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, v, p := parameterConfig(t)
	v.Definitions = append(v.Definitions, Definition{ID: "neighbor-selection", Result: "sequence<int64>", BodyFile: "neighbors.txt", Participants: []Formal{
		{ID: "vertex", Forms: []string{"the requested vertex"}, Type: "int64", Access: "read_only"},
		{ID: "adjacency", Forms: []string{"the adjacency sequences"}, Type: "sequence<sequence<int64>>", Access: "read_only"},
	}})
	v.Sources["neighbors.txt"] = neighborBody36
	v.Terms = append(v.Terms, Term{ID: "neighbors", Canonical: "the neighbors of", Forms: []string{"the neighbors of"}, ResultForms: []string{"those neighbors"}, Category: "sequence_concept", Operation: "parameterized_produce", Participants: []Participant{
		{Name: "result", Type: "sequence<int64>"}, {Name: "source", Type: "sequence<sequence<int64>>"}, {Name: "parameter", Type: "int64"},
	}, Definition: "Select the source-defined neighbor row.", Realization: &Realization{Kind: "composed", Definition: "neighbor-selection", Bindings: []Binding{{Formal: "adjacency", Actual: "source"}, {Formal: "vertex", Actual: "parameter"}}}})
	c := Context{Inputs: []Input{
		{ID: "seeds", Forms: []string{"the seed"}, Type: "sequence<int64>"},
		{ID: "adjacency", Forms: []string{"the adjacency sequences"}, Type: "sequence<sequence<int64>>"},
	}}
	return c, v, p
}

func compile36(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint36Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatalf("compile: %#v", err)
	}
	return d
}

func execute36(t *testing.T, source string, seeds []int64, adjacency [][]int64, trace bool) Execution {
	t.Helper()
	x, err := Execute(compile36(t, source, nil), map[string]RuntimeValue{"seeds": RuntimeSequence(seeds), "adjacency": RuntimeNestedSequence(adjacency)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: trace})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func events36(x Execution, kind string) []TraceEvent {
	var out []TraceEvent
	for _, e := range x.Trace {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

func TestCheckpoint36ApprovedGraphPoliciesAndTrace(t *testing.T) {
	adjacency := [][]int64{{1, 2}, {3}, {3, 4}, {0}, {}}
	for _, tc := range []struct {
		name, source string
		want         []int64
	}{
		{"fifo", fifoGraph36, []int64{0, 1, 2, 3, 4}},
		{"lifo", lifoGraph36, []int64{0, 2, 4, 3, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := execute36(t, tc.source, []int64{0}, adjacency, true)
			if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatalf("result=%v", x.Collection)
			}
			reads := events36(x, "row_read")
			if len(reads) != 5 || len(workEvents34(x, "worklist_insert")) != 5 || len(workEvents34(x, "worklist_remove")) != 5 || len(discoveredEvents35(x)) != 5 || len(definitionEvents(x, "neighbor-selection")) != 10 {
				t.Fatalf("reads/enqueues/removes/discovered/calls=%d/%d/%d/%d/%d", len(reads), len(workEvents34(x, "worklist_insert")), len(workEvents34(x, "worklist_remove")), len(discoveredEvents35(x)), len(definitionEvents(x, "neighbor-selection"))/2)
			}
			var pending [][]int64
			for _, e := range x.Trace {
				if e.Kind == "worklist_insert" || e.Kind == "worklist_remove" {
					pending = append(pending, append([]int64(nil), (*e.Pending)...))
				}
			}
			wantPending := [][]int64{{0}, {}, {1}, {1, 2}, {2}, {2, 3}, {3}, {3, 4}, {4}, {}}
			wantDecisionValues := []int64{0, 1, 2, 3, 3, 4, 0}
			wantDecisions := []bool{false, false, false, false, true, false, true}
			if tc.name == "lifo" {
				wantPending = [][]int64{{0}, {}, {1}, {1, 2}, {1}, {1, 3}, {1, 3, 4}, {1, 3}, {1}, {}}
				wantDecisionValues = []int64{0, 1, 2, 3, 4, 0, 3}
				wantDecisions = []bool{false, false, false, false, false, true, true}
			}
			if !equalNested36(pending, wantPending) {
				t.Fatalf("pending=%v want=%v", pending, wantPending)
			}
			var decisionValues []int64
			var decisions []bool
			for _, e := range x.Trace {
				if e.Kind == "search_complete" && e.Left != nil && e.Result != nil && strings.Contains(e.SemanticID, "membership") {
					decisionValues = append(decisionValues, e.Left.Value)
					decisions = append(decisions, *e.Result)
				}
			}
			if !reflect.DeepEqual(decisionValues, wantDecisionValues) || !reflect.DeepEqual(decisions, wantDecisions) {
				t.Fatalf("admission=%v/%v", decisionValues, decisions)
			}
			for i, e := range discoveredEvents35(x) {
				if !reflect.DeepEqual(*e.Contents, []int64{0, 1, 2, 3, 4}[:i+1]) {
					t.Fatalf("discovered %d=%v", i, *e.Contents)
				}
			}
			for i, read := range reads {
				if read.Source != "input:adjacency" || read.SourceActivation == 0 || read.Position == nil || *read.Position != int(tc.want[i]) || read.Contents == nil || !equalInts36(*read.Contents, adjacency[tc.want[i]]) {
					t.Fatalf("row read %d=%#v", i, read)
				}
			}
			var returns []TraceEvent
			for _, e := range definitionEvents(x, "neighbor-selection") {
				if e.Kind == "definition_return" {
					returns = append(returns, e)
				}
			}
			for i, returned := range returns {
				var candidates []int64
				for _, e := range x.Trace {
					if e.Kind == "search_enter" && e.Left != nil && e.Left.Source == returned.Source && e.Left.SourceActivation == returned.SourceActivation {
						candidates = append(candidates, e.Left.Value)
					}
				}
				if !equalInts36(candidates, adjacency[tc.want[i]]) {
					t.Fatalf("returned expansion %d source/candidates=%s/%v", i, returned.Source, candidates)
				}
			}
			// The empty row for vertex 4 has no visits/admission searches between its access and return.
			for _, e := range x.Trace {
				if e.Kind == "search_enter" && e.Left != nil && strings.HasSuffix(e.Left.Source, "/row/4") {
					t.Fatal("empty row attempted admission")
				}
			}
			// Every removed occurrence is the integer actual for exactly one neighbor call.
			removes := workEvents34(x, "worklist_remove")
			var enters []TraceEvent
			for _, e := range definitionEvents(x, "neighbor-selection") {
				if e.Kind == "definition_enter" {
					enters = append(enters, e)
				}
			}
			for i := range removes {
				var vertex *int64
				adjacencySource := ""
				for _, binding := range enters[i].Bindings {
					if binding.Type == "int64" {
						vertex = binding.Value
					}
					if binding.Type == "sequence<sequence<int64>>" {
						adjacencySource = binding.Source
					}
				}
				if len(enters[i].Bindings) != 2 || vertex == nil || *vertex != *removes[i].Value || adjacencySource != "input:adjacency" {
					t.Fatalf("provenance %d=%#v/%#v", i, removes[i], enters[i])
				}
				if reads[i].Left == nil || reads[i].Left.Occurrence != removes[i].Occurrence || reads[i].Left.Source != removes[i].Source || reads[i].Left.SourceActivation != removes[i].SourceActivation {
					t.Fatalf("row-index provenance %d=%#v/%#v", i, removes[i], reads[i])
				}
			}
		})
	}
}

func TestCheckpoint36GraphBoundaryCases(t *testing.T) {
	cases := []struct {
		name      string
		seeds     []int64
		adjacency [][]int64
		want      []int64
	}{
		{"empty seeds", nil, [][]int64{{1}}, []int64{}},
		{"isolated", []int64{0}, [][]int64{{}}, []int64{0}},
		{"duplicate seeds", []int64{0, 0}, [][]int64{{}}, []int64{0}},
		{"duplicate neighbors", []int64{0}, [][]int64{{1, 1}, {}}, []int64{0, 1}},
		{"self loop", []int64{0}, [][]int64{{0}}, []int64{0}},
		{"two cycle", []int64{0}, [][]int64{{1}, {0}}, []int64{0, 1}},
		{"disconnected", []int64{0}, [][]int64{{1}, {}, {}}, []int64{0, 1}},
		{"multiple seeds", []int64{2, 0}, [][]int64{{1}, {}, {3}, {}}, []int64{2, 0, 3, 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x := execute36(t, fifoGraph36, tc.seeds, tc.adjacency, true)
			if !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatalf("got %v want %v", *x.Collection, tc.want)
			}
			if len(tc.seeds) == 0 && len(events36(x, "row_read")) != 0 {
				t.Fatal("empty seeds accessed adjacency")
			}
			if tc.name == "multiple seeds" {
				firstRemove := workEvents34(x, "worklist_remove")[0].Step
				for _, e := range workEvents34(x, "worklist_insert")[:2] {
					if e.Step >= firstRemove {
						t.Fatal("seed admission did not complete first")
					}
				}
			}
		})
	}
}

func TestCheckpoint36RowSelectionOwnershipAndTraceAllocation(t *testing.T) {
	d := compile36(t, fifoGraph36, nil)
	adjacency := [][]int64{{1, 2}, {}, {}}
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence(adjacency)}
	off, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || off.pendingSnapshots != 0 || off.rowSnapshots != 0 {
		t.Fatalf("trace-off snapshots=%d/%d err=%v", off.pendingSnapshots, off.rowSnapshots, err)
	}
	on, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || on.pendingSnapshots == 0 || on.rowSnapshots != uint64(len(*on.Collection)) || on.Steps != off.Steps {
		t.Fatalf("trace-on=%d/%d steps=%d/%d err=%v", on.pendingSnapshots, on.rowSnapshots, on.Steps, off.Steps, err)
	}
	(*on.Collection)[0] = 99
	if !reflect.DeepEqual(adjacency, [][]int64{{1, 2}, {}, {}}) {
		t.Fatalf("caller adjacency mutated: %v", adjacency)
	}
	later := execute36(t, fifoGraph36, []int64{0}, adjacency, false)
	if !reflect.DeepEqual(*later.Collection, []int64{0, 1, 2}) {
		t.Fatalf("later=%v", *later.Collection)
	}
}

func equalInts36(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalNested36(a, b [][]int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !equalInts36(a[i], b[i]) {
			return false
		}
	}
	return true
}

func TestCheckpoint36BoundsFailureOrderingAndPreflight(t *testing.T) {
	d := compile36(t, fifoGraph36, nil)
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence([][]int64{{2}, {}})}
	x, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || x.Collection != nil {
		t.Fatalf("failure=%v %#v", err, x.Collection)
	}
	if len(workEvents34(x, "worklist_remove")) != 2 || len(events36(x, "row_read")) != 1 {
		t.Fatalf("failure order removes/reads=%d/%d", len(workEvents34(x, "worklist_remove")), len(events36(x, "row_read")))
	}
	// Removal and result insertion of invalid 2 precede its failed row selection.
	removal := workEvents34(x, "worklist_remove")[1]
	appended := false
	for _, e := range x.Trace {
		if e.Kind == "insert" && e.Value != nil && *e.Value == 2 && e.Step > removal.Step {
			appended = true
		}
	}
	if !appended || len(workEvents34(x, "worklist_remove")) > 2 {
		t.Fatal("schedule changed")
	}

	broken := *d
	broken.Body = cloneNode36(t, d.Body)
	visitNodes(broken.Body, func(n *Node) {
		if n.Kind == "row_read" {
			n.Kind = "invalid_row_read"
		}
	})
	emptyInputs := map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "adjacency": RuntimeNestedSequence(nil)}
	pre, preErr := Execute(&broken, emptyInputs, ExecutionOptions{StepBudget: 100})
	if !errors.As(preErr, &diagnostic) || diagnostic.Category != "execution_unsupported" || pre.Steps != 0 {
		t.Fatalf("preflight=%v steps=%d", preErr, pre.Steps)
	}
}

func cloneNode36(t *testing.T, n *Node) *Node {
	t.Helper()
	// Instantiate already uses JSON cloning; this helper exercises the same graph representation.
	b, err := jsonMarshal36(n)
	if err != nil {
		t.Fatal(err)
	}
	var out Node
	if err = Decode(b, &out); err != nil {
		t.Fatal(err)
	}
	return &out
}

func jsonMarshal36(v any) ([]byte, error) { return json.Marshal(v) }

func TestCheckpoint36InputDecodingAndDiagnostics(t *testing.T) {
	c, v, p := checkpoint36Config(t)
	for _, good := range []string{`{"adjacency":[]}`, `{"adjacency":[[]]}`, `{"adjacency":[[-9223372036854775808,9223372036854775807]]}`} {
		if _, err := DecodeRuntimeInputs([]byte(good), []Input{c.Inputs[1]}); err != nil {
			t.Fatalf("good %s: %v", good, err)
		}
	}
	for _, bad := range []string{`{"adjacency":[1]}`, `{"adjacency":[[1],2]}`, `{"adjacency":[[1.5]]}`, `{"adjacency":[[[1]]]}`, `{"adjacency":[[9223372036854775808]]}`, `{"adjacency":[null]}`} {
		if _, err := DecodeRuntimeInputs([]byte(bad), []Input{c.Inputs[1]}); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	for _, pos := range []int64{-1, 1, math.MinInt64, math.MaxInt64} {
		x, err := Execute(compile36(t, fifoGraph36, nil), map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{pos}), "adjacency": RuntimeNestedSequence([][]int64{{}})}, ExecutionOptions{StepBudget: DefaultStepBudget})
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != "execution_bounds" || x.Collection != nil {
			t.Fatalf("position %d: %v", pos, err)
		}
	}
	emptyBounds, emptyErr := Execute(compile36(t, fifoGraph36, nil), map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence(nil)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	var emptyDiagnostic *Diagnostic
	if !errors.As(emptyErr, &emptyDiagnostic) || emptyDiagnostic.Category != "execution_bounds" || emptyBounds.Collection != nil {
		t.Fatalf("empty bounds=%v", emptyErr)
	}
	badContext := c
	badContext.Inputs = append([]Input(nil), c.Inputs...)
	badContext.Inputs[1].Type = "sequence<int64>"
	if _, err := Compile(fifoGraph36, badContext, v, p); err == nil || !strings.Contains(err.Error(), "type") {
		t.Fatalf("bad source=%v", err)
	}
	invalidRoles := v
	invalidRoles.Terms = append([]Term(nil), v.Terms...)
	for i := range invalidRoles.Terms {
		if invalidRoles.Terms[i].ID == "neighbors" {
			invalidRoles.Terms[i].Participants = append([]Participant(nil), invalidRoles.Terms[i].Participants...)
			invalidRoles.Terms[i].Participants[1].Name = "graph"
		}
	}
	if _, err := Compile(fifoGraph36, c, invalidRoles, p); err == nil {
		t.Fatal("invalid realization roles accepted")
	}
	writable := v
	writable.Definitions = append([]Definition(nil), v.Definitions...)
	for i := range writable.Definitions {
		if writable.Definitions[i].ID == "neighbor-selection" {
			writable.Definitions[i].Participants = append([]Formal(nil), writable.Definitions[i].Participants...)
			writable.Definitions[i].Participants[1].Access = "value"
		}
	}
	if _, err := Compile(fifoGraph36, c, writable, p); err == nil {
		t.Fatal("writable nested rows accepted")
	}
	capture := v
	capture.Definitions = append([]Definition(nil), v.Definitions...)
	for i := range capture.Definitions {
		if capture.Definitions[i].ID == "neighbor-selection" {
			capture.Definitions[i].Participants = append([]Formal(nil), capture.Definitions[i].Participants...)
			capture.Definitions[i].Participants[1].Forms = []string{"the supplied rows"}
		}
	}
	if _, err := Compile(fifoGraph36, c, capture, p); err == nil {
		t.Fatal("implicit caller capture accepted")
	}
	ambiguousContext := c
	ambiguousContext.Inputs = append(ambiguousContext.Inputs, Input{ID: "prefix", Forms: []string{"the adjacency"}, Type: "sequence<int64>"})
	if _, err := Compile(fifoGraph36, ambiguousContext, v, p); err == nil || !strings.Contains(err.Error(), "reference") {
		t.Fatalf("ambiguity=%v", err)
	}

	noninteger := v
	noninteger.Definitions = append(noninteger.Definitions, Definition{ID: "bad-row-position", Result: "sequence<int64>", BodyFile: "bad-row-position.txt", Participants: []Formal{{ID: "position", Forms: []string{"the pair position"}, Type: "pair<int64,int64>", Access: "read_only"}, {ID: "rows", Forms: []string{"the supplied rows"}, Type: "sequence<sequence<int64>>", Access: "read_only"}}})
	noninteger.Sources["bad-row-position.txt"] = "Collect the values in the sequence at position the pair position in the supplied rows in encounter order into a fresh sequence. Retain every occurrence."
	if _, err := Compile(fifoGraph36, c, noninteger, p); err == nil || !strings.Contains(err.Error(), "type") {
		t.Fatalf("noninteger position=%v", err)
	}
}

func TestCheckpoint36IndependentRowSelectionOwnership(t *testing.T) {
	c, v, p := checkpoint36Config(t)
	c.Inputs = []Input{{ID: "vertex", Forms: []string{"the requested vertex"}, Type: "int64"}, {ID: "adjacency", Forms: []string{"the adjacency sequences"}, Type: "sequence<sequence<int64>>"}}
	source := "Collect the neighbors of the requested vertex in the adjacency sequences in encounter order into a fresh sequence. Retain every occurrence."
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	rows := [][]int64{{7, 8}, {9}}
	run := func() Execution {
		x, e := Execute(d, map[string]RuntimeValue{"vertex": RuntimeInt(0), "adjacency": RuntimeNestedSequence(rows)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if e != nil {
			t.Fatal(e)
		}
		return x
	}
	first := run()
	if !reflect.DeepEqual(*first.Collection, []int64{7, 8}) || len(events36(first, "row_read")) != 1 {
		t.Fatalf("first=%#v", first)
	}
	(*first.Collection)[0] = 99
	if !reflect.DeepEqual(rows, [][]int64{{7, 8}, {9}}) {
		t.Fatalf("caller rows=%v", rows)
	}
	second := run()
	if !reflect.DeepEqual(*second.Collection, []int64{7, 8}) {
		t.Fatalf("later=%v", *second.Collection)
	}
}

func TestCheckpoint36SourceDefinedNeighborReplacementAndRenaming(t *testing.T) {
	adjacency := [][]int64{{1}, {}, {0, 3}, {}}
	original := execute36(t, fifoGraph36, []int64{2}, adjacency, true)
	if !reflect.DeepEqual(*original.Collection, []int64{2, 0, 3, 1}) {
		t.Fatalf("original=%v", *original.Collection)
	}
	replaced := compile36(t, fifoGraph36, func(_ *Context, v *Vocabulary) {
		v.Sources["neighbors.txt"] = "Collect the values in the sequence at position the requested vertex in the adjacency sequences in encounter order into a fresh sequence. Retain each value only when it is greater than the requested vertex."
	})
	changed, err := Execute(replaced, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{2}), "adjacency": RuntimeNestedSequence(adjacency)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*changed.Collection, []int64{2, 3}) {
		t.Fatalf("changed=%v/%v", err, changed.Collection)
	}
	var originalInstance, changedInstance *Instantiation
	visitNodes(compile36(t, fifoGraph36, nil).Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Instance.Definition == "neighbor-selection" {
			originalInstance = n.Instance
		}
	})
	visitNodes(replaced.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Instance.Definition == "neighbor-selection" {
			changedInstance = n.Instance
		}
	})
	if originalInstance == nil || changedInstance == nil || originalInstance.Definition != changedInstance.Definition || !reflect.DeepEqual(types36(originalInstance.Bindings), types36(changedInstance.Bindings)) {
		t.Fatal("caller signature changed")
	}
	restored := execute36(t, fifoGraph36, []int64{2}, adjacency, false)
	if !reflect.DeepEqual(*restored.Collection, *original.Collection) {
		t.Fatal("restore failed")
	}

	renamedSource := strings.NewReplacer("neighbors", "connections", "adjacency sequences", "edge rows").Replace(fifoGraph36)
	renamed := compile36(t, renamedSource, func(c *Context, v *Vocabulary) {
		c.Inputs[1].Forms = []string{"the edge rows"}
		for i := range v.Definitions {
			if v.Definitions[i].ID == "neighbor-selection" {
				v.Definitions[i].Participants = []Formal{{ID: "rows", Forms: []string{"the edge rows"}, Type: "sequence<sequence<int64>>", Access: "read_only"}, {ID: "point", Forms: []string{"the point"}, Type: "int64", Access: "read_only"}}
				v.Sources["neighbors.txt"] = "Collect the values in the sequence at position the point in the edge rows in encounter order into a fresh sequence. Retain every occurrence."
			}
		}
		for i := range v.Terms {
			if v.Terms[i].ID == "neighbors" {
				v.Terms[i].Canonical = "the connections of"
				v.Terms[i].Forms = []string{"the connections of"}
				v.Terms[i].Realization.Bindings = []Binding{{Formal: "point", Actual: "parameter"}, {Formal: "rows", Actual: "source"}}
			}
		}
	})
	r, err := Execute(renamed, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{2}), "adjacency": RuntimeNestedSequence(adjacency)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*r.Collection, *original.Collection) {
		t.Fatalf("renamed=%v/%v", err, r.Collection)
	}
}

func types36(bindings []BoundParticipant) []string {
	out := make([]string, len(bindings))
	for i, b := range bindings {
		out[i] = b.Actual.Type
	}
	return out
}

func TestCheckpoint36OverflowBudgetAndLaterIndependence(t *testing.T) {
	overflow := compile36(t, fifoGraph36, func(_ *Context, v *Vocabulary) {
		v.Sources["neighbors.txt"] = "Collect the values in the sequence at position the sum of the requested vertex and one using checked addition in the adjacency sequences in encounter order into a fresh sequence. Retain every occurrence."
	})
	x, err := Execute(overflow, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{math.MaxInt64}), "adjacency": RuntimeNestedSequence([][]int64{{}})}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "execution_overflow" || x.Collection != nil || len(workEvents34(x, "worklist_remove")) != 1 || len(events36(x, "row_read")) != 0 {
		t.Fatalf("overflow=%v %#v", err, x)
	}

	good := compile36(t, fifoGraph36, nil)
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence([][]int64{{1, 2}, {}, {}})}
	full, e := Execute(good, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if e != nil {
		t.Fatal(e)
	}
	cut := uint64(0)
	for _, event := range full.Trace {
		if event.Kind == "definition_return" && event.Definition == "neighbor-selection" {
			cut = event.Step - 1
			break
		}
	}
	interrupted, e := Execute(good, inputs, ExecutionOptions{StepBudget: cut, Trace: true})
	if !errors.As(e, &d) || d.Category != "execution_budget" || interrupted.Collection != nil || len(workEvents34(interrupted, "worklist_remove")) != 1 {
		t.Fatalf("budget=%v %#v", e, interrupted)
	}
	later, e := Execute(good, inputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	if e != nil || !reflect.DeepEqual(*later.Collection, []int64{0, 1, 2}) {
		t.Fatalf("later=%v/%v", e, later.Collection)
	}
}

func TestCheckpoint36NestedWorklistInstancesAreFresh(t *testing.T) {
	c, v, p := checkpoint36Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "graph-worklist-wrapper", Result: "sequence<int64>", BodyFile: "graph-worklist.txt", Participants: []Formal{{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "wrapper-rows", Forms: []string{"the adjacency sequences"}, Type: "sequence<sequence<int64>>", Access: "read_only"}}})
	v.Sources["graph-worklist.txt"] = fifoGraph36
	c.Inputs = []Input{{ID: "first-seeds", Forms: []string{"the first seeds"}, Type: "sequence<int64>"}, {ID: "first-rows", Forms: []string{"the first rows"}, Type: "sequence<sequence<int64>>"}, {ID: "second-seeds", Forms: []string{"the second seeds"}, Type: "sequence<int64>"}, {ID: "second-rows", Forms: []string{"the second rows"}, Type: "sequence<sequence<int64>>"}}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Inputs: c.Inputs, Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "graph-worklist-wrapper", Bindings: []Binding{{Formal: "wrapper-rows", Actual: "rows"}, {Formal: "wrapper-seeds", Actual: "seeds"}}}
	makeInstance := func(seed, rows string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{"seeds": {ID: "input:" + seed, Type: "sequence<int64>"}, "rows": {ID: "input:" + rows, Type: "sequence<sequence<int64>>"}}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	first, second := makeInstance("first-seeds", "first-rows"), makeInstance("second-seeds", "second-rows")
	joined, err := r.consumeResult(first, Binder{ID: "first-result", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: c.Inputs, Body: joined, Commitments: map[string]Commitment{}}
	seen := map[string]bool{}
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
				local[n.Store.ID] = true
				local[n.Store.Owner] = true
			}
			if n.Worklist != nil {
				local[n.Worklist.ID] = true
				local[n.Worklist.Owner] = true
			}
		})
		for id := range local {
			if seen[id] {
				t.Fatalf("reused local %s", id)
			}
			seen[id] = true
		}
	}
	inputs := map[string]RuntimeValue{"first-seeds": RuntimeSequence([]int64{0, 0}), "first-rows": RuntimeNestedSequence([][]int64{{1}, {}}), "second-seeds": RuntimeSequence([]int64{1}), "second-rows": RuntimeNestedSequence([][]int64{{}, {2}, {}})}
	run, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*run.Collection, []int64{1, 2}) {
		t.Fatalf("run=%v/%v", err, run.Collection)
	}
	creates := workEvents34(run, "worklist_create")
	if len(creates) != 2 || creates[0].Source == creates[1].Source || creates[0].SourceActivation == creates[1].SourceActivation {
		t.Fatalf("worklists=%#v", creates)
	}
	schedules := map[string][]int64{}
	for _, e := range workEvents34(run, "worklist_remove") {
		schedules[e.Source] = append(schedules[e.Source], *e.Value)
	}
	if !reflect.DeepEqual(schedules[creates[0].Source], []int64{0, 1}) || !reflect.DeepEqual(schedules[creates[1].Source], []int64{1, 2}) {
		t.Fatalf("schedules=%v", schedules)
	}
	discovered := map[string]bool{}
	nestedSources := map[string]bool{}
	for _, e := range run.Trace {
		if e.Kind == "definition_enter" && e.Definition == "integer-sequence-membership" {
			for _, b := range e.Bindings {
				if b.Type == "sequence<int64>" {
					discovered[b.Source] = true
				}
			}
		}
		if e.Kind == "row_read" {
			nestedSources[e.Source] = true
		}
	}
	if len(discovered) != 2 || len(nestedSources) != 2 {
		t.Fatalf("isolation discovered/sources=%v/%v", discovered, nestedSources)
	}
	again, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(run, again) {
		t.Fatal("not repeatable")
	}
	if !reflect.DeepEqual(inputs["first-rows"].nested, [][]int64{{1}, {}}) {
		t.Fatal("input changed")
	}
	(*run.Collection)[0] = 99
	later, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*later.Collection, []int64{1, 2}) {
		t.Fatal("result alias")
	}
}

func TestCheckpoint36LoweringIsGeneralAndBounded(t *testing.T) {
	d := compile36(t, fifoGraph36, nil)
	rows := 0
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "row_read" {
			rows++
			if n.Type != "sequence<int64>" || n.Source == nil || n.Source.Type != "sequence<sequence<int64>>" || len(n.Items) != 1 || n.Items[0].Type != "int64" || n.Rule == nil || n.Rule.Value != "zero_based_checked_row_selection" {
				t.Fatalf("row contract=%#v", n)
			}
		}
		if n.Kind == "neighbors" || n.Kind == "graph" || n.Kind == "bfs" || n.Kind == "dfs" || n.Kind == "reachability" || n.Kind == "enqueue_if_unseen" {
			t.Fatalf("graph-specific evaluator node %s", n.Kind)
		}
	})
	if rows != 1 {
		t.Fatalf("row reads in compiled ordinary body=%d", rows)
	}
	for _, typ := range []string{"sequence<sequence<sequence<int64>>>", "sequence<sequence<boolean>>"} {
		c, v, p := checkpoint36Config(t)
		c.Inputs[1].Type = typ
		if _, err := Compile(fifoGraph36, c, v, p); err == nil {
			t.Fatalf("arbitrary nested type accepted: %s", typ)
		}
	}
}
