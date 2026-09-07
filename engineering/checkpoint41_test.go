package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	nonadjacentFinal41 = "Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using nonadjacent continuation over the input sequence. Return the value at position the difference of the length of the completed table and one using checked subtraction in the completed table."
	fibonacciDouble41  = "Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using Fibonacci continuation. Return the doubled value of the value at position the difference of the length of the completed table and one using checked subtraction in the completed table."
	positionLength41   = "Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using position addition. Return the length of the completed table."
)

func compile41(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint39Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	return d
}

func run41(t *testing.T, source string, input, seeds []int64, length int64, trace bool) (Execution, error) {
	t.Helper()
	return Execute(compile41(t, source, nil), map[string]RuntimeValue{"input": RuntimeSequence(input), "seeds": RuntimeSequence(seeds), "length": RuntimeInt(length)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: trace})
}

func TestCheckpoint41ApprovedResultsAndWholeTableCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name           string
		source         string
		input, seeds   []int64
		length, result int64
	}{
		{"nonadjacent", nonadjacentFinal41, []int64{4, 7, 4, 8, 7}, []int64{0, 0}, 7, 15},
		{"empty input", nonadjacentFinal41, nil, []int64{0, 0}, 2, 0},
		{"negative input", nonadjacentFinal41, []int64{-4, -1, -7}, []int64{0, 0}, 5, 0},
		{"doubled Fibonacci", fibonacciDouble41, nil, []int64{0, 1}, 8, 26},
		{"position length", positionLength41, nil, []int64{10}, 5, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, err := run41(t, tc.source, tc.input, tc.seeds, tc.length, true)
			if err != nil || x.Integer == nil || *x.Integer != tc.result || x.Collection != nil {
				t.Fatalf("result=%#v collection=%#v err=%v", x.Integer, x.Collection, err)
			}
		})
	}
	whole, err := run39(t, nonadjacent39, []int64{4, 7, 4, 8, 7}, []int64{0, 0}, 7, false)
	if err != nil || whole.Steps != 218 || whole.Collection == nil || !reflect.DeepEqual(*whole.Collection, []int64{0, 0, 4, 7, 8, 15, 15}) {
		t.Fatalf("whole table=%#v steps=%d err=%v", whole.Collection, whole.Steps, err)
	}
}

func TestCheckpoint41FinalObservationCountsAndPlacement(t *testing.T) {
	nonadjacent, err := run41(t, nonadjacentFinal41, []int64{4, 7, 4, 8, 7}, []int64{0, 0}, 7, true)
	if err != nil {
		t.Fatal(err)
	}
	var recurrenceCalls, extensionAppends, guards int
	var finalRead TraceEvent
	lastExit := uint64(0)
	for _, event := range nonadjacent.Trace {
		switch {
		case event.Kind == "definition_enter" && event.Definition == "nonadjacent-continuation":
			recurrenceCalls++
		case event.Kind == "insert" && event.Position != nil && *event.Position >= 2:
			extensionAppends++
		case event.Kind == "sequence_length" && event.Origin.Path == "":
			guards++
		case event.Kind == "iteration_exit":
			lastExit = event.Step
		case event.Kind == "indexed_read" && event.Origin.Path == "":
			finalRead = event
		}
	}
	// Seven source-level length observations consist of six loop guards plus the
	// nested final-position expression.
	if recurrenceCalls != 5 || extensionAppends != 5 || guards != 7 || lastExit == 0 || finalRead.Position == nil || *finalRead.Position != 6 || finalRead.Value == nil || *finalRead.Value != 15 || finalRead.Step <= lastExit {
		t.Fatalf("calls/appends/lengths/exit/read=%d/%d/%d/%d/%#v", recurrenceCalls, extensionAppends, guards, lastExit, finalRead)
	}

	fibonacci, err := run41(t, fibonacciDouble41, nil, []int64{0, 1}, 8, true)
	if err != nil {
		t.Fatal(err)
	}
	var finalFibonacciRead TraceEvent
	doublingCalls := 0
	for _, event := range fibonacci.Trace {
		if event.Kind == "indexed_read" && event.Origin.Path == "" {
			finalFibonacciRead = event
		}
		if event.Kind == "definition_enter" && event.Definition == "integer-double" {
			doublingCalls++
		}
	}
	if len(definitionEvents(fibonacci, "fibonacci-continuation")) != 12 || finalFibonacciRead.Value == nil || *finalFibonacciRead.Value != 13 || doublingCalls != 1 {
		t.Fatalf("Fibonacci calls/read/doubling=%d/%#v/%d", len(definitionEvents(fibonacci, "fibonacci-continuation"))/2, finalFibonacciRead, doublingCalls)
	}

	length, err := run41(t, positionLength41, nil, []int64{10}, 5, true)
	if err != nil {
		t.Fatal(err)
	}
	lengths := traceKind38(length, "sequence_length")
	lengthExit := uint64(0)
	for _, event := range length.Trace {
		if event.Kind == "iteration_exit" {
			lengthExit = event.Step
		}
	}
	if len(lengths) != 6 || lengthExit == 0 || lengths[len(lengths)-1].Step <= lengthExit || lengths[len(lengths)-1].Value == nil || *lengths[len(lengths)-1].Value != 5 {
		t.Fatalf("position lengths=%#v", lengths)
	}
}

func TestCheckpoint41ZeroExtensionsAndFailures(t *testing.T) {
	for _, tc := range []struct {
		source       string
		seeds        []int64
		length, want int64
	}{
		{strings.Replace(nonadjacentFinal41, "nonadjacent continuation over the input sequence", "Fibonacci continuation", 1), []int64{10}, 1, 10},
		{positionLength41, []int64{10, 20, 30}, 1, 3},
		{positionLength41, nil, 0, 0},
	} {
		x, err := run41(t, tc.source, nil, tc.seeds, tc.length, true)
		if err != nil || x.Integer == nil || *x.Integer != tc.want || len(traceKind38(x, "iteration_exit")) != 1 {
			t.Fatalf("zero extension result=%#v err=%v", x.Integer, err)
		}
	}
	oneSeed, err := run41(t, strings.Replace(nonadjacentFinal41, "nonadjacent continuation over the input sequence", "Fibonacci continuation", 1), nil, []int64{10}, 1, true)
	if err != nil || len(traceKind38(oneSeed, "indexed_read")) != 1 {
		t.Fatalf("zero-extension final observation count=%d err=%v", len(traceKind38(oneSeed, "indexed_read")), err)
	}
	emptyLength, err := run41(t, positionLength41, nil, nil, 0, true)
	if err != nil || len(traceKind38(emptyLength, "sequence_length")) != 2 {
		t.Fatalf("empty final observation count=%d err=%v", len(traceKind38(emptyLength, "sequence_length")), err)
	}

	emptyEntry := strings.Replace(nonadjacentFinal41, "nonadjacent continuation over the input sequence", "Fibonacci continuation", 1)
	x, err := run41(t, emptyEntry, nil, nil, 0, true)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || x.Integer != nil || len(traceKind38(x, "store_release")) != 1 {
		t.Fatalf("empty final entry=%#v err=%v", x, err)
	}

	overflow, err := run41(t, fibonacciDouble41, nil, []int64{math.MaxInt64}, 1, true)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || overflow.Integer != nil || len(definitionEvents(overflow, "fibonacci-continuation")) != 0 || len(definitionEvents(overflow, "integer-double")) != 2 || len(traceKind38(overflow, "store_release")) != 1 {
		t.Fatalf("final overflow=%#v err=%v", overflow, err)
	}

	recurrenceFailure, err := run41(t, nonadjacentFinal41, []int64{5}, []int64{0, 0}, 4, true)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || recurrenceFailure.Integer != nil {
		t.Fatalf("recurrence failure=%#v err=%v", recurrenceFailure, err)
	}
	for _, event := range recurrenceFailure.Trace {
		if event.Kind == "indexed_read" && event.Origin.Path == "" {
			t.Fatalf("final observation ran after recurrence failure: %#v", event)
		}
	}
	again, err := run41(t, nonadjacentFinal41, []int64{4, 7, 4}, []int64{0, 0}, 5, false)
	if err != nil || again.Integer == nil || *again.Integer != 8 {
		t.Fatalf("subsequent execution=%#v/%v", again.Integer, err)
	}
}

func TestCheckpoint41BudgetsPreflightAndCleanup(t *testing.T) {
	d := compile41(t, nonadjacentFinal41, nil)
	inputs := map[string]RuntimeValue{"input": RuntimeSequence([]int64{4, 7, 4}), "seeds": RuntimeSequence([]int64{0, 0}), "length": RuntimeInt(5)}
	full, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	loopExit, finalRead, finalBind := uint64(0), uint64(0), uint64(0)
	finalBinder := d.Body.Items[3].Binder.ID
	for _, event := range full.Trace {
		switch {
		case event.Kind == "iteration_exit":
			loopExit = event.Step
		case event.Kind == "indexed_read" && event.Origin.Path == "":
			finalRead = event.Step
		case event.Kind == "result_bind" && event.SemanticID == finalBinder:
			finalBind = event.Step
		}
	}
	if loopExit == 0 || finalRead <= loopExit || finalBind < finalRead {
		t.Fatalf("boundaries exit/read/bind=%d/%d/%d", loopExit, finalRead, finalBind)
	}
	seedCut, seedErr := Execute(d, inputs, ExecutionOptions{StepBudget: 2, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(seedErr, &diagnostic) || diagnostic.Category != "execution_budget" || seedCut.Integer != nil || len(traceKind38(seedCut, "store_release")) != 1 {
		t.Fatalf("seed initialization budget=%v/%#v", seedErr, seedCut)
	}
	for _, event := range seedCut.Trace {
		if event.Kind == "indexed_read" && event.Origin.Path == "" {
			t.Fatalf("final observation ran after seed initialization interruption: %#v", event)
		}
	}
	for _, boundary := range []uint64{loopExit, finalRead - 1, finalBind} {
		cut, cutErr := Execute(d, inputs, ExecutionOptions{StepBudget: boundary, Trace: true})
		diagnostic = nil
		if !errors.As(cutErr, &diagnostic) || diagnostic.Category != "execution_budget" || cut.Integer != nil || cut.Collection != nil || len(traceKind38(cut, "store_release")) != 1 {
			t.Fatalf("budget %d=%v/%#v", boundary, cutErr, cut)
		}
	}

	broken := *d
	broken.Body = cloneNode36(t, d.Body)
	finalSubtree := broken.Body.Items[3]
	changed := false
	visitNodes(finalSubtree, func(node *Node) {
		if !changed && node.Kind == "indexed_read" {
			node.Kind, changed = "unsupported_final_observation", true
		}
	})
	preflight, preflightErr := Execute(&broken, map[string]RuntimeValue{"input": RuntimeSequence(nil), "seeds": RuntimeSequence([]int64{0, 0}), "length": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	diagnostic = nil
	if !changed || !errors.As(preflightErr, &diagnostic) || diagnostic.Category != "execution_unsupported" || preflight.Steps != 0 || preflight.Integer != nil {
		t.Fatalf("preflight=%v/%#v", preflightErr, preflight)
	}
}

func TestCheckpoint41TracingDoesNotAffectResultOrCharging(t *testing.T) {
	d := compile41(t, fibonacciDouble41, nil)
	inputs := map[string]RuntimeValue{"input": RuntimeSequence(nil), "seeds": RuntimeSequence([]int64{0, 1}), "length": RuntimeInt(8)}
	off, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: false})
	if err != nil || off.Integer == nil || *off.Integer != 26 || off.pendingSnapshots != 0 || off.rowSnapshots != 0 || len(off.Trace) != 0 {
		t.Fatalf("trace off=%#v err=%v", off, err)
	}
	on, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || on.Integer == nil || *on.Integer != *off.Integer || on.Steps != off.Steps || on.pendingSnapshots != 0 || on.rowSnapshots != 0 {
		t.Fatalf("trace on/off=%#v/%#v err=%v", on, off, err)
	}
}

func TestCheckpoint41CompletedTableProvenance(t *testing.T) {
	d := compile41(t, nonadjacentFinal41, nil)
	x, err := Execute(d, map[string]RuntimeValue{"input": RuntimeSequence([]int64{4, 7, 4, 8, 7}), "seeds": RuntimeSequence([]int64{0, 0}), "length": RuntimeInt(7)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	root := d.Body
	tableID := root.Items[0].Store.ID
	repeatID := root.Items[2].ID
	final := root.Items[3]
	finalBinder := final.Binder.ID
	finalReadID := ""
	visitNodes(final.Items[0], func(node *Node) {
		if node.Kind == "indexed_read" {
			finalReadID = node.ID
		}
	})
	var created, exited, read, bound, published, completed TraceEvent
	var appends []TraceEvent
	for _, event := range x.Trace {
		switch {
		case event.Kind == "store_create" && event.Source == tableID:
			created = event
		case event.Kind == "insert" && event.Source == tableID:
			appends = append(appends, event)
		case event.Kind == "iteration_exit" && event.Target == repeatID:
			exited = event
		case event.Kind == "indexed_read" && event.SemanticID == finalReadID:
			read = event
		case event.Kind == "result_bind" && event.SemanticID == finalBinder:
			bound = event
		case event.Kind == "integer_return" && event.Step >= bound.Step:
			published = event
		case event.Kind == "integer_complete":
			completed = event
		}
	}
	if created.Source == "" || len(appends) != 7 || exited.Step == 0 || read.Step <= exited.Step || read.Source != created.Source || read.SourceActivation != created.SourceActivation || bound.Source != read.SemanticID || bound.SourceActivation != read.Activation || published.Source != bound.Source || published.SourceActivation != bound.SourceActivation || completed.Step < published.Step {
		t.Fatalf("provenance create=%#v appends=%d exit=%#v read=%#v bind=%#v publish=%#v complete=%#v", created, len(appends), exited, read, bound, published, completed)
	}
	for _, appendEvent := range appends {
		if appendEvent.SourceActivation != created.SourceActivation || appendEvent.Step >= exited.Step && appendEvent.Position != nil {
			t.Fatalf("append provenance=%#v create=%#v exit=%#v", appendEvent, created, exited)
		}
	}
}

func TestCheckpoint41SourceDefinedObservationAndRename(t *testing.T) {
	original, err := run41(t, fibonacciDouble41, nil, []int64{0, 1}, 8, true)
	if err != nil || original.Integer == nil || *original.Integer != 26 {
		t.Fatalf("original=%#v/%v", original.Integer, err)
	}
	identity := compile41(t, fibonacciDouble41, func(_ *Context, v *Vocabulary) {
		v.Sources["double.txt"] = "Return the input value."
	})
	changed, err := Execute(identity, map[string]RuntimeValue{"input": RuntimeSequence(nil), "seeds": RuntimeSequence([]int64{0, 1}), "length": RuntimeInt(8)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || changed.Integer == nil || *changed.Integer != 13 || len(definitionEvents(changed, "integer-double")) != 2 {
		t.Fatalf("identity=%#v/%v", changed.Integer, err)
	}
	originalInserts, changedInserts := traceKind38(original, "insert"), traceKind38(changed, "insert")
	if len(originalInserts) != len(changedInserts) {
		t.Fatalf("table append counts=%d/%d", len(originalInserts), len(changedInserts))
	}
	for i := range originalInserts {
		if originalInserts[i].Value == nil || changedInserts[i].Value == nil || *originalInserts[i].Value != *changedInserts[i].Value {
			t.Fatalf("table changed at append %d", i)
		}
	}
	restored, err := run41(t, fibonacciDouble41, nil, []int64{0, 1}, 8, false)
	if err != nil || restored.Integer == nil || *restored.Integer != 26 {
		t.Fatalf("restored=%#v/%v", restored.Integer, err)
	}

	renamedSource := strings.Replace(fibonacciDouble41, "the doubled value of", "the twice-observed value of", 1)
	renamed := compile41(t, renamedSource, func(_ *Context, v *Vocabulary) {
		term := checkpoint40Term(t, v, "doubled-value")
		term.Canonical, term.Forms = "the twice-observed value of", []string{"the twice-observed value of", "the doubled value of"}
	})
	renamedResult, err := Execute(renamed, map[string]RuntimeValue{"input": RuntimeSequence(nil), "seeds": RuntimeSequence([]int64{0, 1}), "length": RuntimeInt(8)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || renamedResult.Integer == nil || *renamedResult.Integer != 26 || len(definitionEvents(renamedResult, "integer-double")) != 2 {
		t.Fatalf("renamed=%#v/%v", renamedResult.Integer, err)
	}
}

func TestCheckpoint41ScopeTypesAndDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, source, category string
		mutate                 func(*Context, *Vocabulary)
	}{
		{"pair result", strings.Replace(positionLength41, "the length of the completed table", "the pair consisting of one and one", 1), "type", nil},
		{"unknown table", strings.Replace(positionLength41, "the completed table", "the absent table", 1), "reference", nil},
		{"missing expression", strings.Replace(positionLength41, "Return the length of the completed table.", "Return.", 1), "reference", nil},
		{"trailing", positionLength41 + " Surprise.", "syntax", nil},
		{"context collision", positionLength41, "reference", func(c *Context, _ *Vocabulary) {
			c.Inputs = append(c.Inputs, Input{ID: "colliding-table", Forms: []string{"the completed table"}, Type: "sequence<int64>"})
		}},
		{"incompatible context collision", positionLength41, "reference", func(c *Context, _ *Vocabulary) {
			c.Inputs = append(c.Inputs, Input{ID: "colliding-table", Forms: []string{"the completed table"}, Type: "int64"})
		}},
	} {
		c, v, p := checkpoint39Config(t)
		if tc.mutate != nil {
			tc.mutate(&c, &v)
		}
		_, err := Compile(tc.source, c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category {
			t.Fatalf("%s=%#v", tc.name, err)
		}
		if strings.Contains(tc.name, "collision") && len(diagnostic.Candidates) != 2 {
			t.Fatalf("%s candidates=%#v", tc.name, diagnostic.Candidates)
		}
	}

	c, v, p := checkpoint39Config(t)
	v.Sources["double.txt"] = "Return the length of the completed table."
	_, escaped := Compile(nonadjacent39, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(escaped, &diagnostic) || diagnostic.Category != "reference" {
		t.Fatalf("escaped table=%#v", escaped)
	}
	c, v, p = checkpoint39Config(t)
	_, standalone := Compile("Return one.", c, v, p)
	if !errors.As(standalone, &diagnostic) || diagnostic.Category != "syntax" {
		t.Fatalf("standalone scalar=%#v", standalone)
	}
}

func TestCheckpoint41ObservedTabulationOrdinaryCompositionAndIsolation(t *testing.T) {
	_, v, p := checkpoint39Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "observed-tabulation-wrapper", Result: "int64", BodyFile: "observed-tabulation-wrapper.txt", Participants: []Formal{
		{ID: "wrapper-input", Forms: []string{"the input sequence"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "wrapper-length", Forms: []string{"the requested"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["observed-tabulation-wrapper.txt"] = nonadjacentFinal41
	c := Context{Inputs: []Input{
		{ID: "first-input", Type: "sequence<int64>"}, {ID: "first-seeds", Type: "sequence<int64>"}, {ID: "first-length", Type: "int64"},
		{ID: "second-input", Type: "sequence<int64>"}, {ID: "second-seeds", Type: "sequence<int64>"}, {ID: "second-length", Type: "int64"},
	}}
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Inputs: c.Inputs, Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "observed-tabulation-wrapper", Bindings: []Binding{{Formal: "wrapper-length", Actual: "length"}, {Formal: "wrapper-input", Actual: "input"}, {Formal: "wrapper-seeds", Actual: "seeds"}}}
	makeInstance := func(prefix string) *Node {
		node, instantiateErr := r.instantiate(realization, map[string]Reference{
			"input": {ID: "input:" + prefix + "-input", Type: "sequence<int64>"}, "seeds": {ID: "input:" + prefix + "-seeds", Type: "sequence<int64>"}, "length": {ID: "input:" + prefix + "-length", Type: "int64"},
		}, Origin{Kind: "test"})
		if instantiateErr != nil {
			t.Fatal(instantiateErr)
		}
		return node
	}
	first, second := makeInstance("first"), makeInstance("second")
	firstBinder := Binder{ID: "first-observed-result", Type: "int64", Origin: Origin{Kind: "test"}}
	doubleTerm := checkpoint40Term(t, &v, "doubled-value")
	doubled, err := r.instantiate(*doubleTerm.Realization, map[string]Reference{"value": {ID: firstBinder.ID, Type: "int64", Origin: Origin{Kind: "test"}}}, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	consumed, err := r.consumeResult(first, firstBinder, doubled, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	joined, err := r.consumeResult(consumed, Binder{ID: "doubled-first-result", Type: "int64", Origin: Origin{Kind: "test"}}, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: c.Inputs, Body: joined, Commitments: map[string]Commitment{}}
	seen := map[string]bool{}
	for _, instance := range []*Node{first, second} {
		local := map[string]bool{}
		visitNodes(instance, func(node *Node) {
			for _, id := range []string{node.ID, node.Target} {
				if id != "" {
					local[id] = true
				}
			}
			if node.Binder != nil {
				local[node.Binder.ID] = true
			}
			if node.Store != nil {
				local[node.Store.ID], local[node.Store.Owner] = true, true
			}
		})
		for id := range local {
			if seen[id] {
				t.Fatalf("observed instances reused local identity %s", id)
			}
			seen[id] = true
		}
	}
	inputs := map[string]RuntimeValue{
		"first-input": RuntimeSequence([]int64{5}), "first-seeds": RuntimeSequence([]int64{0, 0}), "first-length": RuntimeInt(3),
		"second-input": RuntimeSequence([]int64{2, 1, 1, 2}), "second-seeds": RuntimeSequence([]int64{0, 0}), "second-length": RuntimeInt(6),
	}
	x, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 4 || x.Collection != nil {
		t.Fatalf("composed instances=%#v/%v", x.Integer, err)
	}
	stores, wrappers, doubles := traceKind38(x, "store_create"), []TraceEvent{}, definitionEvents(x, "integer-double")
	for _, event := range x.Trace {
		if event.Kind == "definition_enter" && event.Definition == "observed-tabulation-wrapper" {
			wrappers = append(wrappers, event)
		}
	}
	if len(stores) != 2 || stores[0].Source == stores[1].Source || stores[0].SourceActivation == stores[1].SourceActivation || len(wrappers) != 2 || len(doubles) != 2 {
		t.Fatalf("stores/wrappers/doubles=%#v/%#v/%#v", stores, wrappers, doubles)
	}
	for i, prefix := range []string{"first", "second"} {
		actuals := map[string]string{}
		for _, binding := range wrappers[i].Bindings {
			actuals[binding.Formal] = binding.Actual
		}
		if actuals["wrapper-input"] != "input:"+prefix+"-input" || actuals["wrapper-seeds"] != "input:"+prefix+"-seeds" || actuals["wrapper-length"] != "input:"+prefix+"-length" {
			t.Fatalf("wrapper actuals %d=%v", i, actuals)
		}
	}
}
