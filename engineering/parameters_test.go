package engineering

import (
	"errors"
	"math"
	"math/rand"
	"os"
	"reflect"
	"strings"
	"testing"
)

func parameterConfig(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, _, p := config(t, "single")
	var c Context
	var v Vocabulary
	for _, x := range []struct {
		name string
		dst  any
	}{{"context.json", &c}, {"vocabulary.json", &v}} {
		b, err := os.ReadFile("../docs/checkpoints/checkpoint-7/" + x.name)
		if err != nil {
			t.Fatal(err)
		}
		if err = Decode(b, x.dst); err != nil {
			t.Fatal(err)
		}
	}
	if err := LoadDefinitionSources(&v, "../docs/checkpoints/checkpoint-7"); err != nil {
		t.Fatal(err)
	}
	return c, v, p
}
func parameterSource(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("../docs/checkpoints/checkpoint-7/" + name + ".txt")
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func parameterInputs(xs []int64, threshold, candidate int64) map[string]RuntimeValue {
	in := sequenceInputs(xs, candidate)
	in["threshold"] = RuntimeInt(threshold)
	return in
}
func parameterExecute(t *testing.T, d *Composition, in map[string]RuntimeValue, trace bool) Execution {
	t.Helper()
	x, e := Execute(d, in, ExecutionOptions{StepBudget: 100000, Trace: trace})
	if e != nil {
		t.Fatal(e)
	}
	return x
}
func parameterTerm(v *Vocabulary) *Term {
	for i := range v.Terms {
		if v.Terms[i].ID == "values-above" {
			return &v.Terms[i]
		}
	}
	panic("missing fixture")
}
func collectionContext() Context {
	return Context{Inputs: []Input{{ID: "input", Forms: []string{"the input"}, Type: "sequence<int64>"}, {ID: "threshold", Forms: []string{"the threshold"}, Type: "int64"}}}
}

// The expected occurrence decisions below are specified independently of the compiler.
func TestParameterizedCollectionFirstCheck(t *testing.T) {
	_, v, p := parameterConfig(t)
	source := parameterSource(t, "collection")
	if source != "Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold.\n" {
		t.Fatal("changed approved body")
	}
	d := sequenceCompile(t, source, collectionContext(), v, p)
	xs := []int64{4, 7, 4, 8, 7}
	for _, tc := range []struct {
		threshold int64
		want      []int64
		decisions []bool
	}{{4, []int64{7, 8, 7}, []bool{false, true, false, true, true}}, {7, []int64{8}, []bool{false, false, false, true, false}}, {8, []int64{}, []bool{false, false, false, false, false}}} {
		in := map[string]RuntimeValue{"input": RuntimeSequence(xs), "threshold": RuntimeInt(tc.threshold)}
		x := parameterExecute(t, d, in, true)
		if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatal(x)
		}
		comparison := d.Body.Items[1].Items[0].Test
		if comparison.Kind != "greater_than" || d.Body.Items[1].Items[0].Then.Kind != "insert" {
			t.Fatal("comparison must control true-path insertion")
		}
		position, inserted := 0, 0
		pending := false
		created := false
		activations := map[uint64]bool{}
		for _, e := range x.Trace {
			switch e.Kind {
			case "store_create":
				created = true
			case "greater_than":
				if !created || pending || position >= 5 || e.Left.Reference != comparison.Left.ID || e.Right.Reference != comparison.Right.ID || e.Right.Value != tc.threshold || e.Left.Position == nil || *e.Left.Position != position || e.Left.Value != xs[position] || *e.Result != tc.decisions[position] || activations[e.Activation] {
					t.Fatalf("bad comparison: %+v", e)
				}
				activations[e.Activation] = true
				pending = *e.Result
				position++
			case "insert":
				if !pending || *e.Value != tc.want[inserted] || *e.Position != inserted {
					t.Fatalf("insertion without true comparison: %+v", e)
				}
				pending = false
				inserted++
			case "stop":
				t.Fatal("production stopped early")
			}
		}
		if position != 5 || inserted != len(tc.want) || pending {
			t.Fatal(position, inserted, pending)
		}
		if again := parameterExecute(t, d, in, true); !reflect.DeepEqual(x, again) {
			t.Fatal("repeat differs")
		}
		quiet := parameterExecute(t, d, in, false)
		if !reflect.DeepEqual(x.Collection, quiet.Collection) || x.Steps != quiet.Steps || len(quiet.Trace) != 0 {
			t.Fatal("trace changes execution")
		}
		if !reflect.DeepEqual(xs, []int64{4, 7, 4, 8, 7}) || in["threshold"].integer != tc.threshold {
			t.Fatal("input mutation")
		}
		if len(*x.Collection) > 0 {
			(*x.Collection)[0] = 99
			next := parameterExecute(t, d, in, false)
			if !reflect.DeepEqual(*next.Collection, tc.want) {
				t.Fatal("returned storage aliases")
			}
		}
	}
}

func TestParameterizedPublicComposition(t *testing.T) {
	c, v, p := parameterConfig(t)
	for _, name := range []string{"application", "nested"} {
		source := parameterSource(t, name)
		operand := "the input sequence"
		producerCount := 1
		if name == "nested" {
			operand = "a copy of the input sequence"
			producerCount = 2
		}
		if source != "Determine whether the candidate belongs to the values above the threshold in "+operand+" by searching those values in encounter order for a value equal to the candidate. Stop at the first matching value.\n" {
			t.Fatal("approved description changed")
		}
		d := sequenceCompile(t, source, c, v, p)
		producers := sequenceProducers(d)
		if len(producers) != producerCount {
			t.Fatal("producer duplication")
		}
		final := finalSequenceSearch(t, d)
		for _, tc := range []struct {
			xs        []int64
			candidate int64
			want      bool
			compared  []int64
		}{{[]int64{4, 7, 4, 8, 7}, 99, false, []int64{7, 8, 7}}, {[]int64{4, 7, 4, 8, 7}, 7, true, []int64{7}}, {[]int64{}, 99, false, []int64{}}} {
			in := parameterInputs(tc.xs, 4, tc.candidate)
			x := parameterExecute(t, d, in, true)
			if x.Result == nil || *x.Result != tc.want || !reflect.DeepEqual(comparedBy(x, final.Binder.ID), tc.compared) {
				t.Fatal(x.Result, comparedBy(x, final.Binder.ID))
			}
			enters, returns, binds := 0, 0, 0
			comparisons := 0
			searching := false
			var bound TraceEvent
			created, released := 0, 0
			copyVisits := 0
			defs := map[string]uint64{}
			returned := map[string]bool{}
			var priorBind TraceEvent
			for _, e := range x.Trace {
				switch e.Kind {
				case "store_create":
					created++
				case "store_release":
					released++
				case "visit":
					if name == "nested" && e.Source == "input:input" {
						if e.Position == nil || *e.Position != copyVisits || *e.Value != tc.xs[copyVisits] {
							t.Fatal("copy traversal order")
						}
						copyVisits++
					}
				case "definition_enter":
					if enters != returns {
						t.Fatal("producer overlap")
					}
					enters++
					defs[e.SemanticID] = e.Activation
					if name == "nested" && enters == 1 && e.Definition != "integer-sequence-copy" {
						t.Fatal("copy not first")
					}
					if enters == producerCount && e.Definition != "integer-selection" {
						t.Fatal("selection not last")
					}
				case "definition_return":
					if defs[e.SemanticID] != e.Activation || returned[e.SemanticID] {
						t.Fatal("incorrect producer activation")
					}
					returned[e.SemanticID] = true
					wantLength := 3
					if e.Definition == "integer-sequence-copy" {
						wantLength = 5
					}
					if len(tc.xs) == 0 {
						wantLength = 0
					}
					if e.Length == nil || *e.Length != wantLength || released != created {
						t.Fatal("incomplete producer return/cleanup")
					}
					returns++
				case "result_bind":
					if returns != binds+1 {
						t.Fatal("bind before return")
					}
					binds++
					bound = e
					if binds == 1 {
						priorBind = e
					}
				case "greater_than":
					if searching || e.Left.Position == nil || *e.Left.Position != comparisons || e.Left.Value != tc.xs[comparisons] || e.Right.Reference != "input:threshold" || e.Right.Value != 4 {
						t.Fatalf("bad selection comparison %+v", e)
					}
					if name == "nested" && (e.Left.Source != priorBind.Source || e.Left.SourceActivation != priorBind.SourceActivation) {
						t.Fatal("selection did not read completed copy")
					}
					comparisons++
				case "search_enter":
					if e.SemanticID == "check" {
						if returns != producerCount || binds != producerCount || comparisons != len(tc.xs) {
							t.Fatal("consumer began before complete construction")
						}
						searching = true
					}
				case "equality":
					if !searching || e.Left.Reference != final.Binder.ID || e.Left.Source != bound.Source || e.Left.SourceActivation != bound.SourceActivation {
						t.Fatal("final comparison identity/activation mismatch")
					}
				}
			}
			if name == "nested" && copyVisits != len(tc.xs) {
				t.Fatal("copy missed occurrences")
			}
			if enters != producerCount || returns != producerCount || !searching {
				t.Fatal("missing producer even on empty")
			}
			if again := parameterExecute(t, d, in, true); !reflect.DeepEqual(x, again) {
				t.Fatal("repeat differs")
			}
			quiet := parameterExecute(t, d, in, false)
			if *quiet.Result != tc.want || quiet.Steps != x.Steps || len(quiet.Trace) != 0 {
				t.Fatal("trace dependence")
			}
		}
	}
}

func TestParameterizedExtremesAndSeededOracle(t *testing.T) {
	_, v, p := parameterConfig(t)
	d := sequenceCompile(t, parameterSource(t, "collection"), collectionContext(), v, p)
	cases := []struct {
		xs        []int64
		threshold int64
		want      []int64
	}{
		{[]int64{math.MinInt64, math.MaxInt64, 0, math.MinInt64}, math.MinInt64, []int64{math.MaxInt64, 0}},
		{[]int64{math.MinInt64, math.MaxInt64, 0, math.MaxInt64}, math.MaxInt64, []int64{}},
		{[]int64{math.MinInt64, math.MaxInt64, 0, -1, 1}, 0, []int64{math.MaxInt64, 1}},
		{[]int64{}, 4, []int64{}},
	}
	rng := rand.New(rand.NewSource(20260907))
	for i := 0; i < 40; i++ {
		xs := make([]int64, rng.Intn(12))
		threshold := int64(rng.Intn(9) - 4)
		want := []int64{}
		for j := range xs {
			xs[j] = int64(rng.Intn(11) - 5)
			if xs[j] > threshold {
				want = append(want, xs[j])
			}
		}
		cases = append(cases, struct {
			xs        []int64
			threshold int64
			want      []int64
		}{xs, threshold, want})
	}
	for _, tc := range cases {
		saved := append([]int64{}, tc.xs...)
		x := parameterExecute(t, d, map[string]RuntimeValue{"input": RuntimeSequence(tc.xs), "threshold": RuntimeInt(tc.threshold)}, true)
		if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) || !reflect.DeepEqual(tc.xs, saved) {
			t.Fatal(tc, x)
		}
		count := 0
		for _, e := range x.Trace {
			if e.Kind == "greater_than" {
				if *e.Result != (tc.xs[count] > tc.threshold) || e.Right.Value != tc.threshold {
					t.Fatal(e)
				}
				count++
			}
		}
		if count != len(tc.xs) {
			t.Fatal("missed occurrences")
		}
	}
}

func TestParameterizedRenamingAndBodyReplacement(t *testing.T) {
	for _, mode := range []string{"context", "formals", "body"} {
		t.Run(mode, func(t *testing.T) {
			c, v, p := parameterConfig(t)
			source := parameterSource(t, "application")
			inputs := parameterInputs([]int64{4, 7, 4, 8, 7}, 4, 99)
			want := []int64{7, 8, 7}
			switch mode {
			case "context":
				for i := range c.Inputs {
					in := &c.Inputs[i]
					old := in.ID
					in.ID = "renamed-" + old
					form := "the supplied " + old
					source = strings.ReplaceAll(source, in.Forms[0], form)
					in.Forms = []string{form}
					inputs[in.ID] = inputs[old]
					delete(inputs, old)
				}
			case "formals":
				for i := range v.Definitions {
					d := &v.Definitions[i]
					if d.ID != "integer-selection" {
						continue
					}
					d.ID = "new-selection-identity"
					for j := range d.Participants {
						d.Participants[j].ID = "renamed-" + d.Participants[j].ID
					}
					d.Participants[0], d.Participants[1] = d.Participants[1], d.Participants[0]
				}
				term := parameterTerm(&v)
				term.Realization.Definition = "new-selection-identity"
				for i := range term.Realization.Bindings {
					term.Realization.Bindings[i].Formal = "renamed-" + term.Realization.Bindings[i].Formal
				}
				term.Realization.Bindings[0], term.Realization.Bindings[1] = term.Realization.Bindings[1], term.Realization.Bindings[0]
				term.Participants[0], term.Participants[2] = term.Participants[2], term.Participants[0]
			case "body":
				v.Sources["collection.txt"] = "Collect the input values in encounter order into a fresh sequence. Retain every occurrence."
				want = []int64{4, 7, 4, 8, 7}
			}
			d := sequenceCompile(t, source, c, v, p)
			x := parameterExecute(t, d, inputs, true)
			if *x.Result || !reflect.DeepEqual(comparedBy(x, finalSequenceSearch(t, d).Binder.ID), want) {
				t.Fatal(x)
			}
			if mode == "body" {
				for _, e := range x.Trace {
					if e.Kind == "greater_than" {
						t.Fatal("body replacement retained hidden selection")
					}
				}
			}
		})
	}
}

func forwardingTerm(v *Vocabulary) {
	term := *parameterTerm(v)
	term.ID = "forwarded-values"
	term.Canonical = "the forwarded values above"
	term.Forms = []string{term.Canonical}
	term.ResultForms = []string{"that forwarded sequence"}
	term.Realization = &Realization{Kind: "composed", Definition: "forwarding-collection", Bindings: []Binding{{Formal: "limit", Actual: "parameter"}, {Formal: "items", Actual: "source"}}}
	v.Terms = append(v.Terms, term)
}
func TestParameterizedForwardingAndDistinctActuals(t *testing.T) {
	for _, rename := range []bool{false, true} {
		c, v, p := parameterConfig(t)
		wrapper := parameterSource(t, "wrapper")
		if wrapper != "Collect the values above the threshold in the input values in encounter order into a fresh sequence. Retain every occurrence.\n" {
			t.Fatal("wrapper wording changed")
		}
		// Public compilation of the wrapper body, in its signature's declared context.
		wc := collectionContext()
		wc.Inputs[0].Forms = []string{"the input values"}
		direct := sequenceCompile(t, wrapper, wc, v, p)
		x := parameterExecute(t, direct, map[string]RuntimeValue{"input": RuntimeSequence([]int64{4, 7, 4, 8, 7}), "threshold": RuntimeInt(4)}, true)
		if !reflect.DeepEqual(*x.Collection, []int64{7, 8, 7}) {
			t.Fatal(x)
		}
		forwardingTerm(&v)
		if rename {
			for i := range v.Definitions {
				d := &v.Definitions[i]
				if d.ID == "integer-selection" || d.ID == "forwarding-collection" {
					for j := range d.Participants {
						d.Participants[j].ID = "fresh-" + d.Participants[j].ID
					}
					d.Participants[0], d.Participants[1] = d.Participants[1], d.Participants[0]
				}
			}
			for i := range v.Terms {
				term := &v.Terms[i]
				if term.ID == "values-above" || term.ID == "forwarded-values" {
					for j := range term.Realization.Bindings {
						term.Realization.Bindings[j].Formal = "fresh-" + term.Realization.Bindings[j].Formal
					}
				}
			}
		}
		c.Inputs = c.Inputs[:2]
		c.Inputs = append(c.Inputs, Input{ID: "low", Forms: []string{"the lower bound"}, Type: "int64"}, Input{ID: "high", Forms: []string{"the upper bound"}, Type: "int64"})
		// Binding probe only: the declared shared-value outcome and candidate-membership
		// strategy differ. Its overall result does not establish outcome conformance.
		source := "Determine whether the forwarded values above the lower bound in the input sequence and the forwarded values above the upper bound in the input sequence share a value by searching the input sequence in encounter order for a value equal to the candidate. Stop at the first matching value."
		d := sequenceCompile(t, source, c, v, p)
		producers := sequenceProducers(d)
		if len(producers) != 4 {
			t.Fatal(len(producers))
		}
		actuals := []string{}
		ids := map[string]bool{}
		for _, n := range producers {
			if ids[n.ID] {
				t.Fatal("unfresh instance")
			}
			ids[n.ID] = true
			for _, b := range n.Instance.Bindings {
				if b.Actual.Type == "int64" {
					actuals = append(actuals, b.Actual.ID)
				}
			}
		}
		if !reflect.DeepEqual(actuals, []string{"input:low", "input:low", "input:high", "input:high"}) {
			t.Fatal(actuals)
		}
		in := sequenceInputs([]int64{4, 7, 4, 8, 7}, 99)
		in["low"] = RuntimeInt(4)
		in["high"] = RuntimeInt(7)
		x = parameterExecute(t, d, in, true)
		inserted := map[string][]int64{}
		operands := map[string][]int64{}
		returns := []int{}
		active := map[string]uint64{}
		for _, e := range x.Trace {
			if e.Kind == "definition_enter" {
				active[e.SemanticID] = e.Activation
			}
			if e.Kind == "insert" {
				inserted[e.Source] = append(inserted[e.Source], *e.Value)
			}
			if e.Kind == "greater_than" {
				operands[e.Right.Reference] = append(operands[e.Right.Reference], e.Right.Value)
			}
			if e.Kind == "definition_return" {
				if active[e.SemanticID] != e.Activation {
					t.Fatal("activation mismatch")
				}
				returns = append(returns, *e.Length)
			}
		}
		for i, producer := range producers {
			var store string
			// The wrapper has a nested producer before its own value scope.
			visitNodes(producer.Items[0], func(n *Node) {
				if n.Kind == "create_store" && strings.HasPrefix(n.Store.ID, producer.ID+"/") && strings.Count(strings.TrimPrefix(n.Store.ID, producer.ID+"/"), "/") == 0 {
					store = n.Store.ID
				}
			})
			want := []int64{7, 8, 7}
			if i >= 2 {
				want = []int64{8}
			}
			if !reflect.DeepEqual(inserted[store], want) {
				t.Fatal("forwarded result contents", producer.ID, store, inserted)
			}
		}
		if !reflect.DeepEqual(operands["input:low"], []int64{4, 4, 4, 4, 4}) || !reflect.DeepEqual(operands["input:high"], []int64{7, 7, 7, 7, 7}) || !reflect.DeepEqual(returns, []int{3, 3, 1, 1}) {
			t.Fatal(operands, returns)
		}
	}
}

func TestParameterizedRejections(t *testing.T) {
	for _, tc := range []struct {
		name, category string
		edit           func(*Context, *Vocabulary, *string)
	}{
		{"missing scalar", "reference", func(c *Context, v *Vocabulary, s *string) {
			*s = strings.ReplaceAll(*s, "above the threshold in", "above in")
		}},
		{"missing sequence", "reference", func(c *Context, v *Vocabulary, s *string) {
			*s = strings.ReplaceAll(*s, "in the input sequence by", "in by")
		}},
		{"scalar type", "type", func(c *Context, v *Vocabulary, s *string) {
			*s = strings.ReplaceAll(*s, "above the threshold in", "above the input sequence in")
		}},
		{"sequence type", "type", func(c *Context, v *Vocabulary, s *string) {
			*s = strings.ReplaceAll(*s, "in the input sequence by", "in the threshold by")
		}},
		{"missing binding", "definition_binding", func(c *Context, v *Vocabulary, s *string) {
			parameterTerm(v).Realization.Bindings = parameterTerm(v).Realization.Bindings[:1]
		}},
		{"duplicate binding", "definition_binding", func(c *Context, v *Vocabulary, s *string) {
			x := parameterTerm(v).Realization
			x.Bindings = append(x.Bindings, x.Bindings[0])
		}},
		{"invalid role", "definition_binding", func(c *Context, v *Vocabulary, s *string) {
			parameterTerm(v).Realization.Bindings[0].Actual = "threshold"
		}},
		{"wrong role type", "definition_binding", func(c *Context, v *Vocabulary, s *string) { parameterTerm(v).Realization.Bindings[0].Actual = "source" }},
		{"unknown formal", "definition_binding", func(c *Context, v *Vocabulary, s *string) {
			parameterTerm(v).Realization.Bindings[0].Formal = "unknown"
		}},
		{"condition phrase collision", "metadata", func(c *Context, v *Vocabulary, s *string) {
			for i := range v.Terms {
				if v.Terms[i].Category == "integer_relation" {
					v.Terms[i].Canonical = "is absent"
					v.Terms[i].Forms = []string{"is absent"}
				}
			}
		}},
		{"invalid frame", "metadata", func(c *Context, v *Vocabulary, s *string) { parameterTerm(v).Participants[0].Name = "threshold" }},
		{"unresolved reference", "reference", func(c *Context, v *Vocabulary, s *string) {
			*s = strings.ReplaceAll(*s, "searching those values", "searching that copy")
		}},
		{"ambiguous shared reference", "reference", func(c *Context, v *Vocabulary, s *string) {
			*s = "Determine whether the distinct values of the input sequence and the values above the threshold in the input sequence share a value by searching those values in encounter order for a value equal to the candidate. Stop at the first matching value."
		}},
		{"trailing", "syntax", func(c *Context, v *Vocabulary, s *string) { *s += " Surprise." }},
		{"retention scalar type", "type", func(c *Context, v *Vocabulary, s *string) {
			v.Sources["collection.txt"] = strings.ReplaceAll(v.Sources["collection.txt"], "greater than the threshold", "greater than the input")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := parameterConfig(t)
			s := parameterSource(t, "application")
			tc.edit(&c, &v, &s)
			_, e := Compile(s, c, v, p)
			var diag *Diagnostic
			if !errors.As(e, &diag) || diag.Category != tc.category {
				t.Fatal(e)
			}
			if tc.name == "ambiguous shared reference" && (len(diag.Candidates) != 2 || diag.Candidates[0].ID == diag.Candidates[1].ID) {
				t.Fatal(diag)
			}
		})
	}
}

func TestParameterizedBudgetAndDeferred(t *testing.T) {
	c, v, p := parameterConfig(t)
	for _, name := range []string{"application", "nested"} {
		d := sequenceCompile(t, parameterSource(t, name), c, v, p)
		in := parameterInputs([]int64{4, 7, 4, 8, 7}, 4, 99)
		good := parameterExecute(t, d, in, true)
		budget := uint64(0)
		for _, e := range good.Trace {
			if e.Kind == "greater_than" {
				budget = e.Step
				break
			}
		}
		for _, trace := range []bool{false, true} {
			x, e := Execute(d, in, ExecutionOptions{StepBudget: budget, Trace: trace})
			var diag *Diagnostic
			if !errors.As(e, &diag) || diag.Category != "execution_budget" || x.Result != nil || x.Collection != nil || x.Steps != budget {
				t.Fatal(x, e)
			}
			created, released := 0, 0
			for _, event := range x.Trace {
				if event.Kind == "search_enter" && event.SemanticID == "check" {
					t.Fatal("consumer ran")
				}
				if event.Kind == "store_create" {
					created++
				}
				if event.Kind == "store_release" {
					released++
				}
			}
			if created != released {
				t.Fatal("leaked store")
			}
		}
		if again := parameterExecute(t, d, in, true); !reflect.DeepEqual(good, again) {
			t.Fatal("failure contaminated next run")
		}
	}
	// Put a deferred membership body under the same selection signature. Preflight
	// must inspect it even for empty input and before any producer action.
	v.Sources["collection.txt"] = v.Sources["../checkpoint-5/conditional.txt"]
	for i := range v.Terms {
		if v.Terms[i].Category == "lookup" {
			v.Terms[i].Realization = &Realization{Kind: "deferred"}
		}
	}
	d := sequenceCompile(t, parameterSource(t, "nested"), c, v, p)
	x, e := Execute(d, parameterInputs([]int64{}, 4, 99), ExecutionOptions{StepBudget: 1000, Trace: true})
	var diag *Diagnostic
	if !errors.As(e, &diag) || diag.Category != "execution_deferred" || x.Steps != 0 || len(x.Trace) != 0 || x.Result != nil || x.Collection != nil {
		t.Fatal(x, e)
	}
}
