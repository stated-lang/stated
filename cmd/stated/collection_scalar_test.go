package main

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stated-lang/stated/engineering"
	installed "github.com/stated-lang/stated/release"
)

const scalarCollectionFixtures = "../../docs/experiments/callable-collection-scalar/"

func readScalarCollectionFixture(t *testing.T, name string) string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(scalarCollectionFixtures, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func TestNamedCollectionScalarExpressions(t *testing.T) {
	quadruple := readScalarCollectionFixture(t, "quadruple.st")
	shift := readScalarCollectionFixture(t, "shift.st")
	v, p, err := installed.LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	models := map[string]*engineering.Composition{}
	for name, source := range map[string]string{"quadruple": quadruple, "shift": shift} {
		project, err := engineering.ResolveProject(source, v, p)
		if err != nil {
			t.Fatal(err)
		}
		code, err := engineering.CompileGoProject(project)
		if err != nil || string(code) != readScalarCollectionFixture(t, name+".generated.go.txt") {
			t.Fatalf("%s generated evidence changed: %v\n%s", name, err, code)
		}
		// Compile the identical computation independently in the single-composition
		// interpreter. Named projects have no interpreter and we do not bypass that boundary.
		body := strings.SplitN(source, "\n", 3)[2]
		c, err := engineering.Compile(body, engineering.Context{Inputs: project.Functions[0].Computation.Inputs}, v, p)
		if err != nil {
			t.Fatal(err)
		}
		models[name] = c
	}
	cases := []struct {
		Name, Function    string
		Samples           []int64
		Threshold, Offset int64
		Want              []int64
		Overflow          bool
	}{
		{"order and duplicates", "quadruple", []int64{2, -3, 2, 0}, 0, 0, []int64{8, -12, 8, 0}, false},
		{"nil", "quadruple", nil, 0, 0, []int64{}, false},
		{"safe endpoints", "quadruple", []int64{math.MinInt64 / 4, math.MaxInt64 / 4}, 0, 0, []int64{math.MinInt64, math.MaxInt64 - 3}, false},
		{"first positive overflow", "quadruple", []int64{1, math.MaxInt64}, 0, 0, nil, true},
		{"first negative overflow", "quadruple", []int64{math.MinInt64}, 0, 0, nil, true},
		{"second positive overflow", "quadruple", []int64{math.MaxInt64 / 2}, 0, 0, nil, true},
		{"second negative overflow", "quadruple", []int64{math.MinInt64 / 2}, 0, 0, nil, true},
		{"strict comparison and duplicates", "shift", []int64{3, 2, -1, 3, 5}, 2, 10, []int64{13, 13, 15}, false},
		{"all skipped", "shift", []int64{1, 2}, 2, math.MaxInt64, []int64{}, false},
		{"nil shift", "shift", nil, 0, 0, []int64{}, false},
		{"skipped underflow", "shift", []int64{math.MinInt64, 2}, math.MinInt64, -1, []int64{1}, false},
		{"positive overflow after prefix", "shift", []int64{1, math.MaxInt64}, 0, 1, nil, true},
		{"negative overflow", "shift", []int64{-2}, math.MinInt64, math.MinInt64, nil, true},
		{"zero offset", "shift", []int64{math.MaxInt64}, 0, 0, []int64{math.MaxInt64}, false},
		{"safe negative endpoint", "shift", []int64{math.MinInt64 + 1}, math.MinInt64, -1, []int64{math.MinInt64}, false},
	}
	for _, tc := range cases {
		t.Run("interpreter/"+tc.Name, func(t *testing.T) {
			inputs := map[string]engineering.RuntimeValue{"samples": engineering.RuntimeSequence(tc.Samples)}
			if tc.Function == "shift" {
				inputs["threshold"] = engineering.RuntimeInt(tc.Threshold)
				inputs["offset"] = engineering.RuntimeInt(tc.Offset)
			}
			result, err := engineering.Execute(models[tc.Function], inputs, engineering.ExecutionOptions{StepBudget: engineering.DefaultStepBudget})
			if tc.Overflow {
				var d *engineering.Diagnostic
				if !errors.As(err, &d) || d.Category != "execution_overflow" || result.Collection != nil {
					t.Fatalf("overflow: %#v %v", result, err)
				}
			} else if err != nil || result.Collection == nil || !reflect.DeepEqual(*result.Collection, tc.Want) {
				t.Fatalf("result %#v, want %v, err %v", result.Collection, tc.Want, err)
			}
		})
	}
	dir, got := emitGo(t, quadruple+shift)
	_, again := emitGo(t, quadruple+shift)
	if got != again {
		t.Fatal("nondeterministic output")
	}
	assertScalarCollectionStrategy(t, got)
	if err := os.WriteFile(filepath.Join(dir, "reference.go"), []byte(readScalarCollectionFixture(t, "reference.go.txt")), 0600); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cases.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	testGeneratedPackage(t, dir, `package generated
import("encoding/json";"os";"reflect";"slices";"testing")
func TestDifferential(t *testing.T){
 var cases []struct{Name,Function string; Samples []int64; Threshold,Offset int64; Want []int64; Overflow bool}
 raw,e:=os.ReadFile("cases.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&cases);e!=nil{t.Fatal(e)}
 for _,c:=range cases {t.Run(c.Name,func(t *testing.T){
  run,reference:=QuadrupleSamples,referenceQuadruple
  if c.Function=="shift"{run=func(x []int64)([]int64,error){return ShiftSelected(x,c.Threshold,c.Offset)};reference=func(x []int64)([]int64,error){return referenceShift(x,c.Threshold,c.Offset)}}
  original:=slices.Clone(c.Samples)
  got,e:=run(c.Samples);want,re:=reference(c.Samples)
  if !reflect.DeepEqual(got,want)||!reflect.DeepEqual(got,c.Want)||(e!=nil)!=c.Overflow||(re!=nil)!=c.Overflow{t.Fatalf("got=%v %v reference=%v %v expected=%v",got,e,want,re,c.Want)}
  if e!=nil&&e.Error()!="integer overflow"{t.Fatal(e)}
  if !reflect.DeepEqual(c.Samples,original){t.Fatal("input changed")}
  if len(got)>0{got[0]++;again,e:=run(c.Samples);if e!=nil||!reflect.DeepEqual(again,c.Want)||!reflect.DeepEqual(c.Samples,original){t.Fatal("result aliases input or later result")}}
 })}
}`)
}

// Structure checks are separate from behavioral comparisons. Assert that
// both guarded additions execute inside the one authored traversal, before
// the single append, and that shift arithmetic is under its retention guard.
func assertScalarCollectionStrategy(t *testing.T, source string) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "generated.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		var loop *ast.RangeStmt
		loops := 0
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if r, ok := n.(*ast.RangeStmt); ok {
				loops++
				loop = r
			}
			if _, ok := n.(*ast.ForStmt); ok {
				loops++
			}
			return true
		})
		if loops != 1 || loop == nil {
			t.Fatalf("%s: expected one range traversal", fn.Name)
		}
		statements := loop.Body.List
		expected := []string{"guard", "add", "guard", "add", "append"}
		if fn.Name.Name == "ShiftSelected" {
			if len(statements) != 1 {
				t.Fatalf("shift retention not sole outer body: %v", statements)
			}
			cond, ok := statements[0].(*ast.IfStmt)
			if !ok || cond.Else != nil {
				t.Fatal("missing strict retention")
			}
			cmp, ok := cond.Cond.(*ast.BinaryExpr)
			if !ok || cmp.Op != token.GTR {
				t.Fatal("not strict threshold")
			}
			statements = cond.Body.List
			expected = []string{"guard", "add", "append"}
		}
		var events []string
		for _, stmt := range statements {
			switch n := stmt.(type) {
			case *ast.IfStmt:
				if len(n.Body.List) != 1 {
					t.Fatal("expected one error return in guard")
				}
				r, ok := n.Body.List[0].(*ast.ReturnStmt)
				if !ok || len(r.Results) != 2 {
					t.Fatal("missing immediate error return")
				}
				z, ok := r.Results[0].(*ast.Ident)
				if !ok || z.Name != "nil" {
					t.Fatal("partial result published")
				}
				events = append(events, "guard")
			case *ast.AssignStmt:
				for _, expr := range n.Rhs {
					switch a := expr.(type) {
					case *ast.BinaryExpr:
						if a.Op == token.ADD {
							events = append(events, "add")
						}
					case *ast.CallExpr:
						if id, ok := a.Fun.(*ast.Ident); ok && id.Name == "append" {
							events = append(events, "append")
						}
					}
				}
			}
		}
		if !reflect.DeepEqual(events, expected) {
			t.Fatalf("%s: strategy %v want %v", fn.Name, events, expected)
		}
	}
}

func TestNamedCollectionScalarBoundaries(t *testing.T) {
	source := readScalarCollectionFixture(t, "quadruple.st")
	constant := strings.Replace(source, "the doubled value of the doubled value of that value", "one", 1)
	dir, got := emitGo(t, constant)
	if strings.Contains(got, `"math"`) {
		t.Fatal("constant requires no arithmetic import")
	}
	testGeneratedPackage(t, dir, `package generated
import("reflect";"testing")
func TestConstant(t *testing.T){got,e:=QuadrupleSamples([]int64{3,4});if e!=nil||!reflect.DeepEqual(got,[]int64{1,1}){t.Fatal(got,e)}}`)
	v, p, err := installed.LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	changed := false
	for _, definition := range v.Definitions {
		if strings.Contains(v.Sources[definition.BodyFile], "the input value and the input value using checked addition") {
			v.Sources[definition.BodyFile] = "Return the sum of the input value and one using checked addition."
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("no definition changed")
	}
	renamed := strings.Replace(source, "quadruple-samples", "arbitrary-samples", 1)
	project, err := engineering.ResolveProject(renamed, v, p)
	if err != nil {
		t.Fatal(err)
	}
	code, err := engineering.CompileGoProject(project)
	if err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "generated.go"), code, 0600); err != nil {
		t.Fatal(err)
	}
	testGeneratedPackage(t, dir, `package generated
import("reflect";"testing")
func TestDefinitionBody(t *testing.T){got,e:=ArbitrarySamples([]int64{2,2,-3});if e!=nil||!reflect.DeepEqual(got,[]int64{4,4,-1}){t.Fatal(got,e)}}`)
	// Unsupported division is rejected even under a retention guard that
	// can skip the transformation at runtime; no partial Go is emitted.
	shift := readScalarCollectionFixture(t, "shift.st")
	bad := strings.Replace(shift, "the sum of that value and the offset using checked addition", "the halved value of that value", 1)
	project, err = engineering.ResolveProject(bad, v, p)
	if err != nil {
		t.Fatal(err)
	}
	code, err = engineering.CompileGoProject(project)
	var d *engineering.Diagnostic
	if len(code) != 0 || !errors.As(err, &d) || d.Category != "backend_unsupported" {
		t.Fatalf("unsupported: %s %v", code, err)
	}
	// The existing grammar must still reject an unbound transformation reference.
	_, err = engineering.ResolveProject(strings.Replace(shift, "the offset using checked addition", "the absent using checked addition", 1), v, p)
	if err == nil {
		t.Fatal("accepted unbound reference")
	}
}

func TestNamedCollectionScalarCallResultsAndAmbiguity(t *testing.T) {
	source := `Define raised as a function.
It accepts an integer sequence named samples.
Call one-value, storing the result as increment.
Call copy-samples with the samples as source, storing the result as copied.
Collect the copied values into a fresh sequence.
Retain every occurrence.
Replace each retained value with the sum of that value and the increment using checked addition before appending it.
Define one-value as a function.
Return one.
Define copy-samples as a function.
It accepts an integer sequence named source.
Return the source.
`
	dir, _ := emitGo(t, source)
	testGeneratedPackage(t, dir, `package generated
import("math";"reflect";"testing")
func TestCallResults(t *testing.T){got,e:=Raised([]int64{3,4,3});if e!=nil||!reflect.DeepEqual(got,[]int64{4,5,4}){t.Fatal(got,e)};if got,e=Raised([]int64{1,math.MaxInt64});e==nil||got!=nil{t.Fatal(got,e)}}`)
	v, p, err := installed.LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range v.Terms {
		if term.ID == "doubled-value" {
			term.ID = "alternate-doubled-value"
			v.Terms = append(v.Terms, term)
			break
		}
	}
	_, err = engineering.ResolveProject(readScalarCollectionFixture(t, "quadruple.st"), v, p)
	var d *engineering.Diagnostic
	if !errors.As(err, &d) || d.Category != "reference" || len(d.Candidates) != 2 {
		t.Fatalf("expected two ambiguous candidates, got %#v", err)
	}
}
