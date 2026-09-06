package engineering

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const preparedTransition28 = "First compute the value at position the first component of the input pair in the input sequence. Then if that computed value is greater than the second component of the input pair, Return the pair consisting of the sum of the first component of the input pair and one using checked addition and that computed value. Otherwise, Return the pair consisting of the sum of the first component of the input pair and one using checked addition and the second component of the input pair."

func checkpoint28Config(t *testing.T, prepared bool) (Context, Vocabulary, Profile) {
	t.Helper()
	c, v, p := checkpoint27Config(t)
	v.ScalarPreparationForms = []string{"that computed value"}
	for i := range v.Terms {
		if v.Terms[i].ID == "doubled-value" {
			v.Terms[i].ResultForms = append(v.Terms[i].ResultForms, "that doubled result")
		}
	}
	if prepared {
		v.Sources["indexed-maximum.txt"] = preparedTransition28
	}
	return c, v, p
}

func compile28(t *testing.T, source string, prepared bool, mutate func(*Context, *Vocabulary)) *Composition {
	t.Helper()
	c, v, p := checkpoint28Config(t, prepared)
	if mutate != nil {
		mutate(&c, &v)
	}
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func run28(t *testing.T, source string, prepared bool, values []int64, initial Pair) Execution {
	t.Helper()
	x, err := Execute(compile28(t, source, prepared, nil), inputs26(values, initial), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func readPositions28(x Execution) []int64 {
	var out []int64
	for _, event := range indexedEvents(x) {
		out = append(out, int64(*event.Position))
	}
	return out
}

func TestCheckpoint28PreparedMaximumReuseAndCompatibility(t *testing.T) {
	values := []int64{-3, 7, 4, 8, 7}
	prepared := run28(t, indexedMaxFinal27, true, values, Pair{0, -5})
	observation := run28(t, indexedMaxValue27, true, values, Pair{0, -5})
	prefix := run28(t, indexedMaxPrefix27, true, values, Pair{0, -5})
	inline := run28(t, indexedMaxPrefix27, false, values, Pair{0, -5})
	if prepared.Pair == nil || *prepared.Pair != (Pair{5, 8}) || observation.Integer == nil || *observation.Integer != 8 || prefix.Collection == nil || !reflect.DeepEqual(*prefix.Collection, []int64{-3, 7, 7, 8, 8}) {
		t.Fatalf("prepared results = %#v/%#v/%#v", prepared.Pair, observation.Integer, prefix.Collection)
	}
	if inline.Collection == nil || !reflect.DeepEqual(*inline.Collection, *prefix.Collection) || !reflect.DeepEqual(readPositions28(inline), []int64{0, 0, 1, 1, 2, 3, 3, 4}) || !reflect.DeepEqual(readPositions28(prefix), []int64{0, 1, 2, 3, 4}) {
		t.Fatalf("authored reuse = inline %v prepared %v", readPositions28(inline), readPositions28(prefix))
	}
	if len(definitionEvents(prefix, "indexed-maximum-body")) != 10 || count24(prefix, "accumulator_replace") != 5 || count24(prefix, "greater_than") != 11 {
		t.Fatalf("invocations/replacements/comparisons = %d/%d/%d", len(definitionEvents(prefix, "indexed-maximum-body"))/2, count24(prefix, "accumulator_replace"), count24(prefix, "greater_than"))
	}

	// Each read's ordinary result binding retains its semantic source and runtime
	// activation at both the comparison and the selected pair consumer.
	reads := indexedEvents(prefix)
	for _, read := range reads {
		var bind *TraceEvent
		for i := range prefix.Trace {
			e := &prefix.Trace[i]
			if e.Kind == "result_bind" && e.ResultType == "int64" && e.Source == read.SemanticID && e.SourceActivation == read.Activation {
				bind = e
				break
			}
		}
		if bind == nil {
			t.Fatalf("read was not bound: %#v", read)
		}
		comparisonUse := false
		for _, e := range prefix.Trace {
			for _, operand := range []*TraceOperand{e.Left, e.Right} {
				if operand != nil && operand.Reference == bind.SemanticID && operand.Source == read.SemanticID && operand.SourceActivation == read.Activation {
					if e.Kind == "greater_than" {
						comparisonUse = true
					}
				}
			}
		}
		if !comparisonUse {
			t.Fatalf("prepared read missing comparison provenance: %#v", bind)
		}
	}
	preparedUses := 0
	visitNodes(compile28(t, indexedMaxPrefix27, true, nil).Body, func(n *Node) {
		if n.Kind != "bind_result" || n.Binder == nil || len(n.Items) != 2 || n.Items[0].Kind != "indexed_read" {
			return
		}
		visitNodes(n.Items[1], func(consumer *Node) {
			for _, ref := range []*Reference{consumer.Source, consumer.Left, consumer.Right} {
				if ref != nil && ref.ID == n.Binder.ID {
					preparedUses++
				}
			}
		})
	})
	if preparedUses < 2 {
		t.Fatalf("prepared binder has %d static consumer edges", preparedUses)
	}
}

func TestCheckpoint28HistoricalReferenceCharging(t *testing.T) {
	checkpoint26 := run26(t, indexedSumFinal26, []int64{4, 7, 4, 8, 7}, Pair{0, 0})
	checkpoint27 := run27(t, indexedMaxFinal27, []int64{-3, 7, 4, 8, 7}, Pair{0, -5})
	if checkpoint26.Steps != 160 || checkpoint26.Pair == nil || *checkpoint26.Pair != (Pair{5, 30}) {
		t.Fatalf("checkpoint 26 compatibility = %d/%#v", checkpoint26.Steps, checkpoint26.Pair)
	}
	if checkpoint27.Steps != 191 || checkpoint27.Pair == nil || *checkpoint27.Pair != (Pair{5, 8}) {
		t.Fatalf("checkpoint 27 compatibility = %d/%#v", checkpoint27.Steps, checkpoint27.Pair)
	}
}

func TestCheckpoint28ScalarPreparationCompositionAndScope(t *testing.T) {
	cases := []struct {
		name, body        string
		threshold, cutoff int64
		want              int64
	}{
		{"addition conditional", "First compute the sum of the threshold and one using checked addition. Then if that computed value is greater than the cutoff, Return that computed value. Otherwise, Return the cutoff.", 4, 3, 5},
		{"dependent unary", "First compute the sum of the threshold and one using checked addition. Then compute the doubled value of that computed value. Then Return that doubled result.", 4, 0, 10},
		{"before integer", "First compute the sum of the threshold and one using checked addition. Then count the input values in encounter order. Include every occurrence.", 4, 0, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := checkpoint28Config(t, true)
			v.Definitions = append(v.Definitions, Definition{ID: "scalar-preparation-case", Result: "int64", BodyFile: "scalar-preparation-case.txt", Participants: []Formal{{ID: "threshold", Forms: []string{"the threshold"}, Type: "int64", Access: "read_only"}, {ID: "cutoff", Forms: []string{"the cutoff"}, Type: "int64", Access: "read_only"}, {ID: "input", Forms: []string{"the input"}, Type: "sequence<int64>", Access: "read_only"}}})
			v.Sources["scalar-preparation-case.txt"] = tc.body
			library, err := newDefinitionLibrary(v, p)
			if err != nil {
				t.Fatal(err)
			}
			if err = library.checkAll(); err != nil {
				t.Fatal(err)
			}
			r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
			n, err := r.instantiate(Realization{Kind: "composed", Definition: "scalar-preparation-case", Bindings: []Binding{{Formal: "threshold", Actual: "threshold"}, {Formal: "cutoff", Actual: "cutoff"}, {Formal: "input", Actual: "input"}}}, map[string]Reference{"threshold": {ID: "input:threshold", Type: "int64"}, "cutoff": {ID: "input:cutoff", Type: "int64"}, "input": {ID: "input:input", Type: "sequence<int64>"}}, Origin{Kind: "test"})
			if err != nil {
				t.Fatal(err)
			}
			x, err := Execute(&Composition{Body: n, Inputs: c.Inputs}, conditionalInputs27([]int64{2, 3, 4}, nil, tc.threshold, tc.cutoff), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
			if err != nil || x.Integer == nil || *x.Integer != tc.want {
				t.Fatalf("result = %v/%#v", err, x.Integer)
			}
		})
	}

	branchBody := "If the threshold is greater than the cutoff, First compute the sum of the threshold and one using checked addition. Then Return that computed value. Otherwise, Return the cutoff."
	d := compile28(t, conditionalInteger, true, nil)
	_ = d // Public direct scalar Return remains independently rejected below.
	c, v, p := checkpoint28Config(t, true)
	_, err := Compile(branchBody, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "syntax" {
		t.Fatalf("public scalar return restriction = %#v", err)
	}
	if _, err = Compile("First compute the initial pair. Then "+conditionalInteger, c, v, p); !errors.As(err, &diagnostic) || diagnostic.Category != "type" {
		t.Fatalf("pair preparation = %#v", err)
	}
	if _, err = Compile("First compute the reference sequence. Then "+conditionalInteger, c, v, p); !errors.As(err, &diagnostic) || diagnostic.Category != "type" {
		t.Fatalf("sequence scalar preparation = %#v", err)
	}
	sequence := "First compute the sum of the threshold and one using checked addition. Then collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	x, err := Execute(compile28(t, sequence, true, nil), conditionalInputs27([]int64{2, 3}, nil, 4, 0), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{2, 3}) || count24(x, "checked_addition") != 1 {
		t.Fatalf("preparation before sequence = %v/%#v", err, x.Collection)
	}
}

func TestCheckpoint28EagerSkippedFailureAndMaximumBounds(t *testing.T) {
	c, v, p := checkpoint28Config(t, true)
	addDefinition := func(body string) (*Node, error) {
		vv := v
		vv.Definitions = append(append([]Definition{}, v.Definitions...), Definition{ID: "failure-case", Result: "int64", BodyFile: "failure-case.txt", Participants: []Formal{{ID: "high", Forms: []string{"the high value"}, Type: "int64", Access: "read_only"}, {ID: "low", Forms: []string{"the low value"}, Type: "int64", Access: "read_only"}}})
		vv.Sources = map[string]string{}
		for k, value := range v.Sources {
			vv.Sources[k] = value
		}
		vv.Sources["failure-case.txt"] = body
		library, err := newDefinitionLibrary(vv, p)
		if err != nil {
			return nil, err
		}
		if err = library.checkAll(); err != nil {
			return nil, err
		}
		r := &resolver{library: library, v: vv, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
		return r.instantiate(Realization{Kind: "composed", Definition: "failure-case", Bindings: []Binding{{Formal: "high", Actual: "high"}, {Formal: "low", Actual: "low"}}}, map[string]Reference{"high": {ID: "input:threshold", Type: "int64"}, "low": {ID: "input:cutoff", Type: "int64"}}, Origin{Kind: "test"})
	}
	eager, err := addDefinition("First compute the sum of the high value and one using checked addition. Then Return the low value.")
	if err != nil {
		t.Fatal(err)
	}
	actual := conditionalInputs27(nil, nil, math.MaxInt64, 0)
	x, runErr := Execute(&Composition{Body: eager, Inputs: c.Inputs}, actual, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_overflow" || x.Integer != nil {
		t.Fatalf("eager unused = %v/%#v", runErr, x)
	}
	branch, err := addDefinition("If the high value is greater than the low value, First compute the sum of the high value and one using checked addition. Then Return that computed value. Otherwise, Return the low value.")
	if err != nil {
		t.Fatal(err)
	}
	skippedActual := conditionalInputs27(nil, nil, math.MaxInt64, math.MaxInt64)
	skipped, runErr := Execute(&Composition{Body: branch, Inputs: c.Inputs}, skippedActual, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if runErr != nil || skipped.Integer == nil || *skipped.Integer != math.MaxInt64 || count24(skipped, "checked_addition") != 0 {
		t.Fatalf("skipped local = %v/%#v", runErr, skipped)
	}
	selected, runErr := Execute(&Composition{Body: branch, Inputs: c.Inputs}, actual, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_overflow" || selected.Integer != nil {
		t.Fatalf("selected local overflow = %v/%#v", runErr, selected)
	}

	bounds, runErr := Execute(compile28(t, indexedMaxPrefix27, true, nil), inputs26([]int64{1}, Pair{-1, -5}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_bounds" || count24(bounds, "greater_than") != 1 || count24(bounds, "pair_construct") != 0 || count24(bounds, "accumulator_replace") != 0 {
		t.Fatalf("prepared bounds = %v/%#v", runErr, bounds)
	}
	falseGuard := run28(t, indexedMaxPrefix27, true, []int64{1}, Pair{1, -5})
	if len(indexedEvents(falseGuard)) != 0 || len(definitionEvents(falseGuard, "indexed-maximum-body")) != 0 {
		t.Fatalf("false guard entered transition: %#v", falseGuard)
	}
}

func TestCheckpoint28DiagnosticsAndRenaming(t *testing.T) {
	for _, tc := range []struct{ source, category string }{
		{"First compute the missing value. Then " + conditionalInteger, "reference"},
		{"First compute that computed value. Then " + conditionalInteger, "reference"},
		{"First compute the sum of that computed value and one using checked addition. Then " + conditionalInteger, "reference"},
		{"First compute. Then " + conditionalInteger, "reference"},
		{"First compute the threshold. Then " + conditionalInteger + " trailing", "syntax"},
		{"First compute the threshold.", "syntax"},
		{"If the threshold is greater than the cutoff, First compute the sum of the threshold and one using checked addition. Then count the input values in encounter order. Include every occurrence. Otherwise, count the input values in encounter order. Include each value only when it is greater than that computed value.", "reference"},
		{"If the threshold is greater than the cutoff, If the threshold is greater than the cutoff, count the input values in encounter order. Include every occurrence. Otherwise, count the input values in encounter order. Include every occurrence. Otherwise, count the input values in encounter order. Include every occurrence.", "syntax"},
		{"If the value at position one in a copy of the reference sequence is greater than the cutoff, " + strings.SplitN(conditionalInteger, ", ", 2)[1], "type"},
	} {
		c, v, p := checkpoint28Config(t, true)
		_, err := Compile(tc.source, c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category {
			t.Fatalf("diagnostic %q = %#v", tc.source, err)
		}
	}
	c, v, p := checkpoint28Config(t, true)
	_, err := Compile("First compute the threshold. Then compute the cutoff. Then "+strings.Replace(conditionalInteger, "the threshold", "that computed value", 1), c, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "reference" || len(d.Candidates) != 2 {
		t.Fatalf("prepared ambiguity = %#v", err)
	}
	c.Inputs = append(c.Inputs, Input{ID: "collision", Forms: []string{"that computed value"}, Type: "int64"})
	_, err = Compile("First compute the threshold. Then "+strings.Replace(conditionalInteger, "the threshold", "that computed value", 1), c, v, p)
	if !errors.As(err, &d) || d.Category != "reference" || len(d.Candidates) != 2 {
		t.Fatalf("context collision = %#v", err)
	}

	c, v, p = checkpoint28Config(t, true)
	v.Definitions = append(v.Definitions,
		Definition{ID: "local-owner", Result: "int64", BodyFile: "local-owner.txt", Participants: []Formal{{ID: "input", Forms: []string{"the local input"}, Type: "int64", Access: "read_only"}}},
		Definition{ID: "escaping-sibling", Result: "int64", BodyFile: "escaping-sibling.txt", Participants: []Formal{{ID: "input", Forms: []string{"the sibling input"}, Type: "int64", Access: "read_only"}}},
	)
	v.Sources["local-owner.txt"] = "First compute the sum of the local input and one using checked addition. Then Return that computed value."
	v.Sources["escaping-sibling.txt"] = "Return that computed value."
	_, err = Compile(indexedMaxFinal27, c, v, p)
	if !errors.As(err, &d) || d.Category != "reference" {
		t.Fatalf("definition-local escape = %#v", err)
	}

	c, v, p = checkpoint28Config(t, true)
	v.ScalarPreparationForms = []string{"the saved scalar"}
	v.Sources["indexed-maximum.txt"] = strings.ReplaceAll(preparedTransition28, "that computed value", "the saved scalar")
	for i := range v.Definitions {
		if v.Definitions[i].ID == "indexed-maximum-body" {
			v.Definitions[i].Participants[0].ID, v.Definitions[i].Participants[0].Forms = "state", []string{"the old state"}
			v.Definitions[i].Participants[1].ID, v.Definitions[i].Participants[1].Forms = "values", []string{"the supplied values"}
			v.Sources["indexed-maximum.txt"] = strings.NewReplacer("the input pair", "the old state", "the input sequence", "the supplied values").Replace(v.Sources["indexed-maximum.txt"])
			for j := range v.Terms {
				if v.Terms[j].ID == "indexed-maximum-term" {
					v.Terms[j].Realization.Bindings = []Binding{{Formal: "values", Actual: "source"}, {Formal: "state", Actual: "state"}}
				}
			}
		}
	}
	doc, err := Compile(indexedMaxPrefix27, c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	x, err := Execute(doc, inputs26([]int64{-3, 7}, Pair{0, -5}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || x.Collection == nil || !reflect.DeepEqual(*x.Collection, []int64{-3, 7}) || !reflect.DeepEqual(readPositions28(x), []int64{0, 1}) {
		t.Fatalf("metadata/formal rename = %v/%#v", err, x.Collection)
	}
}

func TestCheckpoint28BudgetsAndDeferredPreflight(t *testing.T) {
	d := compile28(t, indexedMaxPrefix27, true, nil)
	full, err := Execute(d, inputs26([]int64{-3}, Pair{0, -5}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	steps := map[string]uint64{}
	var innerComparison uint64
	for _, event := range full.Trace {
		if _, exists := steps[event.Kind]; !exists {
			steps[event.Kind] = event.Step
		}
		if event.Kind == "greater_than" && event.Origin.Path == "indexed-maximum.txt" && innerComparison == 0 {
			innerComparison = event.Step
		}
	}
	var preparedBind uint64
	for _, event := range full.Trace {
		if event.Kind == "result_bind" && event.ResultType == "int64" && event.Source != "" && preparedBind == 0 {
			for _, read := range indexedEvents(full) {
				if event.Source == read.SemanticID && event.SourceActivation == read.Activation {
					preparedBind = event.Step
				}
			}
		}
	}
	if steps["indexed_read"] == 0 || preparedBind == 0 || innerComparison == 0 || steps["pair_construct"] == 0 || steps["accumulator_replace"] == 0 {
		t.Fatalf("missing budget landmarks: %v bind=%d", steps, preparedBind)
	}
	for _, tc := range []struct {
		name                                                    string
		budget                                                  uint64
		reads, innerComparisons, pairs, pairBinds, replacements int
	}{
		{"during prepared expression", steps["indexed_read"] - 1, 0, 0, 0, 0, 0},
		{"after result bind", innerComparison - 1, 1, 0, 0, 0, 0},
		{"during selected pair", steps["pair_construct"] - 1, 1, 1, 0, 0, 0},
		{"after completed pair", steps["accumulator_replace"] - 1, 1, 1, 1, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, runErr := Execute(d, inputs26([]int64{-3}, Pair{0, -5}), ExecutionOptions{StepBudget: tc.budget, Trace: true})
			var diagnostic *Diagnostic
			if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_budget" || x.Collection != nil || len(indexedEvents(x)) != tc.reads || count24(x, "pair_construct") != tc.pairs || count24(x, "accumulator_replace") != tc.replacements {
				t.Fatalf("boundary = %v/%#v", runErr, x)
			}
			inner := 0
			pairBinds := 0
			for _, event := range x.Trace {
				if event.Kind == "greater_than" && event.Origin.Path == "indexed-maximum.txt" {
					inner++
				}
				if event.Kind == "result_bind" && event.ResultType == "pair<int64,int64>" {
					pairBinds++
				}
			}
			if inner != tc.innerComparisons || pairBinds != tc.pairBinds {
				t.Fatalf("inner/binds = %d/%d", inner, pairBinds)
			}
		})
	}
	clean, err := Execute(d, inputs26([]int64{-3}, Pair{0, -5}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || clean.Collection == nil || !reflect.DeepEqual(*clean.Collection, []int64{-3}) {
		t.Fatalf("post-failure isolation = %v/%#v", err, clean.Collection)
	}

	broken := *d
	broken.Body = cloneNodeForTest(t, d.Body)
	marked := false
	visitNodes(broken.Body, func(n *Node) {
		if !marked && n.Kind == "indexed_read" && nodeOrigin(n).Path == "indexed-maximum.txt" {
			n.Deferred, marked = true, true
		}
	})
	if !marked {
		t.Fatal("missing branch-local prepared work")
	}
	preflight, runErr := Execute(&broken, inputs26([]int64{1}, Pair{1, -5}), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	var diagnostic *Diagnostic
	if !errors.As(runErr, &diagnostic) || diagnostic.Category != "execution_deferred" || preflight.Steps != 0 {
		t.Fatalf("whole-tree preflight = %v steps=%d", runErr, preflight.Steps)
	}
}

func TestCheckpoint28PreparedSequenceProvenanceAndInstanceIsolation(t *testing.T) {
	preparedSource := run28(t, preparedMax27, true, []int64{-3, 7, 4}, Pair{0, -5})
	var copyBind *TraceEvent
	for i := range preparedSource.Trace {
		e := &preparedSource.Trace[i]
		if e.Kind == "result_bind" && e.ResultType == "sequence<int64>" {
			copyBind = e
			break
		}
	}
	if copyBind == nil {
		t.Fatal("missing prepared sequence binding")
	}
	for _, read := range indexedEvents(preparedSource) {
		if read.Source != copyBind.Source || read.SourceActivation != copyBind.SourceActivation {
			t.Fatalf("prepared sequence read provenance = bind %#v read %#v", copyBind, read)
		}
	}

	c, v, p := checkpoint28Config(t, true)
	c.Inputs = append(c.Inputs, Input{ID: "alternate-reference", Forms: []string{"the alternate reference"}, Type: "sequence<int64>"}, Input{ID: "alternate-pair", Forms: []string{"the alternate pair"}, Type: "pair<int64,int64>"})
	v.Definitions = append(v.Definitions, Definition{ID: "prepared-maximum-prefix", Result: "sequence<int64>", BodyFile: "prepared-maximum-prefix.txt", Participants: []Formal{{ID: "source", Forms: []string{"the supplied sequence"}, Type: "sequence<int64>", Access: "read_only"}, {ID: "initial", Forms: []string{"the supplied pair"}, Type: "pair<int64,int64>", Access: "read_only"}}})
	v.Sources["prepared-maximum-prefix.txt"] = "First compute the number of values in the supplied sequence. Then iterate from the supplied pair using indexed maximum in the supplied sequence. Before each update, continue only when that number is greater than the first component of the accumulated value. Collect the second component of the accumulated value after each update into a fresh sequence."
	library, err := newDefinitionLibrary(v, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: v, profile: p, context: c, out: &Composition{Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "prepared-maximum-prefix", Bindings: []Binding{{Formal: "source", Actual: "source"}, {Formal: "initial", Actual: "initial"}}}
	makeInstance := func(source, initial string) *Node {
		n, e := r.instantiate(realization, map[string]Reference{"source": {ID: "input:" + source, Type: "sequence<int64>"}, "initial": {ID: "input:" + initial, Type: "pair<int64,int64>"}}, Origin{Kind: "test"})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	a, b := makeInstance("reference", "initial-pair"), makeInstance("alternate-reference", "alternate-pair")
	aIDs := map[string]bool{}
	visitNodes(a, func(n *Node) {
		if n.ID != "" {
			aIDs[n.ID] = true
		}
		if n.Binder != nil {
			aIDs[n.Binder.ID] = true
		}
	})
	visitNodes(b, func(n *Node) {
		if aIDs[n.ID] && n.ID != "" {
			t.Fatalf("instances share node %s", n.ID)
		}
		if n.Binder != nil && aIDs[n.Binder.ID] {
			t.Fatalf("instances share binder %s", n.Binder.ID)
		}
	})
	actuals := inputs26([]int64{-3, 7, 4}, Pair{0, -5})
	actuals["alternate-reference"] = RuntimeSequence([]int64{9, 2})
	actuals["alternate-pair"] = RuntimePair(0, 0)
	first, err := Execute(&Composition{Body: a, Inputs: c.Inputs}, actuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Execute(&Composition{Body: b, Inputs: c.Inputs}, actuals, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil {
		t.Fatal(err)
	}
	if first.Collection == nil || !reflect.DeepEqual(*first.Collection, []int64{-3, 7, 7}) || second.Collection == nil || !reflect.DeepEqual(*second.Collection, []int64{9, 9}) || !reflect.DeepEqual(readPositions28(first), []int64{0, 1, 2}) || !reflect.DeepEqual(readPositions28(second), []int64{0, 1}) {
		t.Fatalf("instance results = %#v/%#v", first.Collection, second.Collection)
	}
	(*first.Collection)[0] = 999
	again, err := Execute(&Composition{Body: b, Inputs: c.Inputs}, actuals, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil {
		t.Fatal(err)
	}
	if again.Collection == nil || !reflect.DeepEqual(*again.Collection, []int64{9, 9}) {
		t.Fatalf("returned mutation escaped = %#v", again.Collection)
	}
}
