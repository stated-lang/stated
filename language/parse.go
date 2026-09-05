package language

import (
	"fmt"
	"regexp"
	"strconv"
)

// Location identifies a byte in the original source.
type Location struct{ Offset, Line, Column int }

// Diagnostic is the structured error used by compilation and execution.
type Diagnostic struct {
	Category string
	Message  string
	Location Location
}

func (d *Diagnostic) Error() string {
	return fmt.Sprintf("%s at %d:%d: %s", d.Category, d.Location.Line, d.Location.Column, d.Message)
}
func diagnostic(category string, at Location, format string, args ...any) error {
	return &Diagnostic{category, fmt.Sprintf(format, args...), at}
}

type token struct {
	kind, text string
	at         Location
}

var namePattern = regexp.MustCompile("^[A-Za-z][A-Za-z0-9]*( [A-Za-z][A-Za-z0-9]*)*$")
var integerPattern = regexp.MustCompile(`^-?[0-9]+$`)

func separator(b byte) bool   { return b == ' ' || b == '\t' || b == '\n' }
func punctuation(b byte) bool { return b == '(' || b == ')' || b == ',' || b == '.' || b == '`' }
func lex(source string) ([]token, error) {
	out := []token{}
	i, line, col := 0, 1, 1
	advance := func() {
		if source[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
		i++
	}
	for i < len(source) {
		if separator(source[i]) {
			advance()
			continue
		}
		at := Location{i, line, col}
		start := i
		if source[i] == '`' {
			advance()
			body := i
			for i < len(source) && source[i] != '`' {
				advance()
			}
			if i == len(source) {
				return nil, diagnostic("syntax", at, "unterminated name")
			}
			name := source[body:i]
			advance()
			if !namePattern.MatchString(name) {
				return nil, diagnostic("syntax", at, "invalid name")
			}
			out = append(out, token{"name", name, at})
			continue
		}
		if punctuation(source[i]) {
			advance()
			out = append(out, token{source[start:i], source[start:i], at})
			continue
		}
		for i < len(source) && !separator(source[i]) && !punctuation(source[i]) {
			advance()
		}
		word := source[start:i]
		kind := "word"
		if integerPattern.MatchString(word) {
			kind = "integer"
		}
		out = append(out, token{kind, word, at})
	}
	return append(out, token{"eof", "", Location{i, line, col}}), nil
}

type rawExpr struct {
	kind     string
	at       Location
	name     string
	value    Value
	children []*rawExpr
}
type parameter struct {
	name string
	typ  Type
	at   Location
}
type rawDefinition struct {
	name   string
	at     Location
	params []parameter
	result Type
	body   *rawExpr
}
type parser struct {
	tokens []token
	pos    int
}

func (p *parser) peek() token { return p.tokens[p.pos] }
func (p *parser) is(s string) bool {
	t := p.peek()
	if s == "name" || s == "eof" {
		return t.kind == s
	}
	return t.kind == s || (t.kind == "word" && t.text == s)
}
func (p *parser) take(s string) (token, error) {
	t := p.peek()
	if !p.is(s) {
		return t, diagnostic("syntax", t.at, "expected %s, got %q", s, t.text)
	}
	p.pos++
	return t, nil
}
func (p *parser) words(words ...string) error {
	for _, w := range words {
		if _, err := p.take(w); err != nil {
			return err
		}
	}
	return nil
}
func (p *parser) typ() (Type, error) {
	t := p.peek()
	if p.is("integer") && t.kind == "word" {
		p.pos++
		return Integer, nil
	}
	if p.is("boolean") {
		p.pos++
		return Boolean, nil
	}
	return "", diagnostic("syntax", t.at, "expected type")
}
func parse(source string) ([]rawDefinition, error) {
	tokens, err := lex(source)
	if err != nil {
		return nil, err
	}
	p := parser{tokens: tokens}
	defs := []rawDefinition{}
	for !p.is("eof") {
		if err := p.words("define"); err != nil {
			return nil, err
		}
		name, err := p.take("name")
		if err != nil {
			return nil, err
		}
		d := rawDefinition{name: name.text, at: name.at}
		if err = p.words("accepting", "("); err != nil {
			return nil, err
		}
		if !p.is(")") {
			for {
				n, e := p.take("name")
				if e != nil {
					return nil, e
				}
				if e = p.words("as"); e != nil {
					return nil, e
				}
				typ, e := p.typ()
				if e != nil {
					return nil, e
				}
				d.params = append(d.params, parameter{n.text, typ, n.at})
				if !p.is(",") {
					break
				}
				p.pos++
			}
		}
		if err = p.words(")", "returning"); err != nil {
			return nil, err
		}
		d.result, err = p.typ()
		if err != nil {
			return nil, err
		}
		if err = p.words(".", "Its", "result", "is"); err != nil {
			return nil, err
		}
		d.body, err = p.expr()
		if err != nil {
			return nil, err
		}
		if err = p.words("."); err != nil {
			return nil, err
		}
		defs = append(defs, d)
	}
	if len(defs) == 0 {
		return nil, diagnostic("syntax", p.peek().at, "expected definition")
	}
	return defs, nil
}
func (p *parser) expr() (*rawExpr, error) {
	t := p.peek()
	e := &rawExpr{at: t.at}
	switch {
	case t.kind == "integer":
		p.pos++
		n, err := strconv.ParseInt(t.text, 10, 64)
		if err != nil {
			return nil, diagnostic("integer_range", t.at, "integer outside signed 64-bit range")
		}
		e.kind = "integer"
		e.value = Int(n)
	case t.kind == "name":
		p.pos++
		e.kind = "parameter"
		e.name = t.text
	case p.is("true") || p.is("false"):
		p.pos++
		e.kind = "boolean"
		e.value = Bool(t.text == "true")
	case p.is("if"):
		p.pos++
		e.kind = "conditional"
		for _, delimiter := range []string{"then", "otherwise", ""} {
			child, err := p.expr()
			if err != nil {
				return nil, err
			}
			e.children = append(e.children, child)
			if delimiter != "" {
				if err = p.words(delimiter); err != nil {
					return nil, err
				}
			}
		}
	case p.is("the"):
		if err := p.words("the", "result", "of"); err != nil {
			return nil, err
		}
		n, err := p.take("name")
		if err != nil {
			return nil, err
		}
		e.kind = "call"
		e.name = n.text
		if err = p.words("with", "("); err != nil {
			return nil, err
		}
		if !p.is(")") {
			for {
				child, err := p.expr()
				if err != nil {
					return nil, err
				}
				e.children = append(e.children, child)
				if !p.is(",") {
					break
				}
				p.pos++
			}
		}
		if err = p.words(")"); err != nil {
			return nil, err
		}
	default:
		return nil, diagnostic("syntax", t.at, "expected expression, got %q", t.text)
	}
	return e, nil
}
