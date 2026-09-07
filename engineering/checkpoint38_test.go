package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	fibonacci38 = "Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using Fibonacci continuation. Return the completed table."
	position38  = "Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using position addition. Return the completed table."
)

func checkpoint38Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, v, p := checkpoint32Config(t)
	c := Context{Inputs: []Input{
		{ID: "seeds", Forms: []string{"the seed"}, Type: "sequence<int64>"},
		{ID: "length", Forms: []string{"the requested"}, Type: "int64"},
	}}
	v.Definitions = append(v.Definitions,
		Definition{ID: "fibonacci-continuation", Result: "int64", BodyFile: "fibonacci-continuation.txt", Participants: []Formal{
			{ID: "table", Forms: []string{"the completed table"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "position", Forms: []string{"the next position"}, Type: "int64", Access: "read_only"},
		}},
		Definition{ID: "position-addition", Result: "int64", BodyFile: "position-addition.txt", Participants: []Formal{
			{ID: "position", Forms: []string{"the next position"}, Type: "int64", Access: "read_only"},
			{ID: "table", Forms: []string{"the completed table"}, Type: "sequence<int64>", Access: "read_only"},
		}},
	)
	v.Sources["fibonacci-continuation.txt"] = "Return the sum of the value at position the difference of the next position and one using checked subtraction in the completed table and the value at position the difference of the next position and the sum of one and one using checked addition using checked subtraction in the completed table using checked addition."
	v.Sources["position-addition.txt"] = "Return the sum of the value at position the difference of the next position and one using checked subtraction in the completed table and the next position using checked addition."
	frame := []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "parameter", Type: "int64"}, {Name: "result", Type: "int64"}}
	v.Terms = append(v.Terms,
		Term{ID: "fibonacci", Canonical: "Fibonacci continuation", Forms: []string{"Fibonacci continuation"}, Category: "integer_concept", Operation: "parameterized_produce", Participants: frame, Definition: "Continue by its ordinary definition.", Realization: &Realization{Kind: "composed", Definition: "fibonacci-continuation", Bindings: []Binding{{Formal: "table", Actual: "source"}, {Formal: "position", Actual: "parameter"}}}},
		Term{ID: "position-add", Canonical: "position addition", Forms: []string{"position addition"}, Category: "integer_concept", Operation: "parameterized_produce", Participants: frame, Definition: "Continue by its ordinary definition.", Realization: &Realization{Kind: "composed", Definition: "position-addition", Bindings: []Binding{{Formal: "position", Actual: "parameter"}, {Formal: "table", Actual: "source"}}}},
	)
	return c, v, p
}

func compile38(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint38Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	return d
}

func run38(t *testing.T, source string, seeds []int64, length int64, trace bool) (Execution, error) {
	t.Helper()
	return Execute(compile38(t, source, nil), map[string]RuntimeValue{"seeds": RuntimeSequence(seeds), "length": RuntimeInt(length)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: trace})
}

func traceKind38(x Execution, kind string) []TraceEvent {
	var out []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == kind {
			out = append(out, event)
		}
	}
	return out
}

func TestCheckpoint38ApprovedTabulationsAndActionOrder(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		seeds        []int64
		length       int64
		want         []int64
		calls        int
		positions    []int64
	}{
		{"fibonacci", fibonacci38, []int64{0, 1}, 8, []int64{0, 1, 1, 2, 3, 5, 8, 13}, 6, []int64{2, 3, 4, 5, 6, 7}},
		{"position", position38, []int64{10}, 5, []int64{10, 11, 13, 16, 20}, 4, []int64{1, 2, 3, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, err := run38(t, tc.source, tc.seeds, tc.length, true)
			if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatalf("result=%v err=%v", x.Collection, err)
			}
			calls, lengths, reads, inserts := []TraceEvent{}, traceKind38(x, "sequence_length"), traceKind38(x, "indexed_read"), traceKind38(x, "insert")
			for _, event := range x.Trace {
				if event.Kind == "definition_enter" && event.Definition == map[bool]string{true: "fibonacci-continuation", false: "position-addition"}[tc.name == "fibonacci"] {
					calls = append(calls, event)
				}
			}
			if len(calls) != tc.calls || len(lengths) != tc.calls+1 || len(inserts) != len(tc.seeds)+tc.calls {
				t.Fatalf("calls/guards/inserts=%d/%d/%d", len(calls), len(lengths), len(inserts))
			}
			for i, call := range calls {
				var supplied *int64
				for _, binding := range call.Bindings {
					if binding.Type == "int64" {
						supplied = binding.Value
					}
				}
				if supplied == nil || *supplied != tc.positions[i] || lengths[i].Value == nil || *lengths[i].Value != tc.positions[i] || call.Step >= inserts[len(tc.seeds)+i].Step {
					t.Fatalf("invocation %d provenance/order=%#v/%#v/%#v", i, lengths[i], call, inserts[len(tc.seeds)+i])
				}
			}
			if tc.name == "fibonacci" {
				var got []int64
				for _, read := range reads {
					got = append(got, int64(*read.Position))
				}
				if !reflect.DeepEqual(got, []int64{1, 0, 2, 1, 3, 2, 4, 3, 5, 4, 6, 5}) {
					t.Fatalf("read positions=%v", got)
				}
				for i := 0; i < tc.calls; i++ {
					if reads[2*i].Step >= inserts[2+i].Step || reads[2*i+1].Step >= inserts[2+i].Step {
						t.Fatal("append preceded completed reads")
					}
				}
			}
		})
	}
}

func TestCheckpoint38BoundariesFailuresAndOwnership(t *testing.T) {
	for _, tc := range []struct {
		seeds []int64
		limit int64
	}{
		{[]int64{0, 1}, 2}, {[]int64{0, 1, 1}, 2}, {nil, 0}, {[]int64{4, 4}, -1},
	} {
		saved := append([]int64(nil), tc.seeds...)
		x, err := run38(t, fibonacci38, tc.seeds, tc.limit, true)
		if err != nil || len(*x.Collection) != len(saved) || len(saved) > 0 && !reflect.DeepEqual(*x.Collection, saved) || len(definitionEvents(x, "fibonacci-continuation")) != 0 {
			t.Fatalf("boundary=%v/%v/%v", tc, x.Collection, err)
		}
	}
	if x, err := run38(t, fibonacci38, []int64{1}, 2, true); err == nil || x.Collection != nil || len(traceKind38(x, "insert")) != 1 {
		t.Fatalf("insufficient=%v %#v", err, x)
	}
	if x, err := run38(t, fibonacci38, []int64{1}, 1, true); err != nil || !reflect.DeepEqual(*x.Collection, []int64{1}) {
		t.Fatalf("guarded insufficient=%v %#v", err, x)
	}
	overflow, err := run38(t, fibonacci38, []int64{math.MaxInt64, 1}, 3, true)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || overflow.Collection != nil || len(traceKind38(overflow, "indexed_read")) != 2 || len(traceKind38(overflow, "insert")) != 2 {
		t.Fatalf("overflow=%v %#v", err, overflow)
	}
	again, err := run38(t, fibonacci38, []int64{0, 1}, 3, false)
	if err != nil || !reflect.DeepEqual(*again.Collection, []int64{0, 1, 1}) || len(again.Trace) != 0 || again.rowSnapshots != 0 || again.pendingSnapshots != 0 {
		t.Fatalf("independent=%v %#v", err, again)
	}
	(*again.Collection)[0] = 99
	final, _ := run38(t, fibonacci38, []int64{0, 1}, 3, false)
	if !reflect.DeepEqual(*final.Collection, []int64{0, 1, 1}) {
		t.Fatal("returned result escaped ownership boundary")
	}
	seedInput := []int64{0, 1}
	owned, err := Execute(compile38(t, fibonacci38, nil), map[string]RuntimeValue{"seeds": RuntimeSequence(seedInput), "length": RuntimeInt(5)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil {
		t.Fatal(err)
	}
	(*owned.Collection)[0] = 77
	if !reflect.DeepEqual(seedInput, []int64{0, 1}) {
		t.Fatalf("returned result aliases seeds: %v", seedInput)
	}

	full, err := run38(t, fibonacci38, []int64{0, 1}, 3, true)
	if err != nil {
		t.Fatal(err)
	}
	reads := traceKind38(full, "indexed_read")
	var returned TraceEvent
	for _, event := range full.Trace {
		if event.Kind == "definition_return" && event.Definition == "fibonacci-continuation" {
			returned = event
		}
	}
	for _, boundary := range []struct {
		name   string
		budget uint64
	}{
		{"during recurrence", reads[0].Step - 1},
		{"after result before append", returned.Step},
	} {
		cut, cutErr := Execute(compile38(t, fibonacci38, nil), map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0, 1}), "length": RuntimeInt(3)}, ExecutionOptions{StepBudget: boundary.budget, Trace: true})
		if !errors.As(cutErr, &diagnostic) || diagnostic.Category != "execution_budget" || cut.Collection != nil || len(traceKind38(cut, "insert")) != 2 {
			t.Fatalf("%s=%v %#v", boundary.name, cutErr, cut)
		}
	}

	broken := *compile38(t, fibonacci38, nil)
	broken.Body = cloneNode36(t, broken.Body)
	visitNodes(broken.Body, func(n *Node) {
		if n.Kind == "indexed_read" {
			n.Kind = "unsupported_recurrence_read"
		}
	})
	preflight, preflightErr := Execute(&broken, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0, 1}), "length": RuntimeInt(2)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	if !errors.As(preflightErr, &diagnostic) || diagnostic.Category != "execution_unsupported" || preflight.Steps != 0 {
		t.Fatalf("skipped-body preflight=%v %#v", preflightErr, preflight)
	}
}

func TestCheckpoint38InvocationAndResultProvenance(t *testing.T) {
	x, err := run38(t, fibonacci38, []int64{0, 1}, 4, true)
	if err != nil {
		t.Fatal(err)
	}
	lengths, reads, inserts := traceKind38(x, "sequence_length"), traceKind38(x, "indexed_read"), traceKind38(x, "insert")
	var calls, returns, binds []TraceEvent
	for _, event := range x.Trace {
		switch {
		case event.Kind == "definition_enter" && event.Definition == "fibonacci-continuation":
			calls = append(calls, event)
		case event.Kind == "definition_return" && event.Definition == "fibonacci-continuation":
			returns = append(returns, event)
		case event.Kind == "result_bind" && event.ResultType == "int64":
			binds = append(binds, event)
		}
	}
	if len(calls) != 2 || len(returns) != 2 || len(reads) != 4 || len(inserts) != 4 {
		t.Fatalf("incomplete trace calls/returns/reads/inserts=%d/%d/%d/%d", len(calls), len(returns), len(reads), len(inserts))
	}
	tableID, tableActivation := lengths[0].Source, lengths[0].SourceActivation
	for i := range calls {
		var source TraceBinding
		for _, binding := range calls[i].Bindings {
			if binding.Type == "sequence<int64>" {
				source = binding
			}
		}
		if source.Actual != tableID || source.Source != tableID || source.SourceActivation != tableActivation || reads[2*i].Source != tableID || reads[2*i+1].Source != tableID || reads[2*i].SourceActivation != tableActivation || reads[2*i+1].SourceActivation != tableActivation {
			t.Fatalf("table provenance %d=%#v/%#v/%#v", i, source, reads[2*i], reads[2*i+1])
		}
		appendEvent := inserts[2+i]
		matched := false
		for _, bind := range binds {
			if bind.Source == returns[i].Source && bind.SourceActivation == returns[i].SourceActivation && appendEvent.Left != nil && appendEvent.Left.Reference == bind.SemanticID && appendEvent.Left.ReferenceActivation == bind.Activation && appendEvent.Left.Source == bind.Source && appendEvent.Left.SourceActivation == bind.SourceActivation {
				matched = true
			}
		}
		if !matched {
			t.Fatalf("append did not consume exact returned binding %d: %#v/%#v", i, returns[i], appendEvent)
		}
	}
}

func TestCheckpoint38SourceReplacementAndResolvedRepresentation(t *testing.T) {
	d := compile38(t, fibonacci38, func(_ *Context, v *Vocabulary) {
		v.Sources["fibonacci-continuation.txt"] = "Return the value at position the difference of the next position and one using checked subtraction in the completed table."
	})
	x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0, 1}), "length": RuntimeInt(8)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{0, 1, 1, 1, 1, 1, 1, 1}) {
		t.Fatalf("replacement=%v %v", x.Collection, err)
	}
	restored, err := run38(t, fibonacci38, []int64{0, 1}, 5, false)
	if err != nil || !reflect.DeepEqual(*restored.Collection, []int64{0, 1, 1, 2, 3}) {
		t.Fatalf("original body was not restored independently: %v/%v", restored.Collection, err)
	}
	wants := map[string]bool{"value_scope": false, "create_store": false, "traverse": false, "repeat": false, "sequence_length": false, "greater_than": false, "definition_instance": false, "bind_result": false, "insert": false, "return_value": false, "exit_iteration": false}
	visitNodes(d.Body, func(n *Node) {
		if _, ok := wants[n.Kind]; ok {
			wants[n.Kind] = true
		}
	})
	for kind, found := range wants {
		if !found {
			t.Errorf("resolved representation lacks %s", kind)
		}
	}
	forbidden := []string{"fibonacci_evaluator", "memo", "indexed_write", "tabulation_loop"}
	visitNodes(d.Body, func(n *Node) {
		for _, bad := range forbidden {
			if strings.Contains(n.Kind, bad) {
				t.Errorf("algorithm-specific node %q", n.Kind)
			}
		}
	})
}

func TestCheckpoint38MetadataChangesAndDiagnostics(t *testing.T) {
	renamed := compile38(t, strings.Replace(fibonacci38, "Fibonacci continuation", "prior-pair recurrence", 1), func(_ *Context, v *Vocabulary) {
		for i := range v.Terms {
			if v.Terms[i].ID == "fibonacci" {
				v.Terms[i].Canonical = "prior-pair recurrence"
				v.Terms[i].Forms = []string{"prior-pair recurrence"}
				v.Terms[i].Realization.Bindings[0], v.Terms[i].Realization.Bindings[1] = v.Terms[i].Realization.Bindings[1], v.Terms[i].Realization.Bindings[0]
			}
		}
	})
	renamedRun, err := Execute(renamed, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0, 1}), "length": RuntimeInt(5)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*renamedRun.Collection, []int64{0, 1, 1, 2, 3}) {
		t.Fatalf("metadata rename/reorder=%v/%v", renamedRun.Collection, err)
	}

	c, v, p := checkpoint38Config(t)
	cases := []struct {
		name, source string
		mutate       func(*Context, *Vocabulary)
	}{
		{"seed type", fibonacci38, func(c *Context, _ *Vocabulary) { c.Inputs[0].Type = "int64" }},
		{"length type", fibonacci38, func(c *Context, _ *Vocabulary) { c.Inputs[1].Type = "sequence<int64>" }},
		{"ambiguous seeds", fibonacci38, func(c *Context, _ *Vocabulary) {
			c.Inputs = append(c.Inputs, Input{ID: "other-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>"})
		}},
		{"ambiguous length", fibonacci38, func(c *Context, _ *Vocabulary) {
			c.Inputs = append(c.Inputs, Input{ID: "other-length", Forms: []string{"the requested"}, Type: "int64"})
		}},
		{"malformed extension", strings.Replace(fibonacci38, "extend it using", "extend it with", 1), nil},
		{"ambiguous recurrence", fibonacci38, func(_ *Context, v *Vocabulary) {
			copy := v.Terms[len(v.Terms)-2]
			copy.ID = "ambiguous-recurrence"
			v.Terms = append(v.Terms, copy)
		}},
		{"caller capture", fibonacci38, func(_ *Context, v *Vocabulary) {
			v.Sources["fibonacci-continuation.txt"] = "Return the requested length."
		}},
		{"recurrence source extension attempt", fibonacci38, func(_ *Context, v *Vocabulary) {
			v.Sources["fibonacci-continuation.txt"] = "Build a table from the completed table values in encounter order. Until its length reaches the next position length, extend it using position addition. Return the completed table."
		}},
		{"missing recurrence role", fibonacci38, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "fibonacci" {
					v.Terms[i].Participants = []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "parameter", Type: "int64"}}
				}
			}
		}},
		{"duplicate recurrence role", fibonacci38, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "fibonacci" {
					v.Terms[i].Participants = []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "int64"}}
				}
			}
		}},
		{"recurrence parameter type", fibonacci38, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "fibonacci" {
					v.Terms[i].Participants[1].Type = "sequence<int64>"
				}
			}
		}},
		{"recurrence source type", fibonacci38, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "fibonacci" {
					v.Terms[i].Participants[0].Type = "int64"
				}
			}
		}},
		{"recurrence result type", fibonacci38, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "fibonacci" {
					v.Terms[i].Participants[2].Type = "boolean"
				}
			}
		}},
	}
	for _, tc := range cases {
		cc, vv := c, v
		cc.Inputs = append([]Input(nil), c.Inputs...)
		vv.Terms = append([]Term(nil), v.Terms...)
		for i := range vv.Terms {
			vv.Terms[i].Participants = append([]Participant(nil), v.Terms[i].Participants...)
			if v.Terms[i].Realization != nil {
				realization := *v.Terms[i].Realization
				realization.Bindings = append([]Binding(nil), realization.Bindings...)
				vv.Terms[i].Realization = &realization
			}
		}
		vv.Definitions = append([]Definition(nil), v.Definitions...)
		for i := range vv.Definitions {
			vv.Definitions[i].Participants = append([]Formal(nil), v.Definitions[i].Participants...)
		}
		vv.Sources = map[string]string{}
		for key, value := range v.Sources {
			vv.Sources[key] = value
		}
		if tc.mutate != nil {
			tc.mutate(&cc, &vv)
		}
		if _, err := Compile(tc.source, cc, vv, p); err == nil {
			t.Errorf("accepted %s", tc.name)
		}
	}
}

func TestCheckpoint38TabulationDefinitionInstancesAreFresh(t *testing.T) {
	_, v, p := checkpoint38Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "tabulation-wrapper", Result: "sequence<int64>", BodyFile: "tabulation-wrapper.txt", Participants: []Formal{
		{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "wrapper-length", Forms: []string{"the requested"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["tabulation-wrapper.txt"] = fibonacci38
	c := Context{Inputs: []Input{
		{ID: "first-seeds", Type: "sequence<int64>"}, {ID: "first-length", Type: "int64"},
		{ID: "second-seeds", Type: "sequence<int64>"}, {ID: "second-length", Type: "int64"},
	}}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Inputs: c.Inputs, Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "tabulation-wrapper", Bindings: []Binding{{Formal: "wrapper-length", Actual: "length"}, {Formal: "wrapper-seeds", Actual: "seeds"}}}
	makeInstance := func(prefix string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{
			"seeds":  {ID: "input:" + prefix + "-seeds", Type: "sequence<int64>"},
			"length": {ID: "input:" + prefix + "-length", Type: "int64"},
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
		})
		for id := range local {
			if seen[id] {
				t.Fatalf("instance reused local identity %s", id)
			}
			seen[id] = true
		}
	}
	inputs := map[string]RuntimeValue{
		"first-seeds": RuntimeSequence([]int64{0, 1}), "first-length": RuntimeInt(4),
		"second-seeds": RuntimeSequence([]int64{2, 3}), "second-length": RuntimeInt(5),
	}
	x, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{2, 3, 5, 8, 13}) {
		t.Fatalf("instances=%v/%v", x.Collection, err)
	}
	creates, wrapperCalls := traceKind38(x, "store_create"), []TraceEvent{}
	for _, event := range x.Trace {
		if event.Kind == "definition_enter" && event.Definition == "tabulation-wrapper" {
			wrapperCalls = append(wrapperCalls, event)
		}
	}
	if len(creates) != 2 || creates[0].Source == creates[1].Source || creates[0].SourceActivation == creates[1].SourceActivation || len(wrapperCalls) != 2 {
		t.Fatalf("stores/calls=%#v/%#v", creates, wrapperCalls)
	}
	for i, prefix := range []string{"first", "second"} {
		actuals := map[string]string{}
		for _, binding := range wrapperCalls[i].Bindings {
			actuals[binding.Formal] = binding.Actual
		}
		if actuals["wrapper-seeds"] != "input:"+prefix+"-seeds" || actuals["wrapper-length"] != "input:"+prefix+"-length" {
			t.Fatalf("instance actuals %d=%v", i, actuals)
		}
	}
	again, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(x, again) {
		t.Fatal("tabulation definition instances are not independently repeatable")
	}
}
