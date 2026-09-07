package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	emptyConstruction42      = "Collect the values in an empty sequence in encounter order into a fresh sequence. Retain every occurrence."
	singletonConstruction42  = "Collect the values in the sequence consisting of one in encounter order into a fresh sequence. Retain every occurrence."
	orderedConstruction42    = "Collect the values in the sequence consisting of the initial value followed by the doubled value of the increment followed by the initial value in encounter order into a fresh sequence. Retain every occurrence."
	fibonacciSourceSeeds42   = "Build a table from the sequence consisting of the difference of one and one using checked subtraction followed by one values in encounter order. Until its length reaches the requested length, extend it using Fibonacci continuation. Return the completed table."
	nonadjacentSourceSeeds42 = "Build a table from the sequence consisting of the difference of one and one using checked subtraction followed by the difference of one and one using checked subtraction values in encounter order. Until its length reaches the requested length, extend it using nonadjacent continuation over the input sequence. Return the value at position the difference of the length of the completed table and one using checked subtraction in the completed table."
)

func compile42(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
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

func TestCheckpoint42BasicConstructionAndOrder(t *testing.T) {
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "initial": RuntimeInt(3), "increment": RuntimeInt(4)}
	for _, tc := range []struct {
		source string
		want   []int64
	}{
		{emptyConstruction42, []int64{}},
		{singletonConstruction42, []int64{1}},
		{orderedConstruction42, []int64{3, 8, 3}},
	} {
		d := compile42(t, tc.source, func(c *Context, _ *Vocabulary) {
			c.Inputs = append(c.Inputs,
				Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"},
				Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
		})
		x, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatalf("%q = %#v, %v", tc.source, x.Collection, err)
		}
		if tc.source == orderedConstruction42 && len(definitionEvents(x, "integer-double"))/2 != 1 {
			t.Fatalf("doubling calls = %d", len(definitionEvents(x, "integer-double"))/2)
		}
	}
}

func TestCheckpoint42PreparedConstructionReuse(t *testing.T) {
	source := "First compute the sequence consisting of the initial value followed by the increment. Then collect the values in that constructed sequence in encounter order into a fresh sequence. Retain every occurrence."
	d := compile42(t, source, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs,
			Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"},
			Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "initial": RuntimeInt(3), "increment": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{3, 4}) {
		t.Fatalf("prepared = %#v, %v", x.Collection, err)
	}
	if len(traceKind38(x, "store_create")) != 2 {
		t.Fatalf("stores = %#v", traceKind38(x, "store_create"))
	}
	var prepared TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "result_bind" && event.ResultType == "sequence<int64>" {
			prepared = event
		}
	}
	visits := traceKind38(x, "visit")
	if prepared.Source == "" || prepared.SourceActivation == 0 || len(visits) != 2 {
		t.Fatalf("prepared binding/visits = %#v/%#v", prepared, visits)
	}
	for _, visit := range visits {
		if visit.Source != prepared.Source || visit.SourceActivation != prepared.SourceActivation {
			t.Fatalf("consumer did not reuse prepared identity: %#v/%#v", prepared, visit)
		}
	}
}

func TestCheckpoint42PreparedConstructionRepeatedReferences(t *testing.T) {
	source := "First compute the sequence consisting of the initial value followed by the increment. Then if the length of that constructed sequence is greater than the length of that constructed sequence, collect the values in that constructed sequence in encounter order into a fresh sequence. Retain every occurrence. Otherwise, collect the values in that constructed sequence in encounter order into a fresh sequence. Retain every occurrence."
	d := compile42(t, source, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs,
			Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"},
			Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "initial": RuntimeInt(3), "increment": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{3, 4}) {
		t.Fatalf("repeated references = %#v, %v", x.Collection, err)
	}
	constructionCreates := 0
	for _, event := range traceKind38(x, "store_create") {
		if strings.Contains(event.Target, "constructionScope") {
			constructionCreates++
		}
	}
	lengths := traceKind38(x, "sequence_length")
	if constructionCreates != 1 || len(lengths) != 2 || lengths[0].Source != lengths[1].Source || lengths[0].SourceActivation != lengths[1].SourceActivation {
		t.Fatalf("create/reuse = %d/%#v", constructionCreates, lengths)
	}
}

func TestCheckpoint42ArithmeticAndUnaryElementsRunOnce(t *testing.T) {
	source := "Collect the values in the sequence consisting of the difference of one and one using checked subtraction followed by the doubled value of the increment in encounter order into a fresh sequence. Retain every occurrence."
	d := compile42(t, source, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	x, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "increment": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{0, 8}) || len(traceKind38(x, "checked_subtraction")) != 1 || len(definitionEvents(x, "integer-double"))/2 != 1 {
		t.Fatalf("arithmetic/unary = %#v/%d/%d/%v", x.Collection, len(traceKind38(x, "checked_subtraction")), len(definitionEvents(x, "integer-double"))/2, err)
	}
}

func TestCheckpoint42SourceDefinedTabulationSeeds(t *testing.T) {
	fibonacci := compile42(t, fibonacciSourceSeeds42, nil)
	x, err := Execute(fibonacci, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{99}), "length": RuntimeInt(8), "input": RuntimeSequence(nil)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{0, 1, 1, 2, 3, 5, 8, 13}) {
		t.Fatalf("Fibonacci = %#v, %v", x.Collection, err)
	}
	nonadjacent := compile42(t, nonadjacentSourceSeeds42, nil)
	x, err = Execute(nonadjacent, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{99}), "length": RuntimeInt(7), "input": RuntimeSequence([]int64{4, 7, 4, 8, 7})}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 15 {
		t.Fatalf("nonadjacent = %#v, %v", x.Integer, err)
	}
	creates := traceKind38(x, "store_create")
	if len(creates) != 2 || creates[0].Step >= creates[1].Step {
		t.Fatalf("construction/table placement = %#v", creates)
	}
}

func checkpoint42DefinitionConfig(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, v, p := checkpoint39Config(t)
	c := Context{Inputs: []Input{{ID: "input", Forms: []string{"the input sequence"}, Type: "sequence<int64>"}}}
	v.Definitions = append(v.Definitions, Definition{ID: "nonadjacent-optimum", Result: "int64", BodyFile: "nonadjacent-optimum.txt", Participants: []Formal{
		{ID: "problem", Forms: []string{"the problem sequence"}, Type: "sequence<int64>", Access: "read_only"},
	}})
	v.Sources["nonadjacent-optimum.txt"] = "First compute the sum of the length of the problem sequence and the sum of one and one using checked addition using checked addition. Then Build a table from the sequence consisting of the difference of one and one using checked subtraction followed by the difference of one and one using checked subtraction values in encounter order. Until its length reaches that computed value length, extend it using nonadjacent continuation over the problem sequence. Return the value at position the difference of the length of the completed table and one using checked subtraction in the completed table."
	v.Terms = append(v.Terms, Term{ID: "nonadjacent-optimum", Canonical: "the nonadjacent optimum of", Forms: []string{"the nonadjacent optimum of"}, ResultForms: []string{"that optimum"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "int64"}}, Definition: "Compute the optimum through its ordinary source definition.", Realization: &Realization{Kind: "composed", Definition: "nonadjacent-optimum", Bindings: []Binding{{Formal: "problem", Actual: "source"}}}})
	return c, v, p
}

func TestCheckpoint42SelfContainedOrdinaryDefinition(t *testing.T) {
	c, v, p := checkpoint42DefinitionConfig(t)
	source := "First compute the nonadjacent optimum of the input sequence. Then sum the sequence consisting of that computed value values in encounter order. Include every occurrence."
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		input []int64
		want  int64
	}{{[]int64{4, 7, 4, 8, 7}, 15}, {nil, 0}, {[]int64{-4, -1, -7}, 0}} {
		x, runErr := Execute(d, map[string]RuntimeValue{"input": RuntimeSequence(tc.input)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if runErr != nil || x.Integer == nil || *x.Integer != tc.want {
			t.Fatalf("input %v = %#v, %v", tc.input, x.Integer, runErr)
		}
		var preparedValue *int64
		for _, event := range x.Trace {
			if event.Kind == "result_bind" && event.Value != nil && event.Origin.Path == "" {
				preparedValue = event.Value
				break
			}
		}
		if preparedValue == nil || *preparedValue != tc.want || len(definitionEvents(x, "nonadjacent-optimum"))/2 != 1 {
			t.Fatalf("definition calls = %#v", x.Trace)
		}
	}
}

func TestCheckpoint42ConstructionDiagnostics(t *testing.T) {
	c, v, p := checkpoint39Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"})
	for _, tc := range []struct {
		source, category string
	}{
		{"Collect the values in the sequence consisting of the input sequence in encounter order into a fresh sequence. Retain every occurrence.", "type"},
		{"Collect the values in the sequence consisting of one followed by in encounter order into a fresh sequence. Retain every occurrence.", "reference"},
		{"Collect the values in the sequence consisting of one trailing in encounter order into a fresh sequence. Retain every occurrence.", "syntax"},
		{"Collect the values in that constructed sequence in encounter order into a fresh sequence. Retain every occurrence.", "reference"},
		{"Collect the values in the sequence consisting of one followed by that value in encounter order into a fresh sequence. Retain every occurrence.", "reference"},
	} {
		_, err := Compile(tc.source, c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category {
			t.Fatalf("%q: %v", tc.source, err)
		}
	}
}

func TestCheckpoint42FailureOrderingAndCleanup(t *testing.T) {
	source := "Collect the values in the sequence consisting of the initial value followed by the doubled value of the increment followed by the doubled value of the initial value in encounter order into a fresh sequence. Retain every occurrence."
	d := compile42(t, source, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs,
			Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"},
			Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "initial": RuntimeInt(3), "increment": RuntimeInt(math.MaxInt64)}
	x, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Collection != nil {
		t.Fatalf("overflow = %#v, %v", x, err)
	}
	constructionAppends := 0
	for _, event := range x.Trace {
		if event.Kind == "insert" && event.Origin.Path == "" {
			constructionAppends++
		}
	}
	if constructionAppends != 1 || len(definitionEvents(x, "integer-double")) != 2 || len(traceKind38(x, "store_release")) != 1 {
		t.Fatalf("failure order appends/double/release = %d/%d/%d", constructionAppends, len(definitionEvents(x, "integer-double")), len(traceKind38(x, "store_release")))
	}
	if len(traceKind38(x, "value_return")) != 0 || len(traceKind38(x, "collection_complete")) != 0 {
		t.Fatalf("failed construction published a sequence: %#v", x.Trace)
	}

	boundsSource := "Collect the values in the sequence consisting of one followed by the value at position the increment in the input sequence followed by the doubled value of the initial value in encounter order into a fresh sequence. Retain every occurrence."
	bounds := compile42(t, boundsSource, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs,
			Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"},
			Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	x, err = Execute(bounds, map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence([]int64{4}), "initial": RuntimeInt(3), "increment": RuntimeInt(2)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || x.Collection != nil || len(definitionEvents(x, "integer-double")) != 0 || len(traceKind38(x, "store_release")) != 1 {
		t.Fatalf("bounds = %#v, %v", x, err)
	}

	again, err := Execute(d, map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "initial": RuntimeInt(3), "increment": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || again.Collection == nil || !reflect.DeepEqual(*again.Collection, []int64{3, 8, 6}) {
		t.Fatalf("later execution = %#v, %v", again.Collection, err)
	}
}

func TestCheckpoint42BudgetBoundaries(t *testing.T) {
	d := compile42(t, orderedConstruction42, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs,
			Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"},
			Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "initial": RuntimeInt(3), "increment": RuntimeInt(4)}
	full, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	var doubleEnter, secondBind, secondAppend uint64
	appends := 0
	for _, event := range full.Trace {
		if event.Kind == "definition_enter" && event.Definition == "integer-double" {
			doubleEnter = event.Step
		}
		if event.Kind == "result_bind" && event.SemanticID != "" && event.Value != nil && event.Origin.Path == "" {
			if *event.Value == 8 {
				secondBind = event.Step
			}
		}
		if event.Kind == "insert" && event.Origin.Path == "" {
			appends++
			if appends == 2 {
				secondAppend = event.Step
			}
		}
	}
	if doubleEnter == 0 || secondBind == 0 || secondAppend <= secondBind {
		t.Fatalf("boundaries enter/bind/append = %d/%d/%d", doubleEnter, secondBind, secondAppend)
	}
	for _, tc := range []struct {
		name   string
		budget uint64
		want   int
	}{{"during element", doubleEnter, 1}, {"before append", secondBind, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			cut, cutErr := Execute(d, inputs, ExecutionOptions{StepBudget: tc.budget, Trace: true})
			var diagnostic *Diagnostic
			if !errors.As(cutErr, &diagnostic) || diagnostic.Category != "execution_budget" || cut.Collection != nil || len(traceKind38(cut, "store_release")) != 1 {
				t.Fatalf("cut = %#v, %v", cut, cutErr)
			}
			got := 0
			for _, event := range cut.Trace {
				if event.Kind == "insert" && event.Origin.Path == "" {
					got++
				}
			}
			if got != tc.want {
				t.Fatalf("appends = %d", got)
			}
		})
	}
}

func TestCheckpoint42ConditionalPlacementAndPreflight(t *testing.T) {
	source := "If the threshold is greater than the cutoff, collect the values in the sequence consisting of the doubled value of the increment in encounter order into a fresh sequence. Retain every occurrence. Otherwise, collect the values in an empty sequence in encounter order into a fresh sequence. Retain every occurrence."
	d := compile42(t, source, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs,
			Input{ID: "threshold", Forms: []string{"the threshold"}, Type: "int64"},
			Input{ID: "cutoff", Forms: []string{"the cutoff"}, Type: "int64"},
			Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "threshold": RuntimeInt(0), "cutoff": RuntimeInt(1), "increment": RuntimeInt(math.MaxInt64)}
	x, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{}) || len(definitionEvents(x, "integer-double")) != 0 {
		t.Fatalf("unselected construction = %#v, %v", x, err)
	}
	broken := *d
	broken.Body = cloneNode36(t, d.Body)
	changed := false
	visitNodes(broken.Body.Then, func(n *Node) {
		if !changed && n.Kind == "definition_instance" && n.Instance.Definition == "integer-double" {
			n.Kind, changed = "unsupported_constructed_element", true
		}
	})
	if !changed {
		t.Fatal("element node not found")
	}
	preflight, preflightErr := Execute(&broken, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(preflightErr, &diagnostic) || diagnostic.Category != "execution_unsupported" || preflight.Steps != 0 {
		t.Fatalf("preflight = %#v, %v", preflight, preflightErr)
	}
}

func TestCheckpoint42OwnershipAndTraceOff(t *testing.T) {
	d := compile42(t, singletonConstruction42, nil)
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil)}
	first, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	(*first.Collection)[0] = 99
	third, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: false})
	if err != nil || !reflect.DeepEqual(*second.Collection, []int64{1}) || !reflect.DeepEqual(*third.Collection, []int64{1}) || third.pendingSnapshots != 0 || third.rowSnapshots != 0 || len(third.Trace) != 0 {
		t.Fatalf("ownership/trace-off = %v/%v/%d/%d", second.Collection, third.Collection, third.pendingSnapshots, third.rowSnapshots)
	}
	for _, x := range []Execution{first, second} {
		creates, inserts, returns := traceKind38(x, "store_create"), traceKind38(x, "insert"), traceKind38(x, "value_return")
		if len(creates) != 2 || len(inserts) != 2 || len(returns) != 2 || inserts[0].Left == nil || inserts[0].Left.Reference == "" || inserts[0].Left.ReferenceActivation == 0 || inserts[0].Source != creates[0].Source || inserts[0].SourceActivation != creates[0].SourceActivation {
			t.Fatalf("provenance create/insert/return = %#v/%#v/%#v", creates, inserts, returns)
		}
		matchedBind := false
		for _, event := range x.Trace {
			if event.Kind == "result_bind" && event.SemanticID == inserts[0].Left.Reference && event.Activation == inserts[0].Left.ReferenceActivation && event.Source == inserts[0].Left.Source && event.SourceActivation == inserts[0].Left.SourceActivation {
				matchedBind = true
			}
		}
		if !matchedBind {
			t.Fatalf("append operand lacks exact producer binding: %#v", inserts[0])
		}
	}

	contextValues := []int64{7}
	readSource := "Collect the values in the sequence consisting of the value at position the difference of one and one using checked subtraction in the input sequence followed by one in encounter order into a fresh sequence. Retain every occurrence."
	read := compile42(t, readSource, nil)
	readInputs := map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(contextValues)}
	readResult, err := Execute(read, readInputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil {
		t.Fatal(err)
	}
	(*readResult.Collection)[0] = 99
	readAgain, err := Execute(read, readInputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(contextValues, []int64{7}) || !reflect.DeepEqual(*readAgain.Collection, []int64{7, 1}) {
		t.Fatalf("context/result isolation = %v/%v/%v", contextValues, readAgain.Collection, err)
	}
}

func TestCheckpoint42ConstructionReferenceAmbiguity(t *testing.T) {
	c, v, p := checkpoint39Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "collision", Forms: []string{"an empty sequence"}, Type: "sequence<int64>"})
	_, err := Compile(emptyConstruction42, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) != 2 {
		t.Fatalf("ambiguity = %#v", err)
	}
}

func TestCheckpoint42IndependentOrdinaryDefinitionInstances(t *testing.T) {
	_, v, p := checkpoint39Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "sequence-maker", Result: "sequence<int64>", BodyFile: "sequence-maker.txt", Participants: []Formal{
		{ID: "first", Forms: []string{"the first value"}, Type: "int64", Access: "read_only"},
		{ID: "second", Forms: []string{"the second value"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["sequence-maker.txt"] = "Collect the values in the sequence consisting of the first value followed by the second value in encounter order into a fresh sequence. Retain every occurrence."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	c := Context{Inputs: []Input{{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"}, {ID: "increment", Forms: []string{"the increment"}, Type: "int64"}}}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Inputs: c.Inputs, Commitments: map[string]Commitment{}}}
	actuals := map[string]Reference{
		"first":  {ID: "input:initial", Type: "int64", Origin: Origin{Kind: "context", Path: "inputs.initial"}},
		"second": {ID: "input:increment", Type: "int64", Origin: Origin{Kind: "context", Path: "inputs.increment"}},
	}
	realization := Realization{Kind: "composed", Definition: "sequence-maker", Bindings: []Binding{{Formal: "first", Actual: "first"}, {Formal: "second", Actual: "second"}}}
	first, err := r.instantiate(realization, actuals, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.instantiate(realization, actuals, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	firstBinder := Binder{ID: "first-made", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}
	secondBinder := Binder{ID: "second-made", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}
	ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: secondBinder.ID, Type: secondBinder.Type}, Rule: &Commitment{"copy_on_return", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}}
	joined, err := r.consumeResult(second, secondBinder, ret, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	joined, err = r.consumeResult(first, firstBinder, joined, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	root := &Node{Kind: "value_scope", Type: "sequence<int64>", ID: "two-makers", Rule: &Commitment{"copy_on_return", Origin{Kind: "test"}}, Origins: []Origin{{Kind: "test"}}, Items: []*Node{joined}}
	x, err := Execute(&Composition{Inputs: c.Inputs, Body: root}, map[string]RuntimeValue{"initial": RuntimeInt(3), "increment": RuntimeInt(4)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{3, 4}) {
		t.Fatalf("instances = %#v, %v", x.Collection, err)
	}
	creates := []TraceEvent{}
	for _, event := range traceKind38(x, "store_create") {
		if strings.Contains(event.Target, "constructionScope") {
			creates = append(creates, event)
		}
	}
	entries := []TraceEvent{}
	for _, event := range x.Trace {
		if event.Kind == "definition_enter" && event.Definition == "sequence-maker" {
			entries = append(entries, event)
		}
	}
	if len(creates) != 2 || creates[0].Source == creates[1].Source || creates[0].SourceActivation == creates[1].SourceActivation || len(entries) != 2 {
		t.Fatalf("fresh stores/entries = %#v/%#v", creates, entries)
	}
	constructionBinders := []TraceOperand{}
	for _, event := range traceKind38(x, "insert") {
		if event.Left != nil && (event.Source == creates[0].Source || event.Source == creates[1].Source) {
			constructionBinders = append(constructionBinders, *event.Left)
		}
	}
	if len(constructionBinders) != 4 || constructionBinders[0].Reference == constructionBinders[2].Reference || constructionBinders[0].ReferenceActivation == constructionBinders[2].ReferenceActivation {
		t.Fatalf("fresh element binders = %#v", constructionBinders)
	}
	for _, entry := range entries {
		if len(entry.Bindings) != 2 || entry.Bindings[0].Formal != "first" || entry.Bindings[0].Actual != "input:initial" || entry.Bindings[1].Formal != "second" || entry.Bindings[1].Actual != "input:increment" {
			t.Fatalf("actual/formal bindings = %#v", entry.Bindings)
		}
	}
}
