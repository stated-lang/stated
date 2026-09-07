package engineering

import (
	"errors"
	"math"
	"math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const (
	lowerBoundBody30     = "First compute the sum of the first component of the input interval and the halved value of the difference of the second component of the input interval and the first component of the input interval using checked subtraction using checked addition. Then if the target value is greater than the value at position that computed value in the input sequence, Return the pair consisting of the sum of that computed value and one using checked addition and the second component of the input interval. Otherwise, Return the pair consisting of the first component of the input interval and that computed value."
	lowerBoundPosition30 = "Iterate from the initial interval using lower-bound narrowing in the reference sequence for the candidate. Before each update, continue only when the second component of the accumulated value is greater than the first component of the accumulated value. Return the first component of the accumulated value."
	lowerBoundInterval30 = "Iterate from the initial interval using lower-bound narrowing in the reference sequence for the candidate. Before each update, continue only when the second component of the accumulated value is greater than the first component of the accumulated value. Return the final accumulated value."
)

func checkpoint30Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint29Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "initial-interval", Forms: []string{"the initial interval"}, Type: "pair<int64,int64>"})
	v.Definitions = append(v.Definitions, Definition{
		ID: "lower-bound-body", Result: "pair<int64,int64>", BodyFile: "lower-bound.txt",
		Participants: []Formal{
			{ID: "interval", Forms: []string{"the input interval"}, Type: "pair<int64,int64>", Access: "read_only"},
			{ID: "sequence", Forms: []string{"the input sequence"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "target", Forms: []string{"the target value"}, Type: "int64", Access: "read_only"},
		},
	})
	v.Sources["lower-bound.txt"] = lowerBoundBody30
	v.Terms = append(v.Terms, Term{
		ID: "lower-bound-narrowing", Canonical: "lower-bound narrowing", Forms: []string{"lower-bound narrowing"},
		Category: "integer_concept", Operation: "produce", Definition: "Narrow one authored lower-bound interval.",
		Participants: []Participant{{Name: "parameter", Type: "int64"}, {Name: "result", Type: "pair<int64,int64>"}, {Name: "source", Type: "sequence<int64>"}, {Name: "state", Type: "pair<int64,int64>"}},
		Realization:  &Realization{Kind: "composed", Definition: "lower-bound-body", Bindings: []Binding{{Formal: "target", Actual: "parameter"}, {Formal: "interval", Actual: "state"}, {Formal: "sequence", Actual: "source"}}},
	})
	return c, v, p
}

func compile30(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint30Config(t)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func inputs30(sequence []int64, interval Pair, target int64) map[string]RuntimeValue {
	in := inputs26(sequence, interval)
	in["initial-interval"] = RuntimePair(interval.First, interval.Second)
	in["candidate"] = RuntimeInt(target)
	return in
}

func run30(t *testing.T, source string, sequence []int64, interval Pair, target int64) Execution {
	t.Helper()
	x, err := Execute(compile30(t, source, nil), inputs30(sequence, interval, target), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func pathEvents30(x Execution, kind, path string) []TraceEvent {
	var out []TraceEvent
	for _, e := range x.Trace {
		if e.Kind == kind && e.Origin.Path == path {
			out = append(out, e)
		}
	}
	return out
}

func TestCheckpoint30ApprovedLowerBoundCases(t *testing.T) {
	sequence := []int64{1, 3, 3, 3, 7, 9}
	for _, tc := range []struct {
		target    int64
		want      int64
		positions []int64
		intervals []Pair
	}{
		{3, 1, []int64{3, 1, 0}, []Pair{{0, 3}, {0, 1}, {1, 1}}},
		{4, 4, []int64{3, 5, 4}, []Pair{{4, 6}, {4, 5}, {4, 4}}},
		{0, 0, []int64{3, 1, 0}, []Pair{{0, 3}, {0, 1}, {0, 0}}},
		{10, 6, []int64{3, 5}, []Pair{{4, 6}, {6, 6}}},
	} {
		x := run30(t, lowerBoundPosition30, sequence, Pair{0, 6}, tc.target)
		if x.Integer == nil || *x.Integer != tc.want || !reflect.DeepEqual(positions25(x), tc.positions) {
			t.Fatalf("target %d result/reads = %#v/%v", tc.target, x.Integer, positions25(x))
		}
		var intervals []Pair
		for _, e := range pathEvents30(x, "pair_construct", "lower-bound.txt") {
			intervals = append(intervals, *e.Pair)
		}
		if !reflect.DeepEqual(intervals, tc.intervals) {
			t.Fatalf("target %d intervals = %v", tc.target, intervals)
		}
		if len(pathEvents30(x, "greater_than", "")) != len(tc.intervals)+1 {
			t.Fatalf("target %d outer guards", tc.target)
		}
		if len(indexedEvents(x)) != len(tc.intervals) || count24(x, "accumulator_replace") != len(tc.intervals) {
			t.Fatalf("target %d update counts", tc.target)
		}
	}
	full := run30(t, lowerBoundInterval30, sequence, Pair{0, 6}, 3)
	if full.Pair == nil || *full.Pair != (Pair{1, 1}) {
		t.Fatalf("final interval = %#v", full.Pair)
	}
}

func linearLowerBound30(values []int64, interval Pair, target int64) int64 {
	for i := interval.First; i < interval.Second; i++ {
		if values[i] >= target {
			return i
		}
	}
	return interval.Second
}

func updateBound30(n int64) int {
	updates := 0
	for width := n; width > 0; width /= 2 {
		updates++
	}
	return updates
}

func TestCheckpoint30BoundariesSeededOracleAndProgress(t *testing.T) {
	cases := []struct {
		values   []int64
		interval Pair
		target   int64
	}{
		{[]int64{2, 2, 2, 2}, Pair{0, 4}, 2}, {[]int64{5}, Pair{0, 1}, 5}, {[]int64{5}, Pair{0, 1}, 4}, {[]int64{5}, Pair{0, 1}, 6},
		{nil, Pair{0, 0}, 1}, {[]int64{1, 2, 3}, Pair{1, 1}, 2}, {[]int64{1, 3, 3, 3, 7, 9}, Pair{2, 5}, 3},
		{[]int64{math.MinInt64, 0, math.MaxInt64}, Pair{0, 3}, math.MinInt64}, {[]int64{math.MinInt64, 0, math.MaxInt64}, Pair{0, 3}, math.MaxInt64},
	}
	rng := rand.New(rand.NewSource(30))
	for i := 0; i < 40; i++ {
		n := rng.Intn(18)
		values := make([]int64, n)
		for j := range values {
			values[j] = int64(rng.Intn(13) - 6)
		}
		sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
		lo := rng.Intn(n + 1)
		hi := lo + rng.Intn(n-lo+1)
		cases = append(cases, struct {
			values   []int64
			interval Pair
			target   int64
		}{values, Pair{int64(lo), int64(hi)}, int64(rng.Intn(17) - 8)})
	}
	for _, tc := range cases {
		x := run30(t, lowerBoundPosition30, tc.values, tc.interval, tc.target)
		want := linearLowerBound30(tc.values, tc.interval, tc.target)
		if x.Integer == nil || *x.Integer != want {
			t.Fatalf("%v %v target %d = %#v want %d", tc.values, tc.interval, tc.target, x.Integer, want)
		}
		reads := indexedEvents(x)
		pairs := pathEvents30(x, "pair_construct", "lower-bound.txt")
		if len(reads) != len(pairs) || len(pairs) > updateBound30(tc.interval.Second-tc.interval.First) {
			t.Fatalf("progress counts reads=%d pairs=%d bound=%d", len(reads), len(pairs), updateBound30(tc.interval.Second-tc.interval.First))
		}
		old := tc.interval
		for i, p := range pairs {
			mid := int64(*reads[i].Position)
			next := *p.Pair
			if mid < old.First || mid >= old.Second || next.First < old.First || next.Second > old.Second || next.First > next.Second || next.Second-next.First >= old.Second-old.First {
				t.Fatalf("progress old=%v mid=%d next=%v", old, mid, next)
			}
			old = next
		}
		if tc.interval.First == tc.interval.Second && (len(reads) != 0 || len(pairs) != 0 || count24(x, "accumulator_replace") != 0) {
			t.Fatal("empty interval performed update work")
		}
	}
}

func TestCheckpoint30FixedBindingsPreparedArgumentsAndSourceDefinedBody(t *testing.T) {
	a := run30(t, lowerBoundPosition30, []int64{1, 3, 5}, Pair{0, 3}, 4)
	b := run30(t, lowerBoundPosition30, []int64{1, 3, 5}, Pair{0, 3}, 1)
	c := run30(t, lowerBoundPosition30, []int64{2, 4, 6, 8}, Pair{0, 4}, 4)
	if *a.Integer != 2 || *b.Integer != 0 || *c.Integer != 1 {
		t.Fatal("fixed argument independence")
	}

	preparedSource := "First compute a copy of the reference sequence. Then compute the sum of the candidate and one using checked addition. Then iterate from the initial interval using lower-bound narrowing in that copy for that computed value. Before each update, continue only when the second component of the accumulated value is greater than the first component of the accumulated value. Return the first component of the accumulated value."
	p := run30(t, preparedSource, []int64{1, 3, 5, 7}, Pair{0, 4}, 4)
	if p.Integer == nil || *p.Integer != 2 || len(definitionEvents(p, "integer-sequence-copy")) != 2 || len(pathEvents30(p, "checked_addition", "")) != 1 {
		t.Fatalf("prepared arguments = %#v", p.Integer)
	}
	var copyBind *TraceEvent
	for i := range p.Trace {
		if p.Trace[i].Kind == "result_bind" && p.Trace[i].ResultType == "sequence<int64>" {
			copyBind = &p.Trace[i]
			break
		}
	}
	if copyBind == nil {
		t.Fatal("missing prepared sequence binding")
	}
	for _, read := range indexedEvents(p) {
		if read.Source != copyBind.Source || read.SourceActivation != copyBind.SourceActivation {
			t.Fatal("prepared sequence not reused")
		}
	}
	var preparedTargetBind *TraceEvent
	for i := range p.Trace {
		e := &p.Trace[i]
		if e.Kind == "result_bind" && e.ResultType == "int64" && e.Origin.Path == "" && e.Value != nil && *e.Value == 5 {
			preparedTargetBind = e
			break
		}
	}
	if preparedTargetBind == nil {
		t.Fatal("missing prepared target binding")
	}
	for _, comparison := range pathEvents30(p, "greater_than", "lower-bound.txt") {
		if comparison.Left == nil || comparison.Left.Reference != preparedTargetBind.SemanticID || comparison.Left.Source != preparedTargetBind.Source || comparison.Left.SourceActivation != preparedTargetBind.SourceActivation {
			t.Fatalf("prepared target not reused: bind=%#v comparison=%#v", preparedTargetBind, comparison)
		}
	}

	identity := compile30(t, lowerBoundPosition30, func(_ *Context, v *Vocabulary) { v.Sources["lower-bound.txt"] = "Return the input interval." })
	failed, err := Execute(identity, inputs30([]int64{1, 3}, Pair{0, 2}, 1), ExecutionOptions{StepBudget: 30, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_budget" || failed.Integer != nil || len(indexedEvents(failed)) != 0 || len(arithmeticEvents29(failed, "checked_subtraction")) != 0 {
		t.Fatalf("identity body = %v/%#v", err, failed.Integer)
	}
	empty, err := Execute(identity, inputs30(nil, Pair{}, 1), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || empty.Integer == nil || *empty.Integer != 0 {
		t.Fatalf("empty identity = %v/%#v", err, empty.Integer)
	}
	restored := run30(t, lowerBoundPosition30, []int64{1, 3, 3, 7}, Pair{0, 4}, 3)
	if *restored.Integer != 1 {
		t.Fatal("restored narrowing body")
	}
}

func TestCheckpoint30ProvenanceAndMetadataIndependence(t *testing.T) {
	x := run30(t, lowerBoundPosition30, []int64{1, 3, 3, 3, 7, 9}, Pair{0, 6}, 3)
	reads := indexedEvents(x)
	comparisons := pathEvents30(x, "greater_than", "lower-bound.txt")
	replacements := pathEvents30(x, "accumulator_replace", "")
	if len(reads) != 3 || len(comparisons) != 3 || len(replacements) != 3 {
		t.Fatalf("provenance event counts = %d/%d/%d", len(reads), len(comparisons), len(replacements))
	}
	for i := range reads {
		read, comparison, replacement := reads[i], comparisons[i], replacements[i]
		if read.Left == nil || read.Left.Reference == "" || read.Left.Source == "" {
			t.Fatalf("read %d lacks prepared-midpoint provenance: %#v", i, read)
		}
		if comparison.Right == nil || comparison.Right.Source != read.SemanticID || comparison.Right.SourceActivation != read.Activation || comparison.Left == nil || comparison.Left.Reference != "input:candidate" || comparison.Left.Source != "input:candidate" {
			t.Fatalf("comparison %d fixed/read provenance = %#v / %#v", i, comparison, read)
		}
		if replacement.Target == "" || replacement.TargetActivation == 0 || replacement.PriorPair == nil || replacement.Pair == nil {
			t.Fatalf("replacement %d lacks completed-result linkage: %#v", i, replacement)
		}
		if i+1 < len(replacements) {
			var nextGuard *TraceEvent
			for j := range x.Trace {
				e := &x.Trace[j]
				if e.Step > replacement.Step && e.Kind == "first_component" && e.Origin.Path == "" {
					nextGuard = e
					break
				}
			}
			if nextGuard == nil || nextGuard.Pair == nil || *nextGuard.Pair != *replacement.Pair || nextGuard.Source != replacement.Source || nextGuard.SourceActivation != replacement.SourceActivation {
				t.Fatalf("replacement %d to next guard = %#v / %#v", i, replacement, nextGuard)
			}
		}
	}

	renamed := compile30(t, strings.Replace(lowerBoundPosition30, "lower-bound narrowing", "interval narrowing", 1), func(_ *Context, v *Vocabulary) {
		term := &v.Terms[len(v.Terms)-1]
		term.ID, term.Canonical, term.Forms = "renamed-narrowing", "interval narrowing", []string{"interval narrowing"}
		term.Participants = []Participant{{Name: "result", Type: "pair<int64,int64>"}, {Name: "state", Type: "pair<int64,int64>"}, {Name: "parameter", Type: "int64"}, {Name: "source", Type: "sequence<int64>"}}
		definition := &v.Definitions[len(v.Definitions)-1]
		definition.ID, definition.BodyFile = "renamed-narrowing-body", "renamed-narrowing.txt"
		definition.Participants = []Formal{
			{ID: "needle", Forms: []string{"the sought value"}, Type: "int64", Access: "read_only"},
			{ID: "table", Forms: []string{"the sorted values"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "range", Forms: []string{"the current range"}, Type: "pair<int64,int64>", Access: "read_only"},
		}
		term.Realization.Definition = definition.ID
		term.Realization.Bindings = []Binding{{Formal: "table", Actual: "source"}, {Formal: "range", Actual: "state"}, {Formal: "needle", Actual: "parameter"}}
		v.Sources[definition.BodyFile] = strings.NewReplacer("the input interval", "the current range", "the input sequence", "the sorted values", "the target value", "the sought value").Replace(lowerBoundBody30)
		delete(v.Sources, "lower-bound.txt")
	})
	renamedRun, err := Execute(renamed, inputs30([]int64{1, 3, 3, 7}, Pair{0, 4}, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || renamedRun.Integer == nil || *renamedRun.Integer != 1 {
		t.Fatalf("metadata-independent mapping = %v/%#v", err, renamedRun.Integer)
	}
}

func TestCheckpoint30DiagnosticsPreflightAndAtomicFailure(t *testing.T) {
	for _, tc := range []struct{ source, category string }{
		{strings.Replace(lowerBoundPosition30, " for the candidate", "", 1), "syntax"},
		{strings.Replace(lowerBoundPosition30, "the candidate", "the reference sequence", 1), "type"},
		{strings.Replace(lowerBoundPosition30, "the reference sequence", "the candidate", 1), "type"},
		{strings.Replace(lowerBoundPosition30, "the initial interval", "the initial value", 1), "type"},
		{lowerBoundPosition30 + " trailing", "syntax"},
	} {
		c, v, p := checkpoint30Config(t)
		_, err := Compile(tc.source, c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category {
			t.Fatalf("diagnostic %s = %#v", tc.category, err)
		}
	}
	c, v, p := checkpoint30Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "overlap-sequence", Forms: []string{"value"}, Type: "sequence<int64>"})
	for i := range v.Terms {
		if v.Terms[i].ID == "sequence-number" {
			v.Terms[i].Forms = append(v.Terms[i].Forms, "that computed")
		}
	}
	_, ambiguityErr := Compile("First compute one. Then compute one. Then compute that computed value. Then "+lowerBoundPosition30, c, v, p)
	var ambiguity *Diagnostic
	if !errors.As(ambiguityErr, &ambiguity) || ambiguity.Category != "reference" {
		t.Fatalf("cross-family ambiguity = %#v", ambiguityErr)
	}
	var candidateIDs []string
	for _, candidate := range ambiguity.Candidates {
		candidateIDs = append(candidateIDs, candidate.ID)
	}
	// Definition bodies are validated before the requested outer body. The new
	// integer-concept collision therefore exposes the ambiguity in the existing
	// prepared-filter definition as soon as that source uses the colliding phrase.
	if !reflect.DeepEqual(candidateIDs, []string{"preparation1:scalar-expression", "sequence-number"}) {
		t.Fatalf("cross-family candidates = %v", candidateIDs)
	}

	broken := *compile30(t, lowerBoundPosition30, nil)
	broken.Body = cloneNodeForTest(t, broken.Body)
	marked := false
	visitNodes(broken.Body, func(n *Node) {
		if !marked && n.Kind == "indexed_read" {
			n.Deferred = true
			marked = true
		}
	})
	x, err := Execute(&broken, inputs30(nil, Pair{}, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var d *Diagnostic
	if !marked || !errors.As(err, &d) || d.Category != "execution_deferred" || x.Steps != 0 {
		t.Fatalf("whole-tree preflight = %v/%v/%d", marked, err, x.Steps)
	}

	bounds, err := Execute(compile30(t, lowerBoundPosition30, nil), inputs30([]int64{1}, Pair{1, 2}, 1), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(err, &d) || d.Category != "execution_bounds" || bounds.Integer != nil || count24(bounds, "accumulator_replace") != 0 {
		t.Fatalf("bounds atomicity = %v/%#v", err, bounds.Integer)
	}
	full := run30(t, lowerBoundPosition30, []int64{1, 3, 5}, Pair{0, 3}, 4)
	midpointStep, readStep, pairStep, replaceStep := uint64(0), uint64(0), uint64(0), uint64(0)
	for _, e := range full.Trace {
		if e.Kind == "checked_subtraction" && midpointStep == 0 {
			midpointStep = e.Step
		}
		if e.Kind == "indexed_read" && readStep == 0 {
			readStep = e.Step
		}
		if e.Kind == "pair_construct" && pairStep == 0 {
			pairStep = e.Step
		}
		if e.Kind == "accumulator_replace" && replaceStep == 0 {
			replaceStep = e.Step
		}
	}
	for _, budget := range []uint64{midpointStep - 1, readStep, pairStep - 1, replaceStep - 1} {
		cut, cutErr := Execute(compile30(t, lowerBoundPosition30, nil), inputs30([]int64{1, 3, 5}, Pair{0, 3}, 4), ExecutionOptions{StepBudget: budget, Trace: true})
		if !errors.As(cutErr, &d) || d.Category != "execution_budget" || cut.Integer != nil || count24(cut, "accumulator_replace") != 0 {
			t.Fatalf("budget %d = %v", budget, cutErr)
		}
	}
	overflow, overflowErr := Execute(compile30(t, lowerBoundPosition30, nil), inputs30([]int64{0}, Pair{math.MinInt64, math.MaxInt64}, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(overflowErr, &d) || d.Category != "execution_overflow" || overflow.Integer != nil || len(indexedEvents(overflow)) != 0 || count24(overflow, "accumulator_replace") != 0 {
		t.Fatalf("internal arithmetic failure = %v/%#v", overflowErr, overflow.Integer)
	}
}

func TestCheckpoint30NestedOrdinaryInstancesAndIsolation(t *testing.T) {
	c, v, p := checkpoint30Config(t)
	c.Inputs = append(c.Inputs,
		Input{ID: "alternate-reference", Forms: []string{"the alternate reference"}, Type: "sequence<int64>"},
		Input{ID: "alternate-interval", Forms: []string{"the alternate interval"}, Type: "pair<int64,int64>"},
		Input{ID: "alternate-target", Forms: []string{"the alternate target"}, Type: "int64"},
	)
	v.Definitions = append(v.Definitions, Definition{
		ID: "lower-bound-wrapper", Result: "int64", BodyFile: "lower-bound-wrapper.txt",
		Participants: []Formal{
			{ID: "wrapper-sequence", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "wrapper-interval", Forms: []string{"the supplied interval"}, Type: "pair<int64,int64>", Access: "read_only"},
			{ID: "wrapper-target", Forms: []string{"the supplied target"}, Type: "int64", Access: "read_only"},
		},
	})
	v.Sources["lower-bound-wrapper.txt"] = "First compute a copy of the supplied sequence. Then " + strings.NewReplacer("the initial interval", "the supplied interval", "the reference sequence", "that copy", "the candidate", "the supplied target").Replace(lowerBoundPosition30)
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "lower-bound-wrapper", Bindings: []Binding{{Formal: "wrapper-target", Actual: "parameter"}, {Formal: "wrapper-sequence", Actual: "source"}, {Formal: "wrapper-interval", Actual: "state"}}}
	makeInstance := func(source, state, parameter string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{
			"source": {ID: "input:" + source, Type: "sequence<int64>"}, "state": {ID: "input:" + state, Type: "pair<int64,int64>"}, "parameter": {ID: "input:" + parameter, Type: "int64"},
		}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	first := makeInstance("reference", "initial-interval", "candidate")
	second := makeInstance("alternate-reference", "alternate-interval", "alternate-target")
	locals := func(root *Node) map[string]bool {
		ids := map[string]bool{}
		visitNodes(root, func(n *Node) {
			if n.ID != "" {
				ids[n.ID] = true
			}
			if n.Binder != nil {
				ids[n.Binder.ID] = true
			}
			if n.Store != nil {
				ids[n.Store.ID] = true
			}
			if n.Kind == "exit_iteration" {
				ids[n.Target] = true
			}
		})
		return ids
	}
	secondLocals := locals(second)
	for id := range locals(first) {
		if secondLocals[id] {
			t.Fatalf("nested local reused: %s", id)
		}
	}
	binder := Binder{ID: r.id("discardedLowerBound"), Type: "int64", Origin: Origin{Kind: "test"}}
	body, err := r.consumeResult(first, binder, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	firstInput := []int64{1, 3, 3}
	secondInput := []int64{2, 4, 6, 8}
	in := inputs30(firstInput, Pair{0, 3}, 3)
	in["alternate-reference"] = RuntimeSequence(secondInput)
	in["alternate-interval"] = RuntimePair(1, 4)
	in["alternate-target"] = RuntimeInt(7)
	x, err := Execute(&Composition{Body: body, Inputs: c.Inputs}, in, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Integer == nil || *x.Integer != 3 {
		t.Fatalf("nested continuation/result = %v/%#v", err, x.Integer)
	}
	if !reflect.DeepEqual(firstInput, []int64{1, 3, 3}) || !reflect.DeepEqual(secondInput, []int64{2, 4, 6, 8}) {
		t.Fatal("ordinary instances mutated caller inputs")
	}
	wrappers := definitionEvents(x, "lower-bound-wrapper")
	if len(wrappers) != 4 || wrappers[0].SemanticID == wrappers[2].SemanticID || wrappers[0].Activation == wrappers[2].Activation {
		t.Fatalf("wrapper freshness = %#v", wrappers)
	}
	transitionIDs := map[string]bool{}
	for _, e := range definitionEvents(x, "lower-bound-body") {
		if e.Kind == "definition_enter" {
			transitionIDs[e.SemanticID] = true
		}
	}
	if len(transitionIDs) != 2 {
		t.Fatalf("transition instance identities = %v", transitionIDs)
	}
}

func TestCheckpoint30FrameAndScopeDiagnostics(t *testing.T) {
	for _, mutate := range []func(*Vocabulary){
		func(v *Vocabulary) {
			v.Terms[len(v.Terms)-1].Realization.Bindings = v.Terms[len(v.Terms)-1].Realization.Bindings[:2]
		},
		func(v *Vocabulary) {
			v.Terms[len(v.Terms)-1].Realization.Bindings = append(v.Terms[len(v.Terms)-1].Realization.Bindings, Binding{Formal: "target", Actual: "parameter"})
		},
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Realization.Bindings[0].Actual = "unknown" },
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Realization.Bindings[0].Formal = "unknown" },
	} {
		c, v, p := checkpoint30Config(t)
		mutate(&v)
		_, err := Compile(lowerBoundPosition30, c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != "definition_binding" {
			t.Fatalf("realization diagnostic = %#v", err)
		}
	}
	for _, mutate := range []func(*Vocabulary){
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Participants[0].Type = "sequence<int64>" },
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Participants[2].Name = "unknown-role" },
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Participants[3].Type = "int64" },
		func(v *Vocabulary) { v.Terms[len(v.Terms)-1].Participants[1].Type = "int64" },
	} {
		c, v, p := checkpoint30Config(t)
		mutate(&v)
		_, err := Compile(lowerBoundPosition30, c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != "metadata" {
			t.Fatalf("frame diagnostic = %#v", err)
		}
	}
	c, v, p := checkpoint30Config(t)
	v.Sources["lower-bound.txt"] = strings.Replace(lowerBoundBody30, "the target value", "the candidate", 1)
	_, err := Compile(lowerBoundPosition30, c, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "reference" {
		t.Fatalf("implicit capture = %#v", err)
	}

	c, v, p = checkpoint30Config(t)
	computedSource := strings.Replace(lowerBoundPosition30, "for the candidate", "for the sum of the candidate and one using checked addition", 1)
	_, err = Compile(computedSource, c, v, p)
	if !errors.As(err, &d) || (d.Category != "reference" && d.Category != "syntax") {
		t.Fatalf("computed reference-only target = %#v", err)
	}
	c, v, p = checkpoint30Config(t)
	missingSource := strings.Replace(lowerBoundPosition30, " in the reference sequence", "", 1)
	_, err = Compile(missingSource, c, v, p)
	if !errors.As(err, &d) || d.Category != "syntax" {
		t.Fatalf("missing source = %#v", err)
	}
	c, v, p = checkpoint30Config(t)
	computedSequence := strings.Replace(lowerBoundPosition30, "in the reference sequence", "in a copy of the reference sequence", 1)
	_, err = Compile(computedSequence, c, v, p)
	if !errors.As(err, &d) || (d.Category != "type" && d.Category != "reference") {
		t.Fatalf("computed reference-only source = %#v", err)
	}
	c, v, p = checkpoint30Config(t)
	noParameter := strings.Replace(indexedSumFinal26, ". Before", " for the candidate. Before", 1)
	_, err = Compile(noParameter, c, v, p)
	if !errors.As(err, &d) || d.Category != "syntax" {
		t.Fatalf("target supplied to old transition = %#v", err)
	}
}
