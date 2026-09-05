package engineering

import (
	"errors"
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func runComposition(t *testing.T, d *Composition, inputs map[string]RuntimeValue, trace bool) Execution {
	t.Helper()
	result, err := Execute(d, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: trace})
	if err != nil {
		t.Fatal(err)
	}
	if result.Result == nil {
		t.Fatal("successful run missing boolean")
	}
	return result
}
func runtimeFixture(t *testing.T, name, context string, inputs map[string]RuntimeValue) Execution {
	t.Helper()
	return runComposition(t, compileFixture(t, name, context), inputs, true)
}
func events(result Execution, kind string) []TraceEvent {
	out := []TraceEvent{}
	for _, event := range result.Trace {
		if event.Kind == kind {
			out = append(out, event)
		}
	}
	return out
}
func scalarInputs(xs []int64) map[string]RuntimeValue {
	return map[string]RuntimeValue{"input": RuntimeSequence(xs)}
}
func sharedInputs(a, b []int64) map[string]RuntimeValue {
	return map[string]RuntimeValue{"first": RuntimeSequence(a), "second": RuntimeSequence(b)}
}
func TestPairwiseRuntimeStrategy(t *testing.T) {
	r := runtimeFixture(t, "pairwise", "single", scalarInputs([]int64{4, 7, 4, 7}))
	if !*r.Result {
		t.Fatal("duplicate pair expected")
	}
	comparisons := events(r, "equality")
	if len(comparisons) != 2 {
		t.Fatal("must compare exactly two pairs", comparisons)
	}
	for i, want := range [][2]int{{0, 1}, {0, 2}} {
		e := comparisons[i]
		if e.Left.Position == nil || e.Right.Position == nil || *e.Left.Position != want[0] || *e.Right.Position != want[1] || e.Left.Source != "input:input" || e.Right.Source != "input:input" {
			t.Fatal("wrong pair order", e)
		}
	}
	if *comparisons[0].Result || !*comparisons[1].Result {
		t.Fatal("wrong equality results")
	}
	stops := events(r, "stop")
	if len(stops) != 1 || stops[0].Target != "check" || stops[0].TargetActivation != events(r, "search_enter")[0].Activation {
		t.Fatal("pair stop must target active root")
	}
	for _, e := range r.Trace {
		if e.Kind == "visit" && e.Position != nil && *e.Position == 3 {
			t.Fatal("visited a position after the successful pair")
		}
	}
}
func TestIncrementalRuntimeStrategy(t *testing.T) {
	r := runtimeFixture(t, "incremental-linear", "single", scalarInputs([]int64{4, 7, 4}))
	if !*r.Result {
		t.Fatal("duplicates expected")
	}
	// The source-defined body compares stored occurrence on the left with query
	// on the right. These expectations are independent of the emitted graph.
	actions := []string{}
	for _, e := range r.Trace {
		switch e.Kind {
		case "insert":
			if *e.Value == 4 {
				actions = append(actions, "insert 4")
			} else if *e.Value == 7 {
				actions = append(actions, "insert 7")
			} else {
				t.Fatal("unexpected inserted value")
			}
		case "equality":
			if e.Left.Value == 4 && e.Right.Value == 7 && !*e.Result {
				actions = append(actions, "query 7 versus stored 4: false")
			} else if e.Left.Value == 4 && e.Right.Value == 4 && *e.Result {
				actions = append(actions, "query 4 versus stored 4: true")
			} else {
				t.Fatal("unexpected equality", e)
			}
		case "stop":
			if e.Target == "check" {
				actions = append(actions, "stop outer")
			}
		}
	}
	want := []string{"insert 4", "query 7 versus stored 4: false", "insert 7", "query 4 versus stored 4: true", "stop outer"}
	if !reflect.DeepEqual(actions, want) {
		t.Fatal(actions)
	}
	returns := events(r, "definition_return")
	if len(returns) != 3 {
		t.Fatal("one membership definition call per candidate required")
	}
	for i, want := range []bool{false, false, true} {
		if returns[i].Result == nil || *returns[i].Result != want {
			t.Fatal("definition result leaked between activations")
		}
	}
	entries := events(r, "definition_enter")
	if entries[0].SemanticID != entries[1].SemanticID || entries[0].Activation == entries[1].Activation {
		t.Fatal("repeated static instance needs distinct dynamic activation")
	}
	creates, releases := events(r, "store_create"), events(r, "store_release")
	if len(creates) != 1 || len(releases) != 1 || creates[0].SourceActivation != releases[0].SourceActivation {
		t.Fatal("caller store must survive nested calls until its owner exits")
	}
}
func TestSharedRuntimeStrategy(t *testing.T) {
	r := runtimeFixture(t, "shared-linear", "two", sharedInputs([]int64{8, 3, 8}, []int64{5, 3, 9}))
	if !*r.Result {
		t.Fatal("shared value expected")
	}
	inserts := events(r, "insert")
	if len(inserts) != 3 {
		t.Fatal("all first-sequence occurrences must be collected")
	}
	for i, want := range []int64{8, 3, 8} {
		if *inserts[i].Value != want || *inserts[i].Position != i {
			t.Fatal("build must retain duplicates and order")
		}
	}
	comparisons := events(r, "equality")
	want := [][2]int64{{8, 5}, {3, 5}, {8, 5}, {8, 3}, {3, 3}}
	if len(comparisons) != len(want) {
		t.Fatal("wrong comparison count", len(comparisons))
	}
	for i, pair := range want {
		e := comparisons[i]
		if e.Left.Value != pair[0] || e.Right.Value != pair[1] || *e.Result != (i == 4) {
			t.Fatal("wrong source-derived comparison order", i, e)
		}
	}
	for _, e := range events(r, "visit") {
		if e.Source == "input:second" {
			if e.Step <= inserts[2].Step {
				t.Fatal("search interleaved with build")
			}
			if *e.Position == 2 {
				t.Fatal("visited 9 after success")
			}
		}
	}
	if events(r, "definition_return")[0].Result == nil || *events(r, "definition_return")[0].Result {
		t.Fatal("exhausted nested search must return false")
	}
}
func TestEmptyAndSingletonExecution(t *testing.T) {
	for _, name := range []string{"pairwise", "incremental-linear"} {
		d := compileFixture(t, name, "single")
		for _, input := range [][]int64{nil, {}, {5}} {
			r := runComposition(t, d, scalarInputs(input), true)
			if *r.Result {
				t.Fatal("empty/singleton sequence has no duplicates")
			}
		}
	}
	d := compileFixture(t, "shared-linear", "two")
	r := runComposition(t, d, sharedInputs([]int64{8, 3, 8}, nil), true)
	if *r.Result || len(events(r, "insert")) != 3 || len(events(r, "definition_enter")) != 0 {
		t.Fatal("empty second input must not erase build")
	}
	r = runComposition(t, d, sharedInputs(nil, []int64{5, 3, 9}), true)
	if *r.Result || len(events(r, "insert")) != 0 || len(events(r, "definition_enter")) != 3 || len(events(r, "equality")) != 0 {
		t.Fatal("empty first input must not erase second traversal")
	}
	positions := []int{}
	for _, e := range events(r, "visit") {
		if e.Source == "input:second" {
			positions = append(positions, *e.Position)
		}
	}
	if !reflect.DeepEqual(positions, []int{0, 1, 2}) {
		t.Fatal(positions)
	}
	m := compileFixture(t, "membership", "membership")
	r = runComposition(t, m, map[string]RuntimeValue{"candidate": RuntimeInt(5), "input": RuntimeSequence(nil)}, true)
	if *r.Result {
		t.Fatal("empty standalone membership must return false")
	}
}
func TestRepeatedRunsPrecisionAndAliases(t *testing.T) {
	d := compileFixture(t, "incremental-linear", "single")
	input := []int64{math.MinInt64, math.MaxInt64, math.MinInt64}
	original := append([]int64{}, input...)
	a := runComposition(t, d, scalarInputs(input), true)
	b := runComposition(t, d, scalarInputs(input), true)
	if !*a.Result || !reflect.DeepEqual(a, b) || !reflect.DeepEqual(input, original) {
		t.Fatal("execution state leaked or input changed")
	}
	plain := runComposition(t, d, scalarInputs(input), false)
	if plain.Result == nil || *plain.Result != *a.Result || plain.Steps != a.Steps || len(plain.Trace) != 0 {
		t.Fatal("tracing changed execution")
	}
	unique := runComposition(t, d, scalarInputs([]int64{math.MinInt64, math.MaxInt64}), true)
	if *unique.Result {
		t.Fatal("int64 extremes must remain distinct")
	}
	both := make([]int64, 3, 8)
	copy(both, []int64{math.MinInt64, 7, math.MaxInt64})
	before := append([]int64{}, both...)
	shared := runComposition(t, compileFixture(t, "shared-linear", "two"), sharedInputs(both, both[1:]), true)
	if !*shared.Result || !reflect.DeepEqual(both, before) {
		t.Fatal("aliased inputs mutated")
	}
	for _, e := range events(shared, "store_create") {
		if e.Source == "input:first" || e.Source == "input:second" {
			t.Fatal("local stores must not reuse input identities")
		}
	}
}
func expectExecutionError(t *testing.T, d *Composition, inputs map[string]RuntimeValue, budget uint64, category string) Execution {
	t.Helper()
	r, err := Execute(d, inputs, ExecutionOptions{StepBudget: budget, Trace: true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != category || r.Result != nil {
		t.Fatalf("wanted %s and no result; got %+v %v", category, r, err)
	}
	return r
}
func TestDeferredPreflightIncludingNestedDefinitions(t *testing.T) {
	for _, tc := range []struct {
		name, context string
		input         map[string]RuntimeValue
	}{{"incremental", "single", scalarInputs(nil)}, {"shared-hash", "two", sharedInputs(nil, nil)}} {
		d := compileFixture(t, tc.name, tc.context)
		r := expectExecutionError(t, d, tc.input, DefaultStepBudget, "execution_deferred")
		if r.Steps != 0 || len(r.Trace) != 0 {
			t.Fatal("deferred rejection must precede evaluation")
		}
	}
	c, v, p := config(t, "two")
	v.Sources[v.Definitions[0].BodyFile] = "Determine whether the candidate belongs to the input sequence by building a hash set from the input sequence, then searching the input sequence in encounter order and stopping at the first value that belongs to that set.\n"
	d, err := Compile(fixture(t, "shared-linear.txt"), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	r := expectExecutionError(t, d, sharedInputs(nil, nil), DefaultStepBudget, "execution_deferred")
	if r.Steps != 0 {
		t.Fatal("nested deferred body was not checked ahead of execution")
	}
	// The ordinary linear composition is executable with unused hash policy data.
	good := compileFixture(t, "shared-linear", "two")
	good.Policies = append(good.Policies, SelectedPolicy{Policy: p.Policies[0]})
	if *runComposition(t, good, sharedInputs(nil, nil), false).Result {
		t.Fatal("expected false")
	}
}
func TestBudgetFailureAndCleanup(t *testing.T) {
	d := compileFixture(t, "incremental-linear", "single")
	inputs := scalarInputs([]int64{4, 7, 4})
	full := runComposition(t, d, inputs, true)
	for _, budget := range []uint64{1, 10, full.Steps - 1} {
		r := expectExecutionError(t, d, inputs, budget, "execution_budget")
		plain, err := Execute(d, inputs, ExecutionOptions{StepBudget: budget})
		if err == nil || plain.Result != nil || plain.Steps != r.Steps || r.Steps != budget {
			t.Fatal("trace changed budget exhaustion")
		}
		if uint64(len(r.Trace)) > 2*r.Steps {
			t.Fatal("trace exceeded budget-derived bound")
		}
		if len(events(r, "store_create")) != len(events(r, "store_release")) {
			t.Fatal("error leaked an owned store")
		}
	}
	again := runComposition(t, d, inputs, true)
	if !reflect.DeepEqual(full, again) {
		t.Fatal("failed run contaminated subsequent execution")
	}
	expectExecutionError(t, d, inputs, 0, "execution_budget")
}
func TestRuntimeInputValidation(t *testing.T) {
	d := compileFixture(t, "pairwise", "single")
	for _, input := range []map[string]RuntimeValue{nil, {"input": RuntimeInt(1)}, {"input": RuntimeSequence(nil), "extra": RuntimeInt(1)}} {
		expectExecutionError(t, d, input, DefaultStepBudget, "runtime_input")
	}
	for _, raw := range []string{`{"input":[9223372036854775808]}`, `{"input":[-9223372036854775809]}`, `{"input":[1.5]}`, `{"input":[null]}`, `{"input":null}`, `{"input":true}`, `{"input":[],"input":[]}`, `{"extra":[]}`, `{"input":[1e0]}`} {
		if _, err := DecodeRuntimeInputs([]byte(raw), d.Inputs); err == nil {
			t.Fatal("accepted bad runtime JSON", raw)
		}
	}
	input, err := DecodeRuntimeInputs([]byte(`{"input":[-9223372036854775808,9223372036854775807]}`), d.Inputs)
	if err != nil {
		t.Fatal(err)
	}
	if *runComposition(t, d, input, true).Result {
		t.Fatal("integer extremes lost precision")
	}
}
func TestChangedDefinitionBodyChangesExecution(t *testing.T) {
	_, v, p := config(t, "single")
	def := Definition{ID: "parameterized-runtime-probe", BodyFile: "runtime-body.txt", Result: "boolean", Participants: []Formal{{ID: "candidate", Forms: []string{"the candidate"}, Type: "int64", Access: "value"}, {ID: "alternate", Forms: []string{"the alternate"}, Type: "int64", Access: "value"}, {ID: "input", Forms: []string{"the input sequence"}, Type: "sequence<int64>", Access: "read_only"}}}
	v.Definitions = append(v.Definitions, def)
	x := Realization{Kind: "composed", Definition: def.ID, Bindings: []Binding{{"candidate", "candidate"}, {"alternate", "alternate"}, {"input", "input"}}}
	actuals := map[string]Reference{"candidate": {ID: "input:candidate", Type: "int64"}, "alternate": {ID: "input:alternate", Type: "int64"}, "input": {ID: "input:input", Type: "sequence<int64>"}}
	inputs := map[string]RuntimeValue{"candidate": RuntimeInt(1), "alternate": RuntimeInt(9), "input": RuntimeSequence([]int64{9})}
	for _, tc := range []struct {
		body    string
		want    bool
		operand int64
	}{{fixture(t, "membership.txt"), false, 1}, {strings.ReplaceAll(fixture(t, "membership.txt"), "equal to the candidate", "equal to the alternate"), true, 9}} {
		v.Sources[def.BodyFile] = tc.body
		r := testResolver(t, v, p)
		instance, err := r.instantiate(x, actuals, Origin{Kind: "source", Path: "caller"})
		if err != nil {
			t.Fatal(err)
		}
		c := &Composition{Body: instance, Inputs: []Input{{ID: "candidate", Type: "int64"}, {ID: "alternate", Type: "int64"}, {ID: "input", Type: "sequence<int64>"}}}
		result := runComposition(t, c, inputs, true)
		if *result.Result != tc.want || len(events(result, "equality")) != 1 || events(result, "equality")[0].Right.Value != tc.operand {
			t.Fatal("runtime must follow the changed source body")
		}
	}
}
func duplicateOracle(xs []int64) bool {
	counts := map[int64]int{}
	for _, x := range xs {
		counts[x]++
	}
	for _, count := range counts {
		if count > 1 {
			return true
		}
	}
	return false
}
func sharedOracle(a, b []int64) bool {
	set := map[int64]bool{}
	for _, x := range a {
		set[x] = true
	}
	for _, y := range b {
		if set[y] {
			return true
		}
	}
	return false
}
func TestReproducibleResultOracles(t *testing.T) {
	pair := compileFixture(t, "pairwise", "single")
	incremental := compileFixture(t, "incremental-linear", "single")
	shared := compileFixture(t, "shared-linear", "two")
	member := compileFixture(t, "membership", "membership")
	rng := rand.New(rand.NewSource(20260905))
	for i := 0; i < 100; i++ {
		a := make([]int64, rng.Intn(9))
		b := make([]int64, rng.Intn(9))
		for j := range a {
			a[j] = int64(rng.Intn(7) - 3)
		}
		for j := range b {
			b[j] = int64(rng.Intn(7) - 3)
		}
		candidate := int64(rng.Intn(7) - 3)
		for _, d := range []*Composition{pair, incremental} {
			if *runComposition(t, d, scalarInputs(a), false).Result != duplicateOracle(a) {
				t.Fatal("duplicate oracle mismatch", a)
			}
		}
		if *runComposition(t, shared, sharedInputs(a, b), false).Result != sharedOracle(a, b) {
			t.Fatal("shared oracle mismatch", a, b)
		}
		if *runComposition(t, member, map[string]RuntimeValue{"candidate": RuntimeInt(candidate), "input": RuntimeSequence(a)}, false).Result != sharedOracle(a, []int64{candidate}) {
			t.Fatal("membership oracle mismatch")
		}
	}
}

func TestRepeatedLocalStoresWithinDefinitionActivations(t *testing.T) {
	// Reuse checkpoint 3.1's existing composed-body stress specimen. This checks
	// activation lifetime, not conformance of that specimen to membership's claim.
	c, v, p := config(t, "single")
	leaf := v.Definitions[0]
	leaf.ID = "lifetime-leaf"
	leaf.BodyFile = "lifetime-leaf.txt"
	v.Definitions = append(v.Definitions, leaf)
	v.Sources[leaf.BodyFile] = fixture(t, "membership.txt")
	addDependentTerm(&v, "lifetime-lookup", "lifetime search", leaf.ID)
	v.Sources[v.Definitions[0].BodyFile] = recursiveBody("lifetime search")
	d, err := Compile(fixture(t, "incremental-linear.txt"), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	result := runComposition(t, d, scalarInputs([]int64{4, 7}), true)
	local := []TraceEvent{}
	for _, e := range events(result, "store_create") {
		if e.Target != "check" {
			local = append(local, e)
		}
	}
	if len(local) != 2 || local[0].Source != local[1].Source || local[0].SourceActivation == local[1].SourceActivation || local[0].TargetActivation == local[1].TargetActivation {
		t.Fatal("repeated local creation must allocate in distinct owner activations", local)
	}
	releases := map[uint64]TraceEvent{}
	for _, e := range events(result, "store_release") {
		releases[e.SourceActivation] = e
	}
	if len(releases) != 3 || releases[local[0].SourceActivation].Step >= local[1].Step {
		t.Fatal("previous local store must be released before next definition activation")
	}
}
func TestUnsupportedPreflightAndOrdinaryInvalidRoots(t *testing.T) {
	r, err := Execute(nil, nil, ExecutionOptions{StepBudget: 1})
	if err == nil || r.Result != nil {
		t.Fatal("nil composition must produce a diagnostic")
	}
	d := compileFixture(t, "pairwise", "single")
	d.Body.Items[0].Items[0].Items[0].Items[0].Then.Kind = "future_operation"
	r = expectExecutionError(t, d, scalarInputs(nil), DefaultStepBudget, "execution_unsupported")
	if r.Steps != 0 {
		t.Fatal("unsupported unreachable node must fail preflight")
	}
}
