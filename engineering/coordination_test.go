package engineering

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestSharedCoordinationPreservesAuthoredSyntax(t *testing.T) {
	source := "alpha, beta, and gamma."
	tokens, err := lex(source)
	if err != nil {
		t.Fatal(err)
	}
	p := &parser{tokens: tokens}
	parseWord := func(q *parser, _ bool) string {
		word := q.tokens[q.pos].text
		q.pos++
		return word
	}
	got := parseCoordination(p, parseWord, coordinationSpec{
		Permitted: map[string]bool{"and": true, "or": true},
		Kind:      func(connector string) string { return "ordered_" + connector },
		Boundary:  func(q *parser) bool { return q.matches(".") },
		Context:   "test items",
	})
	if p.err != nil || !reflect.DeepEqual(got.Items, []string{"alpha", "beta", "gamma"}) || got.Kind != "ordered_and" || len(got.Connectors) != 2 {
		t.Fatalf("coordination = %#v err=%v", got, p.err)
	}
	for _, connector := range got.Connectors {
		if connector.Kind != "and" || connector.Comma == nil || connector.Origin.Span == nil {
			t.Fatalf("connector syntax lost: %#v", connector)
		}
	}
	span := got.Origin.Span
	if span == nil || source[span.Start:span.End] != "alpha, beta, and gamma" {
		t.Fatalf("list span = %#v", span)
	}
}

func compileCoordinatedCondition(t *testing.T, source string) *Composition {
	t.Helper()
	c, v, p := checkpoint16Config(t)
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestBooleanCoordinationFormsAndInclusiveOr(t *testing.T) {
	branches := "count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence."
	forms := []string{
		"the threshold is greater than the cutoff or the cutoff is greater than the threshold",
		"the threshold is greater than the cutoff, the cutoff is greater than the threshold or the threshold is greater than the cutoff",
		"the threshold is greater than the cutoff, the cutoff is greater than the threshold, or the threshold is greater than the cutoff",
	}
	var threeItemSteps uint64
	for i, condition := range forms {
		d := compileCoordinatedCondition(t, "If "+condition+", "+branches)
		x, err := Execute(d, conditionalInputs([]int64{4, 7, 4}, nil, 5, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || x.Integer == nil || *x.Integer != 3 || d.Body.Test.Kind != "or" {
			t.Fatalf("%s: %#v %v", condition, x.Integer, err)
		}
		if i == 1 {
			threeItemSteps = x.Steps
		} else if i == 2 && x.Steps != threeItemSteps {
			t.Fatalf("Oxford comma changed semantic steps: %d != %d", x.Steps, threeItemSteps)
		}
	}
	// Inclusive means true is retained even when more than one child would be
	// true; ordered short circuit means only the first is reached.
	d := compileCoordinatedCondition(t, "If the threshold is greater than the cutoff or the threshold is greater than the cutoff, "+branches)
	x, err := Execute(d, conditionalInputs([]int64{1}, nil, 5, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	comparisons := 0
	for _, event := range x.Trace {
		if event.Kind == "greater_than" {
			comparisons++
		}
	}
	if err != nil || x.Integer == nil || *x.Integer != 1 || comparisons != 1 {
		t.Fatalf("inclusive ordered OR = %#v comparisons=%d err=%v", x.Integer, comparisons, err)
	}
}

func TestBooleanCoordinationAndForms(t *testing.T) {
	branches := "count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence."
	for _, condition := range []string{
		"the threshold is greater than the cutoff and the threshold is greater than the cutoff",
		"the threshold is greater than the cutoff, the threshold is greater than the cutoff and the threshold is greater than the cutoff",
		"the threshold is greater than the cutoff, the threshold is greater than the cutoff, and the threshold is greater than the cutoff",
	} {
		d := compileCoordinatedCondition(t, "If "+condition+", "+branches)
		x, err := Execute(d, conditionalInputs([]int64{4, 7, 4}, nil, 5, 3), ExecutionOptions{StepBudget: DefaultStepBudget})
		if err != nil || x.Integer == nil || *x.Integer != 3 || d.Body.Test.Kind != "and" {
			t.Fatalf("%s: %#v %v", condition, x.Integer, err)
		}
	}
}

func TestRetentionOrAndNestedConnectorBoundary(t *testing.T) {
	for _, condition := range []string{
		aboveCondition + " or it " + absentCondition,
		aboveCondition + ", it " + absentCondition + " or it " + aboveCondition,
		aboveCondition + ", it " + absentCondition + ", or it " + aboveCondition,
	} {
		d := compileCoordinatedCondition(t, collectPrefix+condition+".")
		x, err := Execute(d, conditionalInputs([]int64{4, 7}, nil, 4, 0), ExecutionOptions{StepBudget: DefaultStepBudget})
		if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{4, 7}) {
			t.Fatalf("%s: %#v %v", condition, x.Collection, err)
		}
	}
	// The inner checked-addition `and` belongs to the scalar item grammar.
	d := compileCoordinatedCondition(t, "If the sum of the threshold and one using checked addition is greater than the cutoff or the cutoff is greater than the threshold, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.")
	if d.Body.Test.Kind != "or" || len(d.Body.Test.Items) != 2 {
		t.Fatalf("nested connector escaped item boundary: %#v", d.Body.Test)
	}
}

func TestBooleanCoordinationShortCircuitFailuresAndBackendParity(t *testing.T) {
	branch := "collect the input values in encounter order into a fresh sequence. Retain every occurrence. Otherwise, collect the reference sequence values in encounter order into a fresh sequence. Retain every occurrence."
	makeSource := func(connector, first string) string {
		return "If " + first + " " + connector + " the doubled value of the threshold is greater than the cutoff, " + branch
	}
	for _, tc := range []struct {
		name, connector, first string
		threshold, cutoff      int64
		wantFailure            bool
	}{
		{"and skips false", "and", "the cutoff is greater than the threshold", math.MaxInt64, 0, false},
		{"and reaches true", "and", "the threshold is greater than the cutoff", math.MaxInt64, 0, true},
		{"or skips true", "or", "the threshold is greater than the cutoff", math.MaxInt64, 0, false},
		{"or reaches false", "or", "the cutoff is greater than the threshold", math.MaxInt64, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := compileCoordinatedCondition(t, makeSource(tc.connector, tc.first))
			inputs := conditionalInputs([]int64{7}, []int64{9}, tc.threshold, tc.cutoff)
			x, interpreterErr := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
			bin := buildStandalone44(t, d)
			generated, generatedErr := runStandalone44(t, bin, `{"input":[7],"reference":[9],"candidate":7,"threshold":9223372036854775807,"cutoff":0}`, DefaultStepBudget)
			if tc.wantFailure {
				var diagnostic *Diagnostic
				if !errors.As(interpreterErr, &diagnostic) || diagnostic.Category != "execution_overflow" || generatedErr == nil || generatedErr.Category != diagnostic.Category {
					t.Fatalf("reached failure = %v / %#v", interpreterErr, generatedErr)
				}
				return
			}
			var got []int64
			_ = json.Unmarshal(generated.Result, &got)
			if interpreterErr != nil || generatedErr != nil || x.Collection == nil || !reflect.DeepEqual(got, *x.Collection) || generated.Steps != x.Steps {
				t.Fatalf("skipped = %#v/%v generated=%#v/%#v", x.Collection, interpreterErr, generated, generatedErr)
			}
			for _, budget := range []uint64{x.Steps, x.Steps - 1} {
				_, ie := Execute(d, inputs, ExecutionOptions{StepBudget: budget})
				_, ge := runStandalone44(t, bin, `{"input":[7],"reference":[9],"candidate":7,"threshold":9223372036854775807,"cutoff":0}`, budget)
				if budget == x.Steps && (ie != nil || ge != nil) || budget < x.Steps && (repairCategory(ie) != "execution_budget" || ge == nil || ge.Category != "execution_budget") {
					t.Fatalf("budget %d = %v/%#v", budget, ie, ge)
				}
			}
		})
	}
}

func TestBooleanCoordinationDiagnosticsAndStaticValidation(t *testing.T) {
	for _, condition := range []string{
		"the threshold is greater than the cutoff and the cutoff is greater than the threshold or the threshold is greater than the cutoff",
		"the threshold is greater than the cutoff, the cutoff is greater than the threshold",
	} {
		c, v, p := checkpoint16Config(t)
		_, err := Compile("If "+condition+", count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.", c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "syntax" || diagnostic.At.Span == nil {
			t.Fatalf("%s: %#v", condition, err)
		}
	}
	for _, condition := range []string{
		"the threshold is greater than the cutoff or the missing value is greater than the cutoff",
		"the cutoff is greater than the threshold and the missing value is greater than the cutoff",
	} {
		c, v, p := checkpoint16Config(t)
		_, err := Compile("If "+condition+", count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.", c, v, p)
		var diagnostic *Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" {
			t.Fatalf("invalid skipped reference %q: %#v", condition, err)
		}
	}
	// Whole-tree validation includes a statically invalid skipped OR child.
	d := compileCoordinatedCondition(t, "If the threshold is greater than the cutoff or the cutoff is greater than the threshold, count the input values in encounter order. Include every occurrence. Otherwise, sum the input values in encounter order. Include every occurrence.")
	d.Body.Test.Items[1].Kind = "unsupported_skipped_condition"
	x, err := Execute(d, conditionalInputs(nil, nil, 5, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_unsupported" || x.Steps != 0 || len(x.Trace) != 0 {
		t.Fatalf("static skipped child = %#v %v", x, err)
	}
}
