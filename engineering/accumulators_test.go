package engineering

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"reflect"
	"strings"
	"testing"
)

func accumulationConfig(t *testing.T) (Vocabulary, Profile) {
	t.Helper()
	_, _, p := config(t, "single")
	var v Vocabulary
	b, err := os.ReadFile("../docs/checkpoints/checkpoint-9/vocabulary.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = Decode(b, &v); err != nil {
		t.Fatal(err)
	}
	if err = LoadDefinitionSources(&v, "../docs/checkpoints/checkpoint-9"); err != nil {
		t.Fatal(err)
	}
	return v, p
}
func accumulationSource(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("../docs/checkpoints/checkpoint-9/" + name + ".txt")
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func accumulationCompile(t *testing.T, name string) *Composition {
	t.Helper()
	v, p := accumulationConfig(t)
	c := collectionContext()
	if !strings.HasPrefix(name, "conditional") {
		c.Inputs = c.Inputs[:1]
	}
	return sequenceCompile(t, accumulationSource(t, name), c, v, p)
}
func accumulationInputs(d *Composition, xs []int64, threshold int64) map[string]RuntimeValue {
	in := map[string]RuntimeValue{"input": RuntimeSequence(xs)}
	if len(d.Inputs) > 1 {
		in["threshold"] = RuntimeInt(threshold)
	}
	return in
}
func accumulationActions(x Execution) []string {
	out := []string{}
	for _, e := range x.Trace {
		switch e.Kind {
		case "accumulator_initialize":
			out = append(out, fmt.Sprintf("init:%d", *e.Value))
		case "visit":
			out = append(out, fmt.Sprintf("v%d:%d", *e.Position, *e.Value))
		case "greater_than":
			out = append(out, fmt.Sprintf("g%d>%d:%t", e.Left.Value, e.Right.Value, *e.Result))
		case "accumulator_update":
			out = append(out, fmt.Sprintf("u%d:%d+%d=%d", *e.Position, *e.Prior, *e.Contribution, *e.Value))
		case "integer_return":
			out = append(out, fmt.Sprintf("return:%d", *e.Value))
		case "accumulator_release":
			out = append(out, "release")
		}
	}
	return out
}
func TestAccumulationApprovedResultsAndOrder(t *testing.T) {
	for _, tc := range []struct {
		name, source, contribution string
		want                       int64
		actions                    []string
	}{
		{"count", "Count the input values in encounter order. Include every occurrence.\n", "integer_literal", 5, []string{"init:0", "v0:4", "u0:0+1=1", "v1:7", "u1:1+1=2", "v2:4", "u2:2+1=3", "v3:8", "u3:3+1=4", "v4:7", "u4:4+1=5", "return:5", "release"}},
		{"conditional-count", "Count the input values in encounter order. Include each value only when it is greater than the threshold.\n", "integer_literal", 3, []string{"init:0", "v0:4", "g4>4:false", "v1:7", "g7>4:true", "u1:0+1=1", "v2:4", "g4>4:false", "v3:8", "g8>4:true", "u3:1+1=2", "v4:7", "g7>4:true", "u4:2+1=3", "return:3", "release"}},
		{"conditional-sum", "Sum the input values in encounter order. Include each value only when it is greater than the threshold.\n", "integer_value", 22, []string{"init:0", "v0:4", "g4>4:false", "v1:7", "g7>4:true", "u1:0+7=7", "v2:4", "g4>4:false", "v3:8", "g8>4:true", "u3:7+8=15", "v4:7", "g7>4:true", "u4:15+7=22", "return:22", "release"}},
		{"sum", "Sum the input values in encounter order. Include every occurrence.\n", "integer_value", 30, []string{"init:0", "v0:4", "u0:0+4=4", "v1:7", "u1:4+7=11", "v2:4", "u2:11+4=15", "v3:8", "u3:15+8=23", "v4:7", "u4:23+7=30", "return:30", "release"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if accumulationSource(t, tc.name) != tc.source {
				t.Fatal("approved source changed")
			}
			d := accumulationCompile(t, tc.name)
			xs := []int64{4, 7, 4, 8, 7}
			in := accumulationInputs(d, xs, 4)
			x := parameterExecute(t, d, in, true)
			if x.Integer == nil || *x.Integer != tc.want || x.Result != nil || x.Collection != nil || !reflect.DeepEqual(accumulationActions(x), tc.actions) {
				t.Fatal(x.Integer, accumulationActions(x))
			}
			root := d.Body
			tr := root.Items[1]
			update := tr.Items[0]
			if update.Kind == "branch" {
				update = update.Then
			}
			if root.Type != "int64" || root.Items[0].Kind != "create_accumulator" || root.Items[2].Kind != "return_integer" || update.Kind != "checked_add_store" || update.Items[0].Kind != tc.contribution {
				t.Fatal("hidden accumulation strategy")
			}
			if tc.contribution == "integer_value" && update.Items[0].Source.ID != tr.Binder.ID {
				t.Fatal("contribution not current occurrence")
			}
			if tc.contribution == "integer_literal" && *update.Items[0].Integer != 1 {
				t.Fatal("wrong contribution")
			}
			var initialized TraceEvent
			for _, e := range x.Trace {
				if e.Kind == "accumulator_initialize" {
					initialized = e
				}
				if e.Kind == "accumulator_update" && (e.Source != root.Items[0].Binder.ID || e.SourceActivation != initialized.Activation || e.Left.Reference != tr.Binder.ID || *e.Left.Position != *e.Position || e.Left.Value != xs[*e.Position]) {
					t.Fatal("update identity/position", e)
				}
			}
			if uint64(len(x.Trace)) > 2*x.Steps {
				t.Fatal("trace budget bound")
			}
			again := parameterExecute(t, d, in, true)
			quiet := parameterExecute(t, d, in, false)
			if !reflect.DeepEqual(x, again) || *quiet.Integer != tc.want || quiet.Steps != x.Steps || len(quiet.Trace) != 0 {
				t.Fatal("trace/repeat dependence")
			}
			*x.Integer = 99
			if *again.Integer != tc.want || !reflect.DeepEqual(xs, []int64{4, 7, 4, 8, 7}) {
				t.Fatal("result or input aliasing")
			}
		})
	}
}

func TestAccumulationSharedConjunction(t *testing.T) {
	v, p := accumulationConfig(t)
	c := collectionContext()
	c.Inputs = append(c.Inputs, Input{ID: "upper", Forms: []string{"the other threshold"}, Type: "int64"})
	s := "Sum the input values in encounter order. Include each value only when it is greater than the threshold and it is greater than the other threshold."
	d := sequenceCompile(t, s, c, v, p)
	in := conditionInputs([]int64{4, 7, 8}, 4)
	in["upper"] = RuntimeInt(7)
	x := parameterExecute(t, d, in, true)
	want := []string{"init:0", "v0:4", "g4>4:false", "v1:7", "g7>4:true", "g7>7:false", "v2:8", "g8>4:true", "g8>7:true", "u2:0+8=8", "return:8", "release"}
	if *x.Integer != 8 || !reflect.DeepEqual(accumulationActions(x), want) {
		t.Fatal(accumulationActions(x))
	}
	if d.Body.Items[1].Items[0].Test.Kind != "and" {
		t.Fatal("conditions not shared")
	}
}

func TestAccumulationBoundaryAndSeededResults(t *testing.T) {
	cases := []struct {
		xs                                                []int64
		threshold, count, sum, filteredCount, filteredSum int64
	}{
		{[]int64{}, 4, 0, 0, 0, 0},
		{[]int64{1, 4, 2}, 4, 3, 7, 0, 0},
		{[]int64{-7, 3, 4, -2}, -3, 4, -2, 3, 5},
		{[]int64{7, 7, 7}, 4, 3, 21, 3, 21},
		{[]int64{math.MaxInt64}, 0, 1, math.MaxInt64, 1, math.MaxInt64},
		{[]int64{math.MinInt64}, math.MinInt64, 1, math.MinInt64, 0, 0},
		{[]int64{math.MaxInt64, -math.MaxInt64}, 0, 2, 0, 1, math.MaxInt64},
	}
	rng := rand.New(rand.NewSource(20260909))
	for i := 0; i < 24; i++ {
		xs := make([]int64, rng.Intn(10))
		threshold := int64(rng.Intn(9) - 4)
		var sum, fc, fs int64
		for j := range xs {
			xs[j] = int64(rng.Intn(21) - 10)
			sum += xs[j]
			if xs[j] > threshold {
				fc++
				fs += xs[j]
			}
		}
		cases = append(cases, struct {
			xs                                                []int64
			threshold, count, sum, filteredCount, filteredSum int64
		}{xs, threshold, int64(len(xs)), sum, fc, fs})
	}
	for _, name := range []string{"count", "sum", "conditional-count", "conditional-sum"} {
		d := accumulationCompile(t, name)
		for _, tc := range cases {
			want := tc.count
			switch name {
			case "sum":
				want = tc.sum
			case "conditional-count":
				want = tc.filteredCount
			case "conditional-sum":
				want = tc.filteredSum
			}
			saved := append([]int64{}, tc.xs...)
			in := accumulationInputs(d, tc.xs, tc.threshold)
			x := parameterExecute(t, d, in, true)
			quiet := parameterExecute(t, d, in, false)
			if x.Integer == nil || *x.Integer != want || *quiet.Integer != want || x.Steps != quiet.Steps || !reflect.DeepEqual(tc.xs, saved) {
				t.Fatal(name, tc, x)
			}
			data, e := json.Marshal(x)
			if e != nil {
				t.Fatal(e)
			}
			var wire struct {
				ResultType string `json:"result_type"`
				Result     *int64
			}
			if e = json.Unmarshal(data, &wire); e != nil || wire.Result == nil || *wire.Result != want || wire.ResultType != "int64" {
				t.Fatal("integer wire precision", string(data), e)
			}
		}
	}
}

func TestAccumulationOverflowIsSequential(t *testing.T) {
	d := accumulationCompile(t, "sum")
	for _, xs := range [][]int64{{math.MaxInt64, 1}, {math.MinInt64, -1}, {math.MaxInt64, 1, -1}, {math.MinInt64, -1, 1}} {
		for _, trace := range []bool{false, true} {
			x, err := Execute(d, accumulationInputs(d, xs, 0), ExecutionOptions{StepBudget: 1000, Trace: trace})
			var diag *Diagnostic
			if !errors.As(err, &diag) || diag.Category != "execution_overflow" || x.Integer != nil || x.Result != nil || x.Collection != nil || diag.At.Span == nil {
				t.Fatal(x, err)
			}
			visits, updates, releases := 0, 0, 0
			for _, e := range x.Trace {
				if e.Kind == "visit" {
					visits++
				}
				if e.Kind == "accumulator_update" {
					updates++
					if *e.Value != xs[0] {
						t.Fatal(e)
					}
				}
				if e.Kind == "accumulator_release" {
					releases++
				}
				if e.Kind == "integer_return" {
					t.Fatal("published partial total")
				}
			}
			if trace && (visits != 2 || updates != 1 || releases != 1) {
				t.Fatal("overflow did not stop before compensation", visits, updates, releases)
			}
		}
		again := parameterExecute(t, d, accumulationInputs(d, []int64{-7, 7}, 0), true)
		if *again.Integer != 0 {
			t.Fatal("overflow contaminated later execution")
		}
	}
}

// This caller is internal composition, not new public integer-concept syntax.
// Both instantiated bodies are compiled by the ordinary source definition library.
func accumulationConsumer(t *testing.T, v Vocabulary, p Profile) (*Composition, *Node, *Node, Binder) {
	t.Helper()
	r := testResolver(t, v, p)
	use := Origin{Kind: "internal_test", Path: "integer-result-consumer"}
	producer, err := r.instantiate(Realization{Kind: "composed", Definition: "integer-conditional-count", Bindings: []Binding{{Formal: "items", Actual: "source"}, {Formal: "limit", Actual: "boundary"}}}, map[string]Reference{"source": {ID: "input:input", Type: "sequence<int64>"}, "boundary": {ID: "input:threshold", Type: "int64"}}, use)
	if err != nil {
		t.Fatal(err)
	}
	binder := Binder{ID: r.id("returned"), Type: "int64", Origin: use}
	consumer, err := r.instantiate(Realization{Kind: "composed", Definition: "integer-selection", Bindings: []Binding{{Formal: "items", Actual: "source"}, {Formal: "limit", Actual: "boundary"}}}, map[string]Reference{"source": {ID: "input:selection", Type: "sequence<int64>"}, "boundary": {ID: binder.ID, Type: "int64", Origin: use}}, use)
	if err != nil {
		t.Fatal(err)
	}
	body, err := r.consumeResult(producer, binder, consumer, use)
	if err != nil {
		t.Fatal(err)
	}
	c := collectionContext()
	c.Inputs = append(c.Inputs, Input{ID: "selection", Forms: []string{"the selection input"}, Type: "sequence<int64>"})
	return &Composition{Inputs: c.Inputs, Body: body}, producer, consumer, binder
}
func TestAccumulationIntegerResultComposition(t *testing.T) {
	v, p := accumulationConfig(t)
	for _, unconditional := range []bool{false, true} {
		if unconditional {
			v.Sources["conditional-count.txt"] = accumulationSource(t, "count")
		}
		// The same producer source also passes public Compile directly.
		direct := sequenceCompile(t, v.Sources["conditional-count.txt"], collectionContext(), v, p)
		if *parameterExecute(t, direct, conditionInputs([]int64{4, 7, 4, 8, 7}, 4), false).Integer != map[bool]int64{false: 3, true: 5}[unconditional] {
			t.Fatal("direct producer result")
		}
		d, producer, consumer, binder := accumulationConsumer(t, v, p)
		actual := ""
		for _, b := range consumer.Instance.Bindings {
			if b.Formal == "limit" {
				actual = b.Actual.ID
			}
		}
		if actual != binder.ID {
			t.Fatal("consumer scalar binding", actual, binder)
		}
		identities := map[string]bool{}
		for _, instance := range []*Node{producer, consumer} {
			visitNodes(instance, func(n *Node) {
				for _, id := range []string{n.ID, func() string {
					if n.Binder != nil {
						return n.Binder.ID
					}
					return ""
				}()} {
					if id != "" {
						if identities[id] {
							t.Fatal("identity collision", id)
						}
						identities[id] = true
					}
				}
			})
		}
		inputs := conditionInputs([]int64{4, 7, 4, 8, 7}, 4)
		inputs["selection"] = RuntimeSequence([]int64{1, 3, 4, 5})
		x := parameterExecute(t, d, inputs, true)
		want := []int64{4, 5}
		threshold := int64(3)
		if unconditional {
			want = []int64{}
			threshold = 5
		}
		if !reflect.DeepEqual(*x.Collection, want) || x.Integer != nil {
			t.Fatal(x)
		}
		entered, returned, released, bound, consumed := false, false, false, false, false
		var source TraceEvent
		comparisons := []int64{}
		for _, e := range x.Trace {
			if e.Kind == "definition_enter" && e.SemanticID == producer.ID {
				if entered {
					t.Fatal("producer repeated")
				}
				entered = true
			}
			if e.Kind == "definition_return" && e.SemanticID == producer.ID {
				if !released || e.Value == nil || *e.Value != threshold {
					t.Fatal("return before cleanup or wrong integer")
				}
				returned = true
			}
			if e.Kind == "accumulator_release" {
				released = true
			}
			if e.Kind == "result_bind" {
				if !returned || e.SemanticID != binder.ID || e.Value == nil || *e.Value != threshold || e.ResultType != "int64" {
					t.Fatal(e)
				}
				source = e
				bound = true
			}
			if e.Kind == "definition_enter" && e.SemanticID == consumer.ID {
				if !bound {
					t.Fatal("consumer before producer")
				}
				consumed = true
			}
			if e.Kind == "greater_than" && e.Right.Reference == binder.ID {
				if !consumed || e.Right.Value != threshold || e.Right.Source != source.Source || e.Right.SourceActivation != source.SourceActivation {
					t.Fatal("integer binding identity or activation lost", e)
				}
				comparisons = append(comparisons, e.Left.Value)
			}
		}
		if !entered || !returned || !bound || !consumed || !reflect.DeepEqual(comparisons, []int64{1, 3, 4, 5}) {
			t.Fatal("incomplete composition")
		}
	}
}

func TestAccumulationBudgetAndDeferred(t *testing.T) {
	v, p := accumulationConfig(t)
	d, _, consumer, _ := accumulationConsumer(t, v, p)
	in := conditionInputs([]int64{4, 7, 4, 8, 7}, 4)
	in["selection"] = RuntimeSequence([]int64{1, 3, 4, 5})
	good := parameterExecute(t, d, in, true)
	budget := uint64(0)
	for _, e := range good.Trace {
		if e.Kind == "accumulator_update" {
			budget = e.Step - 1
			break
		}
	}
	if budget == 0 {
		t.Fatal("no arithmetic work")
	}
	for _, trace := range []bool{false, true} {
		x, err := Execute(d, in, ExecutionOptions{StepBudget: budget, Trace: trace})
		var diag *Diagnostic
		if !errors.As(err, &diag) || diag.Category != "execution_budget" || x.Integer != nil || x.Result != nil || x.Collection != nil {
			t.Fatal(x, err)
		}
		released := false
		for _, e := range x.Trace {
			if e.Kind == "accumulator_release" {
				released = true
			}
			if e.Kind == "accumulator_update" || e.Kind == "result_bind" || (e.Kind == "definition_enter" && e.SemanticID == consumer.ID) {
				t.Fatal("partial update or consumer executed", e)
			}
		}
		if trace && !released {
			t.Fatal("accumulator leaked")
		}
	}
	if again := parameterExecute(t, d, in, true); !reflect.DeepEqual(good, again) {
		t.Fatal("failure contamination")
	}
	// A source-defined sequence operand can contain deferred lookup. Preflight
	// must reach it beneath result binding even when its input is empty.
	for i := range v.Terms {
		if v.Terms[i].Category == "lookup" {
			v.Terms[i].Realization = &Realization{Kind: "deferred"}
		}
	}
	c := collectionContext()
	c.Inputs = c.Inputs[:1]
	deferred := sequenceCompile(t, "Count the distinct values of the input in encounter order. Include every occurrence.", c, v, p)
	x, err := Execute(deferred, map[string]RuntimeValue{"input": RuntimeSequence([]int64{})}, ExecutionOptions{StepBudget: 1000, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_deferred" || x.Steps != 0 || len(x.Trace) != 0 || x.Integer != nil || x.Collection != nil || x.Result != nil {
		t.Fatal(x, err)
	}
}

func TestAccumulationTypeAndScopeRejections(t *testing.T) {
	for _, tc := range []struct{ source, category, phrase string }{
		{"Count the unknown values in encounter order. Include every occurrence.", "reference", "the"},
		{"Count the threshold values in encounter order. Include every occurrence.", "type", "the threshold"},
		{"Sum the input values in encounter order. Include each value only when it is greater than the input.", "type", "the input"},
		{"Count the input values in encounter order. Include each value only when it is absent from the collected sequence, using linear search.", "scope", "the collected sequence"},
	} {
		v, p := accumulationConfig(t)
		_, err := Compile(tc.source, collectionContext(), v, p)
		var diag *Diagnostic
		if !errors.As(err, &diag) || diag.Category != tc.category || diag.At.Span == nil {
			t.Fatal(err)
		}
		at := diag.At.Span
		if tc.source[at.Start:at.End] != tc.phrase {
			t.Fatal("nonlocal diagnostic", diag)
		}
	}
	for _, mode := range []string{"bad contribution", "bad participant", "integer declared sequence", "sequence declared integer"} {
		v, p := accumulationConfig(t)
		switch mode {
		case "bad contribution":
			for i := range v.Terms {
				if v.Terms[i].Category == "aggregation" {
					v.Terms[i].Accumulation.Contribution = "boolean"
				}
			}
		case "bad participant":
			for i := range v.Terms {
				if v.Terms[i].Category == "aggregation" {
					v.Terms[i].Participants[0].Type = "int64"
				}
			}
		case "integer declared sequence":
			for i := range v.Definitions {
				if v.Definitions[i].ID == "integer-count" {
					v.Definitions[i].Result = "sequence<int64>"
				}
			}
		case "sequence declared integer":
			for i := range v.Definitions {
				if v.Definitions[i].ID == "integer-count" {
					v.Sources[v.Definitions[i].BodyFile] = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence."
				}
			}
		}
		_, err := Compile(accumulationSource(t, "count"), collectionContext(), v, p)
		var diag *Diagnostic
		category := "metadata"
		if strings.Contains(mode, "declared") {
			category = "definition_type"
		}
		if !errors.As(err, &diag) || diag.Category != category {
			t.Fatal(mode, err)
		}
	}
	v, p := accumulationConfig(t)
	r := testResolver(t, v, p)
	for _, typ := range []string{"boolean", "sequence<int64>"} {
		_, err := r.consumeResult(&Node{Type: typ}, Binder{ID: "integer-result", Type: "int64"}, &Node{Type: "sequence<int64>"}, Origin{Kind: "internal_test"})
		var diag *Diagnostic
		if !errors.As(err, &diag) || diag.Category != "definition_binding" {
			t.Fatal(err)
		}
		_, err = r.library.bind(Realization{Kind: "composed", Definition: "integer-selection", Bindings: []Binding{{Formal: "items", Actual: "source"}, {Formal: "limit", Actual: "boundary"}}}, map[string]Reference{"source": {ID: "source", Type: "sequence<int64>"}, "boundary": {ID: "bad-result", Type: typ}})
		if !errors.As(err, &diag) || diag.Category != "definition_binding" {
			t.Fatal("ordinary scalar binding accepted", err)
		}
	}
	// Malformed internal contributions cannot evade runtime preflight on empty input.
	d := accumulationCompile(t, "count")
	d.Body.Items[1].Items[0].Items[0].Type = "boolean"
	x, err := Execute(d, accumulationInputs(d, []int64{}, 0), ExecutionOptions{StepBudget: 100, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_unsupported" || x.Steps != 0 {
		t.Fatal(x, err)
	}
}

func TestAccumulationMetadataAndNames(t *testing.T) {
	v, p := accumulationConfig(t)
	// Contribution is selected by metadata, not the word Count or a definition ID.
	for i := range v.Terms {
		if v.Terms[i].ID == "count-contribution" {
			v.Terms[i].Accumulation.Contribution = "current_value"
		}
	}
	d := sequenceCompile(t, accumulationSource(t, "count"), Context{Inputs: collectionContext().Inputs[:1]}, v, p)
	if *parameterExecute(t, d, accumulationInputs(d, []int64{4, 7}, 0), false).Integer != 11 {
		t.Fatal("count spelling selected runtime algorithm")
	}
}

func TestAccumulationOrdinaryDefinitionIdentityAndOwnership(t *testing.T) {
	v, p := accumulationConfig(t)
	for i := range v.Definitions {
		if v.Definitions[i].ID == "integer-sum" {
			v.Definitions[i].ID = "fresh-integer-definition"
			v.Definitions[i].Participants[0].ID = "renamed-sequence"
		}
	}
	r := testResolver(t, v, p)
	use := Origin{Kind: "internal_test", Path: "fresh-integer-definition-caller"}
	makeInstance := func() *Node {
		n, err := r.instantiate(Realization{Kind: "composed", Definition: "fresh-integer-definition", Bindings: []Binding{{Formal: "renamed-sequence", Actual: "source"}}}, map[string]Reference{"source": {ID: "input:input", Type: "sequence<int64>"}}, use)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	first, second := makeInstance(), makeInstance()
	if first.Items[0].ID == second.Items[0].ID || first.Items[0].Items[0].Binder.ID == second.Items[0].Items[0].Binder.ID {
		t.Fatal("scalar storage identity reused")
	}
	for _, n := range []*Node{first, second} {
		root := n.Items[0]
		create := root.Items[0]
		if create.Target != root.ID {
			t.Fatal("accumulator owner was not freshened")
		}
		visitNodes(root, func(n *Node) {
			if n.Kind == "checked_add_store" || n.Kind == "integer_value" || n.Kind == "return_integer" {
				if n.Origins[0].Path != "sum.txt" || len(n.Origins) < 2 {
					t.Fatal("missing definition/use provenance")
				}
			}
		})
		d := &Composition{Inputs: collectionContext().Inputs[:1], Body: n}
		x := parameterExecute(t, d, map[string]RuntimeValue{"input": RuntimeSequence([]int64{-5, 9})}, true)
		if x.Integer == nil || *x.Integer != 4 {
			t.Fatal(x)
		}
	}
	// Inputs/bound values cannot be updated as private accumulator storage.
	d := accumulationCompile(t, "conditional-count")
	d.Body.Items[1].Items[0].Then.Source = &Reference{ID: "input:threshold", Type: "int64"}
	x, err := Execute(d, conditionInputs([]int64{7}, 4), ExecutionOptions{StepBudget: 1000, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_state" || x.Integer != nil {
		t.Fatal("mutated immutable scalar", x, err)
	}
}
