package engineering

import (
	"bytes"
	"fmt"
	"go/format"
	"strings"
)

// CompileGoProject emits every declared function, preserving declaration order.
// It consumes resolved references and typed bindings, never source prose.
func CompileGoProject(project *Project) ([]byte, error) {
	if project == nil {
		return nil, projectDiagnostic("missing resolved project", "", Origin{Kind: "backend"})
	}
	if project.Legacy != nil {
		if len(project.Functions) != 0 {
			return nil, projectDiagnostic("mixed project model", "", Origin{Kind: "backend"})
		}
		return CompileGoFunction(project.Legacy)
	}
	if len(project.Functions) == 0 {
		return nil, projectDiagnostic("project has no functions", "", Origin{Kind: "backend"})
	}
	functions := map[string]*ProjectFunction{}
	exports := map[string]bool{}
	for _, f := range project.Functions {
		if f == nil || f.Computation == nil || f.Computation.Body == nil {
			return nil, projectDiagnostic("missing resolved function body", "", Origin{Kind: "backend"})
		}
		if f.ID == "" || f.GoName == "" || functions[f.ID] != nil || exports[f.GoName] {
			return nil, projectDiagnostic("invalid or duplicate resolved function identity", f.ID, f.Origin)
		}
		functions[f.ID] = f
		exports[f.GoName] = true
	}
	var body bytes.Buffer
	needsArithmetic := false
	for _, f := range project.Functions {
		e := &goFunctionEmitter{composition: f.Computation, inputs: map[string]goFunctionInput{}}
		if f.ResultType != f.Computation.Body.Type || (f.ResultType != "sequence<int64>" && f.ResultType != "int64") {
			return nil, e.unsupported(f.Computation.Body, "result", "callable Go emission supports sequence<int64> and int64 results only")
		}
		zero := "nil"
		if f.ResultType == "int64" {
			zero = "0"
		}
		fmt.Fprintf(&body, "func %s(", f.GoName)
		for i, param := range f.Parameters {
			if param.Type != "int64" && param.Type != "sequence<int64>" {
				return nil, e.unsupported(nil, "parameters", "unsupported parameter type")
			}
			if i > 0 {
				body.WriteString(", ")
			}
			name := fmt.Sprintf("p%d", i)
			fmt.Fprintf(&body, "%s %s", name, goType(param.Type))
			e.inputs["input:"+param.ID] = goFunctionInput{name: name, typ: param.Type}
		}
		fmt.Fprintf(&body, ") (%s, error) {\n", goType(f.ResultType))
		for i, call := range f.Calls {
			callee := functions[call.Callee]
			if callee == nil || len(call.Bindings) != len(callee.Parameters) || call.Result.Type != callee.ResultType {
				return nil, e.unsupported(nil, "calls", "invalid resolved callee signature")
			}
			args := []string{}
			for j, binding := range call.Bindings {
				actual, ok := e.inputs[binding.Actual.ID]
				if !ok || actual.typ != binding.Actual.Type || actual.typ != callee.Parameters[j].Type || binding.Formal != callee.Parameters[j].ID {
					return nil, e.unsupported(nil, "calls.bindings", "invalid resolved argument binding")
				}
				args = append(args, actual.name)
			}
			name := fmt.Sprintf("r%d", i)
			errName := fmt.Sprintf("err%d", i)
			fmt.Fprintf(&body, "%s, %s := %s(%s)\nif %s != nil { return %s, %s }\n_ = %s\n", name, errName, callee.GoName, strings.Join(args, ", "), errName, zero, errName, name)
			if _, exists := e.inputs[call.Result.ID]; exists {
				return nil, e.unsupported(nil, "calls.result", "duplicate resolved result identity")
			}
			e.inputs[call.Result.ID] = goFunctionInput{name: name, typ: call.Result.Type}
		}
		n := f.Computation.Body
		if n.Kind == "project_return" {
			if n.Source == nil || !commitmentString(n.Rule, "copy_on_return") {
				return nil, e.unsupported(n, "body", "invalid return contract")
			}
			ref, ok := e.inputs[n.Source.ID]
			if !ok || ref.typ != n.Type || n.Source.Type != n.Type {
				return nil, e.unsupported(n, "body", "invalid return reference")
			}
			if n.Type == "sequence<int64>" {
				fmt.Fprintf(&body, "result := make([]int64, len(%s))\ncopy(result, %s)\nreturn result, nil\n", ref.name, ref.name)
			} else {
				fmt.Fprintf(&body, "return %s, nil\n", ref.name)
			}
		} else if f.ResultType == "int64" {
			scalar := &projectScalarEmitter{out: &body, base: e, errorZero: zero}
			value, err := scalar.emit(n)
			if err != nil {
				return nil, err
			}
			needsArithmetic = needsArithmetic || scalar.arithmetic
			fmt.Fprintf(&body, "return %s, nil\n", value)
		} else {
			plan, err := e.analyzeCollection()
			if err != nil {
				return nil, err
			}
			if plan.copy {
				fmt.Fprintf(&body, "result := make([]int64, len(%s))\ncopy(result, %s)\n", plan.sequence, plan.sequence)
			} else {
				fmt.Fprintf(&body, "result := make([]int64, 0)\nfor _, value := range %s {\n", plan.sequence)
				if plan.condition != "" {
					fmt.Fprintf(&body, "if %s {\n", plan.condition)
				}
				value := "value"
				if plan.transform != nil {
					if _, exists := e.inputs[plan.occurrenceID]; exists {
						return nil, e.unsupported(plan.transform, "body", "occurrence shadows an existing reference")
					}
					// Constant transformations may not reference the occurrence.
					body.WriteString("_ = value\n")
					e.inputs[plan.occurrenceID] = goFunctionInput{name: "value", typ: "int64"}
					scalar := &projectScalarEmitter{out: &body, base: e, errorZero: zero}
					value, err = scalar.emit(plan.transform)
					if err != nil {
						return nil, err
					}
					needsArithmetic = needsArithmetic || scalar.arithmetic
				}
				fmt.Fprintf(&body, "result = append(result, %s)\n", value)
				if plan.condition != "" {
					body.WriteString("}\n")
				}
				body.WriteString("}\n")
			}
			body.WriteString("return result, nil\n")
		}
		body.WriteString("}\n\n")
	}
	var out bytes.Buffer
	out.WriteString("package generated\n\n")
	if needsArithmetic {
		out.WriteString("import (\"errors\"; \"math\")\n\n")
	}
	out.Write(body.Bytes())
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, &Diagnostic{Category: "backend_internal", Message: err.Error(), At: Origin{Kind: "backend"}}
	}
	return formatted, nil
}

type projectScalarEmitter struct {
	out        *bytes.Buffer
	base       *goFunctionEmitter
	next       int
	arithmetic bool
	errorZero  string
}

func (s *projectScalarEmitter) emit(n *Node) (string, error) {
	fail := func() (string, error) {
		return "", s.base.unsupported(n, "body", "unsupported resolved scalar operation")
	}
	if n == nil || n.Type != "int64" {
		return fail()
	}
	switch n.Kind {
	case "integer_literal":
		if n.Integer == nil {
			return fail()
		}
		// Materialize literals so the overflow guard itself never contains
		// an overflowing Go constant expression in an unreachable branch.
		s.next++
		name := fmt.Sprintf("v%d", s.next)
		fmt.Fprintf(s.out, "%s := int64(%d)\n", name, *n.Integer)
		return name, nil
	case "return_integer", "integer_value":
		if n.Source == nil || n.Source.Type != "int64" {
			return fail()
		}
		ref, ok := s.base.inputs[n.Source.ID]
		if !ok || ref.typ != "int64" {
			return fail()
		}
		return ref.name, nil
	case "value_scope":
		if !commitmentString(n.Rule, "copy_value") || len(n.Items) != 1 {
			return fail()
		}
		return s.emit(n.Items[0])
	case "definition_instance":
		if n.Instance == nil || len(n.Items) != 1 {
			return fail()
		}
		return s.emit(n.Items[0])
	case "bind_result":
		if n.Binder == nil || n.Binder.Type != "int64" || len(n.Items) != 2 {
			return fail()
		}
		value, err := s.emit(n.Items[0])
		if err != nil {
			return "", err
		}
		s.next++
		name := fmt.Sprintf("v%d", s.next)
		fmt.Fprintf(s.out, "%s := %s\n_ = %s\n", name, value, name)
		old, exists := s.base.inputs[n.Binder.ID]
		s.base.inputs[n.Binder.ID] = goFunctionInput{name: name, typ: "int64"}
		result, err := s.emit(n.Items[1])
		if exists {
			s.base.inputs[n.Binder.ID] = old
		} else {
			delete(s.base.inputs, n.Binder.ID)
		}
		return result, err
	case "checked_add_value":
		if !commitmentString(n.Rule, "checked_int64_add") || len(n.Items) != 2 {
			return fail()
		}
		left, err := s.emit(n.Items[0])
		if err != nil {
			return "", err
		}
		right, err := s.emit(n.Items[1])
		if err != nil {
			return "", err
		}
		s.arithmetic = true
		s.next++
		name := fmt.Sprintf("v%d", s.next)
		fmt.Fprintf(s.out, "if (%s > 0 && %s > math.MaxInt64-%s) || (%s < 0 && %s < math.MinInt64-%s) { return %s, errors.New(\"integer overflow\") }\n%s := %s + %s\n", right, left, right, right, left, right, s.errorZero, name, left, right)
		return name, nil
	default:
		return fail()
	}
}
