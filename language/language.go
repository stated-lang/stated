// Package language compiles and interprets the checkpoint 1 controlled language.
package language

import "strconv"

type Type string

const (
	Integer Type = "integer"
	Boolean Type = "boolean"
)

// Value preserves the full signed 64-bit integer domain. Its payload is private.
type Value struct {
	typ     Type
	integer int64
	boolean bool
}

func Int(n int64) Value    { return Value{typ: Integer, integer: n} }
func Bool(b bool) Value    { return Value{typ: Boolean, boolean: b} }
func (v Value) Type() Type { return v.typ }
func (v Value) String() string {
	if v.typ == Integer {
		return "integer:" + strconv.FormatInt(v.integer, 10)
	}
	if v.typ == Boolean {
		return "boolean:" + strconv.FormatBool(v.boolean)
	}
	return "invalid"
}

type expression struct {
	kind     string
	typ      Type
	value    Value
	index    int
	children []*expression
}
type definition struct {
	params []parameter
	result Type
	body   *expression
	at     Location
}

// Program contains only checked definitions. Its representation is immutable to callers.
type Program struct {
	definitions []definition
	names       map[string]int
}

func Compile(source string) (*Program, error) {
	raw, err := parse(source)
	if err != nil {
		return nil, err
	}
	p := &Program{names: map[string]int{}, definitions: make([]definition, len(raw))}
	for i, d := range raw {
		if _, ok := p.names[d.name]; ok {
			return nil, diagnostic("duplicate_definition", d.at, "duplicate definition %q", d.name)
		}
		p.names[d.name] = i
		p.definitions[i] = definition{params: d.params, result: d.result, at: d.at}
	}
	edges := make([][]int, len(raw))
	for i, d := range raw {
		scope := map[string]int{}
		for j, param := range d.params {
			if _, ok := scope[param.name]; ok {
				return nil, diagnostic("duplicate_parameter", param.at, "duplicate parameter %q", param.name)
			}
			scope[param.name] = j
		}
		var check func(*rawExpr) (*expression, error)
		check = func(r *rawExpr) (*expression, error) {
			e := &expression{kind: r.kind, value: r.value}
			switch r.kind {
			case "integer", "boolean":
				e.typ = r.value.typ
			case "parameter":
				j, ok := scope[r.name]
				if !ok {
					return nil, diagnostic("unknown_parameter", r.at, "unknown parameter %q", r.name)
				}
				e.index = j
				e.typ = d.params[j].typ
			case "call":
				j, ok := p.names[r.name]
				if !ok {
					return nil, diagnostic("unknown_definition", r.at, "unknown definition %q", r.name)
				}
				target := p.definitions[j]
				if len(r.children) != len(target.params) {
					return nil, diagnostic("arity", r.at, "%q expects %d arguments, got %d", r.name, len(target.params), len(r.children))
				}
				e.index = j
				e.typ = target.result
				edges[i] = append(edges[i], j)
			}
			for _, child := range r.children {
				c, err := check(child)
				if err != nil {
					return nil, err
				}
				e.children = append(e.children, c)
			}
			if r.kind == "call" {
				for j, c := range e.children {
					if c.typ != p.definitions[e.index].params[j].typ {
						return nil, diagnostic("type", r.children[j].at, "argument %d has type %s, expected %s", j+1, c.typ, p.definitions[e.index].params[j].typ)
					}
				}
			}
			if r.kind == "conditional" {
				if e.children[0].typ != Boolean {
					return nil, diagnostic("type", r.children[0].at, "condition must be boolean")
				}
				if e.children[1].typ != e.children[2].typ {
					return nil, diagnostic("type", r.at, "conditional branches must have the same type")
				}
				e.typ = e.children[1].typ
			}
			return e, nil
		}
		body, err := check(d.body)
		if err != nil {
			return nil, err
		}
		if body.typ != d.result {
			return nil, diagnostic("type", d.body.at, "body has type %s, expected %s", body.typ, d.result)
		}
		p.definitions[i].body = body
	}
	state := make([]uint8, len(raw))
	var visit func(int) error
	visit = func(i int) error {
		if state[i] == 1 {
			return diagnostic("cycle", raw[i].at, "call cycle includes %q", raw[i].name)
		}
		if state[i] == 2 {
			return nil
		}
		state[i] = 1
		for _, j := range edges[i] {
			if err := visit(j); err != nil {
				return err
			}
		}
		state[i] = 2
		return nil
	}
	for i := range raw {
		if err := visit(i); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// Run validates the public entry boundary before interpreting resolved structure.
func (p *Program) Run(entry string, args []Value) (Value, error) {
	start := Location{0, 1, 1}
	if p == nil {
		return Value{}, diagnostic("entry", start, "no compiled document")
	}
	i, ok := p.names[entry]
	if !ok {
		return Value{}, diagnostic("entry", start, "unknown entry %q", entry)
	}
	d := p.definitions[i]
	if len(args) != len(d.params) {
		return Value{}, diagnostic("argument", d.at, "entry expects %d arguments, got %d", len(d.params), len(args))
	}
	for j, v := range args {
		if v.typ != d.params[j].typ {
			return Value{}, diagnostic("argument", d.at, "argument %d must be %s", j+1, d.params[j].typ)
		}
	}
	return p.eval(d.body, args), nil
}
func (p *Program) eval(e *expression, args []Value) Value {
	switch e.kind {
	case "integer", "boolean":
		return e.value
	case "parameter":
		return args[e.index]
	case "conditional":
		condition := p.eval(e.children[0], args)
		if condition.boolean {
			return p.eval(e.children[1], args)
		}
		return p.eval(e.children[2], args)
	case "call":
		values := make([]Value, len(e.children))
		for i, child := range e.children {
			values[i] = p.eval(child, args)
		}
		return p.eval(p.definitions[e.index].body, values)
	default:
		panic("invalid internal typed expression")
	}
}
