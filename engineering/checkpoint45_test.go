package engineering

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"reflect"
	"strings"
	"testing"
)

func TestCheckpoint45GeneratedStructureIsStatic(t *testing.T) {
	c := compileFixture44(t, "../docs/checkpoints/checkpoint-42/fibonacci.txt", "../docs/checkpoints/checkpoint-42/fibonacci.context.json")
	source, err := CompileGo(c)
	if err != nil {
		t.Fatal(err)
	}
	f, err := goparser.ParseFile(gotoken.NewFileSet(), "main.go", source, goparser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	forbiddenTypes := map[string]bool{"frame": true, "cell": true, "flow": true, "flowKind": true, "nodeFn": true}
	var ranges, loops, conditions, labeledBreaks int
	ast.Inspect(f, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.TypeSpec:
			if forbiddenTypes[n.Name.Name] {
				t.Errorf("generated dynamic runtime type %q", n.Name.Name)
			}
		case *ast.FuncDecl:
			if strings.HasPrefix(n.Name.Name, "node_") || n.Name.Name == "evalItems" || n.Name.Name == "lookup" || n.Name.Name == "target" {
				t.Errorf("generated interpreter-style function %q", n.Name.Name)
			}
		case *ast.RangeStmt:
			ranges++
		case *ast.ForStmt:
			loops++
		case *ast.IfStmt:
			conditions++
		case *ast.BranchStmt:
			if n.Tok == gotoken.BREAK && n.Label != nil {
				labeledBreaks++
			}
		}
		return true
	})
	if ranges == 0 || loops == 0 || conditions == 0 || labeledBreaks == 0 {
		t.Fatalf("structured statements range/for/if/labeled-break = %d/%d/%d/%d", ranges, loops, conditions, labeledBreaks)
	}
	text := string(source)
	for _, marker := range []string{"// binding ", "// loop target ", " is structurally inlined with resolved actual bindings"} {
		if !strings.Contains(text, marker) {
			t.Fatalf("missing generated relationship documentation %q", marker)
		}
	}
	if bytes.Contains(source, []byte("map[string]cell")) || bytes.Contains(source, []byte("evalItems(")) {
		t.Fatal("generated source retained a dynamic binding or scheduling structure")
	}
}

func TestCheckpoint45Checkpoint44CorpusDifferential(t *testing.T) {
	ordered := compileFixture44(t, "../docs/checkpoints/checkpoint-42/construction.txt", "../docs/checkpoints/checkpoint-42/construction.context.json")
	fibonacci := compileFixture44(t, "../docs/checkpoints/checkpoint-42/fibonacci.txt", "../docs/checkpoints/checkpoint-42/fibonacci.context.json")
	self := compileFixture44(t, "../docs/checkpoints/checkpoint-42/self-contained.txt", "../docs/checkpoints/checkpoint-42/self-contained.context.json")
	for _, tc := range []struct {
		name, input string
		composition *Composition
		actuals     map[string]RuntimeValue
	}{
		{"ordered", `{"initial":3,"increment":4}`, ordered, map[string]RuntimeValue{"initial": RuntimeInt(3), "increment": RuntimeInt(4)}},
		{"fibonacci", `{"length":8}`, fibonacci, map[string]RuntimeValue{"length": RuntimeInt(8)}},
		{"nonadjacent", `{"input":[4,7,4,8,7]}`, self, map[string]RuntimeValue{"input": RuntimeSequence([]int64{4, 7, 4, 8, 7})}},
		{"empty", `{"input":[]}`, self, map[string]RuntimeValue{"input": RuntimeSequence(nil)}},
		{"negative", `{"input":[-4,-1,-7]}`, self, map[string]RuntimeValue{"input": RuntimeSequence([]int64{-4, -1, -7})}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			interpreted, err := Execute(tc.composition, tc.actuals, ExecutionOptions{StepBudget: DefaultStepBudget})
			if err != nil {
				t.Fatal(err)
			}
			bin := buildStandalone44(t, tc.composition)
			generated, d := runStandalone44(t, bin, tc.input, DefaultStepBudget)
			if d != nil || generated.Steps != interpreted.Steps {
				t.Fatalf("steps/diagnostic generated=%d/%#v interpreter=%d", generated.Steps, d, interpreted.Steps)
			}
			if interpreted.Integer != nil {
				var got int64
				_ = json.Unmarshal(generated.Result, &got)
				if generated.ResultType != "int64" || got != *interpreted.Integer {
					t.Fatalf("integer result = %s/%d interpreter=%d", generated.ResultType, got, *interpreted.Integer)
				}
			} else {
				var got []int64
				_ = json.Unmarshal(generated.Result, &got)
				if generated.ResultType != "sequence<int64>" || interpreted.Collection == nil || !reflect.DeepEqual(got, *interpreted.Collection) {
					t.Fatalf("sequence result = %s/%v interpreter=%v", generated.ResultType, got, interpreted.Collection)
				}
			}
			exact, d := runStandalone44(t, bin, tc.input, interpreted.Steps)
			if d != nil || exact.Steps != interpreted.Steps {
				t.Fatalf("exact budget = %#v/%#v", exact, d)
			}
			_, d = runStandalone44(t, bin, tc.input, interpreted.Steps-1)
			if d == nil || d.Category != "execution_budget" {
				t.Fatalf("one-below budget = %#v", d)
			}
		})
	}
}

func TestCheckpoint45FailureDiagnosticDifferential(t *testing.T) {
	computedSource := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the sequence consisting of the doubled value of the initial value before appending it."
	computed := compile43(t, computedSource, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"})
	})
	for _, tc := range []struct {
		name, input string
		initial     int64
	}{
		{"overflow", `{"input":[-1],"reference":[],"candidate":0,"threshold":0,"initial":9223372036854775807}`, int64(^uint64(0) >> 1)},
		{"bounds", `{"input":[-1],"reference":[],"candidate":0,"threshold":0,"initial":1}`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actuals := inputs33([]int64{-1}, nil, 0, 0)
			actuals["initial"] = RuntimeInt(tc.initial)
			_, interpreterErr := Execute(computed, actuals, ExecutionOptions{StepBudget: DefaultStepBudget})
			var interpreterDiagnostic *Diagnostic
			if !errors.As(interpreterErr, &interpreterDiagnostic) {
				t.Fatalf("interpreter error = %v", interpreterErr)
			}
			_, generatedDiagnostic := runStandalone44(t, buildStandalone44(t, computed), tc.input, DefaultStepBudget)
			if generatedDiagnostic == nil || generatedDiagnostic.Category != interpreterDiagnostic.Category || generatedDiagnostic.Reference != interpreterDiagnostic.Reference || !reflect.DeepEqual(generatedDiagnostic.At, interpreterDiagnostic.At) {
				t.Fatalf("generated=%#v interpreter=%#v", generatedDiagnostic, interpreterDiagnostic)
			}
		})
	}

	fibonacci := compileFixture44(t, "../docs/checkpoints/checkpoint-42/fibonacci.txt", "../docs/checkpoints/checkpoint-42/fibonacci.context.json")
	_, interpreterErr := Execute(fibonacci, map[string]RuntimeValue{"length": RuntimeInt(8)}, ExecutionOptions{StepBudget: 60})
	var interpreterDiagnostic *Diagnostic
	if !errors.As(interpreterErr, &interpreterDiagnostic) {
		t.Fatalf("interpreter budget error = %v", interpreterErr)
	}
	_, generatedDiagnostic := runStandalone44(t, buildStandalone44(t, fibonacci), `{"length":8}`, 60)
	if generatedDiagnostic == nil || generatedDiagnostic.Category != interpreterDiagnostic.Category || generatedDiagnostic.Reference != interpreterDiagnostic.Reference || !reflect.DeepEqual(generatedDiagnostic.At, interpreterDiagnostic.At) {
		t.Fatalf("generated budget=%#v interpreter=%#v", generatedDiagnostic, interpreterDiagnostic)
	}
}

func cp45Origin() []Origin { return []Origin{{Kind: "test", Path: "checkpoint-45"}} }

func cp45Rule(value string) *Commitment {
	return &Commitment{Value: value, Origin: Origin{Kind: "test", Path: "checkpoint-45"}}
}

func cp45Store(id, owner string) *Node {
	return &Node{Kind: "create_store", Type: "unit", Origins: cp45Origin(), Store: &Store{
		ID: id, Owner: owner, Type: "sequence<int64>", Initial: *cp45Rule("empty"), Update: *cp45Rule("append_all_occurrences"), Lifetime: *cp45Rule("private_until_scope_returns"),
	}}
}

func cp45Insert(store, value string) *Node {
	return &Node{Kind: "insert", Type: "unit", Origins: cp45Origin(), Source: &Reference{ID: store, Type: "sequence<int64>"}, Left: &Reference{ID: value, Type: "int64"}, Rule: cp45Rule("synchronous_before_advance")}
}

func cp45Return(store string) *Node {
	return &Node{Kind: "return_value", Type: "sequence<int64>", Origins: cp45Origin(), Source: &Reference{ID: store, Type: "sequence<int64>"}, Rule: cp45Rule("copy_on_return")}
}

func cp45Literal(id string, value int64) *Node {
	return &Node{Kind: "integer_literal", Type: "int64", ID: id, Integer: &value, Origins: cp45Origin()}
}

func cp45Binding(id, typ string, producer, consumer *Node) *Node {
	return &Node{Kind: "bind_result", Type: consumer.Type, Binder: &Binder{ID: id, Type: typ}, Items: []*Node{producer, consumer}, Origins: cp45Origin()}
}

func cp45Scope(id string, items ...*Node) *Node {
	return &Node{Kind: "value_scope", Type: "sequence<int64>", ID: id, Rule: cp45Rule("copy_on_return"), Items: items, Origins: cp45Origin()}
}

func cp45RunAndCompare(t *testing.T, c *Composition, inputJSON string, actuals map[string]RuntimeValue, want []int64) {
	t.Helper()
	interpreted, err := Execute(c, actuals, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || interpreted.Collection == nil || !reflect.DeepEqual(*interpreted.Collection, want) {
		t.Fatalf("interpreter = %#v err=%v", interpreted, err)
	}
	bin := buildStandalone44(t, c)
	generated, diagnostic := runStandalone44(t, bin, inputJSON, DefaultStepBudget)
	var got []int64
	_ = json.Unmarshal(generated.Result, &got)
	if diagnostic != nil || !reflect.DeepEqual(got, want) || generated.Steps != interpreted.Steps {
		t.Fatalf("generated=%v/%d diagnostic=%#v interpreter steps=%d", got, generated.Steps, diagnostic, interpreted.Steps)
	}
	exact, d := runStandalone44(t, bin, inputJSON, interpreted.Steps)
	if d != nil || exact.Steps != interpreted.Steps {
		t.Fatalf("exact budget = %#v/%#v", exact, d)
	}
	_, d = runStandalone44(t, bin, inputJSON, interpreted.Steps-1)
	if d == nil || d.Category != "execution_budget" {
		t.Fatalf("one-below budget = %#v", d)
	}
}

func TestCheckpoint45TypedBindingsPreparationsAndReturnedSequence(t *testing.T) {
	// Two same-typed preparations deliberately carry different values through
	// nested bind scopes and a nested conditional before insertion.
	emptyInner := &Node{Kind: "sequence", Type: "unit", Rule: cp45Rule("complete_before_next"), Origins: cp45Origin()}
	emptyOuter := &Node{Kind: "sequence", Type: "unit", Rule: cp45Rule("complete_before_next"), Origins: cp45Origin()}
	innerTest := &Node{Kind: "greater_than", Type: "boolean", Left: &Reference{ID: "seven", Type: "int64"}, Right: &Reference{ID: "two", Type: "int64"}, Rule: cp45Rule("exact_int64"), Origins: cp45Origin()}
	inner := &Node{Kind: "branch", Type: "unit", Test: innerTest, Then: cp45Insert("result-store", "seven"), Else: emptyInner, Origins: cp45Origin()}
	preparedInner := cp45Binding("seven", "int64", cp45Literal("literal-seven", 7), inner)
	outerTest := &Node{Kind: "greater_than", Type: "boolean", Left: &Reference{ID: "two", Type: "int64"}, Right: &Reference{ID: "one", Type: "int64"}, Rule: cp45Rule("exact_int64"), Origins: cp45Origin()}
	outer := &Node{Kind: "branch", Type: "unit", Test: outerTest, Then: preparedInner, Else: emptyOuter, Origins: cp45Origin()}
	prepared := cp45Binding("two", "int64", cp45Literal("literal-two", 2), cp45Binding("one", "int64", cp45Literal("literal-one", 1), outer))
	c := &Composition{Body: cp45Scope("result-scope", cp45Store("result-store", "result-scope"), prepared, cp45Return("result-store"))}
	cp45RunAndCompare(t, c, `{}`, map[string]RuntimeValue{}, []int64{7})

	// A producer's private store is released before the bound result is traversed
	// into an independently owned consumer store.
	producerTraverse := &Node{Kind: "traverse", Type: "unit", ID: "producer-traversal", Source: &Reference{ID: "input:values", Type: "sequence<int64>"}, Binder: &Binder{ID: "producer-item", Type: "occurrence<int64>"}, Order: cp45Rule("increasing_position"), Items: []*Node{cp45Insert("producer-store", "producer-item")}, Origins: cp45Origin()}
	producer := cp45Scope("producer-scope", cp45Store("producer-store", "producer-scope"), producerTraverse, cp45Return("producer-store"))
	consumerTraverse := &Node{Kind: "traverse", Type: "unit", ID: "consumer-traversal", Source: &Reference{ID: "produced", Type: "sequence<int64>"}, Binder: &Binder{ID: "consumer-item", Type: "occurrence<int64>"}, Order: cp45Rule("increasing_position"), Items: []*Node{cp45Insert("consumer-store", "consumer-item")}, Origins: cp45Origin()}
	consumer := cp45Scope("consumer-scope", cp45Store("consumer-store", "consumer-scope"), consumerTraverse, cp45Return("consumer-store"))
	c = &Composition{Inputs: []Input{{ID: "values", Type: "sequence<int64>"}}, Body: cp45Binding("produced", "sequence<int64>", producer, consumer)}
	cp45RunAndCompare(t, c, `{"values":[4,9]}`, map[string]RuntimeValue{"values": RuntimeSequence([]int64{4, 9})}, []int64{4, 9})
}

func TestCheckpoint45InnerRepeatDoesNotExitTraversal(t *testing.T) {
	exit := &Node{Kind: "exit_iteration", Type: "unit", Target: "inner-repeat", Origins: cp45Origin()}
	test := &Node{Kind: "greater_than", Type: "boolean", Left: &Reference{ID: "item", Type: "int64"}, Right: &Reference{ID: "input:limit", Type: "int64"}, Rule: cp45Rule("exact_int64"), Origins: cp45Origin()}
	branch := &Node{Kind: "branch", Type: "unit", Test: test, Then: exit, Else: &Node{Kind: "exit_iteration", Type: "unit", Target: "inner-repeat", Origins: cp45Origin()}, Origins: cp45Origin()}
	repeat := &Node{Kind: "repeat", Type: "unit", ID: "inner-repeat", Rule: cp45Rule("post_update_targeted_exit"), Items: []*Node{branch}, Origins: cp45Origin()}
	traverse := &Node{Kind: "traverse", Type: "unit", ID: "outer-traversal", Source: &Reference{ID: "input:values", Type: "sequence<int64>"}, Binder: &Binder{ID: "item", Type: "occurrence<int64>"}, Order: cp45Rule("increasing_position"), Items: []*Node{repeat, cp45Insert("output", "item")}, Origins: cp45Origin()}
	c := &Composition{Inputs: []Input{{ID: "values", Type: "sequence<int64>"}, {ID: "limit", Type: "int64"}}, Body: cp45Scope("outer-scope", cp45Store("output", "outer-scope"), traverse, cp45Return("output"))}
	cp45RunAndCompare(t, c, `{"values":[1,2,3],"limit":2}`, map[string]RuntimeValue{"values": RuntimeSequence([]int64{1, 2, 3}), "limit": RuntimeInt(2)}, []int64{1, 2, 3})
}

func TestCheckpoint45RepeatedDefinitionEmission(t *testing.T) {
	c := compile42(t, "Collect the values in the sequence consisting of the doubled value of the initial value followed by the doubled value of the increment in encounter order into a fresh sequence. Retain every occurrence.", func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"}, Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	source, err := CompileGo(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(source), "definition integer-double is structurally inlined") != 2 {
		t.Fatal("the two independently instantiated calls were not emitted at distinct lexical call sites")
	}
	actuals := map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "initial": RuntimeInt(3), "increment": RuntimeInt(4)}
	cp45RunAndCompare(t, c, `{"seeds":[],"length":0,"input":[],"initial":3,"increment":4}`, actuals, []int64{6, 8})
}
