package engineering

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type standaloneResult44 struct {
	ResultType string          `json:"result_type"`
	Result     json.RawMessage `json:"result"`
	Steps      uint64          `json:"steps"`
}

func buildStandalone44(t *testing.T, c *Composition) string {
	t.Helper()
	source, err := CompileGo(c)
	if err != nil {
		t.Fatalf("CompileGo: %v", err)
	}
	dir := t.TempDir()
	main := filepath.Join(dir, "main.go")
	if err := os.WriteFile(main, source, 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "program")
	cmd := exec.Command("go", "build", "-o", bin, main)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GOCACHE=" + filepath.Join(t.TempDir(), "cache")}
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("standalone build: %v\n%s\n%s", err, output, source)
	}
	return bin
}

func compileFixture44(t *testing.T, sourcePath, contextPath string) *Composition {
	t.Helper()
	read := func(path string, dst any) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := Decode(data, dst); err != nil {
			t.Fatal(err)
		}
	}
	var c Context
	var v Vocabulary
	var p Profile
	read(contextPath, &c)
	read("../docs/checkpoints/checkpoint-42/vocabulary.json", &v)
	read("testdata/profile.json", &p)
	if err := LoadDefinitionSources(&v, "../docs/checkpoints/checkpoint-42"); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Compile(string(source), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func runStandalone44(t *testing.T, bin, input string, steps uint64) (standaloneResult44, *Diagnostic) {
	t.Helper()
	args := []string{}
	if steps != DefaultStepBudget {
		args = []string{"-steps", strconv.FormatUint(steps, 10)}
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdin = bytes.NewBufferString(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err != nil {
		if stdout.Len() != 0 {
			t.Fatalf("failed program emitted a partial result: %q", stdout.String())
		}
		var d Diagnostic
		if decodeErr := json.Unmarshal(stderr.Bytes(), &d); decodeErr != nil {
			t.Fatalf("run: %v stderr=%q", err, stderr.String())
		}
		return standaloneResult44{}, &d
	}
	var out standaloneResult44
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("result: %v output=%q", err, stdout.String())
	}
	return out, nil
}

func TestCheckpoint44StandaloneRequiredPrograms(t *testing.T) {
	ordered := compileFixture44(t, "../docs/checkpoints/checkpoint-42/construction.txt", "../docs/checkpoints/checkpoint-42/construction.context.json")
	fibonacci := compileFixture44(t, "../docs/checkpoints/checkpoint-42/fibonacci.txt", "../docs/checkpoints/checkpoint-42/fibonacci.context.json")
	self := compileFixture44(t, "../docs/checkpoints/checkpoint-42/self-contained.txt", "../docs/checkpoints/checkpoint-42/self-contained.context.json")
	for _, tc := range []struct {
		name, input, typ string
		composition      *Composition
		want             any
		steps            uint64
	}{
		{"ordered", `{"initial":3,"increment":4}`, "sequence<int64>", ordered, []int64{3, 8, 3}, 35},
		{"fibonacci", `{"length":8}`, "sequence<int64>", fibonacci, []int64{0, 1, 1, 2, 3, 5, 8, 13}, 189},
		{"self", `{"input":[4,7,4,8,7]}`, "int64", self, int64(15), 261},
		{"self-empty", `{"input":[]}`, "int64", self, int64(0), 66},
		{"self-negative", `{"input":[-4,-1,-7]}`, "int64", self, int64(0), 195},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin := buildStandalone44(t, tc.composition)
			out, d := runStandalone44(t, bin, tc.input, DefaultStepBudget)
			if d != nil || out.ResultType != tc.typ || out.Steps != tc.steps {
				t.Fatalf("result = %#v diagnostic=%#v", out, d)
			}
			if tc.typ == "int64" {
				var got int64
				_ = json.Unmarshal(out.Result, &got)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("got %v want %v", got, tc.want)
				}
			} else {
				var got []int64
				_ = json.Unmarshal(out.Result, &got)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("got %v want %v", got, tc.want)
				}
			}
			_, below := runStandalone44(t, bin, tc.input, tc.steps-1)
			if below == nil || below.Category != "execution_budget" {
				t.Fatalf("budget %d = %#v", tc.steps-1, below)
			}
		})
	}
}

func TestCheckpoint44DeterminismAndWholeTreeRejection(t *testing.T) {
	c := compileFixture44(t, "../docs/checkpoints/checkpoint-42/fibonacci.txt", "../docs/checkpoints/checkpoint-42/fibonacci.context.json")
	first, err := CompileGo(c)
	if err != nil {
		t.Fatal(err)
	}
	second, err := CompileGo(c)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("emission is not deterministic", err)
	}
	broken := *c
	broken.Body = cloneNode36(t, c.Body)
	changed := false
	visitNodes(broken.Body, func(n *Node) {
		if !changed && n.Kind == "branch" && n.Else != nil {
			n.Else.Kind = "unsupported_unselected_alternative"
			changed = true
		}
	})
	if !changed {
		t.Fatal("branch not found")
	}
	generated, err := CompileGo(&broken)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "backend_unsupported" || len(generated) != 0 || !strings.Contains(d.Reference, ".else") {
		t.Fatalf("preflight = %q %#v", generated, err)
	}
	if bytes.Contains(first, []byte("github.com/stated-lang/stated/engineering")) || bytes.Contains(first, []byte("Execute(")) || bytes.Contains(first, []byte("switch n.Kind")) {
		t.Fatal("generated source contains repository or interpreter dispatch")
	}
	unsupportedInput := *c
	unsupportedInput.Inputs = append(append([]Input(nil), c.Inputs...), Input{ID: "rows", Type: "sequence<sequence<sequence<int64>>>"})
	generated, err = CompileGo(&unsupportedInput)
	if !errors.As(err, &d) || d.Category != "backend_unsupported" || d.Reference != "inputs[1]" || len(generated) != 0 {
		t.Fatalf("unsupported input preflight = %q %#v", generated, err)
	}
}

func TestCheckpoint44FailureOrderAndLoopBudget(t *testing.T) {
	source := "Collect the values in the sequence consisting of the doubled value of the initial value followed by the value at position the increment in the input sequence in encounter order into a fresh sequence. Retain every occurrence."
	c := compile42(t, source, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"}, Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	actuals := map[string]RuntimeValue{"seeds": RuntimeSequence(nil), "length": RuntimeInt(0), "input": RuntimeSequence(nil), "initial": RuntimeInt(math.MaxInt64), "increment": RuntimeInt(-1)}
	_, interpreterErr := Execute(c, actuals, ExecutionOptions{StepBudget: DefaultStepBudget})
	var interpreterDiagnostic *Diagnostic
	if !errors.As(interpreterErr, &interpreterDiagnostic) || interpreterDiagnostic.Category != "execution_overflow" {
		t.Fatalf("interpreter = %v", interpreterErr)
	}
	_, generatedDiagnostic := runStandalone44(t, buildStandalone44(t, c), `{"seeds":[],"length":0,"input":[],"initial":9223372036854775807,"increment":-1}`, DefaultStepBudget)
	if generatedDiagnostic == nil || generatedDiagnostic.Category != interpreterDiagnostic.Category {
		t.Fatalf("generated = %#v interpreter = %#v", generatedDiagnostic, interpreterDiagnostic)
	}

	computedSource := "Collect the input values in encounter order into a fresh sequence. Retain every occurrence. Replace each retained value with the value at position that value in the sequence consisting of the doubled value of the initial value before appending it."
	computed := compile43(t, computedSource, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"})
	})
	computedActuals := inputs33([]int64{-1}, nil, 0, 0)
	computedActuals["initial"] = RuntimeInt(math.MaxInt64)
	_, computedInterpreterErr := Execute(computed, computedActuals, ExecutionOptions{StepBudget: DefaultStepBudget})
	var computedInterpreterDiagnostic *Diagnostic
	if !errors.As(computedInterpreterErr, &computedInterpreterDiagnostic) || computedInterpreterDiagnostic.Category != "execution_overflow" {
		t.Fatalf("computed-source interpreter = %v", computedInterpreterErr)
	}
	_, computedGenerated := runStandalone44(t, buildStandalone44(t, computed), `{"input":[-1],"reference":[],"candidate":0,"threshold":0,"initial":9223372036854775807}`, DefaultStepBudget)
	if computedGenerated == nil || computedGenerated.Category != computedInterpreterDiagnostic.Category || computedGenerated.Reference != computedInterpreterDiagnostic.Reference || !reflect.DeepEqual(computedGenerated.At, computedInterpreterDiagnostic.At) {
		t.Fatalf("computed-source generated = %#v", computedGenerated)
	}

	skippedSource := "Collect the input values in encounter order into a fresh sequence. Retain each value only when it is greater than the threshold. Replace each retained value with the value at position that value in the sequence consisting of the doubled value of the initial value before appending it."
	skipped := compile43(t, skippedSource, func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"})
	})
	skippedOut, skippedDiagnostic := runStandalone44(t, buildStandalone44(t, skipped), `{"input":[0],"reference":[],"candidate":0,"threshold":1,"initial":9223372036854775807}`, DefaultStepBudget)
	var skippedValues []int64
	_ = json.Unmarshal(skippedOut.Result, &skippedValues)
	if skippedDiagnostic != nil || !reflect.DeepEqual(skippedValues, []int64{}) {
		t.Fatalf("skipped branch = %v %#v", skippedValues, skippedDiagnostic)
	}

	fibonacci := compileFixture44(t, "../docs/checkpoints/checkpoint-42/fibonacci.txt", "../docs/checkpoints/checkpoint-42/fibonacci.context.json")
	_, exhausted := runStandalone44(t, buildStandalone44(t, fibonacci), `{"length":8}`, 60)
	if exhausted == nil || exhausted.Category != "execution_budget" || !strings.Contains(exhausted.Reference, "items") {
		t.Fatalf("loop exhaustion = %#v", exhausted)
	}
}

func TestCheckpoint44ExactInputDecoding(t *testing.T) {
	ordered := compileFixture44(t, "../docs/checkpoints/checkpoint-42/construction.txt", "../docs/checkpoints/checkpoint-42/construction.context.json")
	bin := buildStandalone44(t, ordered)
	out, d := runStandalone44(t, bin, `{"initial":-9223372036854775808,"increment":0}`, DefaultStepBudget)
	var values []int64
	_ = json.Unmarshal(out.Result, &values)
	if d != nil || !reflect.DeepEqual(values, []int64{math.MinInt64, 0, math.MinInt64}) {
		t.Fatalf("exact int64 = %v %#v", values, d)
	}
	for _, input := range []string{
		`{"initial":9223372036854775808,"increment":0}`,
		`{"initial":null,"increment":0}`,
		`{"initial":3}`,
		`{"initial":3,"increment":4,"unknown":0}`,
		`not-json`,
		`{"initial":3,"increment":4} {"initial":3,"increment":4}`,
	} {
		_, d := runStandalone44(t, bin, input, DefaultStepBudget)
		if d == nil || d.Category != "runtime_input" {
			t.Fatalf("input %s = %#v", input, d)
		}
	}
}

func TestCheckpoint44DefinitionReplacementRenamingAndIsolation(t *testing.T) {
	compileSelf := func(t *testing.T, mutate func(*Vocabulary)) *Composition {
		c, v, p := checkpoint42DefinitionConfig(t)
		if mutate != nil {
			mutate(&v)
		}
		source := "First compute the nonadjacent optimum of the input sequence. Then sum the sequence consisting of that computed value values in encounter order. Include every occurrence."
		d, err := Compile(source, c, v, p)
		if err != nil {
			t.Fatalf("%#v", err)
		}
		return d
	}
	replacementOnly := compileSelf(t, func(v *Vocabulary) {
		v.Sources["nonadjacent-continuation.txt"] = "Return the value at position the difference of the next position and the sum of one and one using checked addition using checked subtraction in the problem input."
	})
	replacementOut, replacementDiagnostic := runStandalone44(t, buildStandalone44(t, replacementOnly), `{"input":[4,7,4,8,7]}`, DefaultStepBudget)
	var replacementValue int64
	_ = json.Unmarshal(replacementOut.Result, &replacementValue)
	if replacementDiagnostic != nil || replacementValue != 7 {
		t.Fatalf("body-only replacement = %d %#v", replacementValue, replacementDiagnostic)
	}

	renamed := compileSelf(t, func(v *Vocabulary) {
		v.Sources["nonadjacent-optimum.txt"] = strings.Replace(v.Sources["nonadjacent-optimum.txt"], "nonadjacent continuation", "renamed recurrence", 1)
		v.Sources["nonadjacent-continuation.txt"] = "Return the value at position the difference of the next position and the sum of one and one using checked addition using checked subtraction in the problem input."
		for i := range v.Terms {
			if v.Terms[i].ID == "nonadjacent-continuation" {
				v.Terms[i].Canonical = "renamed recurrence"
				v.Terms[i].Forms = []string{"renamed recurrence"}
				v.Terms[i].Realization.Definition = "renamed-recurrence-definition"
				for j := range v.Terms[i].Realization.Bindings {
					switch v.Terms[i].Realization.Bindings[j].Formal {
					case "problem":
						v.Terms[i].Realization.Bindings[j].Formal = "renamed-problem"
					case "position":
						v.Terms[i].Realization.Bindings[j].Formal = "renamed-position"
					case "table":
						v.Terms[i].Realization.Bindings[j].Formal = "renamed-table"
					}
				}
			}
		}
		for i := range v.Definitions {
			if v.Definitions[i].ID == "nonadjacent-continuation" {
				v.Definitions[i].ID = "renamed-recurrence-definition"
				for j := range v.Definitions[i].Participants {
					v.Definitions[i].Participants[j].ID = "renamed-" + v.Definitions[i].Participants[j].ID
				}
			}
		}
	})
	out, d := runStandalone44(t, buildStandalone44(t, renamed), `{"input":[4,7,4,8,7]}`, DefaultStepBudget)
	var got int64
	_ = json.Unmarshal(out.Result, &got)
	if d != nil || got != 7 {
		t.Fatalf("replacement = %d %#v", got, d)
	}

	two := compile42(t, "Collect the values in the sequence consisting of the doubled value of the initial value followed by the doubled value of the increment in encounter order into a fresh sequence. Retain every occurrence.", func(c *Context, _ *Vocabulary) {
		c.Inputs = append(c.Inputs, Input{ID: "initial", Forms: []string{"the initial value"}, Type: "int64"}, Input{ID: "increment", Forms: []string{"the increment"}, Type: "int64"})
	})
	result, d := runStandalone44(t, buildStandalone44(t, two), `{"seeds":[],"length":0,"input":[],"initial":3,"increment":4}`, DefaultStepBudget)
	var values []int64
	_ = json.Unmarshal(result.Result, &values)
	if d != nil || !reflect.DeepEqual(values, []int64{6, 8}) {
		t.Fatalf("independent instances = %v %#v", values, d)
	}
}
