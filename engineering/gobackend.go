package engineering

import (
	"bytes"
	"fmt"
	"go/format"
	"strconv"
	"strings"
	"unicode"
)

// goBinding exists only while emitting. Generated programs use its typed Go
// identifier directly; they contain no runtime binding environment.
type goBinding struct {
	name    string
	typ     string
	mutable bool
	policy  string
}

type goScope struct {
	parent   *goScope
	id       string
	values   map[string]goBinding
	controls map[string]goControl
	boundary bool
}

type goControl struct {
	label  string
	result string
	kind   string
}

func (s *goScope) lookup(id string) (goBinding, bool) {
	for p := s; p != nil; p = p.parent {
		if v, ok := p.values[id]; ok {
			return v, true
		}
	}
	return goBinding{}, false
}

func (s *goScope) owner(id string) *goScope {
	for p := s; p != nil; p = p.parent {
		if p.id == id {
			return p
		}
		if p.boundary {
			break
		}
	}
	return nil
}

func (s *goScope) control(id string) (goControl, bool) {
	for p := s; p != nil; p = p.parent {
		if label, ok := p.controls[id]; ok {
			return label, true
		}
		if p.boundary {
			break
		}
	}
	return goControl{}, false
}

type goEmitter struct {
	c       *Composition
	paths   map[*Node]string
	order   []*Node
	serial  int
	owned   map[string][]*Node
	input   map[string]goBinding
	rootTyp string
}

// CompileGo lowers an already resolved composition into a standalone Go main
// package. Ordinary definitions are structurally inlined at their call sites.
// Resolved actual references remain lexical inputs and every invocation gets
// fresh block-local private storage. There is no interpreter fallback.
func CompileGo(c *Composition) ([]byte, error) {
	if c != nil && c.ProjectFunction != "" {
		return nil, &Diagnostic{Category: "project_unsupported", Message: "named functions require CompileGoProject; single-body execution is unsupported", Reference: c.ProjectFunction, At: Origin{Kind: "composition"}}
	}
	g := &goEmitter{c: c, paths: map[*Node]string{}, owned: map[string][]*Node{}, input: map[string]goBinding{}, rootTyp: "int64"}
	if c == nil || c.Body == nil {
		return nil, &Diagnostic{Category: "backend_unsupported", Message: "missing resolved body", Reference: "body", At: Origin{Kind: "composition"}}
	}
	if c.Body.Type != "int64" && c.Body.Type != "sequence<int64>" && c.Body.Type != "pair<int64,int64>" {
		return nil, g.unsupported(c.Body, "body", "root result type "+c.Body.Type)
	}
	g.rootTyp = c.Body.Type
	seenInputs := map[string]bool{}
	for i, input := range c.Inputs {
		if input.Type != "int64" && input.Type != "sequence<int64>" && input.Type != "sequence<sequence<int64>>" && input.Type != "pair<int64,int64>" {
			return nil, &Diagnostic{Category: "backend_unsupported", Message: "runtime input type " + input.Type, Reference: fmt.Sprintf("inputs[%d]", i), At: Origin{Kind: "context", Path: "inputs." + input.ID}}
		}
		id := "input:" + input.ID
		if seenInputs[id] {
			return nil, &Diagnostic{Category: "backend_unsupported", Message: "duplicate resolved runtime input identity", Reference: fmt.Sprintf("inputs[%d]", i), At: Origin{Kind: "context", Path: "inputs." + input.ID}}
		}
		seenInputs[id] = true
		g.input[id] = goBinding{name: fmt.Sprintf("input_%03d_%s", i+1, goIdent(input.ID)), typ: input.Type}
	}
	if err := g.inspect(c.Body, "body", nil, nil, nil); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	g.header(&out)
	if err := g.emitRun(&out); err != nil {
		return nil, err
	}
	g.main(&out)
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, &Diagnostic{Category: "backend_internal", Message: err.Error(), At: Origin{Kind: "backend"}}
	}
	return formatted, nil
}

func goIdent(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 || b.String()[0] >= '0' && b.String()[0] <= '9' {
		return "resolved_" + b.String()
	}
	return b.String()
}

func (g *goEmitter) unsupported(n *Node, path, why string) error {
	at := Origin{Kind: "composition"}
	if n != nil && len(n.Origins) != 0 {
		at = n.Origins[0]
	}
	return &Diagnostic{Category: "backend_unsupported", Message: why, Reference: path, At: at}
}

func (g *goEmitter) inspect(n *Node, path string, traversals, repetitions, searches []string) error {
	if n == nil {
		return g.unsupported(n, path, "missing executable node")
	}
	if _, exists := g.paths[n]; exists {
		return g.unsupported(n, path, "resolved body must be a tree")
	}
	g.paths[n] = path
	g.order = append(g.order, n)
	if n.Deferred || n.Implementation != nil && n.Implementation.Kind == "deferred" {
		return g.unsupported(n, path, "deferred realization")
	}
	bad := func(s string) error { return g.unsupported(n, path, s) }
	switch n.Kind {
	case "value_scope":
		if n.ID == "" || n.Rule == nil || !(n.Type == "sequence<int64>" && n.Rule.Value == "copy_on_return" || (n.Type == "int64" || n.Type == "pair<int64,int64>") && n.Rule.Value == "copy_value") {
			return bad("unsupported value scope contract")
		}
	case "bind_result":
		if n.Binder == nil || len(n.Items) != 2 || (n.Binder.Type != "int64" && n.Binder.Type != "sequence<int64>" && n.Binder.Type != "boolean" && n.Binder.Type != "pair<int64,int64>") || n.Items[0] == nil || n.Items[0].Type != n.Binder.Type || n.Items[1] == nil || n.Items[1].Type != n.Type {
			return bad("incompatible result binding")
		}
	case "sequence":
		if n.Rule == nil || n.Rule.Value != "complete_before_next" {
			return bad("unsupported sequence ordering")
		}
	case "definition_instance":
		if n.Instance == nil || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != n.Type || (n.Type != "boolean" && n.Type != "int64" && n.Type != "sequence<int64>" && n.Type != "pair<int64,int64>") {
			return bad("unsupported ordinary definition instance")
		}
		traversals, repetitions, searches = nil, nil, nil
	case "traverse":
		if n.Source == nil || n.Source.Type != "sequence<int64>" || n.Binder == nil || n.Binder.Type != "occurrence<int64>" || n.Order == nil || n.Order.Value != "increasing_position" || n.Relative != nil {
			return bad("unsupported traversal contract")
		}
		traversals = append(traversals, n.ID)
	case "repeat":
		if n.ID == "" || n.Type != "unit" || len(n.Items) == 0 || n.Rule == nil || (n.Rule.Value != "post_update_targeted_exit" && n.Rule.Value != "pre_update_targeted_exit") {
			return bad("unsupported guarded repetition contract")
		}
		repetitions = append(repetitions, n.ID)
	case "search":
		if n.ID == "" || n.Type != "boolean" || n.Exhaustion == nil || len(n.Items) == 0 {
			return bad("unsupported search contract")
		}
		if _, ok := n.Exhaustion.Value.(bool); !ok {
			return bad("search exhaustion must be boolean")
		}
		searches = append(searches, n.ID)
	case "membership":
		if n.ID == "" || n.Type != "boolean" || n.Source == nil || n.Source.Type != "sequence<int64>" || n.Left == nil || n.Left.Type != "int64" || n.Lookup == nil || n.Lookup.Value != "linear" || n.Implementation == nil || n.Implementation.Kind != "composed" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "boolean" {
			return bad("unsupported composed linear membership")
		}
	case "create_store":
		if n.Store == nil || n.Store.ID == "" || n.Store.Owner == "" || n.Store.Type != "sequence<int64>" || n.Store.Initial.Value != "empty" || n.Store.Update.Value != "append_all_occurrences" || (n.Store.Lifetime.Value != "private_until_scope_returns" && n.Store.Lifetime.Value != "private_until_check_returns") {
			return bad("unsupported private sequence store")
		}
		g.owned[n.Store.Owner] = append(g.owned[n.Store.Owner], n)
	case "create_worklist":
		if n.Type != "unit" || n.Worklist == nil || n.Worklist.ID == "" || n.Worklist.Owner == "" || (n.Worklist.Policy != "fifo" && n.Worklist.Policy != "lifo") || n.Worklist.Lifetime.Value != "private_until_scope_returns" {
			return bad("unsupported worklist declaration")
		}
		want := "append_array_with_fifo_head_index"
		if n.Worklist.Policy == "lifo" {
			want = "append_array_with_tail_removal"
		}
		if n.Worklist.Representation.Value != want {
			return bad("unsupported worklist representation")
		}
		g.owned[n.Worklist.Owner] = append(g.owned[n.Worklist.Owner], n)
	case "worklist_insert":
		if n.Type != "unit" || n.Source == nil || n.Source.Type != "worklist<int64>" || n.Left == nil || n.Left.Type != "int64" || (n.Policy != "fifo" && n.Policy != "lifo") || n.Rule == nil || n.Rule.Value != "append_pending_occurrence" {
			return bad("invalid worklist insertion")
		}
	case "worklist_empty":
		if n.Type != "boolean" || n.ID == "" || n.Source == nil || n.Source.Type != "worklist<int64>" || (n.Policy != "fifo" && n.Policy != "lifo") || n.Rule == nil || n.Rule.Value != "observe_pending_extent" {
			return bad("invalid worklist emptiness observation")
		}
	case "worklist_remove":
		if n.Type != "int64" || n.ID == "" || n.Source == nil || n.Source.Type != "worklist<int64>" || (n.Policy != "fifo" && n.Policy != "lifo") || n.Rule == nil || n.Rule.Value != "remove_one_pending_occurrence" {
			return bad("invalid worklist removal")
		}
	case "insert":
		if n.Source == nil || n.Source.Type != "sequence<int64>" || n.Left == nil || n.Left.Type != "int64" || n.Rule == nil || (n.Rule.Value != "synchronous_before_advance" && n.Rule.Value != "record_discovered_before_enqueue") {
			return bad("unsupported sequence insertion")
		}
	case "create_accumulator":
		if n.Type != "unit" || n.Binder == nil || (n.Binder.Type != "int64" && n.Binder.Type != "pair<int64,int64>") || n.Target == "" || (n.Integer == nil) == (n.Source == nil) || n.Integer != nil && n.Binder.Type != "int64" || n.Source != nil && n.Source.Type != n.Binder.Type {
			return bad("unsupported accumulator")
		}
		g.owned[n.Target] = append(g.owned[n.Target], n)
	case "replace_accumulator":
		if n.Type != "unit" || n.Source == nil || (n.Source.Type != "int64" && n.Source.Type != "pair<int64,int64>") || n.Right == nil || n.Right.Type != n.Source.Type || len(n.Items) != 0 {
			return bad("unsupported accumulator replacement")
		}
	case "checked_add_store":
		if n.Type != "unit" || n.Source == nil || n.Source.Type != "int64" || n.Left == nil || n.Left.Type != "int64" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Rule == nil || n.Rule.Value != "checked_int64_add" {
			return bad("unsupported accumulator update")
		}
	case "integer_literal":
		if n.Type != "int64" || n.Integer == nil {
			return bad("invalid integer literal")
		}
	case "integer_value", "return_integer":
		if n.Type != "int64" || n.Source == nil || n.Source.Type != "int64" {
			return bad("invalid integer reference")
		}
	case "checked_add_value", "checked_subtract_value", "checked_divide_value":
		want := "checked_int64_add"
		if n.Kind == "checked_subtract_value" {
			want = "checked_int64_subtract"
		} else if n.Kind == "checked_divide_value" {
			want = "checked_int64_divide_toward_zero"
		}
		if n.Type != "int64" || len(n.Items) != 2 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Items[1] == nil || n.Items[1].Type != "int64" || n.Rule == nil || n.Rule.Value != want {
			return bad("unsupported checked arithmetic contract")
		}
	case "indexed_read":
		if n.Type != "int64" || n.Source == nil || n.Source.Type != "sequence<int64>" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Rule == nil || n.Rule.Value != "zero_based_checked_read" {
			return bad("unsupported indexed read")
		}
	case "row_read":
		if n.Type != "sequence<int64>" || n.Source == nil || n.Source.Type != "sequence<sequence<int64>>" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Rule == nil || n.Rule.Value != "zero_based_checked_row_selection" {
			return bad("unsupported row selection")
		}
	case "sequence_length":
		if n.Type != "int64" || n.Source == nil || n.Source.Type != "sequence<int64>" || len(n.Items) != 0 || n.Rule == nil || n.Rule.Value != "stored_sequence_length" {
			return bad("unsupported sequence length")
		}
	case "return_value":
		if n.Type != "sequence<int64>" || n.Source == nil || n.Source.Type != n.Type || n.Rule == nil || n.Rule.Value != "copy_on_return" {
			return bad("unsupported sequence publication")
		}
	case "equality", "greater_than":
		if n.Type != "boolean" || n.Left == nil || n.Right == nil || n.Left.Type != "int64" || n.Right.Type != "int64" || n.Rule == nil || n.Rule.Value != "exact_int64" {
			return bad("unsupported comparison")
		}
	case "branch":
		if n.Test == nil || n.Test.Type != "boolean" || n.Then == nil || n.Then.Type != n.Type || (n.Type != "unit" && n.Else == nil) || n.Else != nil && n.Else.Type != n.Type {
			return bad("unsupported conditional")
		}
	case "exit_iteration":
		found := false
		for i := len(repetitions) - 1; i >= 0; i-- {
			if repetitions[i] == n.Target {
				found = true
				break
			}
		}
		if n.Type != "unit" || n.Target == "" || !found {
			return bad("iteration exit target is not an enclosing backend repetition")
		}
	case "exit_traversal":
		found := false
		for i := len(traversals) - 1; i >= 0; i-- {
			if traversals[i] == n.Target {
				found = true
				break
			}
		}
		if n.Type != "unit" || n.Target == "" || n.Value != nil || !found {
			return bad("traversal exit target is not an enclosing backend traversal")
		}
	case "stop":
		found := false
		for i := len(searches) - 1; i >= 0; i-- {
			if searches[i] == n.Target {
				found = true
				break
			}
		}
		if n.Type != "unit" || n.Target == "" || n.Value == nil || !found {
			return bad("search stop target is not an enclosing backend search")
		}
	case "boolean_value":
		if n.Type != "boolean" || n.Source == nil || n.Source.Type != "boolean" {
			return bad("invalid boolean reference")
		}
	case "return_pair":
		if n.Type != "pair<int64,int64>" || n.Source == nil || n.Source.Type != n.Type {
			return bad("invalid pair reference")
		}
	case "construct_pair":
		if n.Type != "pair<int64,int64>" || len(n.Items) != 2 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Items[1] == nil || n.Items[1].Type != "int64" {
			return bad("invalid pair construction")
		}
	case "first_component", "second_component":
		if n.Type != "int64" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "pair<int64,int64>" {
			return bad("invalid pair projection")
		}
	case "not", "and", "or":
		if n.Type != "boolean" || n.Kind == "not" && len(n.Items) != 1 || (n.Kind == "and" || n.Kind == "or") && len(n.Items) < 2 {
			return bad("invalid boolean condition arity or result type")
		}
		for _, child := range n.Items {
			if child == nil || child.Type != "boolean" {
				return bad("condition requires boolean operands")
			}
		}
	default:
		return bad("unsupported node kind: " + n.Kind)
	}
	for i, child := range n.Items {
		if err := g.inspect(child, fmt.Sprintf("%s.items[%d]", path, i), traversals, repetitions, searches); err != nil {
			return err
		}
	}
	for _, child := range []struct {
		name string
		n    *Node
	}{{"test", n.Test}, {"then", n.Then}, {"else", n.Else}} {
		if child.n != nil {
			if err := g.inspect(child.n, path+"."+child.name, traversals, repetitions, searches); err != nil {
				return err
			}
		}
	}
	return nil
}

func q(s string) string { return strconv.Quote(s) }

func originLiteral(o Origin) string {
	span := "nil"
	if o.Span != nil {
		span = fmt.Sprintf("&span{Start:%d,End:%d,Line:%d,Column:%d}", o.Span.Start, o.Span.End, o.Span.Line, o.Span.Column)
	}
	return fmt.Sprintf("origin{Kind:%s,Path:%s,Span:%s}", q(o.Kind), q(o.Path), span)
}

func (g *goEmitter) origin(n *Node) string {
	o := Origin{Kind: "composition"}
	if len(n.Origins) != 0 {
		o = n.Origins[0]
	}
	return originLiteral(o)
}

func goType(typ string) string {
	switch typ {
	case "int64":
		return "int64"
	case "boolean":
		return "bool"
	case "sequence<int64>":
		return "[]int64"
	case "sequence<sequence<int64>>":
		return "[][]int64"
	case "worklist<int64>":
		return "worklist"
	case "pair<int64,int64>":
		return "pair"
	default:
		return "struct{}"
	}
}

func (g *goEmitter) next(n *Node, suffix string) string {
	g.serial++
	base := n.ID
	if base == "" && n.Binder != nil {
		base = n.Binder.ID
	}
	if base == "" {
		base = n.Kind
	}
	return fmt.Sprintf("v_%03d_%s_%s", g.serial, goIdent(base), goIdent(suffix))
}

func (g *goEmitter) zero() string {
	if g.rootTyp == "sequence<int64>" {
		return "nil"
	}
	if g.rootTyp == "pair<int64,int64>" {
		return "pair{}"
	}
	return "0"
}

func (g *goEmitter) charge(b *bytes.Buffer, n *Node) {
	fmt.Fprintf(b, "if d:=r.charge(%s,%s);d!=nil{return %s,d}\n", g.origin(n), q(g.paths[n]), g.zero())
}

func (g *goEmitter) fail(b *bytes.Buffer, n *Node, category, message string) {
	fmt.Fprintf(b, "return %s,r.fail(%s,%s,%s,%s)\n", g.zero(), q(category), q(message), g.origin(n), q(g.paths[n]))
}

func (g *goEmitter) binding(env *goScope, ref *Reference, n *Node) (goBinding, error) {
	if ref == nil {
		return goBinding{}, g.unsupported(n, g.paths[n], "missing resolved reference")
	}
	v, ok := env.lookup(ref.ID)
	if !ok {
		return goBinding{}, g.unsupported(n, g.paths[n], "statically unbound reference: "+ref.ID)
	}
	if v.typ != ref.Type && !(ref.Type == "occurrence<int64>" && v.typ == "int64") {
		return goBinding{}, g.unsupported(n, g.paths[n], "resolved reference type mismatch: "+ref.ID)
	}
	return v, nil
}

func (g *goEmitter) enterScope(b *bytes.Buffer, parent *goScope, id string, boundary bool) (*goScope, error) {
	s := &goScope{parent: parent, id: id, values: map[string]goBinding{}, controls: map[string]goControl{}, boundary: boundary}
	for _, declaration := range g.owned[id] {
		var semanticID, typ string
		if declaration.Kind == "create_store" {
			semanticID, typ = declaration.Store.ID, "sequence<int64>"
		} else if declaration.Kind == "create_worklist" {
			semanticID, typ = declaration.Worklist.ID, "worklist<int64>"
		} else {
			semanticID, typ = declaration.Binder.ID, declaration.Binder.Type
		}
		if _, exists := s.values[semanticID]; exists {
			return nil, g.unsupported(declaration, g.paths[declaration], "duplicate private binding in resolved owner: "+semanticID)
		}
		name := g.next(declaration, "private")
		binding := goBinding{name: name, typ: typ, mutable: true}
		if declaration.Kind == "create_worklist" {
			binding.policy = declaration.Worklist.Policy
		}
		s.values[semanticID] = binding
		fmt.Fprintf(b, "var %s %s // binding %s -> %s\n", name, goType(typ), semanticID, name)
	}
	return s, nil
}

func (g *goEmitter) emitRun(b *bytes.Buffer) error {
	fmt.Fprint(b, "func run(r *runtime")
	for _, input := range g.c.Inputs {
		id := "input:" + input.ID
		binding := g.input[id]
		fmt.Fprintf(b, ",%s %s", binding.name, goType(input.Type))
	}
	fmt.Fprintf(b, ")(%s,*diagnostic){\n", goType(g.rootTyp))
	root := &goScope{values: map[string]goBinding{}, controls: map[string]goControl{}}
	for id, binding := range g.input {
		root.values[id] = binding
	}
	for _, input := range g.c.Inputs {
		id := "input:" + input.ID
		v := g.input[id]
		fmt.Fprintf(b, "// binding %s -> %s\n", id, v.name)
	}
	result, err := g.emitValue(b, g.c.Body, root)
	if err != nil {
		return err
	}
	fmt.Fprintf(b, "return %s,nil}\n", result)
	return nil
}

func (g *goEmitter) emitValue(b *bytes.Buffer, n *Node, env *goScope) (string, error) {
	if n.Type == "unit" {
		return "", g.unsupported(n, g.paths[n], "unit activity used as a typed result")
	}
	g.charge(b, n)
	switch n.Kind {
	case "integer_literal":
		v := g.next(n, "literal")
		fmt.Fprintf(b, "%s:=int64(%d)\n", v, *n.Integer)
		return v, nil
	case "integer_value", "return_integer":
		ref, err := g.binding(env, n.Source, n)
		if err != nil {
			return "", err
		}
		v := g.next(n, "integer")
		fmt.Fprintf(b, "%s:=%s\n", v, ref.name)
		return v, nil
	case "checked_add_value", "checked_subtract_value", "checked_divide_value":
		left, err := g.emitValue(b, n.Items[0], env)
		if err != nil {
			return "", err
		}
		right, err := g.emitValue(b, n.Items[1], env)
		if err != nil {
			return "", err
		}
		if n.Kind == "checked_subtract_value" || n.Kind == "checked_divide_value" {
			g.charge(b, n)
		}
		v := g.next(n, "arithmetic")
		if n.Kind == "checked_divide_value" {
			fmt.Fprintf(b, "if %s==0{", right)
			g.fail(b, n, "execution_division_by_zero", "checked signed-int64 division by zero")
			fmt.Fprint(b, "}\n")
			fmt.Fprintf(b, "if %s==math.MinInt64&&%s==int64(-1){", left, right)
			g.fail(b, n, "execution_overflow", "checked signed-int64 division overflow")
			fmt.Fprintf(b, "}\n%s:=%s/%s\n", v, left, right)
			return v, nil
		}
		ok := g.next(n, "ok")
		helper, msg := "checkedAdd", "checked signed-int64 addition overflow"
		if n.Kind == "checked_subtract_value" {
			helper, msg = "checkedSub", "checked signed-int64 subtraction overflow"
		}
		fmt.Fprintf(b, "%s,%s:=%s(%s,%s);if !%s{", v, ok, helper, left, right, ok)
		g.fail(b, n, "execution_overflow", msg)
		fmt.Fprint(b, "}\n")
		return v, nil
	case "sequence_length":
		g.charge(b, n)
		src, err := g.binding(env, n.Source, n)
		if err != nil {
			return "", err
		}
		v := g.next(n, "length")
		fmt.Fprintf(b, "%s:=int64(len(%s))\n", v, src.name)
		return v, nil
	case "indexed_read":
		position, err := g.emitValue(b, n.Items[0], env)
		if err != nil {
			return "", err
		}
		g.charge(b, n)
		src, err := g.binding(env, n.Source, n)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(b, "if %s<0||%s>=int64(len(%s)){", position, position, src.name)
		fmt.Fprintf(b, "return %s,r.fail(\"execution_bounds\",fmt.Sprintf(\"indexed-read position %%d is outside sequence length %%d\",%s,len(%s)),%s,%s)}\n", g.zero(), position, src.name, g.origin(n), q(g.paths[n]))
		v := g.next(n, "read")
		fmt.Fprintf(b, "%s:=%s[int(%s)]\n", v, src.name, position)
		return v, nil
	case "row_read":
		position, err := g.emitValue(b, n.Items[0], env)
		if err != nil {
			return "", err
		}
		g.charge(b, n)
		src, err := g.binding(env, n.Source, n)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(b, "if %s<0||%s>=int64(len(%s)){", position, position, src.name)
		fmt.Fprintf(b, "return %s,r.fail(\"execution_bounds\",fmt.Sprintf(\"row-selection position %%d is outside outer sequence length %%d\",%s,len(%s)),%s,%s)}\n", g.zero(), position, src.name, g.origin(n), q(g.paths[n]))
		v := g.next(n, "row")
		fmt.Fprintf(b, "%s:=%s[int(%s)] // read-only row view; publication performs the authored copy\n", v, src.name, position)
		return v, nil
	case "worklist_empty":
		work, err := g.binding(env, n.Source, n)
		if err != nil {
			return "", err
		}
		if work.policy != n.Policy {
			return "", g.unsupported(n, g.paths[n], "resolved worklist observation policy mismatch")
		}
		v := g.next(n, "empty")
		if n.Policy == "fifo" {
			fmt.Fprintf(b, "%s:=%s.head>=len(%s.pending)\n", v, work.name, work.name)
		} else {
			fmt.Fprintf(b, "%s:=len(%s.pending)==0\n", v, work.name)
		}
		return v, nil
	case "worklist_remove":
		work, err := g.binding(env, n.Source, n)
		if err != nil {
			return "", err
		}
		if work.policy != n.Policy {
			return "", g.unsupported(n, g.paths[n], "resolved worklist removal policy mismatch")
		}
		v := g.next(n, "removed")
		if n.Policy == "fifo" {
			fmt.Fprintf(b, "if %s.head>=len(%s.pending){", work.name, work.name)
			g.fail(b, n, "execution_state", "cannot remove from an empty worklist")
			fmt.Fprintf(b, "};%s:=%s.pending[%s.head];%s.head++ // FIFO advances its head without shifting pending values\n", v, work.name, work.name, work.name)
		} else {
			tail := g.next(n, "tail")
			fmt.Fprintf(b, "if len(%s.pending)==0{", work.name)
			g.fail(b, n, "execution_state", "cannot remove from an empty worklist")
			fmt.Fprintf(b, "};%s:=len(%s.pending)-1;%s:=%s.pending[%s];%s.pending=%s.pending[:%s] // LIFO removes the tail\n", tail, work.name, v, work.name, tail, work.name, work.name, tail)
		}
		return v, nil
	case "boolean_value":
		ref, err := g.binding(env, n.Source, n)
		if err != nil {
			return "", err
		}
		v := g.next(n, "boolean")
		fmt.Fprintf(b, "%s:=%s\n", v, ref.name)
		return v, nil
	case "equality", "greater_than":
		left, err := g.binding(env, n.Left, n)
		if err != nil {
			return "", err
		}
		right, err := g.binding(env, n.Right, n)
		if err != nil {
			return "", err
		}
		v := g.next(n, "condition")
		op := ">"
		if n.Kind == "equality" {
			op = "=="
		}
		fmt.Fprintf(b, "%s:=%s%s%s\n", v, left.name, op, right.name)
		return v, nil
	case "return_pair":
		ref, err := g.binding(env, n.Source, n)
		if err != nil {
			return "", err
		}
		v := g.next(n, "pair")
		fmt.Fprintf(b, "%s:=%s\n", v, ref.name)
		return v, nil
	case "construct_pair":
		first, err := g.emitValue(b, n.Items[0], env)
		if err != nil {
			return "", err
		}
		second, err := g.emitValue(b, n.Items[1], env)
		if err != nil {
			return "", err
		}
		v := g.next(n, "pair")
		fmt.Fprintf(b, "%s:=pair{First:%s,Second:%s}\n", v, first, second)
		return v, nil
	case "first_component", "second_component":
		p, err := g.emitValue(b, n.Items[0], env)
		if err != nil {
			return "", err
		}
		field := "First"
		if n.Kind == "second_component" {
			field = "Second"
		}
		v := g.next(n, "component")
		fmt.Fprintf(b, "%s:=%s.%s\n", v, p, field)
		return v, nil
	case "not":
		value, err := g.emitValue(b, n.Items[0], env)
		if err != nil {
			return "", err
		}
		v := g.next(n, "condition")
		fmt.Fprintf(b, "%s:=!%s\n", v, value)
		return v, nil
	case "and":
		// Keep each operand inside the guard established by every earlier
		// operand. Besides preserving authored order, this makes later charges
		// and failures unreachable after the first false result.
		v := g.next(n, "condition")
		fmt.Fprintf(b, "%s:=true\n", v)
		for _, child := range n.Items {
			fmt.Fprintf(b, "if %s{\n", v)
			value, err := g.emitValue(b, child, env)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(b, "%s=%s\n}\n", v, value)
		}
		return v, nil
	case "or":
		// Mirror the interpreter: each later operand, charge, and possible
		// failure is generated inside the guard left false by its predecessors.
		v := g.next(n, "condition")
		fmt.Fprintf(b, "%s:=false\n", v)
		for _, child := range n.Items {
			fmt.Fprintf(b, "if !%s{\n", v)
			value, err := g.emitValue(b, child, env)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(b, "%s=%s\n}\n", v, value)
		}
		return v, nil
	case "return_value":
		src, err := g.binding(env, n.Source, n)
		if err != nil {
			return "", err
		}
		v := g.next(n, "returned")
		fmt.Fprintf(b, "%s:=make([]int64,len(%s));for i,x:=range %s{", v, src.name, src.name)
		g.charge(b, n)
		fmt.Fprintf(b, "%s[i]=x}\n", v)
		return v, nil
	case "bind_result":
		value, err := g.emitValue(b, n.Items[0], env)
		if err != nil {
			return "", err
		}
		child := &goScope{parent: env, values: map[string]goBinding{}, controls: map[string]goControl{}}
		name := g.next(n, "bound")
		child.values[n.Binder.ID] = goBinding{name: name, typ: n.Binder.Type}
		fmt.Fprintf(b, "%s:=%s // binding %s -> %s\n_=%s\n", name, value, n.Binder.ID, name, name)
		return g.emitValue(b, n.Items[1], child)
	case "value_scope":
		out := g.next(n, "scope_result")
		fmt.Fprintf(b, "var %s %s\n{\n", out, goType(n.Type))
		scope, err := g.enterScope(b, env, n.ID, false)
		if err != nil {
			return "", err
		}
		value, err := g.emitItemsValue(b, n.Items, scope, n)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(b, "%s=%s\n}\n", out, value)
		return out, nil
	case "sequence":
		return g.emitItemsValue(b, n.Items, env, n)
	case "definition_instance":
		for _, binding := range n.Instance.Bindings {
			if _, err := g.binding(env, &binding.Actual, n); err != nil {
				return "", err
			}
		}
		out := g.next(n, "definition_result")
		fmt.Fprintf(b, "var %s %s\n// definition %s is structurally inlined with resolved actual bindings\n{\n", out, goType(n.Type), n.Instance.Definition)
		call := &goScope{parent: env, values: map[string]goBinding{}, controls: map[string]goControl{}, boundary: true}
		value, err := g.emitValue(b, n.Items[0], call)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(b, "%s=%s\n}\n", out, value)
		return out, nil
	case "membership":
		if _, err := g.binding(env, n.Source, n); err != nil {
			return "", err
		}
		if _, err := g.binding(env, n.Left, n); err != nil {
			return "", err
		}
		return g.emitValue(b, n.Items[0], env)
	case "search":
		out := g.next(n, "search_result")
		label := g.next(n, "search")
		fmt.Fprintf(b, "var %s bool\n%s:for{\n", out, label)
		scope := &goScope{parent: env, id: n.ID, values: map[string]goBinding{}, controls: map[string]goControl{n.ID: {label: label, result: out, kind: "search"}}}
		for _, child := range n.Items {
			if child.Type != "unit" {
				return "", g.unsupported(child, g.paths[child], "search work returns a value")
			}
			if err := g.emitUnit(b, child, scope); err != nil {
				return "", err
			}
		}
		fmt.Fprintf(b, "%s=%t;break %s\n}\n", out, n.Exhaustion.Value.(bool), label)
		return out, nil
	case "branch":
		test, err := g.emitValue(b, n.Test, env)
		if err != nil {
			return "", err
		}
		out := g.next(n, "branch_result")
		fmt.Fprintf(b, "var %s %s;if %s{\n", out, goType(n.Type), test)
		thenValue, err := g.emitValue(b, n.Then, env)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(b, "%s=%s\n}else{\n", out, thenValue)
		elseValue, err := g.emitValue(b, n.Else, env)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(b, "%s=%s\n}\n", out, elseValue)
		return out, nil
	default:
		return "", g.unsupported(n, g.paths[n], "supported node lacks static typed result lowering: "+n.Kind)
	}
}

func (g *goEmitter) emitItemsValue(b *bytes.Buffer, items []*Node, env *goScope, owner *Node) (string, error) {
	for i, child := range items {
		if child.Type == "unit" {
			if err := g.emitUnit(b, child, env); err != nil {
				return "", err
			}
			continue
		}
		if i != len(items)-1 {
			return "", g.unsupported(child, g.paths[child], "typed result before later ordered activity cannot be lowered structurally")
		}
		return g.emitValue(b, child, env)
	}
	return "", g.unsupported(owner, g.paths[owner], "typed ordered body has no result activity")
}

func (g *goEmitter) emitUnit(b *bytes.Buffer, n *Node, env *goScope) error {
	g.charge(b, n)
	switch n.Kind {
	case "sequence":
		for _, child := range n.Items {
			if child.Type != "unit" {
				return g.unsupported(child, g.paths[child], "unit ordered activity contains a typed result")
			}
			if err := g.emitUnit(b, child, env); err != nil {
				return err
			}
		}
		return nil
	case "create_store":
		owner := env.owner(n.Store.Owner)
		if owner == nil {
			return g.unsupported(n, g.paths[n], "statically inactive store owner: "+n.Store.Owner)
		}
		store, ok := owner.values[n.Store.ID]
		if !ok {
			return g.unsupported(n, g.paths[n], "missing statically allocated store: "+n.Store.ID)
		}
		fmt.Fprintf(b, "%s=make([]int64,0)\n", store.name)
		return nil
	case "create_worklist":
		owner := env.owner(n.Worklist.Owner)
		if owner == nil {
			return g.unsupported(n, g.paths[n], "statically inactive worklist owner: "+n.Worklist.Owner)
		}
		work, ok := owner.values[n.Worklist.ID]
		if !ok {
			return g.unsupported(n, g.paths[n], "missing statically allocated worklist: "+n.Worklist.ID)
		}
		fmt.Fprintf(b, "%s=worklist{pending:make([]int64,0),head:0} // private typed pending storage\n", work.name)
		return nil
	case "worklist_insert":
		work, err := g.binding(env, n.Source, n)
		if err != nil {
			return err
		}
		if !work.mutable {
			return g.unsupported(n, g.paths[n], "resolved worklist is immutable: "+n.Source.ID)
		}
		if work.policy != n.Policy {
			return g.unsupported(n, g.paths[n], "resolved worklist insertion policy mismatch")
		}
		value, err := g.binding(env, n.Left, n)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "%s.pending=append(%s.pending,%s) // authored insertion preserves order and duplicates\n", work.name, work.name, value.name)
		return nil
	case "insert":
		store, err := g.binding(env, n.Source, n)
		if err != nil {
			return err
		}
		if !store.mutable {
			return g.unsupported(n, g.paths[n], "resolved insertion destination is read-only: "+n.Source.ID)
		}
		value, err := g.binding(env, n.Left, n)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "%s=append(%s,%s) // %v\n", store.name, store.name, value.name, n.Rule.Value)
		return nil
	case "create_accumulator":
		owner := env.owner(n.Target)
		if owner == nil {
			return g.unsupported(n, g.paths[n], "statically inactive accumulator owner: "+n.Target)
		}
		accumulator, ok := owner.values[n.Binder.ID]
		if !ok {
			return g.unsupported(n, g.paths[n], "missing statically allocated accumulator: "+n.Binder.ID)
		}
		if n.Integer != nil {
			fmt.Fprintf(b, "%s=int64(%d)\n", accumulator.name, *n.Integer)
		} else {
			initial, err := g.binding(env, n.Source, n)
			if err != nil {
				return err
			}
			fmt.Fprintf(b, "%s=%s\n", accumulator.name, initial.name)
		}
		return nil
	case "replace_accumulator":
		accumulator, err := g.binding(env, n.Source, n)
		if err != nil {
			return err
		}
		if !accumulator.mutable {
			return g.unsupported(n, g.paths[n], "resolved accumulator is immutable: "+n.Source.ID)
		}
		updated, err := g.binding(env, n.Right, n)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "%s=%s // direct atomic accumulator replacement\n", accumulator.name, updated.name)
		return nil
	case "checked_add_store":
		accumulator, err := g.binding(env, n.Source, n)
		if err != nil {
			return err
		}
		if !accumulator.mutable {
			return g.unsupported(n, g.paths[n], "resolved accumulator is immutable: "+n.Source.ID)
		}
		if _, err := g.binding(env, n.Left, n); err != nil {
			return err
		}
		contribution, err := g.emitValue(b, n.Items[0], env)
		if err != nil {
			return err
		}
		updated, ok := g.next(n, "updated"), g.next(n, "ok")
		fmt.Fprintf(b, "%s,%s:=checkedAdd(%s,%s);if !%s{", updated, ok, accumulator.name, contribution, ok)
		g.fail(b, n, "execution_overflow", "checked signed-int64 addition overflow")
		fmt.Fprintf(b, "};%s=%s\n", accumulator.name, updated)
		return nil
	case "traverse":
		source, err := g.binding(env, n.Source, n)
		if err != nil {
			return err
		}
		item := g.next(n, "occurrence")
		label := ""
		for _, candidate := range g.order {
			if candidate.Kind == "exit_traversal" && candidate.Target == n.ID {
				label = g.next(n, "traversal")
				break
			}
		}
		if label != "" {
			fmt.Fprintf(b, "%s:", label)
		}
		fmt.Fprintf(b, "for _,%s:=range %s{\n", item, source.name)
		fmt.Fprintf(b, "_=%s // an authored count traversal need not read the occurrence value\n", item)
		g.charge(b, n)
		controls := map[string]goControl{}
		if label != "" {
			controls[n.ID] = goControl{label: label, kind: "traversal"}
		}
		loop := &goScope{parent: env, id: n.ID, values: map[string]goBinding{n.Binder.ID: {name: item, typ: "int64"}}, controls: controls}
		fmt.Fprintf(b, "// binding %s -> %s\n", n.Binder.ID, item)
		for _, child := range n.Items {
			if child.Type != "unit" {
				return g.unsupported(child, g.paths[child], "traversal work returns a value")
			}
			if err := g.emitUnit(b, child, loop); err != nil {
				return err
			}
		}
		fmt.Fprint(b, "}\n")
		return nil
	case "repeat":
		label := g.next(n, "loop")
		loop := &goScope{parent: env, id: n.ID, values: map[string]goBinding{}, controls: map[string]goControl{n.ID: {label: label, kind: "iteration"}}}
		fmt.Fprintf(b, "// loop target %s -> %s\n%s:for{\n", n.ID, label, label)
		g.charge(b, n)
		for _, child := range n.Items {
			if child.Type != "unit" {
				return g.unsupported(child, g.paths[child], "repetition work returns a value")
			}
			if err := g.emitUnit(b, child, loop); err != nil {
				return err
			}
		}
		fmt.Fprint(b, "}\n")
		return nil
	case "branch":
		test, err := g.emitValue(b, n.Test, env)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "if %s{\n", test)
		if err := g.emitUnit(b, n.Then, env); err != nil {
			return err
		}
		if n.Else != nil {
			fmt.Fprint(b, "}else{\n")
			if err := g.emitUnit(b, n.Else, env); err != nil {
				return err
			}
		}
		fmt.Fprint(b, "}\n")
		return nil
	case "exit_iteration":
		control, ok := env.control(n.Target)
		if !ok || control.kind != "iteration" {
			return g.unsupported(n, g.paths[n], "statically inactive iteration target: "+n.Target)
		}
		fmt.Fprintf(b, "break %s\n", control.label)
		return nil
	case "exit_traversal":
		control, ok := env.control(n.Target)
		if !ok || control.kind != "traversal" {
			return g.unsupported(n, g.paths[n], "statically inactive traversal target: "+n.Target)
		}
		fmt.Fprintf(b, "break %s\n", control.label)
		return nil
	case "stop":
		control, ok := env.control(n.Target)
		if !ok || control.kind != "search" || control.result == "" {
			return g.unsupported(n, g.paths[n], "statically inactive search target: "+n.Target)
		}
		fmt.Fprintf(b, "%s=%t;break %s\n", control.result, *n.Value, control.label)
		return nil
	case "bind_result":
		value, err := g.emitValue(b, n.Items[0], env)
		if err != nil {
			return err
		}
		child := &goScope{parent: env, values: map[string]goBinding{}, controls: map[string]goControl{}}
		name := g.next(n, "bound")
		child.values[n.Binder.ID] = goBinding{name: name, typ: n.Binder.Type}
		fmt.Fprintf(b, "%s:=%s // binding %s -> %s\n_=%s\n", name, value, n.Binder.ID, name, name)
		return g.emitUnit(b, n.Items[1], child)
	default:
		return g.unsupported(n, g.paths[n], "supported node lacks static unit lowering: "+n.Kind)
	}
}

func (g *goEmitter) header(b *bytes.Buffer) {
	b.WriteString(`package main
import("bytes";"encoding/json";"flag";"fmt";"io";"math";"os";"sort")
type span struct{Start int ` + "`json:\"start\"`" + `;End int ` + "`json:\"end\"`" + `;Line int ` + "`json:\"line\"`" + `;Column int ` + "`json:\"column\"`" + `}
type origin struct{Kind string ` + "`json:\"kind\"`" + `;Path string ` + "`json:\"path,omitempty\"`" + `;Span *span ` + "`json:\"span,omitempty\"`" + `}
type diagnostic struct{Category string ` + "`json:\"category\"`" + `;Message string ` + "`json:\"message\"`" + `;Reference string ` + "`json:\"reference,omitempty\"`" + `;At origin ` + "`json:\"at\"`" + `}
type pair struct{First int64;Second int64}
type worklist struct{pending []int64;head int}
func(p pair)MarshalJSON()([]byte,error){return json.Marshal([2]int64{p.First,p.Second})}
type runtime struct{steps,budget uint64}
func(r *runtime)fail(cat,msg string,at origin,path string)*diagnostic{return &diagnostic{Category:cat,Message:msg,Reference:path,At:at}}
func(r *runtime)charge(at origin,path string)*diagnostic{if r.steps>=r.budget{return r.fail("execution_budget",fmt.Sprintf("execution step budget exhausted after %d steps",r.steps),at,path)};r.steps++;return nil}
func checkedAdd(a,b int64)(int64,bool){if b>0&&a>math.MaxInt64-b||b<0&&a<math.MinInt64-b{return 0,false};return a+b,true}
func checkedSub(a,b int64)(int64,bool){if b>0&&a<math.MinInt64+b||b<0&&a>math.MaxInt64+b{return 0,false};return a-b,true}
func inputError(id,msg string)*diagnostic{return &diagnostic{Category:"runtime_input",Message:msg,Reference:id,At:origin{Kind:"runtime_input",Path:id}}}
func rejectDuplicateJSON(data []byte)error{d:=json.NewDecoder(bytes.NewReader(data));d.UseNumber();var walk func()error;walk=func()error{t,e:=d.Token();if e!=nil{return e};if delim,ok:=t.(json.Delim);ok{switch delim{case '{':seen:=[]string{};for d.More(){key,e:=d.Token();if e!=nil{return e};s,ok:=key.(string);if !ok{return fmt.Errorf("object key is not a string")};for _,prior:=range seen{if prior==s{return fmt.Errorf("duplicate JSON key %q",s)}};seen=append(seen,s);if e=walk();e!=nil{return e}};case '[':for d.More(){if e:=walk();e!=nil{return e}};default:return fmt.Errorf("unexpected delimiter")};_,e=d.Token();return e};return nil};if e:=walk();e!=nil{return e};if _,e:=d.Token();e!=io.EOF{return fmt.Errorf("trailing JSON")};return nil}
func report(d *diagnostic){enc:=json.NewEncoder(os.Stderr);enc.SetEscapeHTML(false);_=enc.Encode(d)}
func encode(v any){enc:=json.NewEncoder(os.Stdout);enc.SetEscapeHTML(false);_=enc.Encode(v)}
var _=bytes.Equal
`)
}

func (g *goEmitter) main(b *bytes.Buffer) {
	fmt.Fprint(b, "func main(){flags:=flag.NewFlagSet(\"program\",flag.ContinueOnError);flags.SetOutput(io.Discard);steps:=flags.Uint64(\"steps\",100000,\"semantic execution step budget\");if flags.Parse(os.Args[1:])!=nil||flags.NArg()!=0{report(&diagnostic{Category:\"usage\",Message:\"program [-steps N]\",At:origin{Kind:\"command\"}});os.Exit(1)};if *steps==0{report(&diagnostic{Category:\"execution_budget\",Message:\"step budget must be positive\",At:origin{Kind:\"execution_options\"}});os.Exit(1)};data,err:=io.ReadAll(os.Stdin);if err!=nil{report(inputError(\"\",err.Error()));os.Exit(1)};if err:=rejectDuplicateJSON(data);err!=nil{report(inputError(\"\",err.Error()));os.Exit(1)};raw:=map[string]json.RawMessage{};dec:=json.NewDecoder(bytes.NewReader(data));if err:=dec.Decode(&raw);err!=nil{report(inputError(\"\",err.Error()));os.Exit(1)};")
	for _, in := range g.c.Inputs {
		id := "input:" + in.ID
		binding := g.input[id]
		fmt.Fprintf(b, "var %s %s;{x,ok:=raw[%s];if !ok{report(inputError(%s,\"missing runtime input\"));os.Exit(1)};", binding.name, goType(in.Type), q(in.ID), q(in.ID))
		switch in.Type {
		case "int64":
			fmt.Fprintf(b, "if bytes.Equal(bytes.TrimSpace(x),[]byte(\"null\"))||json.Unmarshal(x,&%s)!=nil{report(inputError(%s,\"expected signed 64-bit integer\"));os.Exit(1)}", binding.name, q(in.ID))
		case "sequence<int64>":
			fmt.Fprintf(b, "var es []json.RawMessage;if len(bytes.TrimSpace(x))==0||bytes.TrimSpace(x)[0]!='['||json.Unmarshal(x,&es)!=nil{report(inputError(%s,\"expected integer sequence\"));os.Exit(1)};%s=make([]int64,len(es));for i,z:=range es{if bytes.Equal(bytes.TrimSpace(z),[]byte(\"null\"))||json.Unmarshal(z,&%s[i])!=nil{report(inputError(%s,fmt.Sprintf(\"element %%d must be a signed 64-bit integer\",i)));os.Exit(1)}}", q(in.ID), binding.name, binding.name, q(in.ID))
		case "sequence<sequence<int64>>":
			fmt.Fprintf(b, "var rows []json.RawMessage;if len(bytes.TrimSpace(x))==0||bytes.TrimSpace(x)[0]!='['||json.Unmarshal(x,&rows)!=nil{report(inputError(%s,\"expected sequence of integer sequences\"));os.Exit(1)};%s=make([][]int64,len(rows));for i,row:=range rows{trimmed:=bytes.TrimSpace(row);var es []json.RawMessage;if len(trimmed)==0||trimmed[0]!='['||json.Unmarshal(trimmed,&es)!=nil{report(inputError(%s,fmt.Sprintf(\"row %%d must be an integer sequence\",i)));os.Exit(1)};%s[i]=make([]int64,len(es));for j,z:=range es{if bytes.Equal(bytes.TrimSpace(z),[]byte(\"null\"))||json.Unmarshal(z,&%s[i][j])!=nil{report(inputError(%s,fmt.Sprintf(\"row %%d element %%d must be a signed 64-bit integer\",i,j)));os.Exit(1)}}}", q(in.ID), binding.name, q(in.ID), binding.name, binding.name, q(in.ID))
		case "pair<int64,int64>":
			fmt.Fprintf(b, "var es []json.RawMessage;if len(bytes.TrimSpace(x))==0||bytes.TrimSpace(x)[0]!='['||json.Unmarshal(x,&es)!=nil||len(es)!=2{report(inputError(%s,\"expected exactly two signed 64-bit integers\"));os.Exit(1)};var pairValues [2]int64;for i,z:=range es{if bytes.Equal(bytes.TrimSpace(z),[]byte(\"null\"))||json.Unmarshal(z,&pairValues[i])!=nil{report(inputError(%s,fmt.Sprintf(\"component %%d must be a signed 64-bit integer\",i)));os.Exit(1)}};%s=pair{First:pairValues[0],Second:pairValues[1]}", q(in.ID), q(in.ID), binding.name)
		}
		fmt.Fprint(b, ";delete(raw,"+q(in.ID)+")};")
	}
	fmt.Fprint(b, "if len(raw)!=0{keys:=make([]string,0,len(raw));for k:=range raw{keys=append(keys,k)};sort.Strings(keys);report(inputError(keys[0],\"unknown runtime input\"));os.Exit(1)};r:=&runtime{budget:*steps};out,d:=run(r")
	for _, in := range g.c.Inputs {
		id := "input:" + in.ID
		fmt.Fprintf(b, ",%s", g.input[id].name)
	}
	fmt.Fprint(b, ");if d!=nil{report(d);os.Exit(1)};")
	if g.c.Body.Type == "int64" {
		fmt.Fprint(b, "encode(struct{ResultType string `json:\"result_type\"`;Result int64 `json:\"result\"`;Steps uint64 `json:\"steps\"`}{\"int64\",out,r.steps})")
	} else if g.c.Body.Type == "sequence<int64>" {
		fmt.Fprint(b, "encode(struct{ResultType string `json:\"result_type\"`;Result []int64 `json:\"result\"`;Steps uint64 `json:\"steps\"`}{\"sequence<int64>\",out,r.steps})")
	} else {
		fmt.Fprint(b, "encode(struct{ResultType string `json:\"result_type\"`;Result pair `json:\"result\"`;Steps uint64 `json:\"steps\"`}{\"pair<int64,int64>\",out,r.steps})")
	}
	fmt.Fprint(b, "}\n")
}
