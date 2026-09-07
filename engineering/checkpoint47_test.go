package engineering

import (
	"encoding/json"
	"errors"
	"go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func runGenerated47(t *testing.T, bin string, inputs map[string]any, budget uint64) (standaloneResult44, *Diagnostic) {
	t.Helper()
	payload, err := json.Marshal(inputs)
	if err != nil {
		t.Fatal(err)
	}
	return runStandalone44(t, bin, string(payload), budget)
}

func interpreted47(t *testing.T, c *Composition, inputs map[string]RuntimeValue, trace bool) Execution {
	t.Helper()
	x, err := Execute(c, inputs, ExecutionOptions{StepBudget: DefaultStepBudget, Trace: trace})
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func assertGeneratedSequence47(t *testing.T, bin string, raw map[string]any, interpreted Execution) {
	t.Helper()
	out, d := runGenerated47(t, bin, raw, DefaultStepBudget)
	var got []int64
	_ = json.Unmarshal(out.Result, &got)
	if d != nil || out.ResultType != "sequence<int64>" || interpreted.Collection == nil || !reflect.DeepEqual(got, *interpreted.Collection) || out.Steps != interpreted.Steps {
		t.Fatalf("generated=%#v/%#v values=%v interpreter=%v/%d", out, d, got, interpreted.Collection, interpreted.Steps)
	}
	exact, d := runGenerated47(t, bin, raw, interpreted.Steps)
	if d != nil || exact.Steps != interpreted.Steps {
		t.Fatalf("exact budget %d = %#v/%#v", interpreted.Steps, exact, d)
	}
	_, d = runGenerated47(t, bin, raw, interpreted.Steps-1)
	if d == nil || d.Category != "execution_budget" {
		t.Fatalf("one below %d = %#v", interpreted.Steps-1, d)
	}
}

func TestCheckpoint47GraphDifferentialAndBudgets(t *testing.T) {
	rows := [][]int64{{1, 2}, {3}, {3, 4}, {0}, {}}
	type graphCase struct {
		name        string
		composition *Composition
		inputs      []struct {
			seeds  []int64
			target int64
			want   []int64
		}
	}
	groups := []graphCase{
		{"fifo", compile37(t, fifoStop37, nil), []struct {
			seeds  []int64
			target int64
			want   []int64
		}{{[]int64{0}, 3, []int64{0, 1, 2, 3}}, {[]int64{0}, 0, []int64{0}}, {[]int64{0}, 9, []int64{0, 1, 2, 3, 4}}, {nil, 3, []int64{}}, {[]int64{0, 0}, 9, []int64{0, 1, 2, 3, 4}}, {[]int64{4, 0}, 9, []int64{4, 0, 1, 2, 3}}}},
		{"lifo", compile37(t, lifoStop37, nil), []struct {
			seeds  []int64
			target int64
			want   []int64
		}{{[]int64{0}, 3, []int64{0, 2, 4, 3}}, {[]int64{0}, 0, []int64{0}}, {[]int64{0}, 9, []int64{0, 2, 4, 3, 1}}, {nil, 3, []int64{}}, {[]int64{0, 0}, 9, []int64{0, 2, 4, 3, 1}}, {[]int64{4, 0}, 9, []int64{0, 2, 3, 1, 4}}}},
	}
	for _, group := range groups {
		t.Run(group.name, func(t *testing.T) {
			bin := buildStandalone44(t, group.composition) // One build, many runtime inputs.
			for _, tc := range group.inputs {
				runtimeInputs := map[string]RuntimeValue{"seeds": RuntimeSequence(tc.seeds), "adjacency": RuntimeNestedSequence(rows), "target": RuntimeInt(tc.target)}
				x := interpreted47(t, group.composition, runtimeInputs, false)
				if !reflect.DeepEqual(*x.Collection, tc.want) {
					t.Fatalf("seeds=%v target=%d got=%v want=%v", tc.seeds, tc.target, *x.Collection, tc.want)
				}
				seedPayload := tc.seeds
				if seedPayload == nil {
					seedPayload = []int64{}
				}
				assertGeneratedSequence47(t, bin, map[string]any{"seeds": seedPayload, "adjacency": rows, "target": tc.target}, x)
			}
		})
	}
	for _, tc := range []struct {
		name, source string
		want         []int64
	}{
		{"fifo-no-stop", fifoGraph36, []int64{0, 1, 2, 3, 4}},
		{"lifo-no-stop", lifoGraph36, []int64{0, 2, 4, 3, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := compile36(t, tc.source, nil)
			bin := buildStandalone44(t, c)
			x := interpreted47(t, c, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence(rows)}, false)
			if !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatalf("no-stop=%v", *x.Collection)
			}
			assertGeneratedSequence47(t, bin, map[string]any{"seeds": []int64{0}, "adjacency": rows}, x)
			selfRows := [][]int64{{0}}
			self := interpreted47(t, c, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence(selfRows)}, false)
			assertGeneratedSequence47(t, bin, map[string]any{"seeds": []int64{0}, "adjacency": selfRows}, self)
		})
	}

	for _, tc := range []struct {
		name, source string
		want         []int64
	}{
		{"fifo", fifoWorklist34, []int64{1, 2, 3, 3}},
		{"lifo", lifoWorklist34, []int64{1, 3, 2, 3}},
	} {
		t.Run("historical-"+tc.name, func(t *testing.T) {
			c := compile34(t, tc.source, nil)
			bin := buildStandalone44(t, c)
			inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{1}), "reference": RuntimeSequence([]int64{2, 3})}
			x := interpreted47(t, c, inputs, false)
			if !reflect.DeepEqual(*x.Collection, tc.want) {
				t.Fatalf("historical=%v", *x.Collection)
			}
			assertGeneratedSequence47(t, bin, map[string]any{"seeds": []int64{1}, "reference": []int64{2, 3}}, x)
		})
	}
}

func TestCheckpoint47DecisiveFailuresAndStrictNestedInput(t *testing.T) {
	c := compile37(t, fifoStop37, nil)
	bin := buildStandalone44(t, c)
	for _, tc := range []struct {
		seeds    []int64
		rows     [][]int64
		target   int64
		want     []int64
		category string
	}{{[]int64{0}, [][]int64{{7}}, 7, []int64{0, 7}, ""}, {[]int64{0}, [][]int64{{7}}, 8, nil, "execution_bounds"}, {[]int64{7}, [][]int64{}, 7, []int64{7}, ""}} {
		runtimeInputs := map[string]RuntimeValue{"seeds": RuntimeSequence(tc.seeds), "adjacency": RuntimeNestedSequence(tc.rows), "target": RuntimeInt(tc.target)}
		interpreted, interpreterErr := Execute(c, runtimeInputs, ExecutionOptions{StepBudget: DefaultStepBudget})
		generated, generatedErr := runGenerated47(t, bin, map[string]any{"seeds": tc.seeds, "adjacency": tc.rows, "target": tc.target}, DefaultStepBudget)
		if tc.category == "" {
			var got []int64
			_ = json.Unmarshal(generated.Result, &got)
			if interpreterErr != nil || generatedErr != nil || !reflect.DeepEqual(got, tc.want) || generated.Steps != interpreted.Steps {
				t.Fatalf("success=%v/%v %#v/%#v", got, tc.want, interpreterErr, generatedErr)
			}
		} else {
			var d *Diagnostic
			if !errors.As(interpreterErr, &d) || generatedErr == nil || generatedErr.Category != tc.category || generatedErr.Category != d.Category || generatedErr.Reference != d.Reference || !reflect.DeepEqual(generatedErr.At, d.At) {
				t.Fatalf("failure interpreter=%#v generated=%#v", d, generatedErr)
			}
		}
	}

	valid := `{"seeds":[0],"adjacency":[[-9223372036854775808,9223372036854775807],[]],"target":0}`
	if _, d := runStandalone44(t, bin, valid, DefaultStepBudget); d != nil {
		t.Fatal(d)
	}
	for _, malformed := range []string{
		`{"seeds":[0],"adjacency":null,"target":0}`,
		`{"seeds":[0],"adjacency":[null],"target":0}`,
		`{"seeds":[0],"adjacency":[[null]],"target":0}`,
		`{"seeds":[0],"adjacency":[[1.5]],"target":0}`,
		`{"seeds":[0],"adjacency":[[[1]]],"target":0}`,
		`{"seeds":[0],"adjacency":[[9223372036854775808]],"target":0}`,
	} {
		if _, d := runStandalone44(t, bin, malformed, DefaultStepBudget); d == nil || d.Category != "runtime_input" {
			t.Fatalf("malformed %s = %#v", malformed, d)
		}
	}
}

func TestCheckpoint47BudgetPhasesAndUnboundedCycle(t *testing.T) {
	c := compile37(t, fifoStop37, nil)
	inputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence([][]int64{{1}, {}}), "target": RuntimeInt(9)}
	full := interpreted47(t, c, inputs, true)
	bin := buildStandalone44(t, c)
	budgets := map[string]uint64{}
	for _, event := range full.Trace {
		if _, ok := budgets["during admission"]; !ok && event.Kind == "search_enter" && strings.Contains(event.SemanticID, "membership") {
			budgets["during admission"] = event.Step
		}
		if _, ok := budgets["after recording before insertion"]; !ok && event.Kind == "insert" && event.Contents != nil {
			budgets["after recording before insertion"] = event.Step
		}
		if _, ok := budgets["after removal"]; !ok && event.Kind == "worklist_remove" {
			budgets["after removal"] = event.Step
		}
		if _, ok := budgets["before expansion"]; !ok && event.Kind == "definition_enter" && event.Definition == "neighbor-selection" {
			budgets["before expansion"] = event.Step - 1
		}
	}
	for name, budget := range budgets {
		t.Run(name, func(t *testing.T) {
			_, interpreterErr := Execute(c, inputs, ExecutionOptions{StepBudget: budget})
			_, generatedErr := runGenerated47(t, bin, map[string]any{"seeds": []int64{0}, "adjacency": [][]int64{{1}, {}}, "target": 9}, budget)
			var d *Diagnostic
			if !errors.As(interpreterErr, &d) || generatedErr == nil || d.Category != "execution_budget" || generatedErr.Category != d.Category || generatedErr.Reference != d.Reference || !reflect.DeepEqual(generatedErr.At, d.At) {
				t.Fatalf("budget %d interpreter=%#v generated=%#v", budget, d, generatedErr)
			}
		})
	}
	if len(budgets) != 4 {
		t.Fatalf("missing budget phases: %v", budgets)
	}

	cyclic := compile37(t, fifoStopNoAdmission37, nil)
	cycleBin := buildStandalone44(t, cyclic)
	cycleInputs := map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{0}), "adjacency": RuntimeNestedSequence([][]int64{{0}}), "target": RuntimeInt(8)}
	_, interpreterErr := Execute(cyclic, cycleInputs, ExecutionOptions{StepBudget: 120})
	_, generatedErr := runGenerated47(t, cycleBin, map[string]any{"seeds": []int64{0}, "adjacency": [][]int64{{0}}, "target": 8}, 120)
	var d *Diagnostic
	if !errors.As(interpreterErr, &d) || generatedErr == nil || d.Category != "execution_budget" || generatedErr.Category != d.Category || generatedErr.Reference != d.Reference {
		t.Fatalf("cycle interpreter=%#v generated=%#v", d, generatedErr)
	}
}

func TestCheckpoint47SourceReplacementAndWholeTreeRejection(t *testing.T) {
	rows := [][]int64{{1}, {}, {0, 3}, {}}
	compileVersion := func(filtered bool) *Composition {
		return compile36(t, fifoGraph36, func(_ *Context, v *Vocabulary) {
			if filtered {
				v.Sources["neighbors.txt"] = "Collect the values in the sequence at position the requested vertex in the adjacency sequences in encounter order into a fresh sequence. Retain each value only when it is greater than the requested vertex."
			}
		})
	}
	for _, tc := range []struct {
		filtered bool
		want     []int64
	}{{false, []int64{2, 0, 3, 1}}, {true, []int64{2, 3}}, {false, []int64{2, 0, 3, 1}}} {
		c := compileVersion(tc.filtered)
		x := interpreted47(t, c, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{2}), "adjacency": RuntimeNestedSequence(rows)}, false)
		bin := buildStandalone44(t, c)
		out, d := runGenerated47(t, bin, map[string]any{"seeds": []int64{2}, "adjacency": rows}, DefaultStepBudget)
		var got []int64
		_ = json.Unmarshal(out.Result, &got)
		if d != nil || !reflect.DeepEqual(got, tc.want) || !reflect.DeepEqual(got, *x.Collection) || out.Steps != x.Steps {
			t.Fatalf("filtered=%v got=%v want=%v diagnostic=%#v", tc.filtered, got, tc.want, d)
		}
	}

	renamedSource := strings.NewReplacer("neighbors", "connections", "adjacency sequences", "edge rows").Replace(fifoGraph36)
	renamed := compile36(t, renamedSource, func(c *Context, v *Vocabulary) {
		c.Inputs[1].Forms = []string{"the edge rows"}
		for i := range v.Definitions {
			if v.Definitions[i].ID == "neighbor-selection" {
				v.Definitions[i].Participants = []Formal{
					{ID: "rows", Forms: []string{"the edge rows"}, Type: "sequence<sequence<int64>>", Access: "read_only"},
					{ID: "point", Forms: []string{"the point"}, Type: "int64", Access: "read_only"},
				}
				v.Sources["neighbors.txt"] = "Collect the values in the sequence at position the point in the edge rows in encounter order into a fresh sequence. Retain every occurrence."
			}
		}
		for i := range v.Terms {
			if v.Terms[i].ID == "neighbors" {
				v.Terms[i].Canonical = "the connections of"
				v.Terms[i].Forms = []string{"the connections of"}
				v.Terms[i].Realization.Bindings = []Binding{{Formal: "point", Actual: "parameter"}, {Formal: "rows", Actual: "source"}}
			}
		}
	})
	renamedRun := interpreted47(t, renamed, map[string]RuntimeValue{"seeds": RuntimeSequence([]int64{2}), "adjacency": RuntimeNestedSequence(rows)}, false)
	renamedBin := buildStandalone44(t, renamed)
	assertGeneratedSequence47(t, renamedBin, map[string]any{"seeds": []int64{2}, "adjacency": rows}, renamedRun)

	broken := *compile37(t, fifoStop37, nil)
	broken.Body = cloneNode36(t, broken.Body)
	changed := false
	visitNodes(broken.Body, func(n *Node) {
		if !changed && n.Kind == "row_read" {
			n.Kind = "unsupported_deferred_expansion"
			changed = true
		}
	})
	generated, err := CompileGo(&broken)
	var d *Diagnostic
	if !changed || len(generated) != 0 || !errors.As(err, &d) || d.Category != "backend_unsupported" || !strings.Contains(d.Reference, ".else") {
		t.Fatalf("whole-tree rejection=%q %#v", generated, err)
	}
	deferred := *compile37(t, fifoStop37, nil)
	deferred.Body = cloneNode36(t, deferred.Body)
	changed = false
	visitNodes(deferred.Body, func(n *Node) {
		if !changed && n.Kind == "row_read" {
			n.Deferred = true
			changed = true
		}
	})
	generated, err = CompileGo(&deferred)
	if !changed || len(generated) != 0 || !errors.As(err, &d) || d.Category != "backend_unsupported" || !strings.Contains(d.Reference, ".else") {
		t.Fatalf("whole-tree deferred rejection=%q %#v", generated, err)
	}
}

func TestCheckpoint47StaticControlStorageAndOwnership(t *testing.T) {
	for _, tc := range []struct{ name, source string }{{"fifo", fifoStop37}, {"lifo", lifoStop37}} {
		t.Run(tc.name, func(t *testing.T) {
			generated, err := CompileGo(compile37(t, tc.source, nil))
			if err != nil {
				t.Fatal(err)
			}
			file, err := goparser.ParseFile(gotoken.NewFileSet(), "main.go", generated, 0)
			if err != nil {
				t.Fatal(err)
			}
			var headIncrements, tailSlices, labeledBreaks, executableMaps, functionLists int
			ast.Inspect(file, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.IncDecStmt:
					if selector, ok := n.X.(*ast.SelectorExpr); ok && selector.Sel.Name == "head" && n.Tok == gotoken.INC {
						headIncrements++
					}
				case *ast.SliceExpr:
					if selector, ok := n.X.(*ast.SelectorExpr); ok && selector.Sel.Name == "pending" {
						tailSlices++
					}
				case *ast.BranchStmt:
					if n.Tok == gotoken.BREAK && n.Label != nil {
						labeledBreaks++
					}
				case *ast.MapType:
					key, keyOK := n.Key.(*ast.Ident)
					value, valueOK := n.Value.(*ast.SelectorExpr)
					var pkg *ast.Ident
					pkgOK := false
					if valueOK {
						pkg, pkgOK = value.X.(*ast.Ident)
					}
					if !keyOK || key.Name != "string" || !valueOK || !pkgOK || pkg.Name != "json" || value.Sel.Name != "RawMessage" {
						executableMaps++
					}
				case *ast.ArrayType:
					if _, ok := n.Elt.(*ast.FuncType); ok {
						functionLists++
					}
				}
				return true
			})
			text := string(generated)
			if tc.name == "fifo" && (headIncrements != 1 || tailSlices != 0) || tc.name == "lifo" && (headIncrements != 0 || tailSlices != 1) || labeledBreaks < 3 || executableMaps != 0 || functionLists != 0 {
				t.Fatalf("head=%d tail=%d breaks=%d maps=%d funcs=%d", headIncrements, tailSlices, labeledBreaks, executableMaps, functionLists)
			}
			for _, required := range []string{"type worklist struct", "pending []int64", "authored insertion preserves order and duplicates", "record_discovered_before_enqueue", "definition integer-sequence-membership is structurally inlined", "read-only row view"} {
				if !strings.Contains(text, required) {
					t.Fatalf("missing structural evidence %q", required)
				}
			}
			if strings.Count(text, "definition integer-sequence-membership is structurally inlined") != 2 || strings.Count(text, "record_discovered_before_enqueue") != 2 || strings.Count(text, "authored insertion preserves order and duplicates") != 2 {
				t.Fatal("membership, discovered recording, and pending insertion were not emitted as distinct authored operations")
			}
			for _, forbidden := range []string{"map[string]cell", "evalItems(", "graph_search", "enqueue_if_unseen", "[]func("} {
				if strings.Contains(text, forbidden) {
					t.Fatalf("forbidden generated mechanism %q", forbidden)
				}
			}
		})
	}

	// The generated package is also exercised in-process: mutating a returned
	// result cannot mutate nested inputs or a later call's independently owned stores.
	c := compile37(t, fifoStop37, nil)
	generated, err := CompileGo(c)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), generated, 0o600); err != nil {
		t.Fatal(err)
	}
	harness := `package main
import "testing"
func TestOwnership(t *testing.T){rows:=[][]int64{{1},{}};seeds:=[]int64{0};first,d:=run(&runtime{budget:100000},seeds,rows,9);if d!=nil{t.Fatal(d)};first[0]=99;if rows[0][0]!=1||seeds[0]!=0{t.Fatal("input alias")};second,d:=run(&runtime{budget:100000},seeds,rows,9);if d!=nil||len(second)!=2||second[0]!=0||second[1]!=1{t.Fatal("later call alias")}}
`
	if err := os.WriteFile(filepath.Join(dir, "ownership_test.go"), []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GO111MODULE=off")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated ownership harness: %v\n%s", err, output)
	}
}

func TestCheckpoint47InnerWorklistStopReturnsToCallerTraversal(t *testing.T) {
	_, vocabulary, profile := checkpoint37Config(t)
	vocabulary.Definitions = append(vocabulary.Definitions, Definition{
		ID: "generated-caller-worklist", Result: "sequence<int64>", BodyFile: "generated-caller-worklist.txt",
		Participants: []Formal{
			{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "wrapper-rows", Forms: []string{"the adjacency sequences"}, Type: "sequence<sequence<int64>>", Access: "read_only"},
			{ID: "wrapper-target", Forms: []string{"the target"}, Type: "int64", Access: "read_only"},
		},
	})
	vocabulary.Sources["generated-caller-worklist.txt"] = fifoStop37
	context := Context{Inputs: []Input{
		{ID: "caller", Type: "sequence<int64>"},
		{ID: "seeds", Type: "sequence<int64>"},
		{ID: "rows", Type: "sequence<sequence<int64>>"},
		{ID: "target", Type: "int64"},
	}}
	library, err := newDefinitionLibrary(vocabulary, profile)
	if err != nil {
		t.Fatal(err)
	}
	if err := library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: vocabulary, profile: profile, context: context, out: &Composition{Inputs: context.Inputs, Commitments: map[string]Commitment{}}}
	origin := Origin{Kind: "test", Path: "checkpoint47.caller"}
	instance, err := r.instantiate(Realization{Kind: "composed", Definition: "generated-caller-worklist", Bindings: []Binding{
		{Formal: "wrapper-target", Actual: "target"}, {Formal: "wrapper-rows", Actual: "rows"}, {Formal: "wrapper-seeds", Actual: "seeds"},
	}}, map[string]Reference{
		"seeds":  {ID: "input:seeds", Type: "sequence<int64>"},
		"rows":   {ID: "input:rows", Type: "sequence<sequence<int64>>"},
		"target": {ID: "input:target", Type: "int64"},
	}, origin)
	if err != nil {
		t.Fatal(err)
	}
	root := &Node{Kind: "value_scope", Type: "sequence<int64>", ID: r.id("callerScope"), Rule: &Commitment{"copy_on_return", origin}, Origins: []Origin{origin}}
	result, create := r.create("sequence", origin)
	result.Owner = root.ID
	result.Lifetime = Commitment{"private_until_scope_returns", origin}
	traversal, occurrence := r.traverse(Reference{ID: "input:caller", Type: "sequence<int64>", Origin: origin}, origin, &origin)
	afterInner := r.update(result, occurrence, origin)
	bound, err := r.consumeResult(instance, Binder{ID: r.id("innerResult"), Type: "sequence<int64>", Origin: origin}, afterInner, origin)
	if err != nil {
		t.Fatal(err)
	}
	traversal.Items = []*Node{bound}
	ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: result.ID, Type: result.Type, Origin: origin}, Rule: &Commitment{"copy_on_return", origin}, Origins: []Origin{origin}}
	root.Items = []*Node{create, traversal, ret}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: context.Inputs, Body: root, Commitments: map[string]Commitment{}}
	runtimeInputs := map[string]RuntimeValue{
		"caller": RuntimeSequence([]int64{10, 20}), "seeds": RuntimeSequence([]int64{0}),
		"rows": RuntimeNestedSequence([][]int64{{7}}), "target": RuntimeInt(0),
	}
	interpreted := interpreted47(t, composition, runtimeInputs, false)
	if !reflect.DeepEqual(*interpreted.Collection, []int64{10, 20}) {
		t.Fatalf("caller stopped early: %v", *interpreted.Collection)
	}
	bin := buildStandalone44(t, composition)
	assertGeneratedSequence47(t, bin, map[string]any{"caller": []int64{10, 20}, "seeds": []int64{0}, "rows": [][]int64{{7}}, "target": 0}, interpreted)
}

func TestCheckpoint47IndependentGraphsInOneComputation(t *testing.T) {
	_, vocabulary, profile := checkpoint37Config(t)
	vocabulary.Definitions = append(vocabulary.Definitions, Definition{
		ID: "two-generated-worklists", Result: "sequence<int64>", BodyFile: "two-generated-worklists.txt",
		Participants: []Formal{
			{ID: "wrapper-seeds", Forms: []string{"the seed"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "wrapper-rows", Forms: []string{"the adjacency sequences"}, Type: "sequence<sequence<int64>>", Access: "read_only"},
			{ID: "wrapper-target", Forms: []string{"the target"}, Type: "int64", Access: "read_only"},
		},
	})
	vocabulary.Sources["two-generated-worklists.txt"] = fifoStop37
	context := Context{Inputs: []Input{
		{ID: "first-seeds", Type: "sequence<int64>"}, {ID: "first-rows", Type: "sequence<sequence<int64>>"}, {ID: "first-target", Type: "int64"},
		{ID: "second-seeds", Type: "sequence<int64>"}, {ID: "second-rows", Type: "sequence<sequence<int64>>"}, {ID: "second-target", Type: "int64"},
	}}
	library, err := newDefinitionLibrary(vocabulary, profile)
	if err != nil {
		t.Fatal(err)
	}
	if err := library.checkAll(); err != nil {
		t.Fatal(err)
	}
	r := &resolver{library: library, v: vocabulary, profile: profile, context: context, out: &Composition{Inputs: context.Inputs, Commitments: map[string]Commitment{}}}
	realization := Realization{Kind: "composed", Definition: "two-generated-worklists", Bindings: []Binding{
		{Formal: "wrapper-target", Actual: "target"}, {Formal: "wrapper-rows", Actual: "rows"}, {Formal: "wrapper-seeds", Actual: "seeds"},
	}}
	makeInstance := func(prefix string) *Node {
		n, err := r.instantiate(realization, map[string]Reference{
			"seeds":  {ID: "input:" + prefix + "-seeds", Type: "sequence<int64>"},
			"rows":   {ID: "input:" + prefix + "-rows", Type: "sequence<sequence<int64>>"},
			"target": {ID: "input:" + prefix + "-target", Type: "int64"},
		}, Origin{Kind: "test", Path: "checkpoint47.two." + prefix})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	first, second := makeInstance("first"), makeInstance("second")
	joined, err := r.consumeResult(first, Binder{ID: "discard-first-result", Type: "sequence<int64>", Origin: Origin{Kind: "test"}}, second, Origin{Kind: "test"})
	if err != nil {
		t.Fatal(err)
	}
	composition := &Composition{Version: "engineering-composition-v1", Inputs: context.Inputs, Body: joined, Commitments: map[string]Commitment{}}
	firstRows := [][]int64{{7}}
	secondRows := [][]int64{{}, {2}, {}}
	runtimeInputs := map[string]RuntimeValue{
		"first-seeds": RuntimeSequence([]int64{0}), "first-rows": RuntimeNestedSequence(firstRows), "first-target": RuntimeInt(0),
		"second-seeds": RuntimeSequence([]int64{1}), "second-rows": RuntimeNestedSequence(secondRows), "second-target": RuntimeInt(2),
	}
	interpreted := interpreted47(t, composition, runtimeInputs, false)
	if !reflect.DeepEqual(*interpreted.Collection, []int64{1, 2}) {
		t.Fatalf("second graph=%v", *interpreted.Collection)
	}
	bin := buildStandalone44(t, composition)
	assertGeneratedSequence47(t, bin, map[string]any{
		"first-seeds": []int64{0}, "first-rows": firstRows, "first-target": 0,
		"second-seeds": []int64{1}, "second-rows": secondRows, "second-target": 2,
	}, interpreted)
}
