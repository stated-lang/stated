package engineering

import "strings"

type projectDeclaration struct {
	input   Input
	typ     string
	another bool
	origin  Origin
}

// ParseProjectDocument separates the project declarations from the ordinary
// controlled-English computation. Project declarations are deliberately
// limited to the runtime input types supported by the authoring path.
// Coordination uses the same bounded token parser as Boolean condition lists.
// The returned context is deterministic and preserves declaration order.
//
// The grammar is:
//
//	The program accepts an integer named NAME.
//	The program accepts an integer sequence named NAME.
//	The program accepts an integer named LOWER and another integer named UPPER.
//	The program accepts ITEM, ITEM, and ITEM.
//	The program computes the following result.
//	DOCUMENT
//
// NAME is one controlled-English word (internal hyphens are allowed). Its
// runtime JSON key is NAME and its source reference is "the NAME".
func ParseProjectDocument(source string) (string, Context, error) {
	tokens, err := lex(source)
	if err != nil {
		return "", Context{}, err
	}
	for i, t := range tokens {
		if t.text == "define" && (i == 0 || tokens[i-1].text == ".") {
			return "", Context{}, &Diagnostic{Category: "project", Message: "named declarations require ResolveProject; anonymous and named declarations cannot be mixed", At: Origin{Kind: "source", Span: &t.span}}
		}
	}
	p := &parser{tokens: tokens}
	at := func() Origin { return p.at() }
	fail := func(category, message, reference string) (string, Context, error) {
		return "", Context{}, &Diagnostic{Category: category, Message: message, Reference: reference, At: at()}
	}
	need := func(words ...string) bool {
		start := p.pos
		if p.pos+len(words) > len(tokens) {
			return false
		}
		for i, word := range words {
			if tokens[p.pos+i].text != word {
				p.pos = start
				return false
			}
		}
		p.pos += len(words)
		return true
	}

	context := Context{}
	seenNames := map[string]Origin{}
	for {
		start := p.pos
		if !need("the", "program", "accepts") {
			p.pos = start
			break
		}
		parseItem := func(q *parser, initial bool) projectDeclaration {
			itemStart := q.pos
			another := q.eat("another")
			if !another {
				q.need("an")
			}
			if q.err != nil {
				return projectDeclaration{origin: q.span(itemStart)}
			}
			typ := ""
			switch {
			case q.eat("integer sequence named"):
				typ = "sequence<int64>"
			case q.eat("integer named"):
				typ = "int64"
			default:
				q.fail("syntax", "expected an explicit integer or integer sequence input declaration", q.tokens[q.pos].text, q.at())
				return projectDeclaration{origin: q.span(itemStart)}
			}
			if another && initial {
				q.fail("syntax", "'another' is only valid on a noninitial declaration-list item", "another", q.span(itemStart))
			}
			name := q.tokens[q.pos].text
			if name == "<eof>" || name == "." || name == "," || name == ";" || name == "'" || name == "and" || name == "or" {
				q.fail("syntax", "input declaration needs a one-word name", name, q.at())
				return projectDeclaration{typ: typ, another: another, origin: q.span(itemStart)}
			}
			q.pos++
			return projectDeclaration{input: Input{ID: name, Forms: []string{"the " + name}, Type: typ}, typ: typ, another: another, origin: q.span(itemStart)}
		}
		list := parseCoordination(p, parseItem, coordinationSpec{
			Permitted: map[string]bool{"and": true},
			Kind:      func(string) string { return "mandatory_input_declarations" },
			Boundary:  func(q *parser) bool { return q.matches(".") },
			Context:   "project input declarations",
		})
		if p.err != nil {
			return "", Context{}, p.err
		}
		if !need(".") {
			return fail("syntax", "input declaration list must end with a period", tokens[p.pos].text)
		}
		appearedTypes := map[string]bool{}
		for _, declaration := range list.Items {
			if declaration.another && !appearedTypes[declaration.typ] {
				return "", Context{}, &Diagnostic{Category: "syntax", Message: "'another' requires an explicit type already used in this declaration list", Reference: "another", At: declaration.origin}
			}
			if prior, exists := seenNames[declaration.input.ID]; exists {
				return "", Context{}, &Diagnostic{Category: "project", Message: "duplicate runtime input name", Reference: declaration.input.ID, At: declaration.origin, Candidates: []Candidate{{ID: declaration.input.ID, Declaration: prior}}}
			}
			seenNames[declaration.input.ID] = declaration.origin
			context.Inputs = append(context.Inputs, declaration.input)
			appearedTypes[declaration.typ] = true
		}
	}
	if len(context.Inputs) == 0 {
		return fail("project", "project document must declare at least one runtime input", tokens[p.pos].text)
	}
	if !need("the", "program", "computes", "the", "following", "result", ".") {
		return fail("syntax", "expected 'The program computes the following result.' after input declarations", tokens[p.pos].text)
	}
	if tokens[p.pos].text == "<eof>" {
		return fail("syntax", "project document needs a controlled-English computation", tokens[p.pos].text)
	}
	body := strings.TrimSpace(source[tokens[p.pos].span.Start:])
	return body, context, nil
}

// CompileProject compiles a self-declaring project document using an installed
// vocabulary and profile. No declarations are inferred from an external task.
func CompileProject(source string, vocabulary Vocabulary, profile Profile) (*Composition, error) {
	body, context, err := ParseProjectDocument(source)
	if err != nil {
		return nil, err
	}
	return Compile(body, context, vocabulary, profile)
}
