package engineering

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"reflect"
	"testing"
)

const collectPrefix = "Collect the input values in encounter order into a fresh sequence. Retain each value only when it "
const aboveCondition = "is greater than the threshold"
const absentCondition = "is absent from the collected sequence, using linear search"

func conditionSource(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("../docs/checkpoints/checkpoint-8/" + name + ".txt")
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func conditionCompile(t *testing.T, source string, c Context) *Composition {
	t.Helper()
	_, v, p := parameterConfig(t)
	return sequenceCompile(t, source, c, v, p)
}
func conditionInputs(xs []int64, threshold int64) map[string]RuntimeValue {
	return map[string]RuntimeValue{"input": RuntimeSequence(xs), "threshold": RuntimeInt(threshold)}
}
func conditionScope(t *testing.T, d *Composition) *Node {
	t.Helper()
	var scope *Node
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "value_scope" {
			if scope != nil {
				t.Fatal("expected one collection scope")
			}
			scope = n
		}
	})
	if scope == nil {
		t.Fatal("no collection")
	}
	return scope
}

// Project actual actions using resolved outer binder, store, and membership
// instance identities. Empty membership queries are visible as definition entry.
// This does not derive an expected sequence from the compiled condition tree.
func conditionActions(t *testing.T, d *Composition, x Execution) []string {
	t.Helper()
	scope := conditionScope(t, d)
	outer := scope.Items[1].Binder.ID
	store := scope.Items[0].Store.ID
	queries := map[string]int{}
	eqRefs := map[string]bool{}
	count := 0
	visitNodes(scope, func(n *Node) {
		if n.Kind == "definition_instance" && n.Type == "boolean" {
			count++
			queries[n.ID] = count
		}
		if n.Kind == "equality" {
			eqRefs[n.Left.ID] = true
		}
	})
	actions := []string{}
	current := int64(0)
	active := map[string]uint64{}
	seen := map[uint64]bool{}
	for _, e := range x.Trace {
		switch {
		case e.Kind == "visit" && e.SemanticID == outer:
			current = *e.Value
			actions = append(actions, fmt.Sprintf("v%d:%d", *e.Position, current))
		case e.Kind == "greater_than" && e.Left.Reference == outer:
			actions = append(actions, fmt.Sprintf("g%d>%d:%t", e.Left.Value, e.Right.Value, *e.Result))
		case e.Kind == "definition_enter" && queries[e.SemanticID] != 0:
			if seen[e.Activation] {
				t.Fatal("reused definition activation")
			}
			seen[e.Activation] = true
			active[e.SemanticID] = e.Activation
			actions = append(actions, fmt.Sprintf("q%d:%d", queries[e.SemanticID], current))
		case e.Kind == "definition_return" && queries[e.SemanticID] != 0:
			if active[e.SemanticID] != e.Activation {
				t.Fatal("return activation mismatch")
			}
			delete(active, e.SemanticID)
			if e.Result != nil {
				actions = append(actions, fmt.Sprintf("m%d:%t", queries[e.SemanticID], *e.Result))
			}
		case e.Kind == "equality" && eqRefs[e.Left.Reference]:
			actions = append(actions, fmt.Sprintf("e%d=%d:%t", e.Left.Value, e.Right.Value, *e.Result))
		case e.Kind == "insert" && e.Source == store:
			if len(active) != 0 {
				t.Fatal("insert during query")
			}
			actions = append(actions, fmt.Sprintf("i%d", *e.Value))
		}
	}
	return actions
}

var comparisonFirstActions = []string{
	"v0:4", "g4>4:false",
	"v1:7", "g7>4:true", "q1:7", "m1:false", "i7",
	"v2:4", "g4>4:false",
	"v3:8", "g8>4:true", "q1:8", "e7=8:false", "m1:false", "i8",
	"v4:7", "g7>4:true", "q1:7", "e7=7:true", "m1:true",
}
var membershipFirstActions = []string{
	"v0:4", "q1:4", "m1:false", "g4>4:false",
	"v1:7", "q1:7", "m1:false", "g7>4:true", "i7",
	"v2:4", "q1:4", "e7=4:false", "m1:false", "g4>4:false",
	"v3:8", "q1:8", "e7=8:false", "m1:false", "g8>4:true", "i8",
	"v4:7", "q1:7", "e7=7:true", "m1:true",
}

func TestConditionApprovedStrategies(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         []string
	}{
		{"comparison-first", collectPrefix + aboveCondition + " and it " + absentCondition + ".\n", comparisonFirstActions},
		{"membership-first", collectPrefix + absentCondition + ", and it " + aboveCondition + ".\n", membershipFirstActions},
	} {
		source := conditionSource(t, tc.name)
		if source != tc.source {
			t.Fatal("approved source changed")
		}
		d := conditionCompile(t, source, collectionContext())
		x := parameterExecute(t, d, conditionInputs([]int64{4, 7, 4, 8, 7}, 4), true)
		if !reflect.DeepEqual(*x.Collection, []int64{7, 8}) || !reflect.DeepEqual(conditionActions(t, d, x), tc.want) {
			t.Fatal(tc.name, *x.Collection, conditionActions(t, d, x))
		}
		scope := conditionScope(t, d)
		branch := scope.Items[1].Items[0]
		if branch.Test.Kind != "and" || len(branch.Test.Items) != 2 || branch.Then.Kind != "insert" {
			t.Fatal("condition must guard one insertion")
		}
		insertCount := 0
		visitNodes(scope, func(n *Node) {
			if n.Kind == "insert" {
				insertCount++
			}
			if n.Kind == "not" && (len(n.Items) != 1 || n.Items[0].Kind != "membership") {
				t.Fatal("absence must invert membership")
			}
		})
		if insertCount != 1 {
			t.Fatal("distributed insertion")
		}
	}
}

func TestConditionRepeatedAndThreePart(t *testing.T) {
	c := collectionContext()
	c.Inputs = append(c.Inputs, Input{ID: "upper", Forms: []string{"the other threshold"}, Type: "int64"})
	other := "is greater than the other threshold"
	for _, tc := range []struct {
		name, condition string
		xs, want        []int64
		actions         []string
	}{
		{"two comparisons", aboveCondition + " and it " + other, []int64{4, 7, 8}, []int64{8}, []string{"v0:4", "g4>4:false", "v1:7", "g7>4:true", "g7>7:false", "v2:8", "g8>4:true", "g8>7:true", "i8"}},
		{"three", aboveCondition + " and it " + absentCondition + ", and it " + other, []int64{4, 7, 8, 8}, []int64{8}, []string{"v0:4", "g4>4:false", "v1:7", "g7>4:true", "q1:7", "m1:false", "g7>7:false", "v2:8", "g8>4:true", "q1:8", "m1:false", "g8>7:true", "i8", "v3:8", "g8>4:true", "q1:8", "e8=8:true", "m1:true"}},
		{"repeated absence", absentCondition + ", and it " + absentCondition, []int64{7, 8, 7}, []int64{7, 8}, []string{"v0:7", "q1:7", "m1:false", "q2:7", "m2:false", "i7", "v1:8", "q1:8", "e7=8:false", "m1:false", "q2:8", "e7=8:false", "m2:false", "i8", "v2:7", "q1:7", "e7=7:true", "m1:true"}},
		{"repeated comparison", aboveCondition + ", and it " + aboveCondition, []int64{4, 7}, []int64{7}, []string{"v0:4", "g4>4:false", "v1:7", "g7>4:true", "g7>4:true", "i7"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := conditionCompile(t, collectPrefix+tc.condition+".", c)
			in := conditionInputs(tc.xs, 4)
			in["upper"] = RuntimeInt(7)
			x := parameterExecute(t, d, in, true)
			if !reflect.DeepEqual(*x.Collection, tc.want) || !reflect.DeepEqual(conditionActions(t, d, x), tc.actions) {
				t.Fatal(*x.Collection, conditionActions(t, d, x))
			}
			// All repeated source scopes, occurrence binders and stores are fresh. A single
			// static membership use also gets fresh runtime activations on later visits.
			ids := map[string]bool{}
			visitNodes(d.Body, func(n *Node) {
				for _, id := range []string{n.ID, func() string {
					if n.Binder != nil {
						return n.Binder.ID
					}
					return ""
				}()} {
					if id != "" {
						if ids[id] {
							t.Fatal("duplicate resolved identity", id)
						}
						ids[id] = true
					}
				}
			})
		})
	}
	// Separators are generic, with an optional comma for either atomic kind.
	for _, separator := range []string{" and it ", ", and it "} {
		d := conditionCompile(t, collectPrefix+absentCondition+separator+aboveCondition+".", collectionContext())
		x := parameterExecute(t, d, conditionInputs([]int64{7}, 4), true)
		if !reflect.DeepEqual(*x.Collection, []int64{7}) {
			t.Fatal(x)
		}
	}
}

func TestConditionShortCircuitAndLocalStop(t *testing.T) {
	d := conditionCompile(t, conditionSource(t, "comparison-first"), collectionContext())
	for _, tc := range []struct {
		xs   []int64
		want []string
	}{
		{[]int64{}, []string{}},
		{[]int64{1, 4, 2}, []string{"v0:1", "g1>4:false", "v1:4", "g4>4:false", "v2:2", "g2>4:false"}},
		{[]int64{7, 7, 8}, []string{"v0:7", "g7>4:true", "q1:7", "m1:false", "i7", "v1:7", "g7>4:true", "q1:7", "e7=7:true", "m1:true", "v2:8", "g8>4:true", "q1:8", "e7=8:false", "m1:false", "i8"}},
	} {
		x := parameterExecute(t, d, conditionInputs(tc.xs, 4), true)
		if !reflect.DeepEqual(conditionActions(t, d, x), tc.want) {
			t.Fatal(conditionActions(t, d, x))
		}
		for _, e := range x.Trace {
			if e.Kind == "stop" && e.Target == conditionScope(t, d).ID {
				t.Fatal("membership stopped collection")
			}
		}
	}
}

func TestConditionSourceDefinedStrategyChange(t *testing.T) {
	c, v, p := parameterConfig(t)
	caller := parameterSource(t, "application")
	for i, name := range []string{"comparison-first", "membership-first"} {
		// Only the body changes: signature, concept reference, caller and bindings stay.
		v.Sources["collection.txt"] = conditionSource(t, name)
		d := sequenceCompile(t, caller, c, v, p)
		for _, candidate := range []int64{99, 7} {
			x := parameterExecute(t, d, parameterInputs([]int64{4, 7, 4, 8, 7}, 4, candidate), true)
			want := comparisonFirstActions
			if i == 1 {
				want = membershipFirstActions
			}
			if *x.Result != (candidate == 7) || !reflect.DeepEqual(conditionActions(t, d, x), want) {
				t.Fatal(name, x.Result, conditionActions(t, d, x))
			}
			final := finalSequenceSearch(t, d)
			compared := []int64{7, 8}
			if candidate == 7 {
				compared = []int64{7}
			}
			if !reflect.DeepEqual(comparedBy(x, final.Binder.ID), compared) {
				t.Fatal("wrong returned contents")
			}
			returned, bound, searching := false, false, false
			var result TraceEvent
			for _, e := range x.Trace {
				if e.Kind == "definition_return" && e.Definition == "integer-selection" {
					if e.Length == nil || *e.Length != 2 {
						t.Fatal(e)
					}
					returned = true
				}
				if e.Kind == "result_bind" {
					if !returned {
						t.Fatal("binding before return")
					}
					bound = true
					result = e
				}
				if e.Kind == "search_enter" && e.SemanticID == "check" {
					if !returned || !bound {
						t.Fatal("consumer before producer")
					}
					searching = true
				}
				if e.Kind == "equality" && e.Left.Reference == final.Binder.ID {
					if !searching || e.Left.Source != result.Source || e.Left.SourceActivation != result.SourceActivation {
						t.Fatal("consumer activation mismatch")
					}
				}
			}
			if !searching {
				t.Fatal("missing consumer")
			}
		}
		// Generic provenance traversal reaches both boolean wrappers and their bodies.
		visitNodes(d.Body, func(n *Node) {
			if n.Kind == "and" || n.Kind == "not" {
				if n.Origins[0].Path != "collection.txt" || len(n.Origins) < 2 {
					t.Fatal("lost source/use provenance", n)
				}
			}
		})
	}
	// Repeated membership scopes also survive ordinary definition instantiation.
	v.Sources["collection.txt"] = collectPrefix + absentCondition + ", and it " + absentCondition + "."
	d := sequenceCompile(t, caller, c, v, p)
	x := parameterExecute(t, d, parameterInputs([]int64{7, 8, 7}, 4, 99), true)
	want := []string{"v0:7", "q1:7", "m1:false", "q2:7", "m2:false", "i7", "v1:8", "q1:8", "e7=8:false", "m1:false", "q2:8", "e7=8:false", "m2:false", "i8", "v2:7", "q1:7", "e7=7:true", "m1:true"}
	if !reflect.DeepEqual(conditionActions(t, d, x), want) {
		t.Fatal(conditionActions(t, d, x))
	}
	if !reflect.DeepEqual(comparedBy(x, finalSequenceSearch(t, d).Binder.ID), []int64{7, 8}) {
		t.Fatal("repeated body consumption")
	}
}

func TestConditionBoundaryOwnershipAndOracle(t *testing.T) {
	cases := []struct {
		xs        []int64
		threshold int64
		want      []int64
	}{
		{[]int64{}, 4, []int64{}}, {[]int64{1, 4, 2}, 4, []int64{}}, {[]int64{7, 7, 7}, 4, []int64{7}},
		{[]int64{math.MinInt64, math.MaxInt64, math.MinInt64, 0, math.MaxInt64}, math.MinInt64, []int64{math.MaxInt64, 0}},
		{[]int64{math.MinInt64, math.MaxInt64, 0}, math.MaxInt64, []int64{}},
	}
	rng := rand.New(rand.NewSource(20260908))
	for i := 0; i < 24; i++ {
		xs := make([]int64, rng.Intn(9))
		threshold := int64(rng.Intn(7) - 3)
		want := []int64{}
		seen := map[int64]bool{}
		for j := range xs {
			xs[j] = int64(rng.Intn(9) - 4)
			if xs[j] > threshold && !seen[xs[j]] {
				want = append(want, xs[j])
				seen[xs[j]] = true
			}
		}
		cases = append(cases, struct {
			xs        []int64
			threshold int64
			want      []int64
		}{xs, threshold, want})
	}
	for _, name := range []string{"comparison-first", "membership-first"} {
		d := conditionCompile(t, conditionSource(t, name), collectionContext())
		for _, tc := range cases {
			saved := append([]int64{}, tc.xs...)
			in := conditionInputs(tc.xs, tc.threshold)
			x := parameterExecute(t, d, in, true)
			if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatal(name, tc, x)
			}
			again := parameterExecute(t, d, in, true)
			quiet := parameterExecute(t, d, in, false)
			if !reflect.DeepEqual(x, again) || !reflect.DeepEqual(x.Collection, quiet.Collection) || x.Steps != quiet.Steps || len(quiet.Trace) != 0 {
				t.Fatal("repeat or tracing dependency")
			}
			if len(*x.Collection) > 0 {
				(*x.Collection)[0] = 42
			}
			if !reflect.DeepEqual(tc.xs, saved) || !reflect.DeepEqual(*again.Collection, tc.want) || in["threshold"].integer != tc.threshold {
				t.Fatal("ownership mutation")
			}
		}
	}
}

func TestConditionLocalRejections(t *testing.T) {
	for _, tc := range []struct{ tail, category, local string }{
		{aboveCondition + " and.", "syntax", "."},
		{aboveCondition + " and it.", "term", "."},
		{aboveCondition + " and it " + absentCondition + " or it " + aboveCondition + ".", "syntax", "or"},
		{"is greater than.", "reference", "."},
		{"is absent from the collected sequence.", "syntax", "."},
		{"is greater than the input.", "type", "the input"},
		{aboveCondition + ", using linear search.", "syntax", ","},
		{aboveCondition + ". Surprise.", "syntax", "Surprise"},
	} {
		t.Run(tc.tail, func(t *testing.T) {
			_, v, p := parameterConfig(t)
			s := collectPrefix + tc.tail
			_, err := Compile(s, collectionContext(), v, p)
			var diag *Diagnostic
			if !errors.As(err, &diag) || diag.Category != tc.category || diag.At.Span == nil {
				t.Fatal(err)
			}
			span := diag.At.Span
			actual := s[span.Start:span.End]
			if actual != tc.local {
				t.Fatal("nonlocal diagnostic", actual, diag)
			}
		})
	}
}

func TestConditionFailureAndPreflight(t *testing.T) {
	c, v, p := parameterConfig(t)
	for _, name := range []string{"comparison-first", "membership-first"} {
		v.Sources["collection.txt"] = conditionSource(t, name)
		d := sequenceCompile(t, parameterSource(t, "application"), c, v, p)
		in := parameterInputs([]int64{7, 8, 7}, 4, 99)
		good := parameterExecute(t, d, in, true)
		// Fail at a node charge inside the second occurrence's evaluated membership.
		budget := uint64(0)
		for _, e := range good.Trace {
			if e.Kind == "equality" && e.Right.Value == 8 {
				budget = e.Step - 1
				break
			}
		}
		if budget == 0 {
			t.Fatal("no evaluated membership comparison")
		}
		for _, trace := range []bool{true, false} {
			x, err := Execute(d, in, ExecutionOptions{StepBudget: budget, Trace: trace})
			var diag *Diagnostic
			if !errors.As(err, &diag) || diag.Category != "execution_budget" || x.Result != nil || x.Collection != nil || x.Steps != budget {
				t.Fatal(x, err)
			}
			inserts := []int64{}
			created, released := 0, 0
			for _, e := range x.Trace {
				if e.Kind == "insert" {
					inserts = append(inserts, *e.Value)
				}
				if e.Kind == "search_enter" && e.SemanticID == "check" {
					t.Fatal("consumer ran on failure")
				}
				if e.Kind == "store_create" {
					created++
				}
				if e.Kind == "store_release" {
					released++
				}
			}
			if trace && (!reflect.DeepEqual(inserts, []int64{7}) || created != released) {
				t.Fatal("failed occurrence inserted or cleanup missing", inserts)
			}
		}
		if again := parameterExecute(t, d, in, true); !reflect.DeepEqual(good, again) {
			t.Fatal("error contaminated execution")
		}
	}
	// The false first comparison would skip membership at runtime; preflight must
	// nevertheless reject the declared deferred later operand before any action.
	v.Sources["collection.txt"] = conditionSource(t, "comparison-first")
	for i := range v.Terms {
		if v.Terms[i].Category == "lookup" {
			v.Terms[i].Realization = &Realization{Kind: "deferred"}
		}
	}
	d := sequenceCompile(t, parameterSource(t, "application"), c, v, p)
	x, err := Execute(d, parameterInputs([]int64{4}, 4, 99), ExecutionOptions{StepBudget: 1000, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_deferred" || x.Steps != 0 || len(x.Trace) != 0 || x.Result != nil || x.Collection != nil {
		t.Fatal(x, err)
	}
}

func TestConditionPreflightBooleanContracts(t *testing.T) {
	for _, mutation := range []string{"not arity", "and arity", "operand type", "result type"} {
		d := conditionCompile(t, collectPrefix+aboveCondition+" and it "+absentCondition+".", collectionContext())
		test := conditionScope(t, d).Items[1].Items[0].Test
		switch mutation {
		case "not arity":
			test.Items[1].Items = nil
		case "and arity":
			test.Items = test.Items[:1]
		case "operand type":
			test.Items[0].Type = "unit"
		case "result type":
			test.Type = "unit"
		}
		x, err := Execute(d, conditionInputs([]int64{}, 4), ExecutionOptions{StepBudget: 1000, Trace: true})
		var diag *Diagnostic
		if !errors.As(err, &diag) || diag.Category != "execution_unsupported" || x.Steps != 0 || len(x.Trace) != 0 {
			t.Fatal(mutation, x, err)
		}
	}
}
