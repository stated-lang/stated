package engineering

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/format"
	"strconv"
	"strings"
	"unicode"
)

type goEmitter struct {
	c     *Composition
	paths map[*Node]string
	names map[*Node]string
	order []*Node
}

// CompileGo lowers an already resolved composition into a standalone Go main
// package. It never parses authored prose and has no interpreter fallback.
func CompileGo(c *Composition) ([]byte, error) {
	g := &goEmitter{c: c, paths: map[*Node]string{}, names: map[*Node]string{}}
	if c == nil || c.Body == nil {
		return nil, &Diagnostic{Category: "backend_unsupported", Message: "missing resolved body", Reference: "body", At: Origin{Kind: "composition"}}
	}
	if c.Body.Type != "int64" && c.Body.Type != "sequence<int64>" {
		return nil, g.unsupported(c.Body, "body", "root result type "+c.Body.Type)
	}
	for i, input := range c.Inputs {
		if input.Type != "int64" && input.Type != "sequence<int64>" {
			return nil, &Diagnostic{Category: "backend_unsupported", Message: "runtime input type " + input.Type, Reference: fmt.Sprintf("inputs[%d]", i), At: Origin{Kind: "context", Path: "inputs." + input.ID}}
		}
	}
	if err := g.inspect(c.Body, "body", nil); err != nil {
		return nil, err
	}
	for i, n := range g.order {
		base := n.ID
		if base == "" && n.Binder != nil {
			base = n.Binder.ID
		}
		if base == "" && n.Store != nil {
			base = n.Store.ID
		}
		if base == "" {
			base = n.Kind
		}
		h := sha256.Sum256([]byte(g.paths[n]))
		g.names[n] = fmt.Sprintf("node_%s_%03d_%x", goIdent(base), i+1, h[:3])
	}
	var out bytes.Buffer
	g.header(&out)
	for _, n := range g.order {
		g.emitNode(&out, n)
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

func (g *goEmitter) inspect(n *Node, path string, repetitions []string) error {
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
		if n.ID == "" || n.Rule == nil || !(n.Type == "sequence<int64>" && n.Rule.Value == "copy_on_return" || n.Type == "int64" && n.Rule.Value == "copy_value") {
			return bad("unsupported value scope contract")
		}
	case "bind_result":
		if n.Binder == nil || len(n.Items) != 2 || (n.Binder.Type != "int64" && n.Binder.Type != "sequence<int64>" && n.Binder.Type != "boolean") || n.Items[0] == nil || n.Items[0].Type != n.Binder.Type || n.Items[1] == nil || n.Items[1].Type != n.Type {
			return bad("incompatible result binding")
		}
	case "sequence":
		if n.Rule == nil || n.Rule.Value != "complete_before_next" {
			return bad("unsupported sequence ordering")
		}
	case "definition_instance":
		if n.Instance == nil || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != n.Type || (n.Type != "int64" && n.Type != "sequence<int64>") {
			return bad("unsupported ordinary definition instance")
		}
		// Definition instances are a hard boundary for targeted control.
		repetitions = nil
	case "traverse":
		if n.Source == nil || n.Source.Type != "sequence<int64>" || n.Binder == nil || n.Binder.Type != "occurrence<int64>" || n.Order == nil || n.Order.Value != "increasing_position" || n.Relative != nil {
			return bad("unsupported traversal contract")
		}
	case "repeat":
		if n.ID == "" || n.Type != "unit" || len(n.Items) == 0 || n.Rule == nil || (n.Rule.Value != "post_update_targeted_exit" && n.Rule.Value != "pre_update_targeted_exit") {
			return bad("unsupported guarded repetition contract")
		}
		repetitions = append(repetitions, n.ID)
	case "create_store":
		if n.Store == nil || n.Store.ID == "" || n.Store.Owner == "" || n.Store.Type != "sequence<int64>" || n.Store.Initial.Value != "empty" || n.Store.Update.Value != "append_all_occurrences" || (n.Store.Lifetime.Value != "private_until_scope_returns" && n.Store.Lifetime.Value != "private_until_check_returns") {
			return bad("unsupported private sequence store")
		}
	case "insert":
		if n.Source == nil || n.Source.Type != "sequence<int64>" || n.Left == nil || n.Left.Type != "int64" || n.Rule == nil || n.Rule.Value != "synchronous_before_advance" {
			return bad("unsupported sequence insertion")
		}
	case "create_accumulator":
		if n.Type != "unit" || n.Binder == nil || n.Binder.Type != "int64" || n.Target == "" || (n.Integer == nil) == (n.Source == nil) {
			return bad("unsupported integer accumulator")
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
	case "checked_add_value", "checked_subtract_value":
		want := "checked_int64_add"
		if n.Kind == "checked_subtract_value" {
			want = "checked_int64_subtract"
		}
		if n.Type != "int64" || len(n.Items) != 2 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Items[1] == nil || n.Items[1].Type != "int64" || n.Rule == nil || n.Rule.Value != want {
			return bad("unsupported checked arithmetic contract")
		}
	case "indexed_read":
		if n.Type != "int64" || n.Source == nil || n.Source.Type != "sequence<int64>" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Rule == nil || n.Rule.Value != "zero_based_checked_read" {
			return bad("unsupported indexed read")
		}
	case "sequence_length":
		if n.Type != "int64" || n.Source == nil || n.Source.Type != "sequence<int64>" || len(n.Items) != 0 || n.Rule == nil || n.Rule.Value != "stored_sequence_length" {
			return bad("unsupported sequence length")
		}
	case "return_value":
		if n.Type != "sequence<int64>" || n.Source == nil || n.Source.Type != n.Type || n.Rule == nil || n.Rule.Value != "copy_on_return" {
			return bad("unsupported sequence publication")
		}
	case "greater_than":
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
	default:
		return bad("unsupported node kind: " + n.Kind)
	}
	for i, child := range n.Items {
		if err := g.inspect(child, fmt.Sprintf("%s.items[%d]", path, i), repetitions); err != nil {
			return err
		}
	}
	for _, child := range []struct {
		name string
		n    *Node
	}{{"test", n.Test}, {"then", n.Then}, {"else", n.Else}} {
		if child.n != nil {
			if err := g.inspect(child.n, path+"."+child.name, repetitions); err != nil {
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

func (g *goEmitter) fn(n *Node) string { return g.names[n] }

func (g *goEmitter) emitNode(b *bytes.Buffer, n *Node) {
	fmt.Fprintf(b, "func %s(r *runtime, e *frame) (flow, *diagnostic) {\n", g.fn(n))
	fmt.Fprintf(b, "if d:=r.charge(%s,%s); d!=nil { return flow{},d }\n", g.origin(n), q(g.paths[n]))
	fail := func(cat, msg string) {
		fmt.Fprintf(b, "return flow{}, r.fail(%s,%s,%s,%s)\n", q(cat), q(msg), g.origin(n), q(g.paths[n]))
	}
	switch n.Kind {
	case "integer_literal":
		fmt.Fprintf(b, "return flow{kind:integerResult, integer:%d},nil\n", *n.Integer)
	case "integer_value", "return_integer":
		fmt.Fprintf(b, "c,ok:=e.lookup(%s); if !ok || !c.scalar {", q(n.Source.ID))
		fail("execution_state", "unbound integer reference: "+n.Source.ID)
		fmt.Fprint(b, "}; return flow{kind:integerResult,integer:c.intValue()},nil\n")
	case "checked_add_value", "checked_subtract_value":
		fmt.Fprintf(b, "l,d:=%s(r,e); if d!=nil{return flow{},d}; rr,d:=%s(r,e); if d!=nil{return flow{},d}; ", g.fn(n.Items[0]), g.fn(n.Items[1]))
		if n.Kind == "checked_subtract_value" {
			fmt.Fprintf(b, "if d=r.charge(%s,%s);d!=nil{return flow{},d}; v,ok:=checkedSub(l.integer,rr.integer); if !ok {", g.origin(n), q(g.paths[n]))
			fail("execution_overflow", "checked signed-int64 subtraction overflow")
		} else {
			fmt.Fprint(b, "v,ok:=checkedAdd(l.integer,rr.integer); if !ok {")
			fail("execution_overflow", "checked signed-int64 addition overflow")
		}
		fmt.Fprint(b, "}; return flow{kind:integerResult,integer:v},nil\n")
	case "sequence_length":
		fmt.Fprintf(b, "if d:=r.charge(%s,%s);d!=nil{return flow{},d}; c,ok:=e.lookup(%s);if !ok||c.sequence==nil{", g.origin(n), q(g.paths[n]), q(n.Source.ID))
		fail("execution_state", "unbound sequence reference: "+n.Source.ID)
		fmt.Fprint(b, "};return flow{kind:integerResult,integer:int64(len(c.sequence.values))},nil\n")
	case "indexed_read":
		fmt.Fprintf(b, "p,d:=%s(r,e);if d!=nil{return flow{},d};if d=r.charge(%s,%s);d!=nil{return flow{},d};c,ok:=e.lookup(%s);if !ok||c.sequence==nil{", g.fn(n.Items[0]), g.origin(n), q(g.paths[n]), q(n.Source.ID))
		fail("execution_state", "unbound sequence reference: "+n.Source.ID)
		fmt.Fprintf(b, "};if p.integer<0||p.integer>=int64(len(c.sequence.values)){return flow{},r.fail(\"execution_bounds\",fmt.Sprintf(\"indexed-read position %%d is outside sequence length %%d\",p.integer,len(c.sequence.values)),%s,%s)};return flow{kind:integerResult,integer:c.sequence.values[int(p.integer)]},nil\n", g.origin(n), q(g.paths[n]))
	case "value_scope":
		fmt.Fprintf(b, "f:=&frame{parent:e,values:map[string]cell{},scope:%s};out,d:=evalItems(r,f,", q(n.ID))
		g.fnList(b, n.Items)
		fmt.Fprint(b, ");if d!=nil||out.kind==targetedStop{return out,d};")
		want := "integerResult"
		msg := "value scope must return integer"
		if n.Type == "sequence<int64>" {
			want, msg = "sequenceResult", "value scope must return sequence"
		}
		fmt.Fprintf(b, "if out.kind!=%s{", want)
		fail("execution_state", msg)
		fmt.Fprint(b, "};return out,nil\n")
	case "return_value":
		fmt.Fprintf(b, "c,ok:=e.lookup(%s);if !ok||c.sequence==nil{", q(n.Source.ID))
		fail("execution_state", "unbound sequence reference: "+n.Source.ID)
		fmt.Fprintf(b, "};v:=make([]int64,len(c.sequence.values));for i,x:=range c.sequence.values{if d:=r.charge(%s,%s);d!=nil{return flow{},d};v[i]=x};return flow{kind:sequenceResult,sequence:&sequence{values:v}},nil\n", g.origin(n), q(g.paths[n]))
	case "bind_result":
		fmt.Fprintf(b, "v,d:=%s(r,e);if d!=nil||v.kind==targetedStop{return v,d};f:=&frame{parent:e,values:map[string]cell{}};", g.fn(n.Items[0]))
		switch n.Binder.Type {
		case "int64":
			fmt.Fprintf(b, "if v.kind!=integerResult{")
			fail("execution_state", "binding requires integer result")
			fmt.Fprintf(b, "};f.values[%s]=cell{scalar:true,integer:v.integer}\n", q(n.Binder.ID))
		case "sequence<int64>":
			fmt.Fprint(b, "if v.kind!=sequenceResult{")
			fail("execution_state", "binding requires sequence result")
			fmt.Fprintf(b, "};f.values[%s]=cell{sequence:v.sequence}\n", q(n.Binder.ID))
		case "boolean":
			fmt.Fprint(b, "if v.kind!=booleanResult{")
			fail("execution_state", "binding requires boolean result")
			fmt.Fprintf(b, "};f.values[%s]=cell{booleanValue:true,boolean:v.boolean}\n", q(n.Binder.ID))
		}
		fmt.Fprintf(b, "return %s(r,f)\n", g.fn(n.Items[1]))
	case "sequence":
		fmt.Fprint(b, "return evalItems(r,e,")
		g.fnList(b, n.Items)
		fmt.Fprint(b, ")\n")
	case "definition_instance":
		fmt.Fprintf(b, "f:=&frame{parent:e,values:map[string]cell{}};out,d:=%s(r,f);if d!=nil||out.kind==targetedStop{return out,d};", g.fn(n.Items[0]))
		want := "integerResult"
		if n.Type == "sequence<int64>" {
			want = "sequenceResult"
		}
		fmt.Fprintf(b, "if out.kind!=%s{", want)
		fail("execution_state", "definition body must return its declared type")
		fmt.Fprint(b, "};return out,nil\n")
	case "traverse":
		fmt.Fprintf(b, "src,ok:=e.lookup(%s);if !ok||src.sequence==nil{", q(n.Source.ID))
		fail("execution_state", "unbound sequence reference: "+n.Source.ID)
		fmt.Fprintf(b, "};f:=&frame{parent:e,values:map[string]cell{},scope:%s};length:=len(src.sequence.values);for i:=0;i<length;i++{if d:=r.charge(%s,%s);d!=nil{return flow{},d};f.values[%s]=cell{scalar:true,integer:src.sequence.values[i]};out,d:=evalItems(r,f,", q(n.ID), g.origin(n), q(g.paths[n]), q(n.Binder.ID))
		g.fnList(b, n.Items)
		fmt.Fprint(b, ");if d!=nil{return out,d};if out.kind==targetedStop{if out.target==f{return flow{},nil};return out,nil};if out.kind!=continuation{return out,nil}};return flow{},nil\n")
	case "repeat":
		fmt.Fprintf(b, "f:=&frame{parent:e,values:map[string]cell{},scope:%s};for{if d:=r.charge(%s,%s);d!=nil{return flow{},d};out,d:=evalItems(r,f,", q(n.ID), g.origin(n), q(g.paths[n]))
		g.fnList(b, n.Items)
		fmt.Fprint(b, ");if d!=nil{return out,d};if out.kind==targetedStop{if out.target==f{return flow{},nil};return out,nil};if out.kind!=continuation{")
		fail("execution_state", "iteration work must continue or exit")
		fmt.Fprint(b, "}}\n")
	case "create_store":
		fmt.Fprintf(b, "owner:=e.target(%s);if owner==nil{", q(n.Store.Owner))
		fail("execution_state", "store owner scope is not active")
		fmt.Fprintf(b, "};if _,ok:=owner.values[%s];ok{", q(n.Store.ID))
		fail("execution_state", "store declaration already active in owning scope")
		fmt.Fprintf(b, "};owner.values[%s]=cell{sequence:&sequence{mutable:true,values:[]int64{}}};return flow{},nil\n", q(n.Store.ID))
	case "insert":
		fmt.Fprintf(b, "dst,ok:=e.lookup(%s);if !ok||dst.sequence==nil{", q(n.Source.ID))
		fail("execution_state", "unbound sequence reference: "+n.Source.ID)
		fmt.Fprint(b, "};if !dst.sequence.mutable{")
		fail("execution_state", "cannot mutate an input sequence")
		fmt.Fprintf(b, "};v,ok:=e.lookup(%s);if !ok||!v.scalar{", q(n.Left.ID))
		fail("execution_state", "unbound integer reference: "+n.Left.ID)
		fmt.Fprint(b, "};dst.sequence.values=append(dst.sequence.values,v.intValue());return flow{},nil\n")
	case "create_accumulator":
		fmt.Fprintf(b, "owner:=e.target(%s);if owner==nil{", q(n.Target))
		fail("execution_state", "accumulator owner is not active")
		fmt.Fprintf(b, "};if _,ok:=owner.values[%s];ok{", q(n.Binder.ID))
		fail("execution_state", "accumulator is already initialized")
		if n.Integer != nil {
			fmt.Fprintf(b, "};owner.values[%s]=cell{scalar:true,accumulator:&accumulator{value:%d}};return flow{},nil\n", q(n.Binder.ID), *n.Integer)
		} else {
			fmt.Fprintf(b, "};v,ok:=e.lookup(%s);if !ok||!v.scalar{", q(n.Source.ID))
			fail("execution_state", "unbound integer reference: "+n.Source.ID)
			fmt.Fprintf(b, "};owner.values[%s]=cell{scalar:true,accumulator:&accumulator{value:v.intValue()}};return flow{},nil\n", q(n.Binder.ID))
		}
	case "checked_add_store":
		fmt.Fprintf(b, "prior,ok:=e.lookup(%s);if !ok||prior.accumulator==nil{", q(n.Source.ID))
		fail("execution_state", "update requires a private accumulator")
		fmt.Fprintf(b, "};v,d:=%s(r,e);if d!=nil{return flow{},d};sum,ok:=checkedAdd(prior.accumulator.value,v.integer);if !ok{", g.fn(n.Items[0]))
		fail("execution_overflow", "checked signed-int64 addition overflow")
		fmt.Fprint(b, "};prior.accumulator.value=sum;return flow{},nil\n")
	case "greater_than":
		fmt.Fprintf(b, "l,ok:=e.lookup(%s);if !ok||!l.scalar{", q(n.Left.ID))
		fail("execution_state", "unbound integer reference: "+n.Left.ID)
		fmt.Fprintf(b, "};rr,ok:=e.lookup(%s);if !ok||!rr.scalar{", q(n.Right.ID))
		fail("execution_state", "unbound integer reference: "+n.Right.ID)
		fmt.Fprint(b, "};return flow{kind:booleanResult,boolean:l.intValue()>rr.intValue()},nil\n")
	case "branch":
		fmt.Fprintf(b, "v,d:=%s(r,e);if d!=nil||v.kind==targetedStop{return v,d};if v.kind!=booleanResult{", g.fn(n.Test))
		fail("execution_state", "branch condition is not boolean")
		fmt.Fprintf(b, "};if v.boolean{return %s(r,e)}", g.fn(n.Then))
		if n.Else != nil {
			fmt.Fprintf(b, ";return %s(r,e)\n", g.fn(n.Else))
		} else {
			fmt.Fprint(b, ";return flow{},nil\n")
		}
	case "exit_iteration":
		fmt.Fprintf(b, "target:=e.target(%s);if target==nil{", q(n.Target))
		fail("execution_state", "iteration exit target is not active: "+n.Target)
		fmt.Fprint(b, "};return flow{kind:targetedStop,target:target},nil\n")
	}
	fmt.Fprint(b, "}\n")
}

func (g *goEmitter) fnList(b *bytes.Buffer, nodes []*Node) {
	fmt.Fprint(b, "[]nodeFn{")
	for _, n := range nodes {
		fmt.Fprint(b, g.fn(n), ",")
	}
	fmt.Fprint(b, "}")
}

func (g *goEmitter) header(b *bytes.Buffer) {
	b.WriteString(`package main
import("bytes";"encoding/json";"flag";"fmt";"io";"math";"os";"sort")
type span struct{Start int ` + "`json:\"start\"`" + `;End int ` + "`json:\"end\"`" + `;Line int ` + "`json:\"line\"`" + `;Column int ` + "`json:\"column\"`" + `}
type origin struct{Kind string ` + "`json:\"kind\"`" + `;Path string ` + "`json:\"path,omitempty\"`" + `;Span *span ` + "`json:\"span,omitempty\"`" + `}
type diagnostic struct{Category string ` + "`json:\"category\"`" + `;Message string ` + "`json:\"message\"`" + `;Reference string ` + "`json:\"reference,omitempty\"`" + `;At origin ` + "`json:\"at\"`" + `}
type sequence struct{values []int64;mutable bool}
type accumulator struct{value int64}
type cell struct{integer int64;scalar bool;sequence *sequence;boolean bool;booleanValue bool;accumulator *accumulator}
func(c cell)intValue()int64{if c.accumulator!=nil{return c.accumulator.value};return c.integer}
type frame struct{parent *frame;values map[string]cell;scope string}
func(f *frame)lookup(id string)(cell,bool){for p:=f;p!=nil;p=p.parent{if v,ok:=p.values[id];ok{return v,true}};return cell{},false}
func(f *frame)target(id string)*frame{for p:=f;p!=nil;p=p.parent{if p.scope==id{return p}};return nil}
type flowKind uint8
const(continuation flowKind=iota;integerResult;sequenceResult;booleanResult;targetedStop)
type flow struct{kind flowKind;integer int64;sequence *sequence;boolean bool;target *frame}
type runtime struct{steps,budget uint64}
func(r *runtime)fail(cat,msg string,at origin,path string)*diagnostic{return &diagnostic{Category:cat,Message:msg,Reference:path,At:at}}
func(r *runtime)charge(at origin,path string)*diagnostic{if r.steps>=r.budget{return r.fail("execution_budget",fmt.Sprintf("execution step budget exhausted after %d steps",r.steps),at,path)};r.steps++;return nil}
type nodeFn func(*runtime,*frame)(flow,*diagnostic)
func evalItems(r *runtime,e *frame,items []nodeFn)(flow,*diagnostic){for _,fn:=range items{v,d:=fn(r,e);if d!=nil||v.kind==targetedStop{return v,d};if v.kind!=continuation{return v,nil}};return flow{},nil}
func checkedAdd(a,b int64)(int64,bool){if b>0&&a>math.MaxInt64-b||b<0&&a<math.MinInt64-b{return 0,false};return a+b,true}
func checkedSub(a,b int64)(int64,bool){if b>0&&a<math.MinInt64+b||b<0&&a>math.MaxInt64+b{return 0,false};return a-b,true}
func inputError(id,msg string)*diagnostic{return &diagnostic{Category:"runtime_input",Message:msg,Reference:id,At:origin{Kind:"runtime_input",Path:id}}}
func report(d *diagnostic){enc:=json.NewEncoder(os.Stderr);enc.SetEscapeHTML(false);_ = enc.Encode(d)}
func encode(v any){enc:=json.NewEncoder(os.Stdout);enc.SetEscapeHTML(false);_ = enc.Encode(v)}
`)
}

func (g *goEmitter) main(b *bytes.Buffer) {
	fmt.Fprint(b, "func main(){flags:=flag.NewFlagSet(\"program\",flag.ContinueOnError);flags.SetOutput(io.Discard);steps:=flags.Uint64(\"steps\",100000,\"semantic execution step budget\");if flags.Parse(os.Args[1:])!=nil||flags.NArg()!=0{report(&diagnostic{Category:\"usage\",Message:\"program [-steps N]\",At:origin{Kind:\"command\"}});os.Exit(1)};if *steps==0{report(&diagnostic{Category:\"execution_budget\",Message:\"step budget must be positive\",At:origin{Kind:\"execution_options\"}});os.Exit(1)};raw:=map[string]json.RawMessage{};dec:=json.NewDecoder(os.Stdin);if err:=dec.Decode(&raw);err!=nil{report(inputError(\"\",err.Error()));os.Exit(1)};var trailing json.RawMessage;if err:=dec.Decode(&trailing);err!=io.EOF{if err==nil{report(inputError(\"\",\"multiple JSON values\"))}else{report(inputError(\"\",err.Error()))};os.Exit(1)};root:=&frame{values:map[string]cell{}};")
	for _, in := range g.c.Inputs {
		fmt.Fprintf(b, "{x,ok:=raw[%s];if !ok{report(inputError(%s,\"missing runtime input\"));os.Exit(1)};", q(in.ID), q(in.ID))
		switch in.Type {
		case "int64":
			fmt.Fprintf(b, "var v int64;if bytes.Equal(bytes.TrimSpace(x),[]byte(\"null\"))||json.Unmarshal(x,&v)!=nil{report(inputError(%s,\"expected signed 64-bit integer\"));os.Exit(1)};root.values[%s]=cell{scalar:true,integer:v}", q(in.ID), q("input:"+in.ID))
		case "sequence<int64>":
			fmt.Fprintf(b, "var es []json.RawMessage;if len(bytes.TrimSpace(x))==0||bytes.TrimSpace(x)[0]!='['||json.Unmarshal(x,&es)!=nil{report(inputError(%s,\"expected integer sequence\"));os.Exit(1)};v:=make([]int64,len(es));for i,z:=range es{if bytes.Equal(bytes.TrimSpace(z),[]byte(\"null\"))||json.Unmarshal(z,&v[i])!=nil{report(inputError(%s,fmt.Sprintf(\"element %%d must be a signed 64-bit integer\",i)));os.Exit(1)}};root.values[%s]=cell{sequence:&sequence{values:v}}", q(in.ID), q(in.ID), q("input:"+in.ID))
		default:
			// inspect currently rejects graphs needing other inputs, but make the
			// artifact failure deterministic if an unused declaration has one.
			fmt.Fprintf(b, "report(inputError(%s,%s));os.Exit(1)", q(in.ID), q("unsupported runtime input type: "+in.Type))
		}
		fmt.Fprint(b, ";delete(raw,"+q(in.ID)+")};")
	}
	fmt.Fprint(b, ";if len(raw)!=0{keys:=make([]string,0,len(raw));for k:=range raw{keys=append(keys,k)};sort.Strings(keys);report(inputError(keys[0],\"unknown runtime input\"));os.Exit(1)};r:=&runtime{budget:*steps};out,d:=")
	fmt.Fprint(b, g.fn(g.c.Body), "(r,root);if d!=nil{report(d);os.Exit(1)};")
	if g.c.Body.Type == "int64" {
		fmt.Fprint(b, "if out.kind!=integerResult{report(r.fail(\"execution_state\",\"root did not return its declared value type\",origin{Kind:\"composition\"},\"body\"));os.Exit(1)};encode(struct{ResultType string `json:\"result_type\"`;Result int64 `json:\"result\"`;Steps uint64 `json:\"steps\"`}{\"int64\",out.integer,r.steps})")
	} else {
		fmt.Fprint(b, "if out.kind!=sequenceResult{report(r.fail(\"execution_state\",\"root did not return its declared value type\",origin{Kind:\"composition\"},\"body\"));os.Exit(1)};encode(struct{ResultType string `json:\"result_type\"`;Result []int64 `json:\"result\"`;Steps uint64 `json:\"steps\"`}{\"sequence<int64>\",out.sequence.values,r.steps})")
	}
	fmt.Fprint(b, "}\n")
}
