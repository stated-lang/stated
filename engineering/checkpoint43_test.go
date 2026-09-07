package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const (
	constructedIndexed43 = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the sequence consisting of the initial value followed by the increment before appending it."
	distinctLength43     = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the length of the distinct values of the reference sequence before appending it."
	copyLowerBound43     = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the lower-bound position of that value in a copy of the reference sequence before appending it."
	preparedLowerBound43 = "First compute a copy of the reference sequence. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the lower-bound position of that value in that copy before appending it."
)

func compile43(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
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

func diagnosticCategory43(err error) string {
	var diagnostic *Diagnostic
	if errors.As(err, &diagnostic) {
		return diagnostic.Category
	}
	return ""
}

func TestCheckpoint43FailurePrecedenceAndSkippedProduction(t *testing.T) {
	mutate := func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"})
	}
	cases := []struct {
		name, source, category string
		input                  []int64
		initial                int64
		wantCreates, wantReads int
	}{
		{"position first", "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position the sum of that value and one using checked addition in the sequence consisting of one before appending it.", "execution_overflow", []int64{math.MaxInt64}, 0, 0, 0},
		{"source after valid position", "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the sequence consisting of the doubled value of the initial value before appending it.", "execution_overflow", []int64{0}, math.MaxInt64, 1, 0},
		{"negative after source", "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the sequence consisting of one before appending it.", "execution_bounds", []int64{-1}, 0, 1, 0},
		{"source beats negative", "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the sequence consisting of the doubled value of the initial value before appending it.", "execution_overflow", []int64{-1}, math.MaxInt64, 1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := compile43(t, tc.source, mutate)
			actuals := inputs33(tc.input, nil, 0, 0)
			actuals["initial"] = RuntimeInt(tc.initial)
			x, err := Execute(d, actuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
			creates := 0
			for _, event := range x.Trace {
				if event.Kind == "store_create" && strings.Contains(event.Target, "constructionScope") {
					creates++
				}
			}
			if diagnosticCategory43(err) != tc.category || x.Collection != nil || creates != tc.wantCreates || len(indexedEvents(x)) != tc.wantReads {
				t.Fatalf("failure=%v result=%#v creates=%d reads=%d", err, x.Collection, creates, len(indexedEvents(x)))
			}
		})
	}

	parameter := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the lower-bound position of the doubled value of that value in a copy of the reference sequence before appending it."
	x, err := Execute(compile43(t, parameter, nil), inputs33([]int64{math.MaxInt64}, []int64{1, 2}, 0, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if diagnosticCategory43(err) != "execution_overflow" || x.Collection != nil || len(definitionEvents(x, "integer-sequence-copy")) != 0 || len(searchInvocations33(x)) != 0 {
		t.Fatalf("parameter precedence = %v/%#v", err, x.Trace)
	}

	skipped := "Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold. Replace each retained value with the value at position that value in the sequence consisting of the doubled value of the initial value before appending it."
	actuals := inputs33([]int64{0}, nil, 0, 1)
	actuals["initial"] = RuntimeInt(math.MaxInt64)
	x = run43(t, compile43(t, skipped, mutate), actuals)
	if x.Collection == nil || len(*x.Collection) != 0 || len(definitionEvents(x, "integer-double")) != 0 {
		t.Fatalf("rejected occurrence produced source = %#v", x.Trace)
	}
	actuals["input"] = RuntimeSequence(nil)
	x = run43(t, compile43(t, strings.Replace(skipped, "Retain each value only when it is greater than the threshold.", "Retain every occurrence.", 1), mutate), actuals)
	if x.Collection == nil || len(*x.Collection) != 0 || len(definitionEvents(x, "integer-double")) != 0 {
		t.Fatalf("empty traversal produced source = %#v", x.Trace)
	}

	conditional := "If the threshold is greater than the candidate, collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the sequence consisting of the doubled value of the threshold before appending it. Otherwise, collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	x = run43(t, compile43(t, conditional, nil), inputs33([]int64{0}, nil, math.MaxInt64, math.MaxInt64))
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{0}) || len(definitionEvents(x, "integer-double")) != 0 {
		t.Fatalf("unselected alternative produced source = %#v", x.Trace)
	}

	broken := cloneNodeForTest(t, compile43(t, conditional, nil).Body)
	visitNodes(broken, func(n *Node) {
		if n.Kind == "value_scope" && strings.Contains(n.ID, "constructionScope") {
			n.Deferred = true
		}
	})
	preflight, preflightErr := Execute(&Composition{Body: broken, Inputs: compile43(t, conditional, nil).Inputs}, inputs33([]int64{0}, nil, math.MaxInt64, math.MaxInt64), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if diagnosticCategory43(preflightErr) != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("preflight = %v/%d", preflightErr, preflight.Steps)
	}
}

func TestCheckpoint43InterruptionBoundariesAndRecovery(t *testing.T) {
	d := compile43(t, constructedIndexed43, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"}, Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	actuals := inputs33([]int64{1}, nil, 0, 0)
	actuals["initial"], actuals["increment"] = RuntimeInt(10), RuntimeInt(20)
	full := run43(t, d, actuals)
	var afterPosition, duringSource, afterSource uint64
	for _, event := range full.Trace {
		switch {
		case event.Kind == "result_bind" && strings.Contains(event.SemanticID, "indexedPosition"):
			afterPosition = event.Step
		case event.Kind == "insert" && strings.Contains(event.Source, "store") && duringSource == 0:
			duringSource = event.Step
		case event.Kind == "result_bind" && event.ResultType == "sequence<int64>":
			afterSource = event.Step
		}
	}
	if afterPosition == 0 || duringSource <= afterPosition || afterSource <= duringSource {
		t.Fatalf("boundaries = %d/%d/%d", afterPosition, duringSource, afterSource)
	}
	for _, budget := range []uint64{afterPosition, duringSource, afterSource} {
		cut, err := Execute(d, actuals, ExecutionOptions{StepBudget: budget, Trace: true})
		if diagnosticCategory43(err) != "execution_budget" || cut.Collection != nil {
			t.Fatalf("budget %d = %v/%#v", budget, err, cut.Collection)
		}
	}
	again := run43(t, d, actuals)
	if again.Collection == nil || !reflect.DeepEqual(*again.Collection, []int64{20}) {
		t.Fatalf("recovery = %#v", again.Collection)
	}
}

func run43(t *testing.T, d *Composition, actuals map[string]RuntimeValue) Execution {
	t.Helper()
	x, err := Execute(d, actuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestCheckpoint43ConstructedIndexedReadAtConsumer(t *testing.T) {
	d := compile43(t, constructedIndexed43, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs,
			Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"},
			Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	x := run43(t, d, map[string]RuntimeValue{
		"input": RuntimeSequence([]int64{1, 0, 1}), "reference": RuntimeSequence(nil),
		"candidate": RuntimeInt(0), "threshold": RuntimeInt(0),
		"initial": RuntimeInt(10), "increment": RuntimeInt(20),
	})
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{20, 10, 20}) {
		t.Fatalf("result = %#v", x.Collection)
	}
	reads := indexedEvents(x)
	if len(reads) != 3 {
		t.Fatalf("reads = %#v", reads)
	}
	positions := []int64{int64(*reads[0].Position), int64(*reads[1].Position), int64(*reads[2].Position)}
	if !reflect.DeepEqual(positions, []int64{1, 0, 1}) {
		t.Fatalf("positions = %v", positions)
	}
	creates, returns := 0, 0
	for _, event := range x.Trace {
		if event.Kind == "store_create" && strings.Contains(event.Target, "constructionScope") {
			creates++
		}
		if event.Kind == "collection_complete" && strings.Contains(event.SemanticID, "constructionScope") {
			returns++
		}
	}
	if creates != 3 || returns != 3 {
		t.Fatalf("construction creates/returns = %d/%d\n%#v", creates, returns, x.Trace)
	}
	for _, read := range reads {
		if read.Left == nil || read.Position == nil {
			t.Fatalf("indexed read lacks position provenance: %#v", read)
		}
		var positionBind, sequenceBind uint64
		for _, event := range x.Trace {
			if event.Kind == "result_bind" && event.SemanticID == read.Left.Reference && event.Activation == read.Left.ReferenceActivation && event.Value != nil && *event.Value == int64(*read.Position) {
				positionBind = event.Step
			}
			if event.Kind == "result_bind" && event.ResultType == "sequence<int64>" && event.Source == read.Source && event.SourceActivation == read.SourceActivation {
				sequenceBind = event.Step
			}
		}
		if positionBind == 0 || sequenceBind <= positionBind || sequenceBind >= read.Step {
			t.Fatalf("position/source/read order = %d/%d/%d", positionBind, sequenceBind, read.Step)
		}
	}
}

func TestCheckpoint43DistinctLengthAndLowerBoundCopy(t *testing.T) {
	distinct := run43(t, compile43(t, distinctLength43, nil), inputs33([]int64{4, 5}, []int64{9, 9, 2}, 0, 0))
	if distinct.Collection == nil || !reflect.DeepEqual(*distinct.Collection, []int64{2, 2}) || len(definitionEvents(distinct, "stable-integer-collection"))/2 != 2 || len(lengthEvents32(distinct)) != 2 {
		t.Fatalf("distinct result/calls/lengths = %#v/%d/%d", distinct.Collection, len(definitionEvents(distinct, "stable-integer-collection"))/2, len(lengthEvents32(distinct)))
	}
	returns := definitionEvents(distinct, "stable-integer-collection")
	lengths := lengthEvents32(distinct)
	for i := range lengths {
		entered, returned := returns[i*2], returns[i*2+1]
		var values []int64
		for _, event := range distinct.Trace {
			if event.Kind == "insert" && event.Step >= entered.Step && event.Step <= returned.Step && event.Value != nil {
				values = append(values, *event.Value)
			}
		}
		if returned.Length == nil || *returned.Length != 2 || !reflect.DeepEqual(values, []int64{9, 2}) || returned.Step > lengths[i].Step || lengths[i].Source != returned.Source || lengths[i].SourceActivation != returned.SourceActivation {
			t.Fatalf("distinct return/length %d = %#v/%#v", i, returned, lengths[i])
		}
	}
	for _, event := range lengthEvents32(distinct) {
		if event.Contents != nil || event.Value == nil || *event.Value != 2 {
			t.Fatalf("length = %#v", event)
		}
	}

	for _, tc := range []struct {
		source string
		calls  int
	}{{copyLowerBound43, 3}, {preparedLowerBound43, 1}} {
		x := run43(t, compile43(t, tc.source, nil), inputs33([]int64{0, 3, 8}, []int64{1, 3, 3, 7}, 0, 0))
		if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{0, 1, 4}) || len(definitionEvents(x, "integer-sequence-copy"))/2 != tc.calls || len(searchInvocations33(x)) != 3 {
			t.Fatalf("%s = %#v copies=%d searches=%d", tc.source, x.Collection, len(definitionEvents(x, "integer-sequence-copy"))/2, len(searchInvocations33(x)))
		}
		copies := definitionEvents(x, "integer-sequence-copy")
		searches := searchInvocations33(x)
		seenActivations := map[uint64]bool{}
		for i, search := range searches {
			returned := copies[1]
			if tc.calls > 1 {
				returned = copies[i*2+1]
			}
			var source *TraceBinding
			for j := range search.Bindings {
				if search.Bindings[j].Formal == "search-sequence" {
					source = &search.Bindings[j]
				}
			}
			if source == nil || returned.Step > search.Step || source.Source != returned.Source || source.SourceActivation != returned.SourceActivation {
				t.Fatalf("copy/search %d = %#v/%#v/%#v", i, returned, search, source)
			}
			if tc.calls > 1 && seenActivations[returned.SourceActivation] {
				t.Fatalf("inline copy reused activation: %#v", returned)
			}
			seenActivations[returned.SourceActivation] = true
		}
	}
}

func TestCheckpoint43RowSelectionScalarConsumers(t *testing.T) {
	mutate := func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "rows", Forms: []string{"the rows"}, Type: "sequence<sequence<int64>>"})
	}
	indexed := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the sequence at position the threshold in the rows before appending it."
	x := run43(t, compile43(t, indexed, mutate), map[string]RuntimeValue{
		"input": RuntimeSequence([]int64{1, 0}), "reference": RuntimeSequence(nil), "candidate": RuntimeInt(0), "threshold": RuntimeInt(1),
		"rows": RuntimeNestedSequence([][]int64{{7}, {10, 20}}),
	})
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{20, 10}) || len(events36(x, "row_read")) != 2 || len(indexedEvents(x)) != 2 {
		t.Fatalf("indexed row = %#v rows=%d reads=%d", x.Collection, len(events36(x, "row_read")), len(indexedEvents(x)))
	}
	rows := events36(x, "row_read")
	reads := indexedEvents(x)
	for i := range rows {
		if reads[i].Left == nil || reads[i].Position == nil {
			t.Fatalf("indexed read lacks position provenance: %#v", reads[i])
		}
		var indexedPositionBind uint64
		for _, event := range x.Trace {
			if event.Kind == "result_bind" && event.SemanticID == reads[i].Left.Reference && event.Activation == reads[i].Left.ReferenceActivation && event.Value != nil && *event.Value == int64(*reads[i].Position) {
				indexedPositionBind = event.Step
			}
		}
		if indexedPositionBind == 0 || indexedPositionBind >= rows[i].Step || rows[i].Step >= reads[i].Step || reads[i].Source != rows[i].Source+"/row/1" || reads[i].SourceActivation != rows[i].Activation || (i > 0 && rows[i].Activation == rows[i-1].Activation) {
			t.Fatalf("row provenance/order %d = %#v/%#v", i, rows[i], reads[i])
		}
	}

	length := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the length of the sequence at position the threshold in the rows before appending it."
	x = run43(t, compile43(t, length, mutate), map[string]RuntimeValue{
		"input": RuntimeSequence([]int64{4, 5}), "reference": RuntimeSequence(nil), "candidate": RuntimeInt(0), "threshold": RuntimeInt(1),
		"rows": RuntimeNestedSequence([][]int64{{7}, {10, 20}}),
	})
	if x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{2, 2}) || len(events36(x, "row_read")) != 2 || len(lengthEvents32(x)) != 2 {
		t.Fatalf("row length = %#v", x.Collection)
	}

	failedActuals := map[string]RuntimeValue{"input": RuntimeSequence([]int64{0}), "reference": RuntimeSequence(nil), "candidate": RuntimeInt(0), "threshold": RuntimeInt(2), "rows": RuntimeNestedSequence([][]int64{{7}})}
	failed, err := Execute(compile43(t, indexed, mutate), failedActuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	rowPositions := 0
	for _, event := range failed.Trace {
		if event.Kind == "integer_return" && event.Source == "input:threshold" {
			rowPositions++
		}
	}
	if diagnosticCategory43(err) != "execution_bounds" || failed.Collection != nil || len(indexedEvents(failed)) != 0 || rowPositions != 1 {
		t.Fatalf("row bounds = %v result=%#v reads=%d positions=%d", err, failed.Collection, len(indexedEvents(failed)), rowPositions)
	}
}

func TestCheckpoint43ProducerBodyReplacementAndRenaming(t *testing.T) {
	base := run43(t, compile43(t, copyLowerBound43, nil), inputs33([]int64{2}, []int64{1, 1, 3}, 0, 0))
	replaced := run43(t, compile43(t, copyLowerBound43, func(_ *Context, v *Vocabulary) {
		for i := range v.Definitions {
			if v.Definitions[i].ID == "integer-sequence-copy" {
				v.Definitions[i].BodyFile = "distinct-body.txt"
				v.Sources["distinct-body.txt"] = v.Sources["../checkpoint-5/conditional.txt"]
			}
		}
	}), inputs33([]int64{2}, []int64{1, 1, 3}, 0, 0))
	if base.Collection == nil || replaced.Collection == nil || !reflect.DeepEqual(*base.Collection, []int64{2}) || !reflect.DeepEqual(*replaced.Collection, []int64{1}) || len(searchInvocations33(base)) != 1 || len(searchInvocations33(replaced)) != 1 {
		t.Fatalf("body replacement = %#v/%#v", base.Collection, replaced.Collection)
	}

	renamed := compile43(t, copyLowerBound43, func(_ *Context, v *Vocabulary) {
		for i := range v.Definitions {
			if v.Definitions[i].ID == "integer-sequence-copy" {
				v.Definitions[i].ID = "renamed-copy-definition"
			}
		}
		for i := range v.Terms {
			if v.Terms[i].Realization != nil && v.Terms[i].Realization.Definition == "integer-sequence-copy" {
				v.Terms[i].Realization.Definition = "renamed-copy-definition"
			}
		}
	})
	renamedRun := run43(t, renamed, inputs33([]int64{2}, []int64{1, 1, 3}, 0, 0))
	if renamedRun.Collection == nil || !reflect.DeepEqual(*renamedRun.Collection, []int64{2}) || len(definitionEvents(renamedRun, "renamed-copy-definition"))/2 != 1 || len(searchInvocations33(renamedRun)) != 1 {
		t.Fatalf("rename = %#v", renamedRun.Collection)
	}
}
