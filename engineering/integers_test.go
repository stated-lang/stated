package engineering

import (
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

func integerConfig(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, _, p := config(t, "single")
	var c Context
	var v Vocabulary
	for _, x := range []struct {
		name string
		dst  any
	}{{"context.json", &c}, {"vocabulary.json", &v}} {
		b, e := os.ReadFile("../docs/checkpoints/checkpoint-10/" + x.name)
		if e != nil {
			t.Fatal(e)
		}
		if e = Decode(b, x.dst); e != nil {
			t.Fatal(e)
		}
	}
	if e := LoadDefinitionSources(&v, "../docs/checkpoints/checkpoint-10"); e != nil {
		t.Fatal(e)
	}
	return c, v, p
}
func integerSource(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("../docs/checkpoints/checkpoint-10/" + name + ".txt")
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func integerInputs(xs, reference []int64) map[string]RuntimeValue {
	return map[string]RuntimeValue{"input": RuntimeSequence(xs), "reference": RuntimeSequence(reference)}
}
func withThreshold(c Context) Context {
	c.Inputs = append(c.Inputs, Input{ID: "threshold", Forms: []string{"the threshold"}, Type: "int64"})
	return c
}
func countConcept(v *Vocabulary) *Term {
	for i := range v.Terms {
		if v.Terms[i].ID == "sequence-number" {
			return &v.Terms[i]
		}
	}
	panic("missing count fixture")
}

// Project actual operations by resolved static identities. No expected actions
// are obtained from the compiler; the expected lists below are independent.
func integerActions(t *testing.T, d *Composition, x Execution) []string {
	t.Helper()
	var root *Node
	if d.Body.Kind == "value_scope" {
		root = d.Body
	} else if d.Body.Kind == "definition_instance" {
		root = d.Body.Items[0]
	}
	if root == nil {
		t.Fatal("missing collection scope")
	}
	outer := root.Items[1].Binder.ID
	destination := root.Items[0].Store.ID
	definitions := map[string]*Node{}
	nestedStores := map[string]bool{}
	visitNodes(root, func(n *Node) {
		if n.Kind == "definition_instance" && n.Type != "boolean" {
			definitions[n.ID] = n
		}
		if n.Kind == "create_store" && n.Store.ID != destination {
			nestedStores[n.Store.ID] = true
		}
	})
	out := []string{}
	for _, e := range x.Trace {
		switch {
		case e.Kind == "visit" && e.SemanticID == outer:
			out = append(out, fmt.Sprintf("v%d:%d", *e.Position, *e.Value))
		case e.Kind == "definition_enter" && definitions[e.SemanticID] != nil:
			out = append(out, "start:"+e.Definition)
		case e.Kind == "accumulator_initialize":
			out = append(out, fmt.Sprintf("init:%d", *e.Value))
		case e.Kind == "accumulator_update":
			out = append(out, fmt.Sprintf("u:%d+%d=%d", *e.Prior, *e.Contribution, *e.Value))
		case e.Kind == "definition_return" && definitions[e.SemanticID] != nil:
			if e.ResultType == "int64" {
				out = append(out, fmt.Sprintf("return:%d", *e.Value))
			} else {
				out = append(out, fmt.Sprintf("sequence:%d", *e.Length))
			}
		case e.Kind == "result_bind" && e.ResultType == "int64":
			out = append(out, fmt.Sprintf("bind:%d", *e.Value))
		case e.Kind == "greater_than" && e.Left.Reference == outer:
			out = append(out, fmt.Sprintf("g:%d>%d:%t", e.Left.Value, e.Right.Value, *e.Result))
		case e.Kind == "insert" && e.Source == destination:
			out = append(out, fmt.Sprintf("insert:%d", *e.Value))
		case e.Kind == "insert" && nestedStores[e.Source]:
			out = append(out, fmt.Sprintf("collect:%d", *e.Value))
		}
	}
	return out
}

func TestIntegerOperandApprovedPointOfUse(t *testing.T) {
	for _, name := range []string{"count", "nested", "sum"} {
		t.Run(name, func(t *testing.T) {
			c, v, p := integerConfig(t)
			source := integerSource(t, name)
			suffix := "is greater than the number of values in the reference sequence"
			xs, reference := []int64{1, 3, 4, 5}, []int64{9, 9, 2}
			want := []int64{4, 5}
			operand := int64(3)
			invocations := 4
			if name == "nested" {
				suffix = "is greater than the number of values in the distinct values of the reference sequence"
				want = []int64{3, 4, 5}
				operand = 2
			}
			if name == "sum" {
				suffix = "is greater than the threshold and it is greater than the sum of values in the reference sequence"
				c = withThreshold(c)
				xs = []int64{1, 4, 7}
				reference = []int64{2, 3}
				want = []int64{7}
				operand = 5
				invocations = 1
			}
			if source != collectPrefix+suffix+".\n" {
				t.Fatal("changed approved wording")
			}
			d := sequenceCompile(t, source, c, v, p)
			in := integerInputs(xs, reference)
			if name == "sum" {
				in["threshold"] = RuntimeInt(4)
			}
			savedInput, savedReference := append([]int64{}, xs...), append([]int64{}, reference...)
			x := parameterExecute(t, d, in, true)
			if !reflect.DeepEqual(*x.Collection, want) {
				t.Fatal(*x.Collection)
			}
			expected := []string{}
			for i, value := range xs {
				expected = append(expected, fmt.Sprintf("v%d:%d", i, value))
				if name == "sum" {
					expected = append(expected, fmt.Sprintf("g:%d>4:%t", value, value > 4))
					if value <= 4 {
						continue
					}
				}
				if name == "nested" {
					expected = append(expected, "start:stable-integer-collection", "collect:9", "collect:2", "sequence:2")
				}
				if name == "sum" {
					expected = append(expected, "start:integer-sum", "init:0", "u:0+2=2", "u:2+3=5", "return:5", "bind:5")
				} else if name == "nested" {
					expected = append(expected, "start:integer-count", "init:0", "u:0+1=1", "u:1+1=2", "return:2", "bind:2")
				} else {
					expected = append(expected, "start:integer-count", "init:0", "u:0+1=1", "u:1+1=2", "u:2+1=3", "return:3", "bind:3")
				}
				expected = append(expected, fmt.Sprintf("g:%d>%d:%t", value, operand, value > operand))
				if value > operand {
					expected = append(expected, fmt.Sprintf("insert:%d", value))
				}
			}
			if got := integerActions(t, d, x); !reflect.DeepEqual(got, expected) {
				t.Fatal(got, expected)
			}
			expectedPositions := []int{0, 1, 2}
			if name == "nested" || name == "sum" {
				expectedPositions = []int{0, 1}
			}
			verifyOperandActivations(t, d, x, invocations, operand, name == "nested", expectedPositions)
			// The entire computed expression is below traversal, and below the second
			// conjunction child for sum, rather than around its enclosing collection.
			condition := d.Body.Items[1].Items[0].Test
			if name == "sum" {
				if condition.Kind != "and" {
					t.Fatal("lost conjunction")
				}
				condition = condition.Items[1]
			}
			if condition.Kind != "bind_result" {
				t.Fatal("operand was hoisted")
			}
			again := parameterExecute(t, d, in, true)
			quiet := parameterExecute(t, d, in, false)
			if !reflect.DeepEqual(x, again) || !reflect.DeepEqual(quiet.Collection, x.Collection) || x.Steps != quiet.Steps || len(quiet.Trace) != 0 {
				t.Fatal("repeat/trace dependency")
			}
			if len(*x.Collection) > 0 {
				(*x.Collection)[0] = 99
			}
			if !reflect.DeepEqual(xs, savedInput) || !reflect.DeepEqual(reference, savedReference) || !reflect.DeepEqual(*again.Collection, want) {
				t.Fatal("ownership")
			}
			in["input"] = RuntimeSequence([]int64{})
			empty := parameterExecute(t, d, in, true)
			if !reflect.DeepEqual(*empty.Collection, []int64{}) {
				t.Fatal(empty)
			}
			for _, e := range empty.Trace {
				if e.Kind == "definition_enter" {
					t.Fatal("empty traversal evaluated operand")
				}
			}
		})
	}
}

// Each comparison must use the integer from its own reached producer activation,
// with a fresh accumulator and matching local binder. Nested count traversal must
// read the sequence returned by the preceding distinct activation in that visit.
func verifyOperandActivations(t *testing.T, d *Composition, x Execution, want int, operand int64, nested bool, wantPositions []int) {
	t.Helper()
	integerDefs := map[string]bool{}
	integerBinders := map[string]bool{}
	countBinders := map[string]bool{}
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Type == "int64" {
			integerDefs[n.ID] = true
			visitNodes(n, func(child *Node) {
				if child.Kind == "traverse" {
					countBinders[child.Binder.ID] = true
				}
			})
		}
		if n.Kind == "bind_result" && n.Binder.Type == "int64" {
			integerBinders[n.Binder.ID] = true
		}
	})
	enters, returns, bindings, comparisons := 0, 0, 0, 0
	active := map[string]uint64{}
	seenActivations := map[uint64]bool{}
	seenAccumulators := map[uint64]bool{}
	seenSequences := map[uint64]bool{}
	var lastAccumulator, lastBinding, lastSequence TraceEvent
	positions := []int{}
	traversalActivations := map[uint64]bool{}
	for _, e := range x.Trace {
		if e.Kind == "result_bind" && e.ResultType == "sequence<int64>" {
			if seenSequences[e.SourceActivation] {
				t.Fatal("reused distinct result")
			}
			seenSequences[e.SourceActivation] = true
			lastSequence = e
		}
		if e.Kind == "definition_enter" && integerDefs[e.SemanticID] {
			if seenActivations[e.Activation] || enters != comparisons {
				t.Fatal("producer overlap or reuse")
			}
			seenActivations[e.Activation] = true
			active[e.SemanticID] = e.Activation
			enters++
			positions = []int{}
		}
		if e.Kind == "accumulator_initialize" {
			if seenAccumulators[e.Activation] || e.Value == nil || *e.Value != 0 {
				t.Fatal("accumulator reused")
			}
			seenAccumulators[e.Activation] = true
			lastAccumulator = e
		}
		if e.Kind == "visit" && countBinders[e.SemanticID] {
			positions = append(positions, *e.Position)
			traversalActivations[e.Activation] = true
			if nested && (e.Source != lastSequence.Source || e.SourceActivation != lastSequence.SourceActivation) {
				t.Fatal("count missed local distinct result")
			}
		}
		if e.Kind == "definition_return" && integerDefs[e.SemanticID] {
			if active[e.SemanticID] != e.Activation || e.Value == nil || *e.Value != operand {
				t.Fatal("wrong producer return")
			}
			returns++
			if !reflect.DeepEqual(positions, wantPositions) {
				t.Fatal("producer traversal positions", positions)
			}
		}
		if e.Kind == "result_bind" && integerBinders[e.SemanticID] {
			if returns != bindings+1 || e.Value == nil || *e.Value != operand || e.SourceActivation != lastAccumulator.Activation || e.Source != lastAccumulator.Source {
				t.Fatal("wrong integer binding provenance")
			}
			lastBinding = e
			bindings++
		}
		if e.Kind == "greater_than" && integerBinders[e.Right.Reference] {
			if e.Right.Reference != lastBinding.SemanticID || e.Right.Value != operand || e.Right.Source != lastBinding.Source || e.Right.SourceActivation != lastBinding.SourceActivation || bindings != comparisons+1 {
				t.Fatal("comparison used stale integer")
			}
			comparisons++
		}
	}
	if enters != want || returns != want || bindings != want || comparisons != want || len(traversalActivations) != want {
		t.Fatal(enters, returns, bindings, comparisons, traversalActivations)
	}
	if nested && len(seenSequences) != want {
		t.Fatal("distinct results shared")
	}
}

func TestIntegerOperandRepeatedUses(t *testing.T) {
	c, v, p := integerConfig(t)
	expr := "is greater than the number of values in the reference sequence"
	d := sequenceCompile(t, collectPrefix+expr+" and it "+expr+".", c, v, p)
	x := parameterExecute(t, d, integerInputs([]int64{1, 3, 4, 5}, []int64{9, 9, 2}), true)
	expected := []string{}
	for i, value := range []int64{1, 3, 4, 5} {
		expected = append(expected, fmt.Sprintf("v%d:%d", i, value))
		for j := 0; j < 2; j++ {
			expected = append(expected, "start:integer-count", "init:0", "u:0+1=1", "u:1+1=2", "u:2+1=3", "return:3", "bind:3", fmt.Sprintf("g:%d>3:%t", value, value > 3))
			if value <= 3 {
				break
			}
		}
		if value > 3 {
			expected = append(expected, fmt.Sprintf("insert:%d", value))
		}
	}
	if !reflect.DeepEqual(*x.Collection, []int64{4, 5}) || !reflect.DeepEqual(integerActions(t, d, x), expected) {
		t.Fatal(integerActions(t, d, x))
	}
	verifyOperandActivations(t, d, x, 6, 3, false, []int{0, 1, 2})
	ids := map[string]bool{}
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Type == "int64" {
			ids[n.ID] = true
		}
	})
	if len(ids) != 2 {
		t.Fatal("repeated textual expressions merged")
	}
}

func TestIntegerOperandOverflowAndBudget(t *testing.T) {
	c, v, p := integerConfig(t)
	c = withThreshold(c)
	d := sequenceCompile(t, integerSource(t, "sum"), c, v, p)
	for _, xs := range [][]int64{{1, 4}, {}, {1, 7}} {
		in := integerInputs(xs, []int64{math.MaxInt64, 1})
		in["threshold"] = RuntimeInt(4)
		for _, trace := range []bool{false, true} {
			x, err := Execute(d, in, ExecutionOptions{StepBudget: 10000, Trace: trace})
			if len(xs) == 2 && xs[1] == 7 {
				var diag *Diagnostic
				if !errors.As(err, &diag) || diag.Category != "execution_overflow" || x.Result != nil || x.Integer != nil || x.Collection != nil {
					t.Fatal(x, err)
				}
			} else if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{}) {
				t.Fatal(x, err)
			}
			entered, created, released := 0, 0, 0
			for _, e := range x.Trace {
				if e.Kind == "definition_enter" {
					entered++
				}
				if e.Kind == "accumulator_initialize" || e.Kind == "store_create" {
					created++
				}
				if e.Kind == "accumulator_release" || e.Kind == "store_release" {
					released++
				}
				if e.Kind == "insert" {
					t.Fatal("failing/skipped occurrence inserted")
				}
			}
			expected := 0
			if len(xs) == 2 && xs[1] == 7 {
				expected = 1
			}
			if trace && (entered != expected || created != released) {
				t.Fatal("evaluation boundary/cleanup", entered, created, released)
			}
		}
	}
	goodInputs := integerInputs([]int64{1, 4, 7}, []int64{2, 3})
	goodInputs["threshold"] = RuntimeInt(4)
	good := parameterExecute(t, d, goodInputs, true)
	budget := uint64(0)
	for _, e := range good.Trace {
		if e.Kind == "accumulator_update" {
			budget = e.Step - 1
			break
		}
	}
	for _, trace := range []bool{false, true} {
		x, err := Execute(d, goodInputs, ExecutionOptions{StepBudget: budget, Trace: trace})
		var diag *Diagnostic
		if !errors.As(err, &diag) || diag.Category != "execution_budget" || x.Result != nil || x.Integer != nil || x.Collection != nil {
			t.Fatal(x, err)
		}
		created, released := 0, 0
		for _, e := range x.Trace {
			if e.Kind == "accumulator_initialize" || e.Kind == "store_create" {
				created++
			}
			if e.Kind == "accumulator_release" || e.Kind == "store_release" {
				released++
			}
			if e.Kind == "insert" || e.Kind == "result_bind" {
				t.Fatal("consumer ran after failed operand")
			}
		}
		if created != released {
			t.Fatal("budget cleanup", created, released)
		}
	}
	if again := parameterExecute(t, d, goodInputs, true); !reflect.DeepEqual(good, again) {
		t.Fatal("error contamination")
	}
	// Deferred nested sequence production is inspected despite a false earlier atom.
	for i := range v.Terms {
		if v.Terms[i].Category == "lookup" {
			v.Terms[i].Realization = &Realization{Kind: "deferred"}
		}
	}
	s := collectPrefix + "is greater than the threshold and it is greater than the number of values in the distinct values of the reference sequence."
	deferred := sequenceCompile(t, s, c, v, p)
	in := integerInputs([]int64{1}, []int64{9, 9, 2})
	in["threshold"] = RuntimeInt(4)
	x, err := Execute(deferred, in, ExecutionOptions{StepBudget: 10000, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_deferred" || x.Steps != 0 || len(x.Trace) != 0 || x.Collection != nil || x.Integer != nil || x.Result != nil {
		t.Fatal(x, err)
	}
}

func TestIntegerOperandSourceBodyAndRenaming(t *testing.T) {
	for _, mode := range []string{"original", "body", "names"} {
		c, v, p := integerConfig(t)
		source := integerSource(t, "count")
		input := integerInputs([]int64{1, 3, 4, 5}, []int64{9, 9, 2})
		want := []int64{4, 5}
		operand := int64(3)
		contributions := []int64{1, 1, 1}
		if mode == "body" {
			v.Sources["../checkpoint-9/count.txt"] = v.Sources["../checkpoint-9/sum.txt"]
			want = []int64{}
			operand = 20
			contributions = []int64{9, 9, 2}
		}
		if mode == "names" {
			term := countConcept(&v)
			term.Canonical = "the cardinality of"
			term.Forms = []string{term.Canonical}
			term.Realization.Definition = "fresh-integer-identity"
			term.Realization.Bindings[0].Formal = "renamed-items"
			for i := range v.Definitions {
				if v.Definitions[i].ID == "integer-count" {
					v.Definitions[i].ID = "fresh-integer-identity"
					v.Definitions[i].Participants[0].ID = "renamed-items"
				}
			}
			source = strings.ReplaceAll(source, "the number of values in", term.Canonical)
			// Replace longer forms first, preserving unrelated grammar words.
			source = strings.ReplaceAll(source, "the reference sequence", "the comparison sequence")
			source = strings.ReplaceAll(source, "the input", "the supplied input")
			c.Inputs[0].Forms = []string{"the supplied input"}
			c.Inputs[1].Forms = []string{"the comparison sequence"}
			for i := range c.Inputs {
				old := c.Inputs[i].ID
				c.Inputs[i].ID = "renamed-" + old
				input[c.Inputs[i].ID] = input[old]
				delete(input, old)
			}
		}
		d := sequenceCompile(t, source, c, v, p)
		x := parameterExecute(t, d, input, true)
		if !reflect.DeepEqual(*x.Collection, want) {
			t.Fatal(mode, x)
		}
		gotOperands := []int64{}
		gotContributions := []int64{}
		for _, e := range x.Trace {
			if e.Kind == "definition_return" && e.ResultType == "int64" {
				gotOperands = append(gotOperands, *e.Value)
			}
			if e.Kind == "accumulator_update" {
				gotContributions = append(gotContributions, *e.Contribution)
			}
		}
		if !reflect.DeepEqual(gotOperands, []int64{operand, operand, operand, operand}) {
			t.Fatal(gotOperands)
		}
		verifyOperandActivations(t, d, x, 4, operand, false, []int{0, 1, 2})
		expected := []int64{}
		for i := 0; i < 4; i++ {
			expected = append(expected, contributions...)
		}
		if !reflect.DeepEqual(gotContributions, expected) {
			t.Fatal(gotContributions)
		}
		contributionKind := "integer_literal"
		if mode == "body" {
			contributionKind = "integer_value"
		}
		visitNodes(d.Body, func(n *Node) {
			if n.Kind == "checked_add_store" && n.Items[0].Kind != contributionKind {
				t.Fatal("body did not select contribution")
			}
		})
	}
}

func TestIntegerOperandNestedDefinition(t *testing.T) {
	_, v, p := integerConfig(t)
	v.Definitions = append(v.Definitions, Definition{ID: "computed-collection", Result: "sequence<int64>", BodyFile: "computed-body.txt", Participants: []Formal{{ID: "values", Forms: []string{"the input"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "reference-values", Forms: []string{"the reference sequence"}, Type: "sequence<int64>", Access: "read_only"}}})
	v.Sources["computed-body.txt"] = integerSource(t, "count")
	r := testResolver(t, v, p)
	use := Origin{Kind: "internal_test", Path: "nested-integer-operand"}
	instances := []*Node{}
	for i := 0; i < 2; i++ {
		n, e := r.instantiate(Realization{Kind: "composed", Definition: "computed-collection", Bindings: []Binding{{Formal: "values", Actual: "source"}, {Formal: "reference-values", Actual: "reference"}}}, map[string]Reference{"source": {ID: "input:actual", Type: "sequence<int64>"}, "reference": {ID: "input:comparison", Type: "sequence<int64>"}}, use)
		if e != nil {
			t.Fatal(e)
		}
		instances = append(instances, n)
	}
	seen := map[string]bool{}
	for _, n := range instances {
		visitNodes(n, func(child *Node) {
			for _, id := range []string{child.ID, func() string {
				if child.Binder != nil {
					return child.Binder.ID
				}
				return ""
			}()} {
				if id != "" {
					if seen[id] {
						t.Fatal("nested identities not fresh")
					}
					seen[id] = true
				}
			}
			if child.Kind == "traverse" && child.Source.Type == "sequence<int64>" {
				if child.Source.ID != "input:actual" && child.Source.ID != "input:comparison" {
					t.Fatal("formal not substituted", child.Source)
				}
			}
			if child.Kind == "bind_result" && child.Binder.Type == "int64" && (child.Origins[0].Path != "computed-body.txt" || len(child.Origins) < 2) {
				t.Fatal("binding provenance")
			}
		})
		d := &Composition{Inputs: []Input{{ID: "actual", Type: "sequence<int64>"}, {ID: "comparison", Type: "sequence<int64>"}}, Body: n}
		in := map[string]RuntimeValue{"actual": RuntimeSequence([]int64{1, 3, 4, 5}), "comparison": RuntimeSequence([]int64{9, 9, 2})}
		x := parameterExecute(t, d, in, true)
		if !reflect.DeepEqual(*x.Collection, []int64{4, 5}) {
			t.Fatal(x)
		}
		verifyOperandActivations(t, d, x, 4, 3, false, []int{0, 1, 2})
		if again := parameterExecute(t, d, in, true); !reflect.DeepEqual(x, again) {
			t.Fatal("nested state shared")
		}
	}
}

func TestIntegerOperandRejections(t *testing.T) {
	for _, tc := range []struct {
		name, category string
		edit           func(*Context, *Vocabulary, *string)
	}{
		{"unknown", "reference", func(c *Context, v *Vocabulary, s *string) {
			*s = strings.ReplaceAll(*s, "the number of values in", "the median of")
		}},
		{"missing operand", "reference", func(c *Context, v *Vocabulary, s *string) {
			*s = strings.ReplaceAll(*s, "in the reference sequence.", "in.")
		}},
		{"scalar operand", "type", func(c *Context, v *Vocabulary, s *string) {
			*c = withThreshold(*c)
			*s = strings.ReplaceAll(*s, "in the reference sequence.", "in the threshold.")
		}},
		{"boolean result", "definition_type", func(c *Context, v *Vocabulary, s *string) {
			countConcept(v).Realization.Definition = "integer-sequence-membership"
		}},
		{"sequence result", "definition_type", func(c *Context, v *Vocabulary, s *string) {
			countConcept(v).Realization.Definition = "integer-sequence-copy"
		}},
		{"invalid binding", "definition_binding", func(c *Context, v *Vocabulary, s *string) { countConcept(v).Realization.Bindings[0].Actual = "unknown" }},
		{"missing binding", "definition_binding", func(c *Context, v *Vocabulary, s *string) { countConcept(v).Realization.Bindings = nil }},
		{"duplicate binding", "definition_binding", func(c *Context, v *Vocabulary, s *string) {
			term := countConcept(v)
			term.Realization.Bindings = append(term.Realization.Bindings, term.Realization.Bindings[0])
		}},
		{"no realization", "metadata", func(c *Context, v *Vocabulary, s *string) { countConcept(v).Realization = nil }},
		{"arithmetic", "syntax", func(c *Context, v *Vocabulary, s *string) {
			*s = strings.ReplaceAll(*s, "in the reference sequence.", "in the reference sequence plus the input.")
		}},
		{"trailing", "syntax", func(c *Context, v *Vocabulary, s *string) { *s += " Surprise." }},
		{"ambiguous type cannot select", "reference", func(c *Context, v *Vocabulary, s *string) {
			c.Inputs = append(c.Inputs, Input{ID: "ambiguous", Forms: []string{"the number of values in"}, Type: "boolean"})
		}},
		{"cycle", "definition_cycle", func(c *Context, v *Vocabulary, s *string) {
			v.Sources["../checkpoint-9/count.txt"] = "Count the input values in encounter order. Include each value only when it is greater than the number of values in the input."
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := integerConfig(t)
			s := integerSource(t, "count")
			tc.edit(&c, &v, &s)
			_, e := Compile(s, c, v, p)
			var diag *Diagnostic
			if !errors.As(e, &diag) || diag.Category != tc.category {
				t.Fatal(e)
			}
			if tc.category == "reference" || tc.category == "syntax" || tc.category == "type" {
				if diag.At.Span == nil {
					t.Fatal("missing local source diagnostic")
				}
				expected := map[string]string{"unknown": "the", "missing operand": ".", "scalar operand": "the threshold", "arithmetic": "plus", "trailing": "Surprise", "ambiguous type cannot select": "the"}[tc.name]
				if expected != "" && s[diag.At.Span.Start:diag.At.Span.End] != expected {
					t.Fatal("nonlocal diagnostic", diag)
				}
			}
		})
	}
}

func TestIntegerOperandInclusionAndOuterSequencePlacement(t *testing.T) {
	c, v, p := integerConfig(t)
	// Outcome-level sequence producers still finish once; local integer operands
	// remain inside the aggregation's condition. They cannot steal pending bindings.
	s := "Count a copy of the input in encounter order. Include each value only when it is greater than the number of values in the distinct values of the reference sequence."
	d := sequenceCompile(t, s, c, v, p)
	x := parameterExecute(t, d, integerInputs([]int64{1, 3, 4, 5}, []int64{9, 9, 2}), true)
	if x.Integer == nil || *x.Integer != 3 {
		t.Fatal(x)
	}
	copyReturns, distinctReturns, countReturns := 0, 0, 0
	for _, e := range x.Trace {
		if e.Kind == "definition_return" {
			switch e.Definition {
			case "integer-sequence-copy":
				copyReturns++
			case "stable-integer-collection":
				if copyReturns != 1 {
					t.Fatal("outer producer placement")
				}
				distinctReturns++
			case "integer-count":
				countReturns++
			}
		}
	}
	if copyReturns != 1 || distinctReturns != 4 || countReturns != 4 {
		t.Fatal(copyReturns, distinctReturns, countReturns)
	}
	// Other scalar sites deliberately retain their reference-only syntax.
	_, e := Compile("Collect the values above the number of values in the reference sequence in the input in encounter order into a fresh sequence. Retain every occurrence.", c, v, p)
	if e == nil {
		t.Fatal("expanded unrelated scalar position")
	}
}

func TestIntegerOperandSkippedUnsupportedPreflight(t *testing.T) {
	c, v, p := integerConfig(t)
	c = withThreshold(c)
	d := sequenceCompile(t, integerSource(t, "sum"), c, v, p)
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "create_accumulator" {
			n.Kind = "unsupported_operation"
		}
	})
	in := integerInputs([]int64{1}, []int64{2, 3})
	in["threshold"] = RuntimeInt(4)
	x, err := Execute(d, in, ExecutionOptions{StepBudget: 1000, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_unsupported" || x.Steps != 0 || len(x.Trace) != 0 || x.Result != nil || x.Collection != nil || x.Integer != nil {
		t.Fatal(x, err)
	}
}
