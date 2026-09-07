package engineering

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Definition is a temporary metadata signature. Only BodyFile contains authoring
// source; this envelope contains neither an operational graph nor a callback.
type Definition struct {
	ID           string   `json:"id"`
	Participants []Formal `json:"participants"`
	Result       string   `json:"result"`
	BodyFile     string   `json:"body_file"`
}
type Formal struct {
	ID     string   `json:"id"`
	Forms  []string `json:"forms"`
	Type   string   `json:"type"`
	Access string   `json:"access"`
}
type Binding struct {
	Formal string `json:"formal"`
	Actual string `json:"actual"`
}
type Realization struct {
	Kind       string    `json:"kind"`
	Definition string    `json:"definition,omitempty"`
	Bindings   []Binding `json:"bindings,omitempty"`
}
type BoundParticipant struct {
	Formal string    `json:"formal"`
	Access string    `json:"access"`
	Actual Reference `json:"actual"`
}
type Instantiation struct {
	Definition  string                `json:"definition"`
	BodyFile    string                `json:"body_file"`
	Bindings    []BoundParticipant    `json:"bindings"`
	Contract    string                `json:"contract"`
	Outcome     Outcome               `json:"requested_outcome"`
	Commitments map[string]Commitment `json:"commitments"`
	Policies    []SelectedPolicy      `json:"policies"`
}

// LoadDefinitionSources reads only paths explicitly listed in the envelope,
// relative to the vocabulary file's directory. Missing source is never deferred.
// The API's in-memory Sources map is also useful for editors; it stores prose only.
func LoadDefinitionSources(v *Vocabulary, base string) error {
	v.Sources = map[string]string{}
	for _, d := range v.Definitions {
		data, err := os.ReadFile(filepath.Join(base, d.BodyFile))
		if err != nil {
			return &Diagnostic{Category: "definition_source", Message: err.Error(), Reference: d.ID, At: Origin{Kind: "definition", Path: d.BodyFile}}
		}
		v.Sources[d.BodyFile] = string(data)
	}
	return nil
}

type definitionLibrary struct {
	v           Vocabulary
	profile     Profile
	definitions map[string]Definition
	state       map[string]int
	templates   map[string]*Composition
	stack       []string
}

func definitionError(category, id, msg string) error {
	return &Diagnostic{Category: category, Message: msg, Reference: id, At: Origin{Kind: "definition", Path: "definitions." + id}}
}
func newDefinitionLibrary(v Vocabulary, p Profile) (*definitionLibrary, error) {
	l := &definitionLibrary{v: v, profile: p, definitions: map[string]Definition{}, state: map[string]int{}, templates: map[string]*Composition{}}
	for _, d := range v.Definitions {
		if d.ID == "" || d.BodyFile == "" {
			return nil, definitionError("definition", d.ID, "identity and body file are required")
		}
		if _, exists := l.definitions[d.ID]; exists {
			return nil, definitionError("definition", d.ID, "duplicate definition identity")
		}
		if d.Result != "boolean" && d.Result != "sequence<int64>" && d.Result != "int64" && d.Result != "pair<int64,int64>" {
			return nil, definitionError("definition_type", d.ID, "unsupported definition result type")
		}
		c := Context{}
		for _, f := range d.Participants {
			if f.Type == "sequence<int64>" || f.Type == "sequence<sequence<int64>>" {
				if f.Access != "read_only" {
					return nil, definitionError("definition_type", d.ID, "sequence formal requires read_only access")
				}
			} else if f.Type == "pair<int64,int64>" {
				if f.Access != "read_only" {
					return nil, definitionError("definition_type", d.ID, "pair formal requires read_only access")
				}
			} else if f.Type != "int64" || (f.Access != "value" && f.Access != "read_only") {
				return nil, definitionError("definition_type", d.ID, "formal must be int64, pair<int64,int64>, sequence<int64>, or sequence<sequence<int64>> with compatible access")
			}
			c.Inputs = append(c.Inputs, Input{ID: f.ID, Forms: f.Forms, Type: f.Type})
		}
		if err := validate(v, p, c); err != nil {
			return nil, err
		}
		l.definitions[d.ID] = d
	}
	// References are checked even if unused. Dependency edges themselves arise
	// from the parsed bodies, not from a hand-maintained list of dependencies.
	for _, pol := range p.Policies {
		if err := l.checkRealization(pol.Realization, pol.Storage+"<int64>"); err != nil {
			return nil, err
		}
	}
	for _, term := range v.Terms {
		if term.Realization != nil {
			if term.Category == "sequence_concept" || term.Category == "integer_concept" {
				x := *term.Realization
				d, ok := l.definitions[x.Definition]
				if !ok {
					return nil, definitionError("definition", x.Definition, "missing referenced definition")
				}
				actuals := map[string]Reference{}
				resultType := ""
				for _, participant := range term.Participants {
					if participant.Name != "result" {
						actuals[participant.Name] = Reference{ID: "frame:" + participant.Name, Type: participant.Type}
					} else {
						resultType = participant.Type
					}
				}
				if d.Result != resultType || len(d.Participants) != len(actuals) {
					return nil, definitionError("definition_type", d.ID, "concept signature must match its input frame and declared result")
				}
				if _, unary := unaryIntegerParticipant(term); unary && (len(d.Participants) != 1 || d.Participants[0].Type != "int64" || d.Participants[0].Access != "read_only") {
					return nil, definitionError("definition_type", d.ID, "unary integer concept requires one read-only int64 formal and an int64 result")
				}
				if _, state, transition := stateTransitionParticipant(term); transition && state == "pair<int64,int64>" && (len(d.Participants) != 1 || d.Participants[0].Type != state || d.Participants[0].Access != "read_only") {
					return nil, definitionError("definition_type", d.ID, "unary pair transition requires one read-only pair formal and a pair result")
				}
				if _, _, state, transition := sequenceStateTransitionParticipants(term); transition {
					if len(d.Participants) != 2 || d.Participants[0].Access != "read_only" || d.Participants[1].Access != "read_only" || d.Result != state {
						return nil, definitionError("definition_type", d.ID, "sequence transition requires two read-only formals and a result matching its state")
					}
				}
				if _, _, _, state, transition := parameterizedSequenceStateTransitionParticipants(term); transition {
					if len(d.Participants) != 3 || d.Result != state {
						return nil, definitionError("definition_type", d.ID, "parameterized sequence transition requires three formals and a result matching its state")
					}
					for _, formal := range d.Participants {
						if formal.Access != "read_only" {
							return nil, definitionError("definition_type", d.ID, "parameterized sequence transition requires read-only formals")
						}
					}
				}
				if _, _, parameterized := parameterizedIntegerParticipants(term); parameterized {
					if len(d.Participants) != 2 || d.Result != "int64" {
						return nil, definitionError("definition_type", d.ID, "parameterized integer concept requires two formals and an int64 result")
					}
					for _, formal := range d.Participants {
						if formal.Access != "read_only" {
							return nil, definitionError("definition_type", d.ID, "parameterized integer concept requires read-only formals")
						}
					}
				}
				if _, _, _, external := externallyParameterizedIntegerParticipants(term); external {
					if len(d.Participants) != 3 || d.Result != "int64" {
						return nil, definitionError("definition_type", d.ID, "external-source recurrence requires three formals and an int64 result")
					}
					for _, formal := range d.Participants {
						if formal.Access != "read_only" {
							return nil, definitionError("definition_type", d.ID, "external-source recurrence requires read-only formals")
						}
					}
				}
				if _, sourceType, _, parameterized := parameterizedSequenceParticipants(term); parameterized && sourceType == "sequence<sequence<int64>>" {
					if len(d.Participants) != 2 || d.Result != "sequence<int64>" {
						return nil, definitionError("definition_type", d.ID, "parameterized sequence concept requires two formals and a sequence<int64> result")
					}
					for _, formal := range d.Participants {
						if formal.Access != "read_only" {
							return nil, definitionError("definition_type", d.ID, "parameterized sequence concept requires read-only formals")
						}
					}
				}
				if _, binary := binaryIntegerParticipants(term); binary {
					if len(d.Participants) != 2 || d.Participants[0].Type != "int64" || d.Participants[1].Type != "int64" || d.Participants[0].Access != "read_only" || d.Participants[1].Access != "read_only" {
						return nil, definitionError("definition_type", d.ID, "binary integer concept requires two read-only int64 formals and an int64 result")
					}
				}
				if _, state, pairUpdate := accumulationUpdateParticipants(term); pairUpdate && state == "pair<int64,int64>" {
					if len(d.Participants) != 2 {
						return nil, definitionError("definition_type", d.ID, "pair update requires two formals and a pair result")
					}
				}
				if _, err := l.bind(x, actuals); err != nil {
					return nil, err
				}
				used := map[string]bool{}
				for _, binding := range x.Bindings {
					used[binding.Actual] = true
				}
				if len(used) != len(actuals) {
					return nil, definitionError("definition_binding", d.ID, "each concept input role must be bound exactly once")
				}
				continue
			}
			if err := l.checkRealization(*term.Realization, "sequence<int64>"); err != nil {
				return nil, err
			}
		}
	}
	return l, nil
}
func (l *definitionLibrary) checkRealization(x Realization, storeType string) error {
	if x.Kind == "deferred" {
		if x.Definition != "" || len(x.Bindings) != 0 {
			return definitionError("definition", x.Definition, "deferred realization cannot also reference a source body")
		}
		return nil
	}
	if x.Kind != "composed" {
		return definitionError("definition", x.Definition, "realization must explicitly be composed or deferred")
	}
	_, err := l.bind(x, map[string]Reference{"value": {ID: "frame:value", Type: "int64"}, "store": {ID: "frame:store", Type: storeType}})
	if err == nil && l.definitions[x.Definition].Result != "boolean" {
		return definitionError("definition_type", x.Definition, "lookup realization must return boolean")
	}
	return err
}
func (l *definitionLibrary) checkAll() error {
	for _, d := range l.v.Definitions {
		if _, err := l.compile(d.ID); err != nil {
			return err
		}
	}
	return nil
}
func (l *definitionLibrary) compile(id string) (*Composition, error) {
	d, ok := l.definitions[id]
	if !ok {
		return nil, definitionError("definition", id, "missing referenced definition")
	}
	if l.state[id] == 2 {
		return l.templates[id], nil
	}
	if l.state[id] == 1 {
		diag := definitionError("definition_cycle", id, fmt.Sprintf("cyclic source dependency: %v followed by %s", l.stack, id)).(*Diagnostic)
		for _, ancestor := range l.stack {
			diag.Candidates = append(diag.Candidates, Candidate{ancestor, Origin{Kind: "definition", Path: l.definitions[ancestor].BodyFile}})
		}
		return nil, diag
	}
	body, ok := l.v.Sources[d.BodyFile]
	if !ok {
		return nil, &Diagnostic{Category: "definition_source", Message: "referenced body source is unavailable", Reference: id, At: Origin{Kind: "definition", Path: d.BodyFile}}
	}
	l.state[id] = 1
	l.stack = append(l.stack, id)
	c := Context{}
	for _, f := range d.Participants {
		c.Inputs = append(c.Inputs, Input{ID: f.ID, Forms: f.Forms, Type: f.Type})
	}
	out, err := compileSource(body, c, l.v, l.profile, l, true)
	l.stack = l.stack[:len(l.stack)-1]
	if err != nil {
		l.state[id] = 0
		if diag, ok := err.(*Diagnostic); ok {
			if diag.At.Kind == "source" && diag.At.Path == "" {
				diag.At.Path = d.BodyFile
			}
			for i := range diag.Candidates {
				o := &diag.Candidates[i].Declaration
				if o.Kind == "source" && o.Path == "" {
					o.Path = d.BodyFile
				}
			}
		}
		return nil, err
	}
	if out.Body.Type != d.Result {
		l.state[id] = 0
		return nil, definitionError("definition_type", id, "declared result "+d.Result+" differs from body result "+out.Body.Type)
	}
	qualifyComposition(out, d.BodyFile, d.ID)
	l.state[id] = 2
	l.templates[id] = out
	return out, nil
}

// bind uses capabilities, not storage identity or definition spelling. Both an
// input sequence and an internal collected sequence have sequence<int64> type;
// that grants read-only traversal. A set never gains that capability by coercion.
func (l *definitionLibrary) bind(x Realization, actuals map[string]Reference) ([]BoundParticipant, error) {
	d, ok := l.definitions[x.Definition]
	if !ok {
		return nil, definitionError("definition", x.Definition, "missing referenced definition")
	}
	byFormal := map[string]string{}
	for _, b := range x.Bindings {
		if _, ok := byFormal[b.Formal]; ok {
			return nil, definitionError("definition_binding", d.ID, "duplicate formal binding: "+b.Formal)
		}
		byFormal[b.Formal] = b.Actual
	}
	out := []BoundParticipant{}
	for _, f := range d.Participants {
		name, ok := byFormal[f.ID]
		if !ok {
			return nil, definitionError("definition_binding", d.ID, "missing formal binding: "+f.ID)
		}
		actual, ok := actuals[name]
		if !ok {
			return nil, definitionError("definition_binding", d.ID, "unknown actual participant: "+name)
		}
		if actual.ID == "" || actual.Type != f.Type {
			return nil, definitionError("definition_binding", d.ID, "incompatible actual for "+f.ID+": requires "+f.Type+" with "+f.Access+" access")
		}
		out = append(out, BoundParticipant{f.ID, f.Access, actual})
		delete(byFormal, f.ID)
	}
	if len(byFormal) != 0 {
		return nil, definitionError("definition_binding", d.ID, "unknown formal participant in bindings")
	}
	return out, nil
}
func (r *resolver) instantiate(x Realization, actuals map[string]Reference, use Origin) (*Node, error) {
	bindings, err := r.library.bind(x, actuals)
	if err != nil {
		return nil, err
	}
	template, err := r.library.compile(x.Definition)
	if err != nil {
		return nil, err
	}
	// Clone the resolved source, never a graph literal chosen by a technical name.
	data, err := json.Marshal(template)
	if err != nil {
		return nil, err
	}
	var copy Composition
	if err = json.Unmarshal(data, &copy); err != nil {
		return nil, err
	}
	prefix := r.id("instance")
	locals := map[string]string{}
	visitNodes(copy.Body, func(n *Node) {
		if n.ID != "" {
			locals[n.ID] = prefix + "/" + n.ID
		}
		if n.Binder != nil {
			locals[n.Binder.ID] = prefix + "/" + n.Binder.ID
		}
		if n.Store != nil {
			locals[n.Store.ID] = prefix + "/" + n.Store.ID
		}
		if n.Worklist != nil {
			locals[n.Worklist.ID] = prefix + "/" + n.Worklist.ID
		}
	})
	formals := map[string]Reference{}
	for _, b := range bindings {
		formals["input:"+b.Formal] = b.Actual
	}
	replaceRef := func(ref *Reference) {
		if ref == nil {
			return
		}
		if actual, ok := formals[ref.ID]; ok {
			old := ref.Origin
			previousVia := append([]Origin{}, ref.Via...)
			*ref = actual
			ref.Via = append(append(previousVia, actual.Via...), actual.Origin)
			ref.Origin = old
		} else if id, ok := locals[ref.ID]; ok {
			ref.ID = id
		}
	}
	for i := range copy.Outcome.Participants {
		replaceRef(&copy.Outcome.Participants[i])
	}
	visitNodes(copy.Body, func(n *Node) {
		if id, ok := locals[n.ID]; ok {
			n.ID = id
		}
		if id, ok := locals[n.Target]; ok {
			n.Target = id
		}
		if n.Binder != nil {
			n.Binder.ID = locals[n.Binder.ID]
		}
		if n.Store != nil {
			n.Store.ID = locals[n.Store.ID]
			n.Store.Owner = locals[n.Store.Owner]
		}
		if n.Worklist != nil {
			n.Worklist.ID = locals[n.Worklist.ID]
			n.Worklist.Owner = locals[n.Worklist.Owner]
		}
		if n.Relative != nil {
			n.Relative.Earlier = locals[n.Relative.Earlier]
		}
		replaceRef(n.Source)
		replaceRef(n.Left)
		replaceRef(n.Right)
		if n.Instance != nil {
			for i := range n.Instance.Outcome.Participants {
				replaceRef(&n.Instance.Outcome.Participants[i])
			}
			for i := range n.Instance.Bindings {
				replaceRef(&n.Instance.Bindings[i].Actual)
			}
		}
		n.Origins = append(n.Origins, use)
	})
	def := r.library.definitions[x.Definition]
	n := &Node{Kind: "definition_instance", Type: def.Result, ID: prefix, Origins: []Origin{use, {Kind: "definition", Path: def.BodyFile}}, Items: []*Node{copy.Body}, Instance: &Instantiation{Definition: def.ID, BodyFile: def.BodyFile, Bindings: bindings, Contract: "signature_checked_property_conformance_trusted", Outcome: copy.Outcome, Commitments: copy.Commitments, Policies: copy.Policies}}
	return n, nil
}
func visitNodes(n *Node, f func(*Node)) {
	if n == nil {
		return
	}
	f(n)
	for _, child := range n.Items {
		visitNodes(child, f)
	}
	visitNodes(n.Test, f)
	visitNodes(n.Then, f)
	visitNodes(n.Else, f)
}
func qualifyComposition(c *Composition, path, definitionID string) {
	origin := func(o *Origin) {
		if o.Kind == "context" && strings.HasPrefix(o.Path, "inputs.") {
			o.Kind = "definition"
			o.Path = "definitions." + definitionID + ".participants." + strings.TrimPrefix(o.Path, "inputs.")
		}
		if o.Kind == "source" && o.Path == "" {
			o.Path = path
		}
	}
	commitment := func(c *Commitment) {
		if c != nil {
			origin(&c.Origin)
		}
	}
	ref := func(r *Reference) {
		if r != nil {
			origin(&r.Origin)
			for i := range r.Via {
				origin(&r.Via[i])
			}
		}
	}
	for key, value := range c.Commitments {
		origin(&value.Origin)
		c.Commitments[key] = value
	}
	for i := range c.Outcome.Origins {
		origin(&c.Outcome.Origins[i])
	}
	for i := range c.Outcome.Participants {
		ref(&c.Outcome.Participants[i])
	}
	visitNodes(c.Body, func(n *Node) {
		for i := range n.Origins {
			origin(&n.Origins[i])
		}
		ref(n.Source)
		ref(n.Left)
		ref(n.Right)
		if n.Binder != nil {
			origin(&n.Binder.Origin)
		}
		if n.Relative != nil {
			commitment(&n.Relative.Relation)
		}
		for _, c := range []*Commitment{n.Order, n.Success, n.Exhaustion, n.Rule, n.Lookup, n.Contract} {
			commitment(c)
		}
		if n.Store != nil {
			origin(&n.Store.Origin)
			for _, c := range []*Commitment{&n.Store.Storage, &n.Store.Lookup, &n.Store.Initial, &n.Store.Lifetime, &n.Store.Update} {
				commitment(c)
			}
		}
		if n.Worklist != nil {
			origin(&n.Worklist.Origin)
			commitment(&n.Worklist.Representation)
			commitment(&n.Worklist.Lifetime)
		}
		if n.Instance != nil {
			for i := range n.Instance.Outcome.Origins {
				origin(&n.Instance.Outcome.Origins[i])
			}
			for i := range n.Instance.Outcome.Participants {
				ref(&n.Instance.Outcome.Participants[i])
			}
			for i := range n.Instance.Bindings {
				ref(&n.Instance.Bindings[i].Actual)
			}
		}
	})
}
