package engineering

import (
	"encoding/json"
	"errors"
	"go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"math"
	"math/rand"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func runGenerated46(t *testing.T, bin string, values []int64, target int64, budget uint64) (standaloneResult44, *Diagnostic) {
	t.Helper()
	if values == nil {
		values = []int64{}
	}
	payload, err := json.Marshal(map[string]any{"reference": values, "candidate": target})
	if err != nil {
		t.Fatal(err)
	}
	return runStandalone44(t, bin, string(payload), budget)
}

func TestCheckpoint46StoredLengthLowerBoundDifferential(t *testing.T) {
	c := compile32(t, directLowerBound32, nil)
	bin := buildStandalone44(t, c) // Build once and reuse for every runtime input.
	sequence := []int64{1, 3, 3, 3, 7, 9}
	for _, tc := range []struct {
		target int64
		want   int64
	}{{3, 1}, {0, 0}, {1, 0}, {4, 4}, {10, 6}} {
		interpreted, err := Execute(c, inputs31(sequence, tc.target), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
		if err != nil || interpreted.Integer == nil || *interpreted.Integer != tc.want {
			t.Fatalf("interpreter target %d = %#v, %v", tc.target, interpreted.Integer, err)
		}
		generated, diagnostic := runGenerated46(t, bin, sequence, tc.target, DefaultStepBudget)
		var got int64
		_ = json.Unmarshal(generated.Result, &got)
		if diagnostic != nil || generated.ResultType != "int64" || got != tc.want || generated.Steps != interpreted.Steps {
			t.Fatalf("target %d generated=%#v/%#v interpreter steps=%d", tc.target, generated, diagnostic, interpreted.Steps)
		}
		t.Logf("target %d result %d exact budget %d one-below %d", tc.target, got, interpreted.Steps, interpreted.Steps-1)
		exact, diagnostic := runGenerated46(t, bin, sequence, tc.target, interpreted.Steps)
		if diagnostic != nil || exact.Steps != interpreted.Steps {
			t.Fatalf("target %d exact budget = %#v/%#v", tc.target, exact, diagnostic)
		}
		_, diagnostic = runGenerated46(t, bin, sequence, tc.target, interpreted.Steps-1)
		if diagnostic == nil || diagnostic.Category != "execution_budget" {
			t.Fatalf("target %d one-below = %#v", tc.target, diagnostic)
		}
	}

	empty, err := Execute(c, inputs31(nil, 3), ExecutionOptions{StepBudget: DefaultStepBudget, Trace: true})
	if err != nil || empty.Integer == nil || *empty.Integer != 0 || len(indexedEvents(empty)) != 0 {
		t.Fatalf("empty interpreter = %#v/%v", empty, err)
	}
	generated, diagnostic := runGenerated46(t, bin, nil, 3, DefaultStepBudget)
	var got int64
	_ = json.Unmarshal(generated.Result, &got)
	if diagnostic != nil || got != 0 || generated.Steps != empty.Steps {
		t.Fatalf("empty generated = %#v/%#v", generated, diagnostic)
	}

	rng := rand.New(rand.NewSource(46))
	for i := 0; i < 24; i++ {
		values := make([]int64, rng.Intn(20))
		for j := range values {
			values[j] = int64(rng.Intn(15) - 7)
		}
		sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
		target := int64(rng.Intn(19) - 9)
		want := int64(len(values))
		for j, value := range values { // Independent linear oracle.
			if value >= target {
				want = int64(j)
				break
			}
		}
		interpreted, err := Execute(c, inputs31(values, target), ExecutionOptions{StepBudget: DefaultStepBudget})
		generated, diagnostic := runGenerated46(t, bin, values, target, DefaultStepBudget)
		var got int64
		_ = json.Unmarshal(generated.Result, &got)
		if err != nil || interpreted.Integer == nil || *interpreted.Integer != want || diagnostic != nil || got != want || generated.Steps != interpreted.Steps {
			t.Fatalf("oracle values=%v target=%d want=%d interpreter=%#v/%v generated=%#v/%#v", values, target, want, interpreted.Integer, err, generated, diagnostic)
		}
	}
}

func TestCheckpoint46PairIOCheckedDivisionAndAtomicStructure(t *testing.T) {
	origins := cp45Origin()
	pairInput := &Node{Kind: "return_pair", Type: "pair<int64,int64>", Source: &Reference{ID: "input:value", Type: "pair<int64,int64>"}, Origins: origins}
	first := &Node{Kind: "first_component", Type: "int64", Items: []*Node{pairInput}, Origins: origins}
	pairInput2 := &Node{Kind: "return_pair", Type: "pair<int64,int64>", Source: &Reference{ID: "input:value", Type: "pair<int64,int64>"}, Origins: origins}
	second := &Node{Kind: "second_component", Type: "int64", Items: []*Node{pairInput2}, Origins: origins}
	divide := &Node{Kind: "checked_divide_value", Type: "int64", Items: []*Node{first, second}, Rule: cp45Rule("checked_int64_divide_toward_zero"), Origins: origins}
	c := &Composition{Inputs: []Input{{ID: "value", Type: "pair<int64,int64>"}}, Body: divide}
	bin := buildStandalone44(t, c)
	for _, tc := range []struct {
		input, category string
		want            int64
	}{{`{"value":[7,3]}`, "", 2}, {`{"value":[-7,3]}`, "", -2}, {`{"value":[-9223372036854775808,1]}`, "", math.MinInt64}, {`{"value":[9223372036854775807,1]}`, "", math.MaxInt64}, {`{"value":[1,0]}`, "execution_division_by_zero", 0}, {`{"value":[-9223372036854775808,-1]}`, "execution_overflow", 0}} {
		interpreted, interpreterErr := Execute(c, map[string]RuntimeValue{"value": RuntimePairFromJSON46(t, tc.input)}, ExecutionOptions{StepBudget: DefaultStepBudget})
		generated, diagnostic := runStandalone44(t, bin, tc.input, DefaultStepBudget)
		if tc.category == "" {
			var got int64
			_ = json.Unmarshal(generated.Result, &got)
			if interpreterErr != nil || interpreted.Integer == nil || *interpreted.Integer != tc.want || diagnostic != nil || got != tc.want || generated.Steps != interpreted.Steps {
				t.Fatalf("division %s = %#v/%v %#v/%#v", tc.input, interpreted.Integer, interpreterErr, generated, diagnostic)
			}
		} else {
			var interpreterDiagnostic *Diagnostic
			if !errors.As(interpreterErr, &interpreterDiagnostic) || diagnostic == nil || diagnostic.Category != tc.category || diagnostic.Category != interpreterDiagnostic.Category || diagnostic.Reference != interpreterDiagnostic.Reference || !reflect.DeepEqual(diagnostic.At, interpreterDiagnostic.At) {
				t.Fatalf("division failure %s = %#v/%#v", tc.input, interpreterDiagnostic, diagnostic)
			}
		}
	}

	for _, malformed := range []string{`{"value":null}`, `{"value":[1]}`, `{"value":[1,2,3]}`, `{"value":[1,null]}`, `{"value":[1,2.5]}`, `{"value":[1,9223372036854775808]}`} {
		_, diagnostic := runStandalone44(t, bin, malformed, DefaultStepBudget)
		if diagnostic == nil || diagnostic.Category != "runtime_input" {
			t.Fatalf("malformed pair %s = %#v", malformed, diagnostic)
		}
	}

	search := compile32(t, directLowerBound32, nil)
	var replacement *Node
	visitNodes(search.Body, func(n *Node) {
		if n.Kind == "replace_accumulator" {
			if replacement != nil {
				t.Fatal("expected one accumulator replacement node")
			}
			replacement = n
		}
	})
	if replacement == nil || replacement.Source == nil || replacement.Right == nil {
		t.Fatal("resolved accumulator replacement is incomplete")
	}
	source, err := CompileGo(search)
	if err != nil {
		t.Fatal(err)
	}
	f, err := goparser.ParseFile(gotoken.NewFileSet(), "main.go", source, goparser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	bindingNames := map[string]string{}
	bindingComment := regexp.MustCompile(`binding (.+) -> ([[:alnum:]_]+)$`)
	for _, group := range f.Comments {
		for _, comment := range group.List {
			if match := bindingComment.FindStringSubmatch(strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))); match != nil {
				bindingNames[match[1]] = match[2]
			}
		}
	}
	accumulatorName, accumulatorOK := bindingNames[replacement.Source.ID]
	completedName, completedOK := bindingNames[replacement.Right.ID]
	if !accumulatorOK || !completedOK {
		t.Fatalf("missing static names for replacement %s <- %s: %#v", replacement.Source.ID, replacement.Right.ID, bindingNames)
	}
	var pairLiterals, completedPairLiterals, pairTemporaries, accumulatorReplacements, labeledBreaks, executableMaps, functionLists int
	ast.Inspect(f, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.CompositeLit:
			if id, ok := n.Type.(*ast.Ident); ok && id.Name == "pair" {
				pairLiterals++
				if len(n.Elts) == 2 {
					completed := true
					for _, elt := range n.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							completed = false
							continue
						}
						if _, ok := kv.Value.(*ast.Ident); !ok {
							completed = false
						}
					}
					if completed {
						completedPairLiterals++
					}
				}
			}
		case *ast.ValueSpec:
			if id, ok := n.Type.(*ast.Ident); ok && id.Name == "pair" {
				pairTemporaries++
			}
		case *ast.AssignStmt:
			if n.Tok == gotoken.ASSIGN && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
				left, leftOK := n.Lhs[0].(*ast.Ident)
				right, rightOK := n.Rhs[0].(*ast.Ident)
				if leftOK && rightOK && left.Name == accumulatorName && right.Name == completedName {
					accumulatorReplacements++
				}
			}
		case *ast.BranchStmt:
			if n.Tok == gotoken.BREAK && n.Label != nil {
				labeledBreaks++
			}
		case *ast.MapType:
			key, keyOK := n.Key.(*ast.Ident)
			value, valueOK := n.Value.(*ast.SelectorExpr)
			pkg, pkgOK := func() (*ast.Ident, bool) {
				if !valueOK {
					return nil, false
				}
				x, ok := value.X.(*ast.Ident)
				return x, ok
			}()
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
	text := string(source)
	if pairLiterals < 2 || completedPairLiterals < 2 || pairTemporaries == 0 || accumulatorReplacements != 1 || labeledBreaks == 0 || executableMaps != 0 || functionLists != 0 || !strings.Contains(text, "direct atomic accumulator replacement") || strings.Contains(text, "map[string]cell") || strings.Contains(text, "evalItems(") {
		t.Fatalf("static structure pairs=%d completed=%d temporaries=%d accumulator-replacements=%d breaks=%d maps=%d function-lists=%d", pairLiterals, completedPairLiterals, pairTemporaries, accumulatorReplacements, labeledBreaks, executableMaps, functionLists)
	}
}

func RuntimePairFromJSON46(t *testing.T, payload string) RuntimeValue {
	t.Helper()
	inputs, err := DecodeRuntimeInputs([]byte(payload), []Input{{ID: "value", Type: "pair<int64,int64>"}})
	if err != nil {
		t.Fatal(err)
	}
	return inputs["value"]
}

func TestCheckpoint46PairResultPublication(t *testing.T) {
	first, second := int64(math.MinInt64), int64(math.MaxInt64)
	body := &Node{Kind: "construct_pair", Type: "pair<int64,int64>", Items: []*Node{
		{Kind: "integer_literal", Type: "int64", Integer: &first, Origins: cp45Origin()},
		{Kind: "integer_literal", Type: "int64", Integer: &second, Origins: cp45Origin()},
	}, Origins: cp45Origin()}
	c := &Composition{Body: body}
	interpreted, err := Execute(c, nil, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || interpreted.Pair == nil || *interpreted.Pair != (Pair{First: first, Second: second}) {
		t.Fatalf("interpreter pair = %#v/%v", interpreted.Pair, err)
	}
	generated, diagnostic := runStandalone44(t, buildStandalone44(t, c), `{}`, DefaultStepBudget)
	var got [2]int64
	_ = json.Unmarshal(generated.Result, &got)
	if diagnostic != nil || generated.ResultType != "pair<int64,int64>" || got != [2]int64{first, second} || generated.Steps != interpreted.Steps {
		t.Fatalf("generated pair = %#v/%#v", generated, diagnostic)
	}
}

func TestCheckpoint46BatchedSearchAndSourceSelectedTransition(t *testing.T) {
	counted := compile31(t, fullLowerBound31, nil)
	countedRun, countedDiagnostic := runGenerated46(t, buildStandalone44(t, counted), []int64{1, 3, 3, 7}, 3, DefaultStepBudget)
	var countedValue int64
	_ = json.Unmarshal(countedRun.Result, &countedValue)
	if countedDiagnostic != nil || countedValue != 1 {
		t.Fatalf("count-based compatibility = %#v/%#v", countedRun, countedDiagnostic)
	}

	batched := compile33(t, batchLowerBound33, nil)
	bin := buildStandalone44(t, batched)
	actuals := inputs33([]int64{0, 3, 4, 10}, []int64{1, 3, 3, 3, 7, 9}, 0, 0)
	interpreted, err := Execute(batched, actuals, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || interpreted.Collection == nil || !reflect.DeepEqual(*interpreted.Collection, []int64{0, 1, 4, 6}) {
		t.Fatalf("batched interpreter = %#v/%v", interpreted.Collection, err)
	}
	generated, diagnostic := runStandalone44(t, bin, `{"input":[0,3,4,10],"reference":[1,3,3,3,7,9],"candidate":0,"threshold":0}`, DefaultStepBudget)
	var got []int64
	_ = json.Unmarshal(generated.Result, &got)
	if diagnostic != nil || !reflect.DeepEqual(got, *interpreted.Collection) || generated.Steps != interpreted.Steps {
		t.Fatalf("batched generated = %#v/%#v", generated, diagnostic)
	}

	identity := compile32(t, directLowerBound32, func(_ *Context, v *Vocabulary) {
		v.Sources["lower-bound.txt"] = "Return the input interval."
	})
	identityBin := buildStandalone44(t, identity)
	_, interpreterErr := Execute(identity, inputs31([]int64{1, 3}, 1), ExecutionOptions{StepBudget: 30})
	_, generatedDiagnostic := runGenerated46(t, identityBin, []int64{1, 3}, 1, 30)
	var interpreterDiagnostic *Diagnostic
	if !errors.As(interpreterErr, &interpreterDiagnostic) || generatedDiagnostic == nil || generatedDiagnostic.Category != "execution_budget" || generatedDiagnostic.Category != interpreterDiagnostic.Category || generatedDiagnostic.Reference != interpreterDiagnostic.Reference || !reflect.DeepEqual(generatedDiagnostic.At, interpreterDiagnostic.At) {
		t.Fatalf("source-selected identity transition = %#v/%#v", interpreterDiagnostic, generatedDiagnostic)
	}

	restored := compile32(t, directLowerBound32, nil)
	restoredResult, restoredDiagnostic := runGenerated46(t, buildStandalone44(t, restored), []int64{1, 3}, 1, DefaultStepBudget)
	var restoredValue int64
	_ = json.Unmarshal(restoredResult.Result, &restoredValue)
	if restoredDiagnostic != nil || restoredValue != 0 {
		t.Fatalf("restored transition = %#v/%#v", restoredResult, restoredDiagnostic)
	}
}

func TestCheckpoint46RenamedReorderedTransitionMetadata(t *testing.T) {
	renamed := compile32(t, directLowerBound32, func(_ *Context, v *Vocabulary) {
		var definition *Definition
		for i := range v.Definitions {
			if v.Definitions[i].ID == "lower-bound-body" {
				definition = &v.Definitions[i]
				break
			}
		}
		if definition == nil {
			t.Fatal("missing lower-bound definition")
		}
		delete(v.Sources, definition.BodyFile)
		definition.ID, definition.BodyFile = "renamed-transition", "renamed-transition.txt"
		definition.Participants = []Formal{
			{ID: "needle", Forms: []string{"the sought value"}, Type: "int64", Access: "read_only"},
			{ID: "table", Forms: []string{"the sorted values"}, Type: "sequence<int64>", Access: "read_only"},
			{ID: "interval", Forms: []string{"the current interval"}, Type: "pair<int64,int64>", Access: "read_only"},
		}
		v.Sources[definition.BodyFile] = strings.NewReplacer("the target value", "the sought value", "the input sequence", "the sorted values", "the input interval", "the current interval").Replace(lowerBoundBody30)
		for i := range v.Terms {
			if v.Terms[i].ID == "lower-bound-narrowing" {
				v.Terms[i].Realization.Definition = definition.ID
				v.Terms[i].Realization.Bindings = []Binding{{Formal: "table", Actual: "source"}, {Formal: "needle", Actual: "parameter"}, {Formal: "interval", Actual: "state"}}
				break
			}
		}
	})
	result, diagnostic := runGenerated46(t, buildStandalone44(t, renamed), []int64{1, 3, 3, 7}, 3, DefaultStepBudget)
	var got int64
	_ = json.Unmarshal(result.Result, &got)
	if diagnostic != nil || got != 1 {
		t.Fatalf("renamed/reordered metadata = %#v/%#v", result, diagnostic)
	}
}

func pairUpdate46(secondOverflow bool, appendLateFailure bool) *Composition {
	ref := func(id string) *Node {
		return &Node{Kind: "integer_value", Type: "int64", Source: &Reference{ID: "input:" + id, Type: "int64"}, Origins: cp45Origin()}
	}
	update := func(suffix string, left, right *Node) *Node {
		produced := &Node{Kind: "construct_pair", Type: "pair<int64,int64>", ID: "produced-" + suffix, Items: []*Node{left, right}, Origins: cp45Origin()}
		replace := &Node{Kind: "replace_accumulator", Type: "unit", Source: &Reference{ID: "pair-accumulator", Type: "pair<int64,int64>"}, Right: &Reference{ID: "updated-" + suffix, Type: "pair<int64,int64>"}, Origins: cp45Origin()}
		return &Node{Kind: "bind_result", Type: "unit", Binder: &Binder{ID: "updated-" + suffix, Type: "pair<int64,int64>"}, Items: []*Node{produced, replace}, Origins: cp45Origin()}
	}
	first := &Node{Kind: "checked_add_value", Type: "int64", Items: []*Node{ref("a"), ref("b")}, Rule: cp45Rule("checked_int64_add"), Origins: cp45Origin()}
	secondKind, secondRule := "checked_divide_value", "checked_int64_divide_toward_zero"
	if secondOverflow {
		secondKind, secondRule = "checked_add_value", "checked_int64_add"
	}
	second := &Node{Kind: secondKind, Type: "int64", Items: []*Node{ref("c"), ref("d")}, Rule: cp45Rule(secondRule), Origins: cp45Origin()}
	items := []*Node{
		{Kind: "create_accumulator", Type: "unit", Binder: &Binder{ID: "pair-accumulator", Type: "pair<int64,int64>"}, Target: "pair-scope", Source: &Reference{ID: "input:initial", Type: "pair<int64,int64>"}, Origins: cp45Origin()},
		update("first", first, second),
	}
	if appendLateFailure {
		lateFirst := &Node{Kind: "checked_add_value", Type: "int64", Items: []*Node{ref("a"), ref("b")}, Rule: cp45Rule("checked_int64_add"), Origins: cp45Origin()}
		zero := int64(0)
		lateSecond := &Node{Kind: "checked_divide_value", Type: "int64", Items: []*Node{ref("c"), {Kind: "integer_literal", Type: "int64", Integer: &zero, Origins: cp45Origin()}}, Rule: cp45Rule("checked_int64_divide_toward_zero"), Origins: cp45Origin()}
		items = append(items, update("late", lateFirst, lateSecond))
	}
	items = append(items, &Node{Kind: "return_pair", Type: "pair<int64,int64>", Source: &Reference{ID: "pair-accumulator", Type: "pair<int64,int64>"}, Origins: cp45Origin()})
	body := &Node{Kind: "value_scope", Type: "pair<int64,int64>", ID: "pair-scope", Rule: cp45Rule("copy_value"), Items: items, Origins: cp45Origin()}
	return &Composition{Inputs: []Input{{ID: "initial", Type: "pair<int64,int64>"}, {ID: "a", Type: "int64"}, {ID: "b", Type: "int64"}, {ID: "c", Type: "int64"}, {ID: "d", Type: "int64"}}, Body: body}
}

func TestCheckpoint46PairAtomicityAndBudgetBoundaries(t *testing.T) {
	tests := []struct {
		name, input, category string
		composition           *Composition
	}{
		{"first component overflow suppresses division", `{"initial":[8,9],"a":9223372036854775807,"b":1,"c":1,"d":0}`, "execution_overflow", pairUpdate46(false, false)},
		{"second component overflow", `{"initial":[8,9],"a":1,"b":2,"c":9223372036854775807,"d":1}`, "execution_overflow", pairUpdate46(true, false)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actuals, err := DecodeRuntimeInputs([]byte(tc.input), tc.composition.Inputs)
			if err != nil {
				t.Fatal(err)
			}
			interpreted, interpreterErr := Execute(tc.composition, actuals, ExecutionOptions{StepBudget: DefaultStepBudget})
			_, generatedDiagnostic := runStandalone44(t, buildStandalone44(t, tc.composition), tc.input, DefaultStepBudget)
			var interpreterDiagnostic *Diagnostic
			if interpreted.Pair != nil || !errors.As(interpreterErr, &interpreterDiagnostic) || generatedDiagnostic == nil || generatedDiagnostic.Category != tc.category || generatedDiagnostic.Category != interpreterDiagnostic.Category || generatedDiagnostic.Reference != interpreterDiagnostic.Reference || !reflect.DeepEqual(generatedDiagnostic.At, interpreterDiagnostic.At) {
				t.Fatalf("failure = %#v/%#v pair=%#v", interpreterDiagnostic, generatedDiagnostic, interpreted.Pair)
			}
		})
	}

	success := pairUpdate46(false, false)
	successInput := `{"initial":[8,9],"a":1,"b":2,"c":8,"d":2}`
	actuals, err := DecodeRuntimeInputs([]byte(successInput), success.Inputs)
	if err != nil {
		t.Fatal(err)
	}
	interpreted, err := Execute(success, actuals, ExecutionOptions{StepBudget: DefaultStepBudget})
	if err != nil || interpreted.Pair == nil || *interpreted.Pair != (Pair{3, 4}) {
		t.Fatalf("successful update = %#v/%v", interpreted.Pair, err)
	}
	bin := buildStandalone44(t, success)
	for budget := uint64(1); budget < interpreted.Steps; budget++ {
		_, interpreterErr := Execute(success, actuals, ExecutionOptions{StepBudget: budget})
		_, generatedDiagnostic := runStandalone44(t, bin, successInput, budget)
		var interpreterDiagnostic *Diagnostic
		if !errors.As(interpreterErr, &interpreterDiagnostic) || generatedDiagnostic == nil || generatedDiagnostic.Category != interpreterDiagnostic.Category || generatedDiagnostic.Reference != interpreterDiagnostic.Reference || !reflect.DeepEqual(generatedDiagnostic.At, interpreterDiagnostic.At) {
			t.Fatalf("budget %d = %#v/%#v", budget, interpreterDiagnostic, generatedDiagnostic)
		}
	}

	late := pairUpdate46(false, true)
	lateInput := `{"initial":[8,9],"a":1,"b":2,"c":8,"d":2}`
	lateActuals, err := DecodeRuntimeInputs([]byte(lateInput), late.Inputs)
	if err != nil {
		t.Fatal(err)
	}
	lateExecution, lateErr := Execute(late, lateActuals, ExecutionOptions{StepBudget: DefaultStepBudget})
	_, lateDiagnostic := runStandalone44(t, buildStandalone44(t, late), lateInput, DefaultStepBudget)
	var lateInterpreterDiagnostic *Diagnostic
	if lateExecution.Pair != nil || !errors.As(lateErr, &lateInterpreterDiagnostic) || lateDiagnostic == nil || lateDiagnostic.Category != "execution_division_by_zero" || lateDiagnostic.Reference != lateInterpreterDiagnostic.Reference || !reflect.DeepEqual(lateDiagnostic.At, lateInterpreterDiagnostic.At) {
		t.Fatalf("later failure leaked result = %#v/%#v/%#v", lateExecution.Pair, lateInterpreterDiagnostic, lateDiagnostic)
	}
}
