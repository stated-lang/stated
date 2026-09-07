package engineering

import (
	"errors"
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

const (
	nonadjacent39 = "Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using nonadjacent continuation over the input sequence. Return the completed table."
	prepared39    = "First compute a copy of the input sequence. Then Build a table from the seed values in encounter order. Until its length reaches the requested length, extend it using nonadjacent continuation over that copy. Return the completed table."
	derived39     = "First compute the sum of the length of the input sequence and the sum of one and one using checked addition using checked addition. Then Build a table from the seed values in encounter order. Until its length reaches that computed value length, extend it using nonadjacent continuation over the input sequence. Return the completed table."
)

func nonadjacentBody39() string {
	return "First compute the sum of the value at position the difference of the next position and the sum of one and one using checked addition using checked subtraction in the completed table and the value at position the difference of the next position and the sum of one and one using checked addition using checked subtraction in the problem input using checked addition. Then if that computed value is greater than the value at position the difference of the next position and one using checked subtraction in the completed table, Return that computed value. Otherwise, Return the value at position the difference of the next position and one using checked subtraction in the completed table."
}

func checkpoint39Config(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint38Config(t)
	c.Inputs = append(c.Inputs, Input{ID: "input", Forms: []string{"the input sequence"}, Type: "sequence<int64>"})
	v.Definitions = append(v.Definitions, Definition{ID: "nonadjacent-continuation", Result: "int64", BodyFile: "nonadjacent-continuation.txt", Participants: []Formal{
		{ID: "problem", Forms: []string{"the problem input"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "position", Forms: []string{"the next position"}, Type: "int64", Access: "read_only"},
		{ID: "table", Forms: []string{"the completed table"}, Type: "sequence<int64>", Access: "read_only"},
	}})
	v.Sources["nonadjacent-continuation.txt"] = nonadjacentBody39()
	v.Terms = append(v.Terms, Term{
		ID: "nonadjacent-continuation", Canonical: "nonadjacent continuation", Forms: []string{"nonadjacent continuation"}, Category: "integer_concept", Operation: "parameterized_produce",
		Participants: []Participant{{Name: "input", Type: "sequence<int64>"}, {Name: "result", Type: "int64"}, {Name: "source", Type: "sequence<int64>"}, {Name: "parameter", Type: "int64"}},
		Definition:   "Apply the ordinary input-dependent recurrence definition.", Realization: &Realization{Kind: "composed", Definition: "nonadjacent-continuation", Bindings: []Binding{{Formal: "position", Actual: "parameter"}, {Formal: "table", Actual: "source"}, {Formal: "problem", Actual: "input"}}},
	})
	return c, v, p
}

func compile39(t *testing.T, source string, mutate func(*Context, *Vocabulary)) *Composition {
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

func run39(t *testing.T, source string, input, seeds []int64, length int64, trace bool) (Execution, error) {
	t.Helper()
	return Execute(compile39(t, source, nil), map[string]RuntimeValue{"input": RuntimeSequence(input), "seeds": RuntimeSequence(seeds), "length": RuntimeInt(length)}, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: trace})
}

func TestCheckpoint39RequiredResultsAndTrace(t *testing.T) {
	cases := []struct {
		input, want []int64
	}{
		{[]int64{4, 7, 4, 8, 7}, []int64{0, 0, 4, 7, 8, 15, 15}},
		{[]int64{}, []int64{0, 0}},
		{[]int64{-4, -1, -7}, []int64{0, 0, 0, 0, 0}},
		{[]int64{5}, []int64{0, 0, 5}},
		{[]int64{2, 1, 1, 2}, []int64{0, 0, 2, 2, 3, 4}},
		{[]int64{5, 5}, []int64{0, 0, 5, 5}},
	}
	for _, tc := range cases {
		x, err := run39(t, nonadjacent39, tc.input, []int64{0, 0}, int64(len(tc.input)+2), true)
		if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.want) {
			t.Fatalf("input=%v result=%v err=%v", tc.input, x.Collection, err)
		}
	}
	x, err := run39(t, nonadjacent39, []int64{4, 7, 4, 8, 7}, []int64{0, 0}, 7, true)
	if err != nil {
		t.Fatal(err)
	}
	var positions, candidates, previous []int64
	var comparisons []bool
	calls := 0
	for _, event := range x.Trace {
		switch {
		case event.Kind == "definition_enter" && event.Definition == "nonadjacent-continuation":
			calls++
			for _, binding := range event.Bindings {
				if binding.Formal == "position" {
					positions = append(positions, *binding.Value)
				}
			}
		case event.Kind == "result_bind" && event.Origin.Path == "nonadjacent-continuation.txt" && event.Value != nil && strings.Contains(event.SemanticID, "preparedResult"):
			candidates = append(candidates, *event.Value)
		case event.Kind == "greater_than" && event.Origin.Path == "nonadjacent-continuation.txt":
			previous = append(previous, event.Right.Value)
			comparisons = append(comparisons, *event.Result)
		}
	}
	if calls != 5 || len(traceKind38(x, "sequence_length")) != 6 || !reflect.DeepEqual(positions, []int64{2, 3, 4, 5, 6}) || !reflect.DeepEqual(candidates, []int64{4, 7, 8, 15, 15}) || !reflect.DeepEqual(previous, []int64{0, 4, 7, 8, 15}) || !reflect.DeepEqual(comparisons, []bool{true, true, true, true, false}) {
		t.Fatalf("trace calls=%d guards=%d positions=%v candidates=%v previous=%v comparisons=%v", calls, len(traceKind38(x, "sequence_length")), positions, candidates, previous, comparisons)
	}
	input, seeds := []int64{4, 7, 4}, []int64{0, 0}
	owned, err := run39(t, nonadjacent39, input, seeds, 5, false)
	if err != nil {
		t.Fatal(err)
	}
	(*owned.Collection)[2] = 99
	if !reflect.DeepEqual(input, []int64{4, 7, 4}) || !reflect.DeepEqual(seeds, []int64{0, 0}) {
		t.Fatalf("recurrence or returned result mutated source input=%v seeds=%v", input, seeds)
	}
}

func exhaustiveNonadjacent39(values []int64) int64 {
	best := int64(0)
	for mask := 0; mask < 1<<len(values); mask++ {
		valid, sum := true, int64(0)
		for i, value := range values {
			if mask&(1<<i) == 0 {
				continue
			}
			if i > 0 && mask&(1<<(i-1)) != 0 {
				valid = false
				break
			}
			sum += value
		}
		if valid && sum > best {
			best = sum
		}
	}
	return best
}

func TestCheckpoint39SeededExhaustiveOracle(t *testing.T) {
	rng := rand.New(rand.NewSource(39))
	for n := 0; n <= 8; n++ {
		for sample := 0; sample < 8; sample++ {
			values := make([]int64, n)
			for i := range values {
				values[i] = int64(rng.Intn(11) - 5)
			}
			x, err := run39(t, nonadjacent39, values, []int64{0, 0}, int64(n+2), false)
			if err != nil {
				t.Fatal(err)
			}
			for prefix := 0; prefix <= n; prefix++ {
				if (*x.Collection)[prefix+1] != exhaustiveNonadjacent39(values[:prefix]) {
					t.Fatalf("values=%v prefix=%d table=%v", values, prefix, *x.Collection)
				}
			}
		}
	}
}

func TestCheckpoint39PreparedSourceDerivedLengthAndFailures(t *testing.T) {
	input := []int64{4, 7, 4, 8, 7}
	for _, source := range []string{prepared39, derived39} {
		x, err := run39(t, source, input, []int64{0, 0}, 7, true)
		if err != nil || !reflect.DeepEqual(*x.Collection, []int64{0, 0, 4, 7, 8, 15, 15}) {
			t.Fatalf("prepared=%v/%v", x.Collection, err)
		}
		if source == prepared39 {
			if len(definitionEvents(x, "integer-sequence-copy")) != 2 {
				t.Fatalf("prepared source evaluated more than once: %#v", definitionEvents(x, "integer-sequence-copy"))
			}
			var problemSources map[string]uint64 = map[string]uint64{}
			for _, event := range x.Trace {
				if event.Kind == "definition_enter" && event.Definition == "nonadjacent-continuation" {
					for _, binding := range event.Bindings {
						if binding.Formal == "problem" {
							problemSources[binding.Source] = binding.SourceActivation
						}
					}
				}
			}
			copyReturn, storeCreate := uint64(0), uint64(0)
			for _, event := range x.Trace {
				if event.Kind == "definition_return" && event.Definition == "integer-sequence-copy" {
					copyReturn = event.Step
				}
				if event.Kind == "store_create" && copyReturn != 0 && storeCreate == 0 {
					storeCreate = event.Step
				}
			}
			if len(problemSources) != 1 || copyReturn == 0 || storeCreate == 0 || copyReturn >= storeCreate {
				t.Fatalf("prepared recurrence source identities=%v", problemSources)
			}
		} else {
			lengths, additions := 0, 0
			firstStore := uint64(0)
			for _, event := range x.Trace {
				if event.Kind == "store_create" && firstStore == 0 {
					firstStore = event.Step
				}
				if event.Kind == "sequence_length" && event.Source == "input:input" {
					lengths++
				}
				if event.Kind == "checked_addition" && event.Origin.Path == "" && firstStore == 0 {
					additions++
				}
			}
			if lengths != 1 || additions != 2 {
				t.Fatalf("derived length used lengths/additions=%d/%d", lengths, additions)
			}
		}
	}
	overflow, err := run39(t, nonadjacent39, []int64{math.MaxInt64, 0, 1}, []int64{0, 0}, 5, true)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "execution_overflow" || overflow.Collection != nil || len(traceKind38(overflow, "insert")) != 4 {
		t.Fatalf("overflow=%v %#v", err, overflow)
	}
	if len(definitionEvents(overflow, "nonadjacent-continuation")) != 6 || len(traceKind38(overflow, "store_release")) != 1 {
		t.Fatalf("overflow invocation/cleanup=%d/%d", len(definitionEvents(overflow, "nonadjacent-continuation")), len(traceKind38(overflow, "store_release")))
	}
	if reached, err := run39(t, nonadjacent39, []int64{5}, []int64{0, 0}, 4, true); !errors.As(err, &diagnostic) || diagnostic.Category != "execution_bounds" || reached.Collection != nil {
		t.Fatalf("bounds=%v %#v", err, reached)
	}
	if short, err := run39(t, nonadjacent39, []int64{5}, []int64{0, 0}, 3, true); err != nil || !reflect.DeepEqual(*short.Collection, []int64{0, 0, 5}) {
		t.Fatalf("short=%v/%v", short.Collection, err)
	}
	again, err := run39(t, nonadjacent39, []int64{2, 1, 1, 2}, []int64{0, 0}, 6, false)
	if err != nil || !reflect.DeepEqual(*again.Collection, []int64{0, 0, 2, 2, 3, 4}) {
		t.Fatalf("subsequent execution=%v/%v", again.Collection, err)
	}
}

func TestCheckpoint39ReadAndResultProvenance(t *testing.T) {
	x, err := run39(t, nonadjacent39, []int64{4, 7, 4, 8, 7}, []int64{0, 0}, 7, true)
	if err != nil {
		t.Fatal(err)
	}
	reads := traceKind38(x, "indexed_read")
	wantSources := []string{}
	wantPositions := []int{}
	for k := 2; k <= 6; k++ {
		wantSources = append(wantSources, "table", "input", "table")
		wantPositions = append(wantPositions, k-2, k-2, k-1)
		if k == 6 {
			wantSources = append(wantSources, "table")
			wantPositions = append(wantPositions, k-1)
		}
	}
	if len(reads) != len(wantSources) {
		t.Fatalf("reads=%d want=%d", len(reads), len(wantSources))
	}
	tableSource, tableActivation := "", uint64(0)
	for _, event := range traceKind38(x, "sequence_length") {
		if event.Source != "input:input" {
			tableSource, tableActivation = event.Source, event.SourceActivation
			break
		}
	}
	for i, read := range reads {
		wantSource, wantActivation := "input:input", uint64(0)
		if wantSources[i] == "table" {
			wantSource, wantActivation = tableSource, tableActivation
		}
		if read.Source != wantSource || read.SourceActivation != wantActivation || read.Position == nil || *read.Position != wantPositions[i] {
			t.Fatalf("read %d=%#v want %s/%d/%d", i, read, wantSource, wantActivation, wantPositions[i])
		}
	}
	// Follow resolved reference and activation identities through the complete
	// chain. This does not infer provenance from equal integer values or from
	// generated-name substrings.
	var comparisons, returns, appends []TraceEvent
	for _, event := range x.Trace {
		switch {
		case event.Kind == "greater_than" && event.Origin.Path == "nonadjacent-continuation.txt":
			comparisons = append(comparisons, event)
		case event.Kind == "definition_return" && event.Definition == "nonadjacent-continuation":
			returns = append(returns, event)
		case event.Kind == "insert" && event.Position != nil && *event.Position >= 2:
			appends = append(appends, event)
		}
	}
	if len(comparisons) != 5 || len(returns) != 5 || len(appends) != 5 {
		t.Fatalf("provenance event counts=%d/%d/%d", len(comparisons), len(returns), len(appends))
	}
	for i := range comparisons {
		comparison, returned, appendEvent := comparisons[i], returns[i], appends[i]
		var candidateBind, candidateProducer, branchProducer, outerBind *TraceEvent
		for j := range x.Trace {
			event := &x.Trace[j]
			if event.Kind == "result_bind" && comparison.Left != nil && event.SemanticID == comparison.Left.Reference && event.Activation == comparison.Left.ReferenceActivation && event.Step < comparison.Step {
				candidateBind = event
			}
			if appendEvent.Left != nil && event.Kind == "result_bind" && event.SemanticID == appendEvent.Left.Reference && event.Activation == appendEvent.Left.ReferenceActivation && returned.Step <= event.Step && event.Step <= appendEvent.Step {
				outerBind = event
			}
			if event.SemanticID == returned.Source && event.Activation == returned.SourceActivation && comparison.Step <= event.Step && event.Step <= returned.Step {
				branchProducer = event
			}
		}
		if candidateBind != nil {
			for j := range x.Trace {
				event := &x.Trace[j]
				if event.SemanticID == candidateBind.Source && event.Activation == candidateBind.SourceActivation && event.Step <= candidateBind.Step {
					candidateProducer = event
				}
			}
		}
		selectedBranch := false
		if comparison.Result != nil && *comparison.Result {
			selectedBranch = comparison.Left != nil && returned.Source == comparison.Left.Source && returned.SourceActivation == comparison.Left.SourceActivation
		} else {
			selectedBranch = branchProducer != nil && branchProducer.Value != nil && returned.Value != nil && *branchProducer.Value == *returned.Value
		}
		if candidateBind == nil || candidateProducer == nil || candidateBind.SourceActivation != candidateProducer.Activation || !selectedBranch || returned.Value == nil || outerBind == nil || appendEvent.Left == nil || appendEvent.Left.ReferenceActivation != outerBind.Activation || outerBind.Source != returned.Source || outerBind.SourceActivation != returned.SourceActivation || appendEvent.Left.Source != outerBind.Source || appendEvent.Left.SourceActivation != outerBind.SourceActivation || appendEvent.Value == nil || *returned.Value != *appendEvent.Value {
			t.Fatalf("broken candidate/result chain %d: producer=%#v bind=%#v comparison=%#v branch=%#v return=%#v outer=%#v append=%#v", i, candidateProducer, candidateBind, comparison, branchProducer, returned, outerBind, appendEvent)
		}
	}
}

func TestCheckpoint39BudgetAndSkippedPreflight(t *testing.T) {
	full, err := run39(t, nonadjacent39, []int64{4}, []int64{0, 0}, 3, true)
	if err != nil {
		t.Fatal(err)
	}
	reads := traceKind38(full, "indexed_read")
	var returned TraceEvent
	for _, event := range full.Trace {
		if event.Kind == "definition_return" && event.Definition == "nonadjacent-continuation" {
			returned = event
		}
	}
	for _, boundary := range []uint64{reads[1].Step - 1, returned.Step} {
		cut, cutErr := Execute(compile39(t, nonadjacent39, nil), map[string]RuntimeValue{"input": RuntimeSequence([]int64{4}), "seeds": RuntimeSequence([]int64{0, 0}), "length": RuntimeInt(3)}, ExecutionOptions{StepBudget: boundary, Trace: true})
		var diagnostic *Diagnostic
		if !errors.As(cutErr, &diagnostic) || diagnostic.Category != "execution_budget" || cut.Collection != nil || len(traceKind38(cut, "insert")) != 2 {
			t.Fatalf("budget %d=%v %#v", boundary, cutErr, cut)
		}
	}
	broken := *compile39(t, nonadjacent39, nil)
	broken.Body = cloneNode36(t, broken.Body)
	visitNodes(broken.Body, func(n *Node) {
		if n.Kind == "indexed_read" && n.Source != nil && n.Source.ID == "input:input" {
			n.Kind = "unsupported_external_read"
		}
	})
	pre, preErr := Execute(&broken, map[string]RuntimeValue{"input": RuntimeSequence(nil), "seeds": RuntimeSequence([]int64{0, 0}), "length": RuntimeInt(2)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	var diagnostic *Diagnostic
	if !errors.As(preErr, &diagnostic) || diagnostic.Category != "execution_unsupported" || pre.Steps != 0 {
		t.Fatalf("preflight=%v %#v", preErr, pre)
	}
}

func TestCheckpoint39Checkpoint38CollisionAmbiguity(t *testing.T) {
	c, v, p := checkpoint38Config(t)
	bad := Term{ID: "incompatible-position-collision", Canonical: "position addition", Forms: []string{"position addition"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "source", Type: "sequence<int64>"}, {Name: "result", Type: "int64"}}, Definition: "A valid unary declaration incompatible with tabulation recurrence use.", Realization: &Realization{Kind: "composed", Definition: "sequence-length-wrapper", Bindings: []Binding{{Formal: "source", Actual: "source"}}}}
	v.Terms = append(v.Terms, bad)
	_, err := Compile(position38, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) != 2 {
		t.Fatalf("collision=%v", err)
	}
}

func TestCheckpoint39SourceReplacementAndHistoricalCompatibility(t *testing.T) {
	d := compile39(t, nonadjacent39, func(_ *Context, v *Vocabulary) {
		v.Sources["nonadjacent-continuation.txt"] = "Return the value at position the difference of the next position and the sum of one and one using checked addition using checked subtraction in the problem input."
	})
	x, err := Execute(d, map[string]RuntimeValue{"input": RuntimeSequence([]int64{4, 7, 4, 8, 7}), "seeds": RuntimeSequence([]int64{0, 0}), "length": RuntimeInt(7)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{0, 0, 4, 7, 4, 8, 7}) {
		t.Fatalf("replacement=%v/%v", x.Collection, err)
	}
	restored, err := run39(t, nonadjacent39, []int64{4, 7, 4, 8, 7}, []int64{0, 0}, 7, false)
	if err != nil || !reflect.DeepEqual(*restored.Collection, []int64{0, 0, 4, 7, 8, 15, 15}) {
		t.Fatalf("restore=%v/%v", restored.Collection, err)
	}
	fibonacci, err := run39(t, fibonacci38, []int64{99}, []int64{0, 1}, 8, false)
	if err != nil || !reflect.DeepEqual(*fibonacci.Collection, []int64{0, 1, 1, 2, 3, 5, 8, 13}) || fibonacci.Steps != 174 {
		t.Fatalf("historical Fibonacci=%v/%d/%v", fibonacci.Collection, fibonacci.Steps, err)
	}
	position, err := run39(t, position38, []int64{99}, []int64{10}, 5, false)
	if err != nil || !reflect.DeepEqual(*position.Collection, []int64{10, 11, 13, 16, 20}) || position.Steps != 91 {
		t.Fatalf("historical position=%v/%d/%v", position.Collection, position.Steps, err)
	}
	if _, err := Compile(strings.Replace(fibonacci38, ". Return", " over the input sequence. Return", 1), func() Context { c, _, _ := checkpoint39Config(t); return c }(), func() Vocabulary { _, v, _ := checkpoint39Config(t); return v }(), func() Profile { _, _, p := checkpoint39Config(t); return p }()); err == nil {
		t.Fatal("historical recurrence silently accepted external source")
	}
}

func TestCheckpoint39MetadataRenamingAndDiagnostics(t *testing.T) {
	renamedSource := strings.Replace(nonadjacent39, "nonadjacent continuation", "separated-choice recurrence", 1)
	d := compile39(t, renamedSource, func(_ *Context, v *Vocabulary) {
		for i := range v.Terms {
			if v.Terms[i].ID == "nonadjacent-continuation" {
				v.Terms[i].Canonical = "separated-choice recurrence"
				v.Terms[i].Forms = []string{"separated-choice recurrence"}
				bindings := v.Terms[i].Realization.Bindings
				bindings[0], bindings[2] = bindings[2], bindings[0]
			}
		}
		for i := range v.Definitions {
			if v.Definitions[i].ID == "nonadjacent-continuation" {
				formals := v.Definitions[i].Participants
				formals[0], formals[2] = formals[2], formals[0]
			}
		}
	})
	x, err := Execute(d, map[string]RuntimeValue{"input": RuntimeSequence([]int64{4, 7, 4}), "seeds": RuntimeSequence([]int64{0, 0}), "length": RuntimeInt(5)}, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{0, 0, 4, 7, 8}) {
		t.Fatalf("metadata-only changes=%v/%v", x.Collection, err)
	}

	for _, tc := range []struct {
		name, source string
		mutate       func(*Context, *Vocabulary)
	}{
		{"missing over", strings.Replace(nonadjacent39, " over the input sequence", " the input sequence", 1), nil},
		{"malformed over", strings.Replace(nonadjacent39, " over the input sequence", " alongside the input sequence", 1), nil},
		{"unresolved external", strings.Replace(nonadjacent39, "the input sequence", "the absent sequence", 1), nil},
		{"incompatible external", nonadjacent39, func(c *Context, _ *Vocabulary) { c.Inputs[2].Type = "int64" }},
		{"implicit caller capture", nonadjacent39, func(_ *Context, v *Vocabulary) {
			v.Sources["nonadjacent-continuation.txt"] = "Return the caller value."
		}},
		{"missing role", nonadjacent39, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "nonadjacent-continuation" {
					v.Terms[i].Participants = v.Terms[i].Participants[:3]
				}
			}
		}},
		{"duplicate role", nonadjacent39, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "nonadjacent-continuation" {
					v.Terms[i].Participants[1].Name = "input"
				}
			}
		}},
		{"unknown role", nonadjacent39, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "nonadjacent-continuation" {
					v.Terms[i].Participants[0].Name = "unknown"
				}
			}
		}},
		{"incompatible role", nonadjacent39, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "nonadjacent-continuation" {
					v.Terms[i].Participants[0].Type = "int64"
				}
			}
		}},
		{"incorrect binding", nonadjacent39, func(_ *Context, v *Vocabulary) {
			for i := range v.Terms {
				if v.Terms[i].ID == "nonadjacent-continuation" {
					v.Terms[i].Realization.Bindings[0].Actual = "input"
				}
			}
		}},
	} {
		c, v, p := checkpoint39Config(t)
		if tc.mutate != nil {
			tc.mutate(&c, &v)
		}
		if _, err := Compile(tc.source, c, v, p); err == nil {
			t.Errorf("accepted %s", tc.name)
		}
	}
}

func TestCheckpoint39EnclosingDefinitionInstancesAreFresh(t *testing.T) {
	_, v, p := checkpoint39Config(t)
	v.Definitions = append(v.Definitions, Definition{ID: "external-tabulation-wrapper", Result: "sequence<int64>", BodyFile: "external-tabulation-wrapper.txt", Participants: []Formal{
		{ID: "wrapper-input", Forms: []string{"the input sequence"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"},
		{ID: "wrapper-length", Forms: []string{"the requested"}, Type: "int64", Access: "read_only"},
	}})
	v.Sources["external-tabulation-wrapper.txt"] = nonadjacent39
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
	realization := Realization{Kind: "composed", Definition: "external-tabulation-wrapper", Bindings: []Binding{{Formal: "wrapper-length", Actual: "length"}, {Formal: "wrapper-input", Actual: "input"}, {Formal: "wrapper-seeds", Actual: "seeds"}}}
	makeInstance := func(prefix string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{
			"input": {ID: "input:" + prefix + "-input", Type: "sequence<int64>"}, "seeds": {ID: "input:" + prefix + "-seeds", Type: "sequence<int64>"}, "length": {ID: "input:" + prefix + "-length", Type: "int64"},
		}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	first, second := makeInstance("first"), makeInstance("second")
	joined, err := r.consumeResult(first, Binder{ID: "first-result", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: c.Inputs, Body: joined, Commitments: map[string]Commitment{}}
	ids := map[string]bool{}
	for _, instance := range []*Node{first, second} {
		local := map[string]bool{}
		visitNodes(instance, func(n *Node) {
			for _, id := range []string{n.ID, n.Target} {
				if id != "" {
					local[id] = true
				}
			}
			if n.Binder != nil {
				local[n.Binder.ID] = true
			}
			if n.Store != nil {
				local[n.Store.ID], local[n.Store.Owner] = true, true
			}
		})
		for id := range local {
			if ids[id] {
				t.Fatalf("reused instance identity %s", id)
			}
			ids[id] = true
		}
	}
	inputs := map[string]RuntimeValue{
		"first-input": RuntimeSequence([]int64{5}), "first-seeds": RuntimeSequence([]int64{0, 0}), "first-length": RuntimeInt(3),
		"second-input": RuntimeSequence([]int64{2, 1, 1, 2}), "second-seeds": RuntimeSequence([]int64{0, 0}), "second-length": RuntimeInt(6),
	}
	x, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(*x.Collection, []int64{0, 0, 2, 2, 3, 4}) {
		t.Fatalf("instances=%v/%v", x.Collection, err)
	}
	var wrapperCalls []TraceEvent
	for _, event := range x.Trace {
		if event.Kind == "definition_enter" && event.Definition == "external-tabulation-wrapper" {
			wrapperCalls = append(wrapperCalls, event)
		}
	}
	if len(wrapperCalls) != 2 {
		t.Fatalf("wrapper calls=%d", len(wrapperCalls))
	}
	for i, prefix := range []string{"first", "second"} {
		actuals := map[string]string{}
		for _, binding := range wrapperCalls[i].Bindings {
			actuals[binding.Formal] = binding.Actual
		}
		if actuals["wrapper-input"] != "input:"+prefix+"-input" || actuals["wrapper-seeds"] != "input:"+prefix+"-seeds" || actuals["wrapper-length"] != "input:"+prefix+"-length" {
			t.Fatalf("wrapper actuals %d=%v", i, actuals)
		}
	}
	again, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || !reflect.DeepEqual(x, again) {
		t.Fatal("instances not repeatable")
	}
	(*x.Collection)[0] = 99
	later, err := Execute(composition, inputs, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || !reflect.DeepEqual(*later.Collection, []int64{0, 0, 2, 2, 3, 4}) {
		t.Fatal("returned mutation escaped instance")
	}
}
