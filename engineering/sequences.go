package engineering

// A sequence expression is an ordinary context reference (rawRef.ids), a
// concept with its grammatical participants, a reference to a visible result,
// or the bounded scalar-element construction. Nested operands do not export
// their own result into the enclosing discourse.
type rawSequence struct {
	concept        *termUse
	elements       []*rawScalar
	construction   bool
	source         rawRef
	parameter      rawRef
	referenceTerms []string
	rowPosition    *rawScalar
	nestedSource   *rawRef
}

// sequenceConstruction recognizes one bounded, structured grammar family.
// It is probed alongside every other sequence-expression interpretation; the
// caller, rather than this helper, applies the normal ambiguity rule.
func (p *parser) sequenceConstruction(start int) (rawRef, bool) {
	if p.eat("an empty sequence") {
		return rawRef{text: "an empty sequence", origin: p.span(start), expr: &rawSequence{construction: true}}, true
	}
	p.pos = start
	if !p.eat("the sequence consisting of") {
		p.pos = start
		return rawRef{}, false
	}
	elements := []*rawScalar{p.scalarExpression(false)}
	for p.err == nil && p.eat("followed by") {
		elements = append(elements, p.scalarExpression(false))
	}
	return rawRef{text: "the sequence consisting of", origin: p.span(start), expr: &rawSequence{construction: true, elements: elements}}, true
}

// parameterizedSequenceParticipants recognizes the existing integer-source
// frame and the one bounded nested-source frame. Role names, not declaration
// order or vocabulary spelling, map the call.
func parameterizedSequenceParticipants(t Term) (string, string, string, bool) {
	if t.Category != "sequence_concept" || t.Operation != "parameterized_produce" || len(t.Participants) != 3 {
		return "", "", "", false
	}
	roles := map[string]string{}
	for _, p := range t.Participants {
		if _, duplicate := roles[p.Name]; duplicate {
			return "", "", "", false
		}
		roles[p.Name] = p.Type
	}
	if roles["parameter"] != "int64" || roles["result"] != "sequence<int64>" || (roles["source"] != "sequence<int64>" && roles["source"] != "sequence<sequence<int64>>") {
		return "", "", "", false
	}
	return "parameter", roles["source"], "source", true
}

func (p *parser) nestedSequenceRef() rawRef {
	start := p.pos
	choices := []rawRef{}
	ends := []int{}
	for _, in := range p.c.Inputs {
		for _, form := range in.Forms {
			p.pos = start
			if p.eat(form) {
				choices = append(choices, rawRef{text: form, origin: p.span(start), ids: []string{in.ID}})
				ends = append(ends, p.pos)
			}
		}
	}
	p.pos = start
	if len(choices) != 1 {
		d := &Diagnostic{Category: "reference", Message: "nested-sequence source needs exactly one admitted existing reference", Reference: p.tokens[start].text, At: p.at()}
		for _, choice := range choices {
			d.Candidates = append(d.Candidates, Candidate{ID: choice.ids[0], Declaration: Origin{Kind: "context", Path: "inputs." + choice.ids[0]}})
		}
		if p.err == nil {
			p.err = d
		}
		return rawRef{origin: p.at()}
	}
	p.pos = ends[0]
	return choices[0]
}

func (p *parser) sequenceRef(group bool) rawRef {
	if p.err != nil {
		return rawRef{origin: p.at()}
	}
	start := p.pos
	// Select by admitted phrases, never by type or textual proximity. Competing
	// input/concept/reference phrases and the bounded row-selection syntax are
	// rejected rather than given precedence.
	type choice struct {
		ref     rawRef
		end     int
		concept *termUse
	}
	choices := []choice{}
	var rowErr error
	var constructionErr error
	constructionProbe := *p
	constructionProbe.pos, constructionProbe.err = start, nil
	if construction, matched := constructionProbe.sequenceConstruction(start); matched {
		if constructionProbe.err == nil {
			choices = append(choices, choice{ref: construction, end: constructionProbe.pos})
		} else {
			constructionErr = constructionProbe.err
		}
	}
	probe := *p
	if probe.eat("the sequence at position") {
		position := probe.scalarExpression(false)
		probe.need("in")
		source := probe.nestedSequenceRef()
		if probe.err == nil {
			origin := probe.span(start)
			choices = append(choices, choice{ref: rawRef{text: "the sequence at position", origin: origin, expr: &rawSequence{rowPosition: position, nestedSource: &source}}, end: probe.pos})
		} else {
			rowErr = probe.err
		}
	}
	for _, in := range p.c.Inputs {
		for _, form := range in.Forms {
			p.pos = start
			if p.eat(form) {
				choices = append(choices, choice{ref: rawRef{text: form, origin: p.span(start), ids: []string{in.ID}}, end: p.pos})
			}
		}
	}
	for _, declaration := range p.scoped {
		p.pos = start
		if p.eat(declaration.form) {
			choices = append(choices, choice{ref: rawRef{text: declaration.form, origin: p.span(start), scope: declaration.scope}, end: p.pos})
		}
	}
	// Every prepared result remains a lexical candidate in every declaration
	// position. Type is diagnosed later and never used to break ambiguity.
	for i, prep := range p.preparations {
		for _, form := range prep.resultForms {
			p.pos = start
			if p.eat(form) {
				choices = append(choices, choice{ref: rawRef{text: form, origin: p.span(start), prepared: i + 1}, end: p.pos})
			}
		}
	}
	if group {
		for _, g := range p.c.Groups {
			p.pos = start
			if p.eat(g.Form) {
				choices = append(choices, choice{ref: rawRef{text: g.Form, origin: p.span(start), ids: g.Inputs}, end: p.pos})
			}
		}
	}
	// Identical result phrases across concepts select a candidate family; the
	// resolver requires exactly one visible result in that family.
	refs := map[string]int{}
	for _, term := range p.v.Terms {
		if term.Category != "sequence_concept" {
			continue
		}
		for _, form := range term.Forms {
			p.pos = start
			if p.eat(form) {
				choices = append(choices, choice{concept: &termUse{term, p.span(start)}, end: p.pos})
			}
		}
		for _, form := range term.ResultForms {
			p.pos = start
			if !p.eat(form) {
				continue
			}
			key, _ := phraseKey(form)
			// Vocabulary result forms are candidate families, not declarations.
			if index, ok := refs[key]; ok {
				choices[index].ref.expr.referenceTerms = append(choices[index].ref.expr.referenceTerms, term.ID)
			} else {
				refs[key] = len(choices)
				choices = append(choices, choice{ref: rawRef{text: form, origin: p.span(start), expr: &rawSequence{referenceTerms: []string{term.ID}}}, end: p.pos})
			}
		}
	}
	p.pos = start
	if len(choices) == 2 {
		var prep, family *choice
		for i := range choices {
			if choices[i].ref.prepared > 0 {
				prep = &choices[i]
			}
			if choices[i].ref.expr != nil && choices[i].ref.expr.concept == nil && choices[i].ref.expr.rowPosition == nil && !choices[i].ref.expr.construction {
				family = &choices[i]
			}
		}
		if prep != nil && family != nil && prep.end == family.end {
			prep.ref.expr = family.ref.expr
			choices = []choice{*prep}
		}
	}
	if len(choices) != 1 {
		if len(choices) == 0 && rowErr != nil {
			p.err = rowErr
			return rawRef{origin: p.at()}
		}
		if len(choices) == 0 && constructionErr != nil {
			p.err = constructionErr
			return rawRef{origin: p.at()}
		}
		d := &Diagnostic{Category: "reference", Message: "sequence participant needs exactly one admitted input, concept, or result phrase", Reference: p.tokens[start].text, At: p.at()}
		for _, candidate := range choices {
			switch {
			case candidate.ref.expr != nil && candidate.ref.expr.construction:
				d.Candidates = append(d.Candidates, Candidate{ID: "sequence-construction", Declaration: candidate.ref.origin})
			case candidate.ref.expr != nil && candidate.ref.expr.rowPosition != nil:
				d.Candidates = append(d.Candidates, Candidate{ID: "row-selection", Declaration: candidate.ref.origin})
			case candidate.ref.prepared > 0:
				prep := p.preparations[candidate.ref.prepared-1]
				d.Candidates = append(d.Candidates, Candidate{ID: prep.diagnosticID, Declaration: prep.resultOrigin})
			case len(candidate.ref.ids) == 1:
				d.Candidates = append(d.Candidates, Candidate{ID: candidate.ref.ids[0], Declaration: Origin{Kind: "context", Path: "inputs." + candidate.ref.ids[0]}})
			case candidate.ref.scope != "":
				for _, declaration := range p.scoped {
					if declaration.scope == candidate.ref.scope && declaration.form == candidate.ref.text {
						d.Candidates = append(d.Candidates, Candidate{ID: declaration.id, Declaration: declaration.origin})
						break
					}
				}
			case candidate.concept != nil:
				d.Candidates = append(d.Candidates, Candidate{ID: candidate.concept.term.ID, Declaration: vo(candidate.concept.term)})
			}
		}
		if p.err == nil {
			p.err = d
		}
		return rawRef{origin: p.at()}
	}
	c := choices[0]
	p.pos = c.end
	if c.ref.expr != nil && c.ref.expr.rowPosition != nil {
		return c.ref
	}
	if c.concept == nil {
		// A context form may already contain its sequence noun ("the reference
		// sequence") or leave it to the surrounding prose ("the input values").
		// Admit an explicit trailing noun only for a declared sequence input.
		if c.ref.prepared == 0 && len(c.ref.ids) == 1 && p.matches("sequence") {
			for _, in := range p.c.Inputs {
				if in.ID == c.ref.ids[0] && in.Type == "sequence<int64>" {
					p.eat("sequence")
					c.ref.origin = p.span(start)
					break
				}
			}
		}
		return c.ref
	}
	var parameter rawRef
	if c.concept.term.Operation == "parameterized_produce" {
		parameter = p.scalarRef()
		p.need("in")
	}
	source := p.sequenceRef(false)
	return rawRef{text: c.concept.term.Canonical, origin: p.span(start), expr: &rawSequence{concept: c.concept, source: source, parameter: parameter}}
}

type sequenceBinding struct {
	producer *Node
	binder   Binder
}
type visibleSequence struct {
	term string
	ref  Reference
}

// exposeCompletedSequence makes a computed source's completed binding visible
// to later clauses through that concept's declared result forms. It does not
// evaluate, copy, or widen the source expression grammar.
func (r *resolver) exposeCompletedSequence(raw rawRef, ref Reference) {
	if raw.expr != nil && raw.expr.concept != nil {
		r.visibleSequences = append(r.visibleSequences, visibleSequence{raw.expr.concept.term.ID, ref})
	}
}

func (r *resolver) participant(raw rawRef, want string) (Reference, error) {
	if raw.scope != "" {
		ref, ok := r.scopedSequences[raw.scope]
		if !ok {
			return Reference{}, &Diagnostic{Category: "scope", Message: "scoped sequence reference is not available here", Reference: raw.text, At: raw.origin}
		}
		if ref.Type != want {
			return Reference{}, &Diagnostic{Category: "type", Message: "selected " + ref.Type + " scoped result cannot supply " + want, Reference: raw.text, At: raw.origin}
		}
		ref.Origin = raw.origin
		return ref, nil
	}
	if raw.expr == nil {
		if want == "int64" {
			return r.scalar(raw)
		}
		if raw.prepared > 0 {
			return r.preparationReference(raw, want)
		}
		return r.input(raw, want)
	}
	if want != "sequence<int64>" {
		return Reference{}, &Diagnostic{Category: "type", Message: "sequence expression cannot supply " + want, At: raw.origin}
	}
	x := raw.expr
	if x.construction {
		root := &Node{Kind: "value_scope", Type: "sequence<int64>", ID: r.id("constructionScope"), Rule: &Commitment{"copy_on_return", raw.origin}, Origins: []Origin{raw.origin}}
		store, create := r.create("sequence", raw.origin)
		store.Owner = root.ID
		store.Lifetime = Commitment{"private_until_scope_returns", raw.origin}
		items := []*Node{create}
		for _, element := range x.elements {
			outer := r.sequenceBindings
			r.sequenceBindings = nil
			producer, err := r.resolveScalarExpressionWithState(element, nil, nil)
			if err != nil {
				r.sequenceBindings = outer
				return Reference{}, err
			}
			if producer.Type != "int64" {
				r.sequenceBindings = outer
				return Reference{}, &Diagnostic{Category: "type", Message: "sequence construction elements must return int64", At: element.origin}
			}
			producer, err = r.bindSequences(r.sequenceBindings, producer)
			r.sequenceBindings = outer
			if err != nil {
				return Reference{}, err
			}
			binder := Binder{ID: r.id("constructedElement"), Type: "int64", Origin: element.origin}
			value := Reference{ID: binder.ID, Type: "int64", Origin: element.origin}
			appendElement := r.update(store, value, element.origin)
			bound, err := r.consumeResult(producer, binder, appendElement, element.origin)
			if err != nil {
				return Reference{}, err
			}
			items = append(items, bound)
		}
		storeRef := Reference{ID: store.ID, Type: store.Type, Origin: raw.origin}
		items = append(items, &Node{Kind: "return_value", Type: store.Type, Source: &storeRef, Rule: &Commitment{"copy_on_return", raw.origin}, Origins: []Origin{raw.origin}})
		root.Items = items
		binder := Binder{ID: r.id("constructedSequence"), Type: "sequence<int64>", Origin: raw.origin}
		r.sequenceBindings = append(r.sequenceBindings, sequenceBinding{root, binder})
		return Reference{ID: binder.ID, Type: binder.Type, Origin: raw.origin}, nil
	}
	if x.rowPosition != nil {
		source, err := r.input(*x.nestedSource, "sequence<sequence<int64>>")
		if err != nil {
			return Reference{}, err
		}
		position, err := r.resolveScalarExpressionWithState(x.rowPosition, nil, nil)
		if err != nil {
			return Reference{}, err
		}
		if position.Type != "int64" {
			return Reference{}, &Diagnostic{Category: "type", Message: "row-selection position must return int64", At: x.rowPosition.origin}
		}
		producer := &Node{Kind: "row_read", Type: "sequence<int64>", ID: r.id("rowRead"), Source: &source, Items: []*Node{position}, Rule: &Commitment{"zero_based_checked_row_selection", raw.origin}, Origins: []Origin{raw.origin}}
		binder := Binder{ID: r.id("rowResult"), Type: "sequence<int64>", Origin: raw.origin}
		r.sequenceBindings = append(r.sequenceBindings, sequenceBinding{producer, binder})
		return Reference{ID: binder.ID, Type: binder.Type, Origin: raw.origin}, nil
	}
	if x.concept == nil {
		candidates := []Reference{}
		declarations := []Candidate{}
		if raw.prepared > 0 {
			prepared, declaration, err := r.preparedDeclaration(raw)
			if err != nil {
				return Reference{}, err
			}
			candidates = append(candidates, prepared)
			declarations = append(declarations, declaration)
		}
		for _, visible := range r.visibleSequences {
			for _, term := range x.referenceTerms {
				if visible.term == term {
					candidates = append(candidates, visible.ref)
					declarations = append(declarations, Candidate{visible.ref.ID, visible.ref.Origin})
					break
				}
			}
		}
		if len(candidates) != 1 {
			d := &Diagnostic{Category: "reference", Message: "result reference requires exactly one visible result admitted by its concept", Reference: raw.text, At: raw.origin}
			d.Candidates = append(d.Candidates, declarations...)
			return Reference{}, d
		}
		ref := candidates[0]
		if ref.Type != want {
			return Reference{}, &Diagnostic{Category: "type", Message: "selected " + ref.Type + " result cannot supply " + want, Reference: raw.text, At: raw.origin, Candidates: declarations}
		}
		ref.Via = append(append([]Origin{}, ref.Via...), ref.Origin)
		ref.Origin = raw.origin
		return ref, nil
	}
	actuals := map[string]Reference{}
	if x.concept.term.Operation == "parameterized_produce" {
		parameter, err := r.scalar(x.parameter)
		if err != nil {
			return Reference{}, err
		}
		actuals["parameter"] = parameter
	}
	_, sourceType, _, parameterized := parameterizedSequenceParticipants(x.concept.term)
	if !parameterized {
		sourceType = "sequence<int64>"
	}
	src, err := r.participant(x.source, sourceType)
	if err != nil {
		return Reference{}, err
	}
	actuals["source"] = src
	producer, err := r.instantiate(*x.concept.term.Realization, actuals, x.concept.origin)
	if err != nil {
		return Reference{}, err
	}
	producer.Origins = append(producer.Origins, vo(x.concept.term))
	binder := Binder{ID: r.id("result"), Type: "sequence<int64>", Origin: raw.origin}
	r.sequenceBindings = append(r.sequenceBindings, sequenceBinding{producer, binder})
	return Reference{ID: binder.ID, Type: binder.Type, Origin: raw.origin, Via: []Origin{vo(x.concept.term)}}, nil
}

// Bind from the inside out so that evaluation runs sources before their users.
// No runtime cache or second evaluation is introduced for reference reuse.
func (r *resolver) bindSequences(bindings []sequenceBinding, consumer *Node) (*Node, error) {
	var err error
	for i := len(bindings) - 1; i >= 0; i-- {
		b := bindings[i]
		consumer, err = r.consumeResult(b.producer, b.binder, consumer, b.binder.Origin)
		if err != nil {
			return nil, err
		}
	}
	return consumer, nil
}

// consumeSequenceAtScalar completes every producer introduced while resolving
// one sequence expression immediately around its scalar consumer. Existing
// references introduce no bindings and therefore retain their historical node
// shape and execution cost. The callback is told whether production is local so
// an earlier scalar operand can be completed outside that production boundary.
func (r *resolver) consumeSequenceAtScalar(raw rawRef, consumer func(Reference, bool) (*Node, error)) (*Node, error) {
	outer := r.sequenceBindings
	r.sequenceBindings = nil
	defer func() { r.sequenceBindings = outer }()

	source, err := r.participant(raw, "sequence<int64>")
	if err != nil {
		return nil, err
	}
	local := r.sequenceBindings
	node, err := consumer(source, len(local) != 0)
	if err != nil {
		return nil, err
	}
	return r.bindSequences(local, node)
}
func (r *resolver) finishSequenceActivity(seq *Node, start int) error {
	if len(r.sequenceBindings) == 0 {
		return nil
	}
	activity := unit("sequence", seq.Origins[0])
	phase := r.defaultChoice("phase_order")
	activity.Rule = &phase
	activity.Items = append([]*Node{}, seq.Items[start:]...)
	bound, err := r.bindSequences(r.sequenceBindings, activity)
	if err != nil {
		return err
	}
	r.sequenceBindings = nil
	seq.Items = append(seq.Items[:start], bound)
	return nil
}
