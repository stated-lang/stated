// Command acceptance verifies the complete PoC v0.1 release corpus through
// both the interpreter and independently built standalone Go programs.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/stated-lang/stated/engineering"
)

type manifest struct {
	Vocabulary string    `json:"vocabulary"`
	Profile    string    `json:"profile"`
	Examples   []example `json:"examples"`
}

type example struct {
	ID              string         `json:"id"`
	Source          string         `json:"source"`
	Context         string         `json:"context"`
	Origin          string         `json:"origin"`
	Strategy        []string       `json:"strategy"`
	GeneratedGo     bool           `json:"generated_go"`
	BudgetProbeCase string         `json:"budget_probe_case"`
	Cases           []successCase  `json:"cases"`
	Failures        []failureCase  `json:"failures"`
	InputFailures   []inputFailure `json:"input_failures"`
}

type inputFailure struct {
	Name            string `json:"name"`
	Input           string `json:"input"`
	Category        string `json:"category"`
	MessageContains string `json:"message_contains"`
}

type successCase struct {
	Name       string          `json:"name"`
	Inputs     json.RawMessage `json:"inputs"`
	ResultType string          `json:"result_type"`
	Expected   json.RawMessage `json:"expected"`
	Boundary   bool            `json:"boundary"`
}

type failureCase struct {
	Name     string          `json:"name"`
	Inputs   json.RawMessage `json:"inputs"`
	Category string          `json:"category"`
}

type resultEnvelope struct {
	ResultType string          `json:"result_type"`
	Result     json.RawMessage `json:"result"`
	Steps      uint64          `json:"steps"`
}

func decodeFile(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return engineering.Decode(data, dst)
}

func normalized(raw json.RawMessage) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing JSON value")
	}
	return value, nil
}

func envelope(execution engineering.Execution) (resultEnvelope, error) {
	data, err := json.Marshal(execution)
	if err != nil {
		return resultEnvelope{}, err
	}
	var result resultEnvelope
	if err := json.Unmarshal(data, &result); err != nil {
		return resultEnvelope{}, err
	}
	return result, nil
}

func buildGenerated(root, id string, composition *engineering.Composition, parent string) (string, error) {
	generated, err := engineering.CompileGo(composition)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(parent, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	mainPath := filepath.Join(dir, "main.go")
	if err := os.WriteFile(mainPath, generated, 0o600); err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "program")
	command := exec.Command("go", "build", "-o", bin, mainPath)
	command.Dir = root
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("standalone build: %w\n%s", err, output)
	}
	return bin, nil
}

func runGenerated(bin string, input json.RawMessage, budget uint64) (resultEnvelope, *engineering.Diagnostic, error) {
	args := []string{}
	if budget != engineering.DefaultStepBudget {
		args = append(args, "-steps", strconv.FormatUint(budget, 10))
	}
	command := exec.Command(bin, args...)
	command.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	if err != nil {
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) || exitError.ExitCode() == 0 {
			return resultEnvelope{}, nil, fmt.Errorf("generated program did not report a nonzero process exit: %w", err)
		}
		if stdout.Len() != 0 {
			return resultEnvelope{}, nil, fmt.Errorf("failed generated program emitted stdout %q", stdout.String())
		}
		var diagnostic engineering.Diagnostic
		if decodeErr := json.Unmarshal(stderr.Bytes(), &diagnostic); decodeErr != nil {
			return resultEnvelope{}, nil, fmt.Errorf("generated failure %v; invalid diagnostic %q", err, stderr.String())
		}
		return resultEnvelope{}, &diagnostic, nil
	}
	if stderr.Len() != 0 {
		return resultEnvelope{}, nil, fmt.Errorf("successful generated program emitted stderr %q", stderr.String())
	}
	var result resultEnvelope
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return resultEnvelope{}, nil, fmt.Errorf("generated result: %w", err)
	}
	return result, nil, nil
}

func equalJSON(left, right json.RawMessage) (bool, error) {
	a, err := normalized(left)
	if err != nil {
		return false, err
	}
	b, err := normalized(right)
	if err != nil {
		return false, err
	}
	return reflect.DeepEqual(a, b), nil
}

func diagnosticCategory(err error) string {
	var diagnostic *engineering.Diagnostic
	if errors.As(err, &diagnostic) {
		return diagnostic.Category
	}
	return ""
}

func main() {
	corpusPath := flag.String("corpus", "release/acceptance/corpus.json", "release corpus, relative to repository root")
	flag.Parse()
	root, err := os.Getwd()
	if err != nil {
		fatal(err)
	}
	var corpus manifest
	if err := decodeFile(filepath.Join(root, *corpusPath), &corpus); err != nil {
		fatal(err)
	}
	if len(corpus.Examples) != 10 {
		fatal(fmt.Errorf("acceptance corpus has %d examples; want 10", len(corpus.Examples)))
	}
	var regressions manifest
	if err := decodeFile(filepath.Join(root, "release/acceptance/regressions.json"), &regressions); err != nil {
		fatal(err)
	}
	if regressions.Vocabulary != corpus.Vocabulary || regressions.Profile != corpus.Profile || len(regressions.Examples) == 0 {
		fatal(fmt.Errorf("regression set must use the maintained bundle and contain examples"))
	}
	var vocabulary engineering.Vocabulary
	if err := decodeFile(filepath.Join(root, corpus.Vocabulary), &vocabulary); err != nil {
		fatal(err)
	}
	if err := engineering.LoadDefinitionSources(&vocabulary, filepath.Dir(filepath.Join(root, corpus.Vocabulary))); err != nil {
		fatal(err)
	}
	var profile engineering.Profile
	if err := decodeFile(filepath.Join(root, corpus.Profile), &profile); err != nil {
		fatal(err)
	}
	buildRoot, err := os.MkdirTemp("", "stated-release-acceptance-")
	if err != nil {
		fatal(err)
	}
	defer os.RemoveAll(buildRoot)

	runSet := func(label string, examples []example) int {
		passed := 0
		for _, item := range examples {
			if item.ID == "" || item.Origin == "" || len(item.Strategy) == 0 || !item.GeneratedGo || len(item.Cases) == 0 {
				fatal(fmt.Errorf("%q has incomplete release metadata", item.ID))
			}
			hasBoundary := false
			for _, test := range item.Cases {
				hasBoundary = hasBoundary || test.Boundary
			}
			if !hasBoundary {
				fatal(fmt.Errorf("%s has no boundary case", item.ID))
			}
			var context engineering.Context
			if err := decodeFile(filepath.Join(root, item.Context), &context); err != nil {
				fatal(fmt.Errorf("%s context: %w", item.ID, err))
			}
			source, err := os.ReadFile(filepath.Join(root, item.Source))
			if err != nil {
				fatal(fmt.Errorf("%s source: %w", item.ID, err))
			}
			composition, err := engineering.Compile(string(source), context, vocabulary, profile)
			if err != nil {
				fatal(fmt.Errorf("%s compile: %w", item.ID, err))
			}
			bin, err := buildGenerated(root, item.ID, composition, buildRoot)
			if err != nil {
				fatal(fmt.Errorf("%s: %w", item.ID, err))
			}
			caseSteps := map[string]uint64{}
			for _, test := range item.Cases {
				actuals, err := engineering.DecodeRuntimeInputs(test.Inputs, composition.Inputs)
				if err != nil {
					fatal(fmt.Errorf("%s/%s inputs: %w", item.ID, test.Name, err))
				}
				interpreted, err := engineering.Execute(composition, actuals, engineering.ExecutionOptions{StepBudget: engineering.DefaultStepBudget})
				if err != nil {
					fatal(fmt.Errorf("%s/%s interpreter: %w", item.ID, test.Name, err))
				}
				interpretedResult, err := envelope(interpreted)
				if err != nil {
					fatal(err)
				}
				generated, diagnostic, err := runGenerated(bin, test.Inputs, engineering.DefaultStepBudget)
				if err != nil || diagnostic != nil {
					fatal(fmt.Errorf("%s/%s generated: %v diagnostic=%v", item.ID, test.Name, err, diagnostic))
				}
				interpreterExpected, err := equalJSON(interpretedResult.Result, test.Expected)
				if err != nil {
					fatal(err)
				}
				generatedExpected, err := equalJSON(generated.Result, test.Expected)
				if err != nil {
					fatal(err)
				}
				if interpretedResult.ResultType != test.ResultType || generated.ResultType != test.ResultType || !interpreterExpected || !generatedExpected || interpretedResult.Steps != generated.Steps {
					fatal(fmt.Errorf("%s/%s mismatch: expected %s:%s; interpreter=%s:%s steps=%d; generated=%s:%s steps=%d", item.ID, test.Name, test.ResultType, test.Expected, interpretedResult.ResultType, interpretedResult.Result, interpretedResult.Steps, generated.ResultType, generated.Result, generated.Steps))
				}
				caseSteps[test.Name] = interpretedResult.Steps
				passed++
			}
			for _, test := range item.Failures {
				actuals, err := engineering.DecodeRuntimeInputs(test.Inputs, composition.Inputs)
				if err != nil {
					fatal(fmt.Errorf("%s/%s inputs: %w", item.ID, test.Name, err))
				}
				_, interpreterErr := engineering.Execute(composition, actuals, engineering.ExecutionOptions{StepBudget: engineering.DefaultStepBudget})
				_, generatedDiagnostic, generatedErr := runGenerated(bin, test.Inputs, engineering.DefaultStepBudget)
				if generatedErr != nil || diagnosticCategory(interpreterErr) != test.Category || generatedDiagnostic == nil || generatedDiagnostic.Category != test.Category {
					fatal(fmt.Errorf("%s/%s expected failure %s; interpreter=%v generated=%v/%v", item.ID, test.Name, test.Category, interpreterErr, generatedDiagnostic, generatedErr))
				}
				passed++
			}
			for _, test := range item.InputFailures {
				input := json.RawMessage(test.Input)
				_, interpreterErr := engineering.DecodeRuntimeInputs(input, composition.Inputs)
				_, generatedDiagnostic, generatedErr := runGenerated(bin, input, engineering.DefaultStepBudget)
				var interpreterDiagnostic *engineering.Diagnostic
				if generatedErr != nil || !errors.As(interpreterErr, &interpreterDiagnostic) || interpreterDiagnostic.Category != test.Category || generatedDiagnostic == nil || generatedDiagnostic.Category != test.Category || !strings.Contains(interpreterDiagnostic.Message, test.MessageContains) || !strings.Contains(generatedDiagnostic.Message, test.MessageContains) {
					fatal(fmt.Errorf("%s/%s expected input failure %s containing %q; interpreter=%v generated=%v/%v", item.ID, test.Name, test.Category, test.MessageContains, interpreterErr, generatedDiagnostic, generatedErr))
				}
				passed++
			}
			if item.BudgetProbeCase != "" {
				steps, ok := caseSteps[item.BudgetProbeCase]
				if !ok || steps < 1 {
					fatal(fmt.Errorf("%s budget probe names no successful case", item.ID))
				}
				var probe successCase
				for _, test := range item.Cases {
					if test.Name == item.BudgetProbeCase {
						probe = test
					}
				}
				actuals, _ := engineering.DecodeRuntimeInputs(probe.Inputs, composition.Inputs)
				exact, exactErr := engineering.Execute(composition, actuals, engineering.ExecutionOptions{StepBudget: steps})
				exactGenerated, exactDiagnostic, runErr := runGenerated(bin, probe.Inputs, steps)
				if exactErr != nil || runErr != nil || exactDiagnostic != nil || exact.Steps != steps || exactGenerated.Steps != steps {
					fatal(fmt.Errorf("%s exact budget %d failed", item.ID, steps))
				}
				_, belowErr := engineering.Execute(composition, actuals, engineering.ExecutionOptions{StepBudget: steps - 1})
				_, belowDiagnostic, runErr := runGenerated(bin, probe.Inputs, steps-1)
				if runErr != nil || diagnosticCategory(belowErr) != "execution_budget" || belowDiagnostic == nil || belowDiagnostic.Category != "execution_budget" {
					fatal(fmt.Errorf("%s one-below budget %d mismatch", item.ID, steps-1))
				}
				passed += 2
			}
			fmt.Printf("PASS %-38s cases=%d failures=%d input_failures=%d\n", item.ID, len(item.Cases), len(item.Failures), len(item.InputFailures))
		}
		fmt.Printf("PASS release %s: %d examples, %d checks; standalone programs built once per example\n", label, len(examples), passed)
		return passed
	}
	originalChecks := runSet("original corpus", corpus.Examples)
	regressionChecks := runSet("repair regressions", regressions.Examples)
	fmt.Printf("PASS release acceptance: original=10 examples/%d checks regressions=%d examples/%d checks\n", originalChecks, len(regressions.Examples), regressionChecks)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "FAIL release acceptance:", err)
	os.Exit(1)
}
