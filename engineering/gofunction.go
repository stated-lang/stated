package engineering

import (
	"bytes"
	"fmt"
	"go/format"
	"strings"
)

// CompileGoFunction lowers the bounded, resolved sequence-copy/filter subset
// into a callable package. It intentionally has no runtime or process wrapper;
// CompileGo remains the standalone-executable backend.
func CompileGoFunction(c *Composition) ([]byte, error) {
	if c != nil && c.ProjectFunction != "" {
		return nil, &Diagnostic{Category: "project_unsupported", Message: "named functions require CompileGoProject; single-body execution is unsupported", Reference: c.ProjectFunction, At: Origin{Kind: "composition"}}
	}
	e := &goFunctionEmitter{composition: c, inputs: map[string]goFunctionInput{}}
	if err := e.validateInputs(); err != nil {
		return nil, err
	}
	plan, err := e.analyzeCollection()
	if err != nil {
		return nil, err
	}
	// Preserve the legacy callable surface and its exact emitted doubling form.
	// Named projects use the general checked scalar emitter instead.
	double := plan.transform != nil
	if double {
		if plan.condition == "" {
			return nil, e.unsupported(plan.transform, "body", "legacy callable emission requires a filtered transformation")
		}
		value, err := e.integerValue(plan.transform, map[string]goFunctionValue{plan.occurrenceID: {identity: "value"}}, "body.transform")
		if err != nil {
			return nil, err
		}
		if value.identity != "value" || !value.double {
			return nil, e.unsupported(plan.transform, "body.transform", "resolved transformation is not checked doubling of the retained value")
		}
	}

	var out bytes.Buffer
	out.WriteString("package generated\n\n")
	if double {
		out.WriteString("import (\n\t\"errors\"\n\t\"math\"\n)\n\n")
	}
	out.WriteString("func Compute(")
	for i, input := range c.Inputs {
		if i != 0 {
			out.WriteString(", ")
		}
		fmt.Fprintf(&out, "%s %s", e.inputs["input:"+input.ID].name, goType(input.Type))
	}
	out.WriteString(") ([]int64, error) {\n")
	if plan.copy {
		fmt.Fprintf(&out, "\tresult := make([]int64, len(%s))\n", plan.sequence)
		fmt.Fprintf(&out, "\tcopy(result, %s)\n", plan.sequence)
	} else {
		out.WriteString("\tresult := make([]int64, 0)\n")
		fmt.Fprintf(&out, "\tfor _, value := range %s {\n", plan.sequence)
		fmt.Fprintf(&out, "\t\tif %s {\n", plan.condition)
		if double {
			out.WriteString("\t\t\tif value > math.MaxInt64/2 || value < math.MinInt64/2 {\n")
			out.WriteString("\t\t\t\treturn nil, errors.New(\"integer overflow\")\n")
			out.WriteString("\t\t\t}\n")
			out.WriteString("\t\t\tresult = append(result, value+value)\n")
		} else {
			out.WriteString("\t\t\tresult = append(result, value)\n")
		}
		out.WriteString("\t\t}\n\t}\n")
	}
	out.WriteString("\treturn result, nil\n}\n")
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, &Diagnostic{Category: "backend_internal", Message: err.Error(), At: Origin{Kind: "backend"}}
	}
	return formatted, nil
}

type goFunctionInput struct {
	name string
	typ  string
}

type goFunctionPlan struct {
	sequence     string
	condition    string
	copy         bool
	occurrenceID string
	transform    *Node
}

type goFunctionEmitter struct {
	composition *Composition
	inputs      map[string]goFunctionInput
}

func (e *goFunctionEmitter) unsupported(n *Node, path, reason string) error {
	at := Origin{Kind: "composition"}
	if n != nil && len(n.Origins) != 0 {
		at = n.Origins[0]
	}
	return &Diagnostic{Category: "backend_unsupported", Message: reason, Reference: path, At: at}
}

func (e *goFunctionEmitter) validateInputs() error {
	if e.composition == nil || e.composition.Body == nil {
		return e.unsupported(nil, "body", "callable Go emission requires a resolved body")
	}
	names := map[string]bool{}
	for i, input := range e.composition.Inputs {
		if input.Type != "int64" && input.Type != "sequence<int64>" {
			return e.unsupported(nil, fmt.Sprintf("inputs[%d]", i), "callable Go emission does not support input type "+input.Type)
		}
		name := goIdent(input.ID)
		if name == "" || isGoKeyword(name) || reservedCallableName(name) {
			name += "_"
		}
		if names[name] {
			return e.unsupported(nil, fmt.Sprintf("inputs[%d]", i), "input names collide after conversion to Go identifiers")
		}
		names[name] = true
		e.inputs["input:"+input.ID] = goFunctionInput{name: name, typ: input.Type}
	}
	return nil
}

func reservedCallableName(s string) bool {
	switch s {
	case "result", "value", "errors", "math", "make", "len", "copy", "append", "int64", "error", "nil", "true", "false", "Compute":
		return true
	}
	return false
}

func isGoKeyword(s string) bool {
	switch s {
	case "break", "default", "func", "interface", "select", "case", "defer", "go", "map", "struct", "chan", "else", "goto", "package", "switch", "const", "fallthrough", "if", "range", "type", "continue", "for", "import", "return", "var":
		return true
	}
	return false
}

func commitmentString(c *Commitment, want string) bool {
	if c == nil {
		return false
	}
	actual, ok := c.Value.(string)
	return ok && actual == want
}

func (e *goFunctionEmitter) analyzeCollection() (goFunctionPlan, error) {
	n := e.composition.Body
	if n.Kind != "value_scope" || n.Type != "sequence<int64>" || n.ID == "" || !commitmentString(n.Rule, "copy_on_return") || len(n.Items) != 3 {
		return goFunctionPlan{}, e.unsupported(n, "body", "callable Go emission supports only a resolved sequence collection")
	}
	create, traversal, publication := n.Items[0], n.Items[1], n.Items[2]
	if create == nil || create.Kind != "create_store" || create.Type != "unit" || create.Store == nil || create.Store.ID == "" || create.Store.Owner != n.ID || create.Store.Type != "sequence<int64>" || !commitmentString(&create.Store.Initial, "empty") || !commitmentString(&create.Store.Update, "append_all_occurrences") || !commitmentString(&create.Store.Lifetime, "private_until_scope_returns") {
		return goFunctionPlan{}, e.unsupported(create, "body.items[0]", "unsupported resolved result storage")
	}
	if traversal == nil || traversal.Kind != "traverse" || traversal.Type != "unit" || traversal.Source == nil || traversal.Source.Type != "sequence<int64>" || traversal.Binder == nil || traversal.Binder.ID == "" || traversal.Binder.Type != "occurrence<int64>" || traversal.Relative != nil || !commitmentString(traversal.Order, "increasing_position") || len(traversal.Items) != 1 {
		return goFunctionPlan{}, e.unsupported(traversal, "body.items[1]", "unsupported resolved sequence traversal")
	}
	input, ok := e.inputs[traversal.Source.ID]
	if !ok || input.typ != "sequence<int64>" {
		return goFunctionPlan{}, e.unsupported(traversal, "body.items[1].source", "traversal source is not a declared integer-sequence input")
	}
	if publication == nil || publication.Kind != "return_value" || publication.Type != "sequence<int64>" || publication.Source == nil || publication.Source.ID != create.Store.ID || publication.Source.Type != "sequence<int64>" || !commitmentString(publication.Rule, "copy_on_return") {
		return goFunctionPlan{}, e.unsupported(publication, "body.items[2]", "unsupported resolved sequence publication")
	}

	plan := goFunctionPlan{sequence: input.name, occurrenceID: traversal.Binder.ID}
	action := traversal.Items[0]
	path := "body.items[1].items[0]"
	if action != nil && action.Kind == "branch" {
		if action.Type != "unit" || action.Test == nil || action.Then == nil || !emptyResolvedSequence(action.Else) {
			return goFunctionPlan{}, e.unsupported(action, path, "unsupported resolved collection action")
		}
		condition, err := e.condition(action.Test, traversal.Binder.ID, path+".test")
		if err != nil {
			return goFunctionPlan{}, err
		}
		plan.condition = condition
		action = action.Then
		path += ".then"
	}
	if err := e.validateInsert(action, create.Store.ID, traversal.Binder.ID); err == nil {
		plan.copy = plan.condition == ""
		return plan, nil
	}
	if action == nil || action.Kind != "bind_result" || action.Type != "unit" || action.Binder == nil || action.Binder.ID == "" || action.Binder.Type != "int64" || len(action.Items) != 2 || action.Items[0] == nil || action.Items[0].Type != "int64" {
		return goFunctionPlan{}, e.unsupported(action, path, "collection action must insert the occurrence or a bound integer transformation")
	}
	if err := e.validateInsert(action.Items[1], create.Store.ID, action.Binder.ID); err != nil {
		return goFunctionPlan{}, e.unsupported(action.Items[1], path+".items[1]", "transformed value is not inserted into the result")
	}
	plan.transform = action.Items[0]
	return plan, nil
}

func emptyResolvedSequence(n *Node) bool {
	return n != nil && n.Kind == "sequence" && n.Type == "unit" && len(n.Items) == 0 && commitmentString(n.Rule, "complete_before_next")
}

func (e *goFunctionEmitter) validateInsert(n *Node, storeID, valueID string) error {
	if n == nil || n.Kind != "insert" || n.Type != "unit" || n.Source == nil || n.Source.ID != storeID || n.Source.Type != "sequence<int64>" || n.Left == nil || n.Left.ID != valueID || n.Left.Type != "int64" || !commitmentString(n.Rule, "synchronous_before_advance") {
		return e.unsupported(n, "insert", "unsupported resolved sequence insertion")
	}
	return nil
}

func (e *goFunctionEmitter) reference(ref *Reference, occurrenceID, path string) (string, error) {
	if ref == nil || ref.Type != "int64" {
		return "", e.unsupported(nil, path, "comparison operand is not a resolved integer reference")
	}
	if ref.ID == occurrenceID {
		return "value", nil
	}
	input, ok := e.inputs[ref.ID]
	if !ok || input.typ != "int64" {
		return "", e.unsupported(nil, path, "comparison operand is not a declared integer input or traversal value")
	}
	return input.name, nil
}

func (e *goFunctionEmitter) condition(n *Node, occurrenceID, path string) (string, error) {
	if n == nil || n.Type != "boolean" {
		return "", e.unsupported(n, path, "filter condition is not a resolved boolean operation")
	}
	switch n.Kind {
	case "greater_than", "equality":
		if !commitmentString(n.Rule, "exact_int64") {
			return "", e.unsupported(n, path, "unsupported comparison contract")
		}
		left, err := e.reference(n.Left, occurrenceID, path+".left")
		if err != nil {
			return "", err
		}
		right, err := e.reference(n.Right, occurrenceID, path+".right")
		if err != nil {
			return "", err
		}
		op := ">"
		if n.Kind == "equality" {
			op = "=="
		}
		return left + " " + op + " " + right, nil
	case "and":
		if len(n.Items) < 2 {
			return "", e.unsupported(n, path, "ordered conjunction requires at least two operands")
		}
		parts := make([]string, len(n.Items))
		for i, child := range n.Items {
			part, err := e.condition(child, occurrenceID, fmt.Sprintf("%s.items[%d]", path, i))
			if err != nil {
				return "", err
			}
			parts[i] = part
		}
		return strings.Join(parts, " && "), nil
	default:
		return "", e.unsupported(n, path, "unsupported filter condition operation: "+n.Kind)
	}
}

type goFunctionValue struct {
	identity string
	double   bool
}

func (e *goFunctionEmitter) integerValue(n *Node, env map[string]goFunctionValue, path string) (goFunctionValue, error) {
	if n == nil || n.Type != "int64" {
		return goFunctionValue{}, e.unsupported(n, path, "transformation contains a non-integer operation")
	}
	switch n.Kind {
	case "integer_value", "return_integer":
		if n.Source == nil {
			return goFunctionValue{}, e.unsupported(n, path, "transformation contains an unresolved reference")
		}
		value, ok := env[n.Source.ID]
		if !ok {
			return goFunctionValue{}, e.unsupported(n, path, "transformation references a value outside checked doubling")
		}
		return value, nil
	case "bind_result":
		if n.Binder == nil || n.Binder.Type != "int64" || len(n.Items) != 2 {
			return goFunctionValue{}, e.unsupported(n, path, "unsupported integer result binding")
		}
		bound, err := e.integerValue(n.Items[0], env, path+".items[0]")
		if err != nil {
			return goFunctionValue{}, err
		}
		next := make(map[string]goFunctionValue, len(env)+1)
		for id, value := range env {
			next[id] = value
		}
		next[n.Binder.ID] = bound
		return e.integerValue(n.Items[1], next, path+".items[1]")
	case "definition_instance":
		if n.Instance == nil || len(n.Items) != 1 {
			return goFunctionValue{}, e.unsupported(n, path, "unsupported resolved definition instance")
		}
		return e.integerValue(n.Items[0], env, path+".items[0]")
	case "value_scope":
		if !commitmentString(n.Rule, "copy_value") || len(n.Items) != 1 {
			return goFunctionValue{}, e.unsupported(n, path, "unsupported resolved integer value scope")
		}
		return e.integerValue(n.Items[0], env, path+".items[0]")
	case "checked_add_value":
		if !commitmentString(n.Rule, "checked_int64_add") || len(n.Items) != 2 {
			return goFunctionValue{}, e.unsupported(n, path, "unsupported checked arithmetic contract")
		}
		left, err := e.integerValue(n.Items[0], env, path+".items[0]")
		if err != nil {
			return goFunctionValue{}, err
		}
		right, err := e.integerValue(n.Items[1], env, path+".items[1]")
		if err != nil {
			return goFunctionValue{}, err
		}
		if left.identity != "value" || right.identity != "value" || left.double || right.double {
			return goFunctionValue{}, e.unsupported(n, path, "checked addition is not doubling of the retained value")
		}
		return goFunctionValue{identity: "value", double: true}, nil
	default:
		return goFunctionValue{}, e.unsupported(n, path, "unsupported transformation operation: "+n.Kind)
	}
}
