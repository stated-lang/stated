package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stated-lang/stated/engineering"
	installed "github.com/stated-lang/stated/release"
)

const namedCopy = `Define copy-values as a function.
It accepts an integer sequence named input.
Collect the input values in encounter order into a fresh sequence.
Retain every occurrence.`

const namedCalls = `Define twice as a function.
It accepts an integer sequence named input.
Call copy-values with the input as input, storing the result as first.
Call copy-values with the first as input, storing the result as second.
Return the second.
` + namedCopy + `
Define filter-values as a function.
It accepts an integer sequence named input and an integer named threshold.
Collect the input values in encounter order into a fresh sequence.
Retain each value only when it is greater than the threshold.
Replace each retained value with the doubled value of that value before appending it.
Define delegated-filter as a function.
It accepts an integer sequence named input and an integer named threshold.
Call filter-values with the threshold as threshold and the input as input, storing the result as filtered.
Call copy-values with the filtered as input, storing the result as copied.
Return the copied.
Define scalar as a function.
It accepts an integer named input.
Return the doubled value of the input.
Define delegated-scalar as a function.
It accepts an integer named input.
Call scalar with the input as input, storing the result as doubled.
Return the doubled.
Define constant as a function.
Return one.
Define constant-caller as a function.
Call constant, storing the result as amount.
Return the amount.
Define filtered-copy as a function.
It accepts an integer sequence named input and an integer named threshold.
Call copy-values with the input as input, storing the result as copied.
Collect the copied values in encounter order into a fresh sequence.
Retain each value only when it is greater than the threshold.
`

func TestNamedProjectGeneratedExecution(t *testing.T) {
	directory, got := emitGo(t, namedCalls)
	if strings.Contains(got, "func Compute(") || strings.Count(got, "CopyValues(") < 5 || !strings.Contains(got, "func Scalar(p0 int64) (int64, error)") {
		t.Fatalf("missing named calls or scalar signature:\n%s", got)
	}
	_, again := emitGo(t, namedCalls)
	if got != again {
		t.Fatal("nondeterministic emission")
	}
	testGeneratedPackage(t, directory, `package generated_test
import (
 "math"
 "reflect"
 "testing"
 g "generatedtest"
)
func TestCalls(t *testing.T) {
 input:=[]int64{2,2,-1,4}
 for _,fn:=range []func([]int64)([]int64,error){g.Twice,g.CopyValues} {
  first,err:=fn(input);if err!=nil || !reflect.DeepEqual(first,input){t.Fatalf("copy %v %v",first,err)}
  first[0]=99
  second,err:=fn(input);if err!=nil || !reflect.DeepEqual(second,[]int64{2,2,-1,4}) || input[0]!=2{t.Fatalf("fresh result %v %v",second,err)}
  empty,err:=fn(nil);if err!=nil || empty==nil || len(empty)!=0{t.Fatalf("empty %v %v",empty,err)}
 }
 for _,fn:=range []func([]int64,int64)([]int64,error){g.FilterValues,g.DelegatedFilter} {
  got,err:=fn(input,1);if err!=nil || !reflect.DeepEqual(got,[]int64{4,4,8}){t.Fatalf("filter %v %v",got,err)}
  got,err=fn([]int64{math.MaxInt64},0);if err==nil || err.Error()!="integer overflow" || got!=nil{t.Fatalf("overflow %v %v",got,err)}
  got,err=fn([]int64{math.MinInt64+1},math.MinInt64);if err==nil || got!=nil{t.Fatalf("negative overflow %v %v",got,err)}
  got,err=fn([]int64{math.MinInt64},0);if err!=nil || len(got)!=0{t.Fatalf("filtered overflow %v %v",got,err)}
 }
 for _,fn:=range []func(int64)(int64,error){g.Scalar,g.DelegatedScalar} {
  got,err:=fn(7);if err!=nil || got!=14{t.Fatalf("scalar %v %v",got,err)}
  for _,x:=range []int64{math.MinInt64,math.MaxInt64} {if _,err:=fn(x);err==nil{t.Fatal("lost scalar overflow")}}
 }
 if got,err:=g.ConstantCaller();got!=1 || err!=nil{t.Fatalf("constant %v %v",got,err)}
 if got,err:=g.FilteredCopy(input,1);err!=nil || !reflect.DeepEqual(got,[]int64{2,2,4}){t.Fatalf("local collection %v %v",got,err)}
}
`)
}

func TestNamedIndependentWithoutWhitespaceBoundaries(t *testing.T) {
	source := namedCopy + " Define other as a function. It accepts an integer sequence named input. Collect the input values in encounter order into a fresh sequence. Retain every occurrence."
	source = strings.ReplaceAll(source, "\n", " ")
	directory, got := emitGo(t, source)
	if !strings.Contains(got, "func CopyValues(") || !strings.Contains(got, "func Other(") {
		t.Fatal(got)
	}
	testGeneratedPackage(t, directory, `package generated_test
import("testing"; g "generatedtest")
func TestBoth(t *testing.T){for _,f:=range []func([]int64)([]int64,error){g.CopyValues,g.Other}{x,e:=f([]int64{3,3});if e!=nil||len(x)!=2||x[1]!=3{t.Fatal(x,e)}}}`)
}

func TestNamedProjectModelAndConsumerBoundary(t *testing.T) {
	v, p, err := installed.LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	project, err := engineering.ResolveProject(namedCalls, v, p)
	if err != nil {
		t.Fatal(err)
	}
	if project.Legacy != nil || len(project.Functions) != 9 {
		t.Fatalf("project %#v", project)
	}
	f := project.Functions[0]
	if f.ID != "twice" || f.GoName != "Twice" || f.ResultType != "sequence<int64>" || len(f.Parameters) != 1 || len(f.Calls) != 2 || len(f.Dependencies) != 1 || f.Dependencies[0] != "copy-values" {
		t.Fatalf("function %#v", f)
	}
	if f.Origin.Span.Line != 1 || f.Calls[0].Origin.Span.Line != 3 || f.Calls[1].Bindings[0].Actual.ID != f.Calls[0].Result.ID || f.Calls[0].Result.ID == f.Calls[1].Result.ID {
		t.Fatalf("call provenance %#v", f.Calls)
	}
	if len(f.Computation.Inputs) != 1 {
		t.Fatal("locals exposed as parameters")
	}
	if _, err := engineering.Compile(namedCopy, engineering.Context{}, v, p); err == nil {
		t.Fatal("context compiler accepted named source")
	}
	if _, err := engineering.CompileProject(namedCopy, v, p); err == nil {
		t.Fatal("single-body compile accepted named source")
	}
	if _, err := engineering.CompileGoFunction(f.Computation); err == nil {
		t.Fatal("single-function emission skipped calls")
	}
	if _, err := engineering.CompileGo(f.Computation); err == nil {
		t.Fatal("standalone emission skipped calls")
	}
	if _, err := engineering.Execute(f.Computation, nil, engineering.ExecutionOptions{}); err == nil {
		t.Fatal("interpreter skipped calls")
	}
}

func TestNamedProjectDiagnostics(t *testing.T) {
	v, p, err := installed.LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	prefix := "Define caller as a function.\nIt accepts an integer sequence named input.\n"
	cases := []struct{ name, source, message string }{
		{"late parameter", namedCopy + "\nIt accepts an integer named late.", "precede"},
		{"parameter after call", prefix + "Call copy-values with the input as input, storing the result as copied.\nIt accepts an integer named late.\nReturn the copied.\n" + namedCopy, "precede"},
		{"empty body", "Define empty as a function.\nDefine next as a function. Return one.", "final computation"},
		{"bad return punctuation", "Define bad as a function. It accepts an integer named input. Return the input,", "expected"},
		{"missing period", "Define empty as a function\nReturn one.", "expected"},
		{"duplicate", namedCopy + "\n" + namedCopy, "duplicate function"},
		{"collision", namedCopy + "\nDefine copyValues as a function. Return one.", "collide"},
		{"duplicate parameter", "Define bad as a function. It accepts an integer named input and an integer named input. Return the input.", "duplicate parameter"},
		{"unknown callee", prefix + "Call missing with the input as input, storing the result as copied. Return the copied.", "unknown callee"},
		{"unknown argument", prefix + "Call copy-values with the missing as input, storing the result as copied. Return the copied. " + namedCopy, "unknown argument"},
		{"unknown formal", prefix + "Call copy-values with the input as wrong, storing the result as copied. Return the copied. " + namedCopy, "unknown callee parameter"},
		{"missing argument", prefix + "Call copy-values, storing the result as copied. Return the copied. " + namedCopy, "missing argument"},
		{"duplicate argument", prefix + "Call copy-values with the input as input and the input as input, storing the result as copied. Return the copied. " + namedCopy, "duplicate argument"},
		{"wrong argument type", "Define caller as a function. It accepts an integer named input. Call copy-values with the input as input, storing the result as copied. Return the copied. " + namedCopy, "argument requires"},
		{"wrong result use", prefix + "Call scalar, storing the result as number. Call copy-values with the number as input, storing the result as copied. Return the copied. Define scalar as a function. Return one. " + namedCopy, "argument requires"},
		{"result shadow", prefix + "Call copy-values with the input as input, storing the result as input. Return the input. " + namedCopy, "already declared"},
		{"scope leak", namedCopy + " Define wrong as a function. Return the input.", "unknown return"},
		{"direct recursion", prefix + "Call caller with the input as input, storing the result as copied. Return the copied.", "caller -> caller"},
		{"indirect recursion", "Define first as a function. Call second, storing the result as result. Return the result. Define second as a function. Call first, storing the result as result. Return the result.", "first -> second -> first"},
		{"mixed named first", namedCopy + " " + copyProject, "cannot be mixed"},
		{"mixed legacy first", copyProject + " " + namedCopy, "cannot be mixed"},
		{"trailing call", namedCopy + " Call copy-values with the input as input, storing the result as copied.", "calls must precede"},
		{"body marker", "Define bad as a function. It computes the following result. Return one.", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := engineering.ResolveProject(tc.source, v, p)
			var d *engineering.Diagnostic
			if !errors.As(err, &d) || d.At.Span == nil || !strings.Contains(d.Message, tc.message) {
				t.Fatalf("wanted source-located %q, got %#v", tc.message, err)
			}
		})
	}
	// The full-document line, not a body-relative line, must survive resolution.
	_, err = engineering.ResolveProject(namedCopy+"\nDefine broken as a function.\nIt accepts an integer sequence named input.\nCollect the missing values in encounter order into a fresh sequence.\nRetain every occurrence.", v, p)
	var d *engineering.Diagnostic
	if !errors.As(err, &d) || d.At.Span == nil || d.At.Span.Line != 7 {
		t.Fatalf("absolute source location: %#v", err)
	}
}

func TestNamedShadowingAndOrderedUnusedCalls(t *testing.T) {
	source := `Define safe as a function.
It accepts an integer sequence named errors, an integer named value, and an integer named math.
Call filter-values with the errors as input and the value as threshold, storing the result as copy.
Call copy-values with the copy as input, storing the result as result.
Return the result.
Define filter-values as a function.
It accepts an integer sequence named input and an integer named threshold.
Collect the input values in encounter order into a fresh sequence.
Retain each value only when it is greater than the threshold.
Replace each retained value with the doubled value of that value before appending it.
` + namedCopy + `
Define ordered as a function.
It accepts an integer named input.
Call double-value with the input as input, storing the result as unused.
Call constant, storing the result as result.
Return the result.
Define double-value as a function.
It accepts an integer named input.
Return the doubled value of the input.
Define constant as a function.
Return one.
Define copy as a function.
It accepts an integer sequence named copy.
Collect the copy values in encounter order into a fresh sequence.
Retain every occurrence.
Define errors as a function.
Return one.
Define math as a function.
Return one.
`
	directory, got := emitGo(t, source)
	if strings.Index(got, "DoubleValue(p0)") > strings.Index(got, "Constant()\n") {
		t.Fatal("call order changed")
	}
	testGeneratedPackage(t, directory, `package generated_test
import("testing";"math";"reflect";g "generatedtest")
func TestScope(t *testing.T){
 x:=[]int64{1,2,2,3};y,e:=g.Safe(x,1,7);if e!=nil||!reflect.DeepEqual(y,[]int64{4,4,6})||x[0]!=1{t.Fatal(y,e)}
 if n,e:=g.Ordered(7);e!=nil||n!=1{t.Fatal(n,e)}
 if n,e:=g.Ordered(math.MaxInt64);e==nil||n!=0{t.Fatal("unused call error lost",n,e)}
 if y,e:=g.Copy(x);e!=nil||!reflect.DeepEqual(x,y){t.Fatal(y,e)}
 if n,e:=g.Errors();e!=nil||n!=1{t.Fatal(n,e)}
 if n,e:=g.Math();e!=nil||n!=1{t.Fatal(n,e)}
}`)
}

func TestNamedUnsupportedComputations(t *testing.T) {
	v, p, err := installed.LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		"If the threshold is greater than the threshold, collect the input values in encounter order into a fresh sequence. Retain every occurrence. Otherwise, collect the input values in encounter order into a fresh sequence. Retain every occurrence.",
		"Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold or it is greater than the threshold.",
	} {
		project, err := engineering.ResolveProject("Define unsupported as a function.\nIt accepts an integer sequence named input and an integer named threshold.\n"+body, v, p)
		if err != nil {
			t.Fatal(err)
		}
		if project.Functions[0].ResultType != "sequence<int64>" {
			t.Fatal("result type not derived")
		}
		_, err = engineering.CompileGoProject(project)
		var d *engineering.Diagnostic
		if !errors.As(err, &d) || d.Category != "backend_unsupported" || d.At.Span == nil {
			t.Fatalf("unsupported computation not source-located: %#v", err)
		}
	}
}

func TestNamedAuthoringExamples(t *testing.T) {
	for _, name := range []string{"07-named-functions.st", "08-forward-calls.st", "09-scalar-calls.st"} {
		t.Run(name, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join("..", "..", "examples", name))
			if err != nil {
				t.Fatal(err)
			}
			dir, _ := emitGo(t, string(source))
			tests := map[string]string{
				"07-named-functions.st": `func TestExample(t *testing.T){x,e:=g.CopyValues([]int64{1,1});if e!=nil||len(x)!=2{t.Fatal(x,e)};x,e=g.FilterValues([]int64{1,2},1);if e!=nil||len(x)!=1||x[0]!=2{t.Fatal(x,e)}}`,
				"08-forward-calls.st":   `func TestExample(t *testing.T){x,e:=g.FilterAndCopy([]int64{1,2,2},1);if e!=nil||len(x)!=2||x[0]!=4||x[1]!=4{t.Fatal(x,e)}}`,
				"09-scalar-calls.st":    `func TestExample(t *testing.T){x,e:=g.Quadruple(3);if e!=nil||x!=12{t.Fatal(x,e)}}`,
			}
			testGeneratedPackage(t, dir, "package generated_test\nimport(\"testing\";g \"generatedtest\")\n"+tests[name])
		})
	}
}

func TestLegacyCallableReservedNames(t *testing.T) {
	source := `The program accepts an integer sequence named errors and an integer named value.
The program computes the following result.
Collect the errors values in encounter order into a fresh sequence.
Retain each value only when it is greater than the value.
Replace each retained value with the doubled value of that value before appending it.`
	dir, _ := emitGo(t, source)
	testGeneratedPackage(t, dir, `package generated_test
import("testing";g "generatedtest")
func TestReserved(t *testing.T){x,e:=g.Compute([]int64{1,2,3},1);if e!=nil||len(x)!=2||x[0]!=4||x[1]!=6{t.Fatal(x,e)}}`)
}

func TestNamedScalarAdditionAndResultTyping(t *testing.T) {
	source := `Define increment as a function.
It accepts an integer named input.
Return the sum of the input and one using checked addition.
Define two as a function.
Return the sum of one and one using checked addition.
Define combine as a function.
It accepts an integer named left and another integer named right.
Return the sum of the left and the right using checked addition.
Define nested as a function.
It accepts an integer named input.
Return the sum of the sum of the input and one using checked addition and one using checked addition.
`
	dir, _ := emitGo(t, source)
	testGeneratedPackage(t, dir, `package generated_test
import("testing";"math";g "generatedtest")
func TestArithmetic(t *testing.T){
 if x,e:=g.Two();e!=nil||x!=2{t.Fatal(x,e)}
 if x,e:=g.Increment(math.MinInt64);e!=nil||x!=math.MinInt64+1{t.Fatal(x,e)}
 if x,e:=g.Increment(math.MaxInt64);e==nil||x!=0{t.Fatal(x,e)}
 for _,c:=range []struct{a,b,w int64;fail bool}{
 {math.MinInt64,0,math.MinInt64,false},{0,math.MinInt64,math.MinInt64,false},
 {math.MaxInt64,0,math.MaxInt64,false},{0,math.MaxInt64,math.MaxInt64,false},
 {math.MinInt64,math.MaxInt64,-1,false},{math.MaxInt64,math.MinInt64,-1,false},
 {math.MinInt64,-1,0,true},{math.MaxInt64,1,0,true},
 }{x,e:=g.Combine(c.a,c.b);if (e!=nil)!=c.fail||x!=c.w{t.Fatal(c,x,e)}}
 if x,e:=g.Nested(1);e!=nil||x!=3{t.Fatal(x,e)}
 if x,e:=g.Nested(math.MaxInt64-1);e==nil||x!=0{t.Fatal(x,e)}
}`)
	v, p, err := installed.LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	project, err := engineering.ResolveProject("Define pair as a function. Return the pair consisting of one and one.", v, p)
	if err != nil {
		t.Fatal(err)
	}
	if project.Functions[0].ResultType != "pair<int64,int64>" {
		t.Fatal("result type assumed")
	}
	_, err = engineering.CompileGoProject(project)
	var d *engineering.Diagnostic
	if !errors.As(err, &d) || d.Category != "backend_unsupported" || d.At.Span == nil {
		t.Fatalf("pair backend boundary: %#v", err)
	}
}

func TestNamedCLIRejectsWholeUnsupportedProject(t *testing.T) {
	source := namedCopy + "\nDefine unsupported as a function.\nReturn the pair consisting of one and one."
	dir := t.TempDir()
	path := filepath.Join(dir, "input.st")
	out := filepath.Join(dir, "generated.go")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("existing output"), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-source", path, "-emit-go", out}, &stdout, &stderr); code != 1 {
		t.Fatal("unsupported second function ignored")
	}
	var d engineering.Diagnostic
	if err := json.Unmarshal(stderr.Bytes(), &d); err != nil || d.Category != "backend_unsupported" || d.At.Span == nil || d.At.Span.Line != 6 || d.At.Path != path {
		t.Fatalf("CLI diagnostic %s", stderr.String())
	}
	got, err := os.ReadFile(out)
	if err != nil || string(got) != "existing output" {
		t.Fatal("partial project emitted", string(got), err)
	}
}
