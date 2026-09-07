package engineering

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const (
	fifoStop37            = "Process the seed values using a first-in, first-out worklist. Admit a value only when it is absent from the discovered values, using linear search. Record each admitted value before adding it to the worklist. After removing each value, append it to a fresh result sequence. Stop processing if that value is equal to the target. Add the neighbors of that value in the adjacency sequences to the worklist in encounter order. Continue until the worklist is empty."
	lifoStop37            = "Process the seed values using a last-in, first-out worklist. Admit a value only when it is absent from the discovered values, using linear search. Record each admitted value before adding it to the worklist. After removing each value, append it to a fresh result sequence. Stop processing if that value is equal to the target. Add the neighbors of that value in the adjacency sequences to the worklist in encounter order. Continue until the worklist is empty."
	fifoStopNoAdmission37 = "Process the seed values using a first-in, first-out worklist. After removing each value, append it to a fresh result sequence. Stop processing if that value is equal to the target. Add the neighbors of that value in the adjacency sequences to the worklist in encounter order. Continue until the worklist is empty."
)

func checkpoint37Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint36Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "target", Forms: []string{"the target"}, Type: "int64"})
	return c, v, p
}

func compile37(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint37Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatalf("compile: %#v", err)
	}
	return d
}

func execute37(t *testing.T, source string, seeds []int64, adjacency [][]int64, target int64, trace bool) Execution {
	t.Helper()
	x, err := Execute(compile37(t, source, nil), map[string]RuntimeValue{"seeds": RuntimeSequence(seeds), "adjacency": RuntimeNestedSequence(adjacency), "target": RuntimeInt(target)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: trace})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func resultAppends37(_ *Composition, x Execution) []TraceEvent {
	var out []TraceEvent
	for _, e := range x.Trace {
		if e.Kind == "insert" && e.Left != nil && e.Left.Occurrence != 0 {
			out = append(out, e)
		}
	}
	return out
}

func stoppingEqualities37(x Execution) []TraceEvent {
	var out []TraceEvent
	for _, e := range x.Trace {
		if e.Kind == "equality" && e.Left != nil && e.Left.Occurrence != 0 && strings.HasPrefix(e.Left.Source, "worklist") {
			out = append(out, e)
		}
	}
	return out
}

func TestCheckpoint37ApprovedStoppingPoliciesAndProvenance(t *testing.T) {
	adjacency := [][]int64{{1, 2}, {3}, {3, 4}, {0}, {}}
	for _, tc := range []struct {
		name, source string
		target       int64
		want, expand []int64
		steps        uint64
	}{
		{"fifo match", fifoStop37, 3, []int64{0, 1, 2, 3}, []int64{0, 1, 2}, 212},
		{"lifo match", lifoStop37, 3, []int64{0, 2, 4, 3}, []int64{0, 2, 4}, 186},
		{"fifo immediate", fifoStop37, 0, []int64{0}, []int64{}, 30},
		{"lifo immediate", lifoStop37, 0, []int64{0}, []int64{}, 30},
		{"fifo exhaustion", fifoStop37, 9, []int64{0, 1, 2, 3, 4}, []int64{0, 1, 2, 3, 4}, 266},
		{"lifo exhaustion", lifoStop37, 9, []int64{0, 2, 4, 3, 1}, []int64{0, 2, 4, 3, 1}, 266},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := compile37(t, tc.source, nil)
			x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence(adjacency), "target": RuntimeInt(tc.target)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
			if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) || x.Steps != tc.steps {
				t.Fatalf("result=%v err=%v", x.Collection, err)
			}
			off, offErr := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence(adjacency), "target": RuntimeInt(tc.target)}, ExecutionOptions{StepBudget: DefaultStepBudget})
			if offErr != nil || off.Steps != x.Steps || !reflect.DeepEqual(*off.Collection, *x.Collection) {
				t.Fatalf("trace changed execution: %v steps=%d/%d", offErr, off.Steps, x.Steps)
			}
			removes, appends, comparisons := workEvents34(x, "worklist_remove"), resultAppends37(d, x), stoppingEqualities37(x)
			reads := events36(x, "row_read")
			if len(removes) != len(tc.want) || len(appends) != len(tc.want) || len(comparisons) != len(tc.want) || len(reads) != len(tc.expand) || len(definitionEvents(x, "neighbor-selection")) != 2*len(tc.expand) {
				t.Fatalf("remove/append/compare/read/calls=%d/%d/%d/%d/%d", len(removes), len(appends), len(comparisons), len(reads), len(definitionEvents(x, "neighbor-selection"))/2)
			}
			if len(workEvents34(x, "worklist_release")) != 1 || len(workEvents34(x, "store_release")) < 2 {
				t.Fatal("successful stopping did not publish through normal cleanup")
			}
			for i, want := range tc.want {
				if *removes[i].Value != want || *appends[i].Value != want || comparisons[i].Left.Value != want || comparisons[i].Right.Value != tc.target || *comparisons[i].Result != (want == tc.target) {
					t.Fatalf("event %d=%#v/%#v/%#v", i, removes[i], appends[i], comparisons[i])
				}
				for _, operand := range []*TraceOperand{appends[i].Left, comparisons[i].Left} {
					if operand == nil || operand.Reference == "" || operand.ReferenceActivation == 0 || operand.Source != removes[i].Source || operand.SourceActivation != removes[i].SourceActivation || operand.Occurrence != removes[i].Occurrence {
						t.Fatalf("lost removal provenance at %d: %#v / %#v", i, removes[i], operand)
					}
				}
				if appends[i].Left.Reference != comparisons[i].Left.Reference || appends[i].Left.ReferenceActivation != comparisons[i].Left.ReferenceActivation {
					t.Fatalf("append/equality used different removed binding at %d", i)
				}
				bound := false
				for _, event := range x.Trace {
					if event.Kind == "result_bind" && event.SemanticID == appends[i].Left.Reference && event.Activation == appends[i].Left.ReferenceActivation && event.Occurrence == removes[i].Occurrence {
						bound = true
						break
					}
				}
				if !bound {
					t.Fatalf("removed binder activation not traced at %d", i)
				}
			}
			for i, want := range tc.expand {
				if reads[i].Position == nil || int64(*reads[i].Position) != want {
					t.Fatalf("row positions=%#v", reads)
				}
			}
			if tc.target != 9 && len(reads) > 0 && reads[len(reads)-1].Step >= comparisons[len(comparisons)-1].Step {
				t.Fatal("matching value was expanded")
			}
		})
	}
}

func TestCheckpoint37BoundaryCasesAndNoAdmission(t *testing.T) {
	if x := execute37(t, fifoStop37, nil, [][]int64{{1}}, 0, true); !reflect.DeepEqual(*x.Collection, []int64{}) || len(stoppingEqualities37(x)) != 0 {
		t.Fatalf("empty=%v comparisons=%d", *x.Collection, len(stoppingEqualities37(x)))
	}
	for _, tc := range []struct {
		name   string
		seeds  []int64
		rows   [][]int64
		target int64
		want   []int64
	}{
		{"duplicate seeds", []int64{0, 0}, [][]int64{{}}, 0, []int64{0}},
		{"cycle", []int64{0}, [][]int64{{1}, {0}}, 1, []int64{0, 1}},
	} {
		x := execute37(t, fifoStop37, tc.seeds, tc.rows, tc.target, true)
		if !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatalf("%s=%v", tc.name, *x.Collection)
		}
	}
	// With admission omitted, duplicate occurrences remain pending independently.
	x := execute37(t, fifoStopNoAdmission37, []int64{0, 0, 2}, [][]int64{{}, {}, {}}, 2, true)
	removes := workEvents34(x, "worklist_remove")
	if !reflect.DeepEqual(*x.Collection, []int64{0, 0, 2}) || len(workEvents34(x, "worklist_insert")) != 3 || len(removes) != 3 || removes[0].Occurrence == removes[1].Occurrence {
		t.Fatalf("no admission=%v insert/remove=%d/%d", *x.Collection, len(workEvents34(x, "worklist_insert")), len(workEvents34(x, "worklist_remove")))
	}
}

func TestCheckpoint37SkippedInvalidExpansionAndPreflight(t *testing.T) {
	for _, tc := range []struct {
		target int64
		want   []int64
		fail   bool
	}{{7, []int64{0, 7}, false}, {8, nil, true}} {
		d := compile37(t, fifoStop37, nil)
		x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence([][]int64{{7}}), "target": RuntimeInt(tc.target)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		var diagnostic *Diagnostic
		if tc.fail {
			if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || x.Collection != nil || len(workEvents34(x, "worklist_remove")) != 2 || len(events36(x, "row_read")) != 1 {
				t.Fatalf("reached=%v %#v", err, x)
			}
		} else if err != nil || !reflect.DeepEqual(*x.Collection, tc.want) || len(events36(x, "row_read")) != 1 {
			t.Fatalf("skipped=%v result=%v reads=%d", err, x.Collection, len(events36(x, "row_read")))
		}
	}
	x := execute37(t, fifoStop37, []int64{7}, nil, 7, true)
	if !reflect.DeepEqual(*x.Collection, []int64{7}) || len(events36(x, "row_read")) != 0 {
		t.Fatalf("immediate invalid seed=%v", *x.Collection)
	}

	broken := *compile37(t, fifoStop37, nil)
	broken.Body = cloneNode36(t, broken.Body)
	visitNodes(broken.Body, func(n *Node) {
		if n.Kind == "row_read" {
			n.Kind = "unsupported_expansion"
		}
	})
	pre, err := Execute(&broken, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence(nil), "target": RuntimeInt(0)}, ExecutionOptions{StepBudget: 100})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_unsupported" || pre.Steps != 0 {
		t.Fatalf("preflight=%v steps=%d", err, pre.Steps)
	}
	deferred := *compile37(t, fifoStop37, nil)
	deferred.Body = cloneNode36(t, deferred.Body)
	visitNodes(deferred.Body, func(n *Node) {
		if n.Kind == "row_read" {
			n.Deferred = true
		}
	})
	pre, err = Execute(&deferred, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence(nil), "target": RuntimeInt(0)}, ExecutionOptions{StepBudget: 100})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_deferred" || pre.Steps != 0 {
		t.Fatalf("deferred preflight=%v steps=%d", err, pre.Steps)
	}
}

func TestCheckpoint37PreparationCompatibilityAndFailures(t *testing.T) {
	prepared := "First compute the length of the preparation sequence. Then " + strings.Replace(fifoStop37, "equal to the target", "equal to that computed value", 1)
	d := compile37(t, prepared, func(c *Context, v *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "target-source", Forms: []string{"the preparation sequence"}, Type: "sequence<int64>"})
		v.ScalarPreparationForms = []string{"that computed value"}
	})
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence([][]int64{{1}, {2}, {}}), "target": RuntimeInt(99), "target-source": RuntimeSequence([]int64{8, 8})}
	x, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{0, 1, 2}) {
		t.Fatalf("prepared=%v %v", x.Collection, err)
	}
	lengths := events36(x, "sequence_length")
	if len(lengths) != 1 || lengths[0].Step >= workEvents34(x, "worklist_insert")[0].Step {
		t.Fatalf("preparation order=%#v", lengths)
	}
	comparisons := stoppingEqualities37(x)
	if len(comparisons) != 3 || comparisons[0].Right.Reference == "input:target" {
		t.Fatalf("prepared comparisons=%#v", comparisons)
	}
	for _, comparison := range comparisons[1:] {
		if comparison.Right.Reference != comparisons[0].Right.Reference || comparison.Right.ReferenceActivation != comparisons[0].Right.ReferenceActivation || comparison.Right.Value != 2 {
			t.Fatalf("prepared binding was not reused: %#v", comparisons)
		}
	}
	// A preparation budget failure occurs before worklist initialization.
	fail, failErr := Execute(d, inputs, ExecutionOptions{StepBudget: 1, Trace: true})
	if failErr == nil || len(workEvents34(fail, "worklist_create")) != 0 || fail.Collection != nil {
		t.Fatalf("preparation failure=%v %#v", failErr, fail)
	}

	noStop := execute36(t, fifoGraph36, []int64{0}, [][]int64{{}}, true)
	noStopAgain, err := Execute(compile37(t, fifoGraph36, nil), map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence([][]int64{{}}), "target": RuntimeInt(0)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || noStopAgain.Steps != noStop.Steps || !reflect.DeepEqual(noStopAgain.Trace, noStop.Trace) {
		t.Fatal("checkpoint-36 no-stop trace or cost changed")
	}
}

func TestCheckpoint37DiagnosticsAndControlValidation(t *testing.T) {
	c, v, p := checkpoint37Config(t)
	for _, tc := range []struct{ source, category string }{
		{strings.Replace(fifoStop37, "the target", "the missing target", 1), "reference"},
		{strings.Replace(fifoStop37, "the target", "the adjacency sequences", 1), "type"},
		{strings.Replace(fifoStop37, "Stop processing if that value is equal to the target. ", "Stop processing if that value is equal to the target. Stop processing if that value is equal to the target. ", 1), "syntax"},
		{strings.Replace(fifoStop37, "Stop processing if that value is equal to the target. ", "Stop processing if the target is equal to that value. ", 1), "syntax"},
		{strings.Replace(fifoStop37, "equal to the target", "equal to that value", 1), "reference"},
		{strings.Replace(fifoStop37, "equal to the target", "equal to the length of the adjacency sequences", 1), "reference"},
	} {
		_, err := Compile(tc.source, c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category {
			t.Fatalf("%s: %v", tc.category, err)
		}
	}
	ambiguous := c
	ambiguous.Inputs = append(ambiguous.Inputs, Input{ID: "other-target", Forms: []string{"the target"}, Type: "int64"})
	if _, err := Compile(fifoStop37, ambiguous, v, p); err == nil || !strings.Contains(err.Error(), "reference") {
		t.Fatalf("ambiguous=%v", err)
	}

	invalid := *compile37(t, fifoStop37, nil)
	invalid.Body = cloneNode36(t, invalid.Body)
	var exits []*Node
	visitNodes(invalid.Body, func(n *Node) {
		if n.Kind == "exit_iteration" {
			exits = append(exits, n)
		}
	})
	if len(exits) != 2 {
		t.Fatalf("exits=%d", len(exits))
	}
	exits[1].Target = "missing-repeat"
	x, err := Execute(&invalid, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence([][]int64{{}}), "target": RuntimeInt(0)}, ExecutionOptions{StepBudget: 100})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_unsupported" || diagnostic.Message != "iteration exit target is not an enclosing iteration" || x.Steps != 0 {
		t.Fatalf("target validation=%v steps=%d", err, x.Steps)
	}
}

func TestCheckpoint36RowSyntaxCompetesWithContextReference(t *testing.T) {
	c, v, p := checkpoint36Config(t)
	c.Inputs = []Input{
		{ID: "vertex", Forms: []string{"the requested vertex"}, Type: "int64"},
		{ID: "adjacency", Forms: []string{"the adjacency sequences"}, Type: "sequence<sequence<int64>>"},
		{ID: "wording-collision", Forms: []string{"the sequence at position the requested vertex in the adjacency sequences"}, Type: "int64"},
	}
	_, err := Compile(neighborBody36, c, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "reference" || len(d.Candidates) < 2 {
		t.Fatalf("row/context ambiguity=%#v", err)
	}
}

func TestCheckpoint37BudgetBoundariesCleanupAndLaterExecution(t *testing.T) {
	d := compile37(t, fifoStop37, nil)
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence([][]int64{{}}), "target": RuntimeInt(9)}
	full, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	remove := workEvents34(full, "worklist_remove")[0]
	appendEvent := resultAppends37(d, full)[0]
	comparison := stoppingEqualities37(full)[0]
	expansionEnter := uint64(0)
	for _, e := range full.Trace {
		if e.Kind == "definition_enter" && e.Definition == "neighbor-selection" {
			expansionEnter = e.Step
			break
		}
	}
	for _, tc := range []struct {
		name                                      string
		budget                                    uint64
		removes, appends, comparisons, expansions int
	}{
		{"after removal", remove.Step, 1, 0, 0, 0},
		{"after append", appendEvent.Step, 1, 1, 0, 0},
		{"before expansion", expansionEnter - 1, 1, 1, 1, 0},
	} {
		x, runErr := Execute(d, inputs, ExecutionOptions{StepBudget: tc.budget, Trace: true})
		var diagnostic *Diagnostic
		enters := 0
		for _, e := range x.Trace {
			if e.Kind == "definition_enter" && e.Definition == "neighbor-selection" {
				enters++
			}
		}
		if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_budget" || x.Collection != nil || len(workEvents34(x, "worklist_remove")) != tc.removes || len(resultAppends37(d, x)) != tc.appends || len(stoppingEqualities37(x)) != tc.comparisons || enters != tc.expansions || len(workEvents34(x, "worklist_release")) != 1 || len(workEvents34(x, "store_release")) < 2 {
			t.Fatalf("%s: %v", tc.name, runErr)
		}
	}
	seedAdmissionCut := uint64(0)
	for _, e := range full.Trace {
		if e.Kind == "definition_return" && e.Definition == "integer-sequence-membership" {
			seedAdmissionCut = e.Step - 1
			break
		}
	}
	admissionFailure, admissionErr := Execute(d, inputs, ExecutionOptions{StepBudget: seedAdmissionCut, Trace: true})
	var admissionDiagnostic *Diagnostic
	if !errors.As(admissionErr, &admissionDiagnostic) || admissionDiagnostic.Category != "execution_budget" || len(workEvents34(admissionFailure, "worklist_remove")) != 0 || admissionFailure.Collection != nil {
		t.Fatalf("seed admission failure=%v", admissionErr)
	}
	if comparison.Step >= expansionEnter {
		t.Fatal("comparison did not precede expansion")
	}
	later, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*later.Collection, []int64{0}) {
		t.Fatalf("later=%v/%v", later.Collection, err)
	}
}

func TestCheckpoint37LoweringUsesOrdinaryTargetedControl(t *testing.T) {
	d := compile37(t, fifoStop37, nil)
	var repeat *Node
	var exits []*Node
	var stopBranch *Node
	var remove *Node
	removedBinder := ""
	visitNodes(d.Body, func(n *Node) {
		switch n.Kind {
		case "repeat":
			repeat = n
		case "exit_iteration":
			exits = append(exits, n)
		case "worklist_remove":
			remove = n
		case "bind_result":
			if len(n.Items) > 0 && n.Items[0].Kind == "worklist_remove" && n.Binder != nil {
				removedBinder = n.Binder.ID
			}
		case "branch":
			if n.Test != nil && n.Test.Kind == "equality" && n.Test.Right != nil && n.Test.Right.ID == "input:target" {
				stopBranch = n
			}
		}
	})
	if repeat == nil || remove == nil || stopBranch == nil || len(exits) != 2 || stopBranch.Then.Kind != "exit_iteration" || stopBranch.Then.Target != repeat.ID || stopBranch.Else == nil || stopBranch.Else.Kind != "bind_result" {
		t.Fatalf("lowering repeat=%#v remove=%#v branch=%#v exits=%#v", repeat, remove, stopBranch, exits)
	}
	if stopBranch.Test.Left == nil || stopBranch.Test.Right == nil || removedBinder == "" || stopBranch.Test.Left.ID != removedBinder || stopBranch.Test.Right.ID != "input:target" || stopBranch.Test.Rule == nil || stopBranch.Test.Rule.Value != "exact_int64" {
		t.Fatalf("comparison=%#v", stopBranch.Test)
	}
	for _, exit := range exits {
		if exit.Target != repeat.ID {
			t.Fatalf("exit escaped worklist repeat: %#v", exit)
		}
	}
	forbidden := map[string]bool{"graph_search": true, "find_target": true, "worklist_target": true}
	visitNodes(d.Body, func(n *Node) {
		if forbidden[n.Kind] {
			t.Fatalf("graph/target-specific runtime node: %s", n.Kind)
		}
	})
}

func TestCheckpoint37NestedStoppingDefinitionsAreFreshAndContained(t *testing.T) {
	_, v, p := checkpoint37Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "stopping-worklist-wrapper", Result: "sequence<int64>", BodyFile: "stopping-worklist.txt", Participants: []Formal{
		{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "wrapper-rows", Forms: []string{"the adjacency sequences"}, Type: "sequence<sequence<int64>>", Access: "read_only"},
		{ID: "wrapper-target", Forms: []string{"the target"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["stopping-worklist.txt"] = fifoStop37
	c := Context{Inputs: []Input{
		{ID: "first-seeds", Type: "sequence<int64>"}, {ID: "first-rows", Type: "sequence<sequence<int64>>"}, {ID: "first-target", Type: "int64"},
		{ID: "second-seeds", Type: "sequence<int64>"}, {ID: "second-rows", Type: "sequence<sequence<int64>>"}, {ID: "second-target", Type: "int64"},
	}}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Inputs: c.Inputs, Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "stopping-worklist-wrapper", Bindings: []Binding{{Formal: "wrapper-target", Actual: "target"}, {Formal: "wrapper-rows", Actual: "rows"}, {Formal: "wrapper-seeds", Actual: "seeds"}}}
	makeInstance := func(prefix string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{
			"seeds":  {ID: "input:" + prefix + "-seeds", Type: "sequence<int64>"},
			"rows":   {ID: "input:" + prefix + "-rows", Type: "sequence<sequence<int64>>"},
			"target": {ID: "input:" + prefix + "-target", Type: "int64"},
		}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	first, second := makeInstance("first"), makeInstance("second")
	joined, err := r.consumeResult(first, Binder{ID: "first-result", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: c.Inputs, Body: joined, Commitments: map[string]Commitment{}}
	seen := map[string]bool{}
	for _, instance := range []*Node{first, second} {
		local := map[string]bool{}
		repeats := map[string]bool{}
		var instanceExits []*Node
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
			if n.Kind == "repeat" {
				repeats[n.ID] = true
			}
			if n.Kind == "exit_iteration" {
				instanceExits = append(instanceExits, n)
			}
		})
		if len(repeats) != 1 || len(instanceExits) != 2 {
			t.Fatalf("local control repeats/exits=%v/%d", repeats, len(instanceExits))
		}
		for _, exit := range instanceExits {
			if !repeats[exit.Target] {
				t.Fatalf("exit does not target its own worklist: %#v", exit)
			}
		}
		for id := range local {
			if seen[id] {
				t.Fatalf("reused local %s", id)
			}
			seen[id] = true
		}
	}
	inputs := map[string]RuntimeValue{
		"first-seeds": RuntimeSequence([]int64{0}), "first-rows": RuntimeNestedSequence([][]int64{{7}}), "first-target": RuntimeInt(0),
		"second-seeds": RuntimeSequence([]int64{1}), "second-rows": RuntimeNestedSequence([][]int64{{}, {2}, {}}), "second-target": RuntimeInt(2),
	}
	x, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{1, 2}) {
		t.Fatalf("nested=%v/%v", x.Collection, err)
	}
	creates, stops := workEvents34(x, "worklist_create"), events36(x, "iteration_exit")
	if len(creates) != 2 || creates[0].Source == creates[1].Source || len(stops) != 2 || stops[0].Target == stops[1].Target || stops[0].TargetActivation == stops[1].TargetActivation {
		t.Fatalf("instances=%#v stops=%#v", creates, stops)
	}
	schedules := map[string][]int64{}
	for _, e := range workEvents34(x, "worklist_remove") {
		schedules[e.Source] = append(schedules[e.Source], *e.Value)
	}
	if !reflect.DeepEqual(schedules[creates[0].Source], []int64{0}) || !reflect.DeepEqual(schedules[creates[1].Source], []int64{1, 2}) {
		t.Fatalf("schedules=%v", schedules)
	}
	var calls []TraceEvent
	for _, e := range x.Trace {
		if e.Kind == "definition_enter" && e.Definition == "stopping-worklist-wrapper" {
			calls = append(calls, e)
		}
	}
	if len(calls) != 2 || len(calls[0].Bindings) != 3 || len(calls[1].Bindings) != 3 {
		t.Fatalf("bindings=%#v", calls)
	}
	for i, prefix := range []string{"first", "second"} {
		actuals := map[string]string{}
		for _, binding := range calls[i].Bindings {
			actuals[binding.Formal] = binding.Actual
		}
		if actuals["wrapper-seeds"] != "input:"+prefix+"-seeds" || actuals["wrapper-rows"] != "input:"+prefix+"-rows" || actuals["wrapper-target"] != "input:"+prefix+"-target" {
			t.Fatalf("actual/formal bindings=%v", actuals)
		}
	}
	again, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(x, again) {
		t.Fatal("nested executions are not independent and repeatable")
	}
	(*x.Collection)[0] = 99
	later, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*later.Collection, []int64{1, 2}) {
		t.Fatal("returned result aliases later execution")
	}
}

// This closes the caller-control evidence gap: the stopping definition runs
// inside an actual traversal activation, and its local exit cannot stop that
// caller before the next outer occurrence is processed.
func TestCheckpoint37InnerStopDoesNotEscapeCallerTraversal(t *testing.T) {
	_, v, p := checkpoint37Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "stopping-worklist-in-traversal", Result: "sequence<int64>", BodyFile: "stopping-worklist-in-traversal.txt", Participants: []Formal{
		{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "wrapper-rows", Forms: []string{"the adjacency sequences"}, Type: "sequence<sequence<int64>>", Access: "read_only"},
		{ID: "wrapper-target", Forms: []string{"the target"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["stopping-worklist-in-traversal.txt"] = fifoStop37
	c := Context{Inputs: []Input{
		{ID: "outer", Type: "sequence<int64>"}, {ID: "seeds", Type: "sequence<int64>"},
		{ID: "rows", Type: "sequence<sequence<int64>>"}, {ID: "target", Type: "int64"},
	}}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Inputs: c.Inputs, Commitments: map[string]Commitment{}}}
	root := &Node{Kind: "value_scope", Type: "sequence<int64>", ID: r.id("callerScope"), Rule: &Commitment{"copy_on_return", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}}
	store, create := r.create("sequence", Origin{Kind: "test"})
	store.Owner, store.Lifetime = root.ID, Commitment{"private_until_scope_returns", Origin{Kind: "test"}}
	outer, current := r.traverse(Reference{ID: "input:outer", Type: "sequence<int64>"}, Origin{Kind: "test"}, nil)
	instance, err := r.instantiate(Realization{Kind: "composed", Definition: "stopping-worklist-in-traversal", Bindings: []Binding{
		{Formal: "wrapper-target", Actual: "target"}, {Formal: "wrapper-rows", Actual: "rows"}, {Formal: "wrapper-seeds", Actual: "seeds"},
	}}, map[string]Reference{
		"seeds": {ID: "input:seeds", Type: "sequence<int64>"}, "rows": {ID: "input:rows", Type: "sequence<sequence<int64>>"}, "target": {ID: "input:target", Type: "int64"},
	}, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	afterInner := r.update(store, current, Origin{Kind: "test"})
	outer.Items = []*Node{}
	outer.Items = append(outer.Items, mustConsume37(t, r, instance, Binder{ID: r.id("innerResult"), Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, afterInner))
	ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: store.ID, Type: store.Type}, Rule: &Commitment{"copy_on_return", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}}
	root.Items = []*Node{create, outer, ret}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: c.Inputs, Body: root, Commitments: map[string]Commitment{}}
	x, err := Execute(composition, map[string]RuntimeValue{
		"outer": RuntimeSequence([]int64{10, 20}), "seeds": RuntimeSequence([]int64{0}),
		"rows": RuntimeNestedSequence([][]int64{{1}, {}}), "target": RuntimeInt(0),
	}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{10, 20}) || len(events36(x, "iteration_exit")) != 2 {
		t.Fatalf("caller continuation=%v/%v exits=%d", x.Collection, err, len(events36(x, "iteration_exit")))
	}
}

func mustConsume37(t *testing.T, r *resolver, producer *Node, binder Binder, consumer *Node) *Node {
	t.Helper()
	n, err := r.consumeResult(producer, binder, consumer, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	return n
}
