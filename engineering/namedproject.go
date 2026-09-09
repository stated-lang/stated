package engineering

import (
	"fmt"
	"strings"
)

// Project has either ordered source-defined functions or one explicit legacy body.
// Named projects have no implicit entrypoint. IDs are normalized source names.
type Project struct {
	Version   string             `json:"version"`
	Functions []*ProjectFunction `json:"functions,omitempty"`
	Legacy    *Composition       `json:"legacy,omitempty"`
}
type ProjectParameter struct {
	Input
	Origin Origin `json:"origin"`
}
type ProjectFunction struct {
	ID           string             `json:"id"`
	SourceName   string             `json:"source_name"`
	GoName       string             `json:"go_name"`
	Origin       Origin             `json:"origin"`
	Parameters   []ProjectParameter `json:"parameters"`
	ResultType   string             `json:"result_type"`
	Calls        []ProjectCall      `json:"calls,omitempty"`
	Computation  *Composition       `json:"computation"`
	Dependencies []string           `json:"dependencies,omitempty"`
}
type ProjectCall struct {
	Callee   string             `json:"callee"`
	Origin   Origin             `json:"origin"`
	Bindings []BoundParticipant `json:"bindings"`
	Result   Binder             `json:"result"`
}
type rawProjectCall struct {
	callee, result string
	origin         Origin
	args           []rawProjectArgument
}
type rawProjectArgument struct {
	actual, formal string
	origin         Origin
}
type rawProjectFunction struct {
	function *ProjectFunction
	calls    []rawProjectCall
	body     []token
}

func exportedFunctionName(name string) string {
	parts := strings.Split(name, "-")
	for i, part := range parts {
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "")
}
func projectName(p *parser) string {
	t := p.tokens[p.pos]
	if t.text == "<eof>" || t.text[0] < 'a' || t.text[0] > 'z' {
		p.fail("syntax", "expected a one-word name", t.text, p.at())
		return ""
	}
	p.pos++
	return t.text
}
func projectDiagnostic(message, ref string, at Origin) error {
	return &Diagnostic{Category: "project", Message: message, Reference: ref, At: at}
}

// ResolveProject collects all declarations before resolving any body. Calls are
// ordered immutable bindings; their result types are inferred in dependency order.
func ResolveProject(source string, v Vocabulary, profile Profile) (*Project, error) {
	ts, err := lex(source)
	if err != nil {
		return nil, err
	}
	project := &Project{Version: "engineering-project-v1"}
	if ts[0].text != "define" {
		c, err := CompileProject(source, v, profile)
		if err != nil {
			return nil, err
		}
		project.Legacy = c
		return project, nil
	}
	p := &parser{tokens: ts}
	var declarations []*rawProjectFunction
	names := map[string]*rawProjectFunction{}
	goNames := map[string]Origin{}
	for p.err == nil && p.tokens[p.pos].text != "<eof>" {
		start := p.pos
		p.need("define")
		name := projectName(p)
		p.need("as a function .")
		if p.err != nil {
			return nil, p.err
		}
		sourceName := source[ts[start+1].span.Start:ts[start+1].span.End]
		f := &ProjectFunction{ID: name, SourceName: sourceName, GoName: exportedFunctionName(sourceName), Origin: p.span(start)}
		if _, ok := names[name]; ok {
			return nil, projectDiagnostic("duplicate function declaration", name, f.Origin)
		}
		if prior, ok := goNames[f.GoName]; ok {
			return nil, &Diagnostic{Category: "project", Message: "function names collide after Go export conversion", Reference: name, At: f.Origin, Candidates: []Candidate{{ID: f.GoName, Declaration: prior}}}
		}
		goNames[f.GoName] = f.Origin
		seen := map[string]bool{}
		for p.eat("it accepts") {
			appeared := map[string]bool{}
			list := parseCoordination(p, func(q *parser, initial bool) ProjectParameter {
				at := q.pos
				another := q.eat("another")
				if !another {
					q.need("an")
				}
				typ := ""
				if q.eat("integer sequence named") {
					typ = "sequence<int64>"
				} else {
					q.need("integer named")
					typ = "int64"
				}
				id := projectName(q)
				if another && (initial || !appeared[typ]) {
					q.fail("syntax", "another requires a preceding declaration of the same type", id, q.span(at))
				}
				appeared[typ] = true
				return ProjectParameter{Input: Input{ID: id, Forms: []string{"the " + id}, Type: typ}, Origin: q.span(at)}
			}, coordinationSpec{Permitted: map[string]bool{"and": true}, Kind: func(string) string { return "parameters" }, Boundary: func(q *parser) bool { return q.matches(".") }, Context: "function parameters"})
			p.need(".")
			if p.err != nil {
				return nil, p.err
			}
			for _, param := range list.Items {
				if seen[param.ID] {
					return nil, projectDiagnostic("duplicate parameter", param.ID, param.Origin)
				}
				seen[param.ID] = true
				f.Parameters = append(f.Parameters, param)
			}
		}
		raw := &rawProjectFunction{function: f}
		for p.eat("call") {
			at := p.pos - 1
			call := rawProjectCall{callee: projectName(p)}
			if p.eat("with") {
				for p.err == nil {
					argStart := p.pos
					p.need("the")
					actual := projectName(p)
					p.need("as")
					formal := projectName(p)
					call.args = append(call.args, rawProjectArgument{actual: actual, formal: formal, origin: p.span(argStart)})
					if !p.eat("and") {
						break
					}
				}
			}
			p.need(", storing the result as")
			call.result = projectName(p)
			p.need(".")
			call.origin = p.span(at)
			if p.err != nil {
				return nil, p.err
			}
			raw.calls = append(raw.calls, call)
		}
		bodyStart := p.pos
		// Only a sentence boundary can introduce a declaration. The computation
		// parser subsequently validates the complete bounded body, including nesting.
		for p.tokens[p.pos].text != "<eof>" {
			boundary := p.pos == bodyStart || p.tokens[p.pos-1].text == "."
			if boundary && p.matches("define") {
				break
			}
			if boundary && p.matches("it accepts") {
				return nil, projectDiagnostic("parameter declarations must precede computation", name, p.at())
			}
			if boundary && p.matches("the program") {
				return nil, projectDiagnostic("anonymous and named declarations cannot be mixed", name, p.at())
			}
			if boundary && p.matches("call") {
				return nil, projectDiagnostic("calls must precede the final computation", name, p.at())
			}
			p.pos++
		}
		if bodyStart == p.pos {
			return nil, projectDiagnostic("function needs a final computation", name, p.at())
		}
		raw.body = append([]token(nil), ts[bodyStart:p.pos]...)
		end := ts[p.pos]
		end.text = "<eof>"
		raw.body = append(raw.body, end)
		names[name] = raw
		declarations = append(declarations, raw)
		project.Functions = append(project.Functions, f)
	}
	if p.err != nil {
		return nil, p.err
	}
	library, err := newDefinitionLibrary(v, profile)
	if err != nil {
		return nil, err
	}
	if err = library.checkAll(); err != nil {
		return nil, err
	}
	state := map[string]int{}
	var stack []string
	var resolve func(*rawProjectFunction) error
	resolve = func(raw *rawProjectFunction) error {
		f := raw.function
		if state[f.ID] == 2 {
			return nil
		}
		state[f.ID] = 1
		stack = append(stack, f.ID)
		defer func() { stack = stack[:len(stack)-1] }()
		context := Context{}
		visible := map[string]Reference{}
		for _, param := range f.Parameters {
			context.Inputs = append(context.Inputs, param.Input)
			visible[param.ID] = Reference{ID: "input:" + param.ID, Type: param.Type, Origin: param.Origin}
		}
		for _, call := range raw.calls {
			target, ok := names[call.callee]
			if !ok {
				return projectDiagnostic("unknown callee", call.callee, call.origin)
			}
			if state[call.callee] == 1 {
				return projectDiagnostic("recursive calls are unsupported: "+strings.Join(append(append([]string(nil), stack...), call.callee), " -> "), call.callee, call.origin)
			}
			if err := resolve(target); err != nil {
				return err
			}
			callee := target.function
			bound := map[string]Reference{}
			for _, arg := range call.args {
				if _, exists := bound[arg.formal]; exists {
					return projectDiagnostic("duplicate argument binding", arg.formal, arg.origin)
				}
				actual, exists := visible[arg.actual]
				if !exists {
					return projectDiagnostic("unknown argument or result outside its scope", arg.actual, arg.origin)
				}
				var formal *ProjectParameter
				for i := range callee.Parameters {
					if callee.Parameters[i].ID == arg.formal {
						formal = &callee.Parameters[i]
						break
					}
				}
				if formal == nil {
					return projectDiagnostic("unknown callee parameter", arg.formal, arg.origin)
				}
				if actual.Type != formal.Type {
					return &Diagnostic{Category: "type", Message: fmt.Sprintf("argument requires %s, got %s", formal.Type, actual.Type), Reference: arg.formal, At: arg.origin}
				}
				actual.Origin = arg.origin
				bound[arg.formal] = actual
			}
			resolved := ProjectCall{Callee: callee.ID, Origin: call.origin, Result: Binder{ID: "input:" + call.result, Type: callee.ResultType, Origin: call.origin}}
			for _, formal := range callee.Parameters {
				actual, ok := bound[formal.ID]
				if !ok {
					return projectDiagnostic("missing argument", formal.ID, call.origin)
				}
				resolved.Bindings = append(resolved.Bindings, BoundParticipant{Formal: formal.ID, Access: "read_only", Actual: actual})
			}
			if _, exists := visible[call.result]; exists {
				return projectDiagnostic("result name is already declared in this function", call.result, call.origin)
			}
			visible[call.result] = Reference{ID: resolved.Result.ID, Type: resolved.Result.Type, Origin: call.origin}
			context.Inputs = append(context.Inputs, Input{ID: call.result, Forms: []string{"the " + call.result}, Type: callee.ResultType})
			f.Calls = append(f.Calls, resolved)
			found := false
			for _, dep := range f.Dependencies {
				found = found || dep == callee.ID
			}
			if !found {
				f.Dependencies = append(f.Dependencies, callee.ID)
			}
		}
		if err := validate(v, profile, context); err != nil {
			return err
		}
		q := &parser{tokens: raw.body, v: v, c: context}
		// Direct publication of a named immutable value also supports sequences.
		if len(raw.body) == 5 && q.eat("return the") {
			referenceOrigin := q.at()
			name := projectName(q)
			q.need(".")
			if q.err != nil {
				return q.err
			}
			ref, ok := visible[name]
			if !ok {
				return projectDiagnostic("unknown return value", name, referenceOrigin)
			}
			ref.Origin = q.span(0)
			f.Computation = &Composition{Version: "engineering-composition-v1", Vocabulary: v.ID, Profile: profile.ID, Inputs: context.Inputs, Body: &Node{Kind: "project_return", Type: ref.Type, Source: &ref, Origins: []Origin{ref.Origin}, Rule: &Commitment{Value: "copy_on_return", Origin: ref.Origin}}}
		} else {
			q.pos = 0
			body, err := q.document()
			if err != nil {
				return err
			}
			if q.tokens[q.pos].text != "<eof>" {
				return projectDiagnostic("unrecognized trailing material", q.tokens[q.pos].text, q.at())
			}
			c, err := resolveDocument(body, context, v, profile, library, true)
			if err != nil {
				return err
			}
			f.Computation = c
		}
		if f.Computation.Commitments == nil {
			f.Computation.Commitments = map[string]Commitment{}
		}
		for _, param := range f.Parameters {
			f.Computation.Commitments["input:"+param.ID+".type"] = Commitment{Value: param.Type, Origin: param.Origin}
		}
		f.Computation.ProjectFunction = f.ID
		f.ResultType = f.Computation.Body.Type
		// Locals are represented in call bindings, never exposed as function inputs.
		f.Computation.Inputs = nil
		for _, param := range f.Parameters {
			f.Computation.Inputs = append(f.Computation.Inputs, param.Input)
		}
		state[f.ID] = 2
		return nil
	}
	for _, raw := range declarations {
		if err := resolve(raw); err != nil {
			return nil, err
		}
	}
	return project, nil
}
