package engineering

// Integer expressions are admitted only in retention/inclusion comparison
// operands. Other scalar positions retain their existing reference-only grammar.
type rawInteger struct {
	concept termUse
	source  rawRef
}

func (p *parser) integerRef() rawRef {
	if p.err != nil {
		return rawRef{origin: p.at()}
	}
	start := p.pos
	type choice struct {
		ref     rawRef
		concept *termUse
		end     int
	}
	choices := []choice{}
	// Collect all admitted matches before selecting. Type never breaks ambiguity.
	for _, in := range p.c.Inputs {
		for _, form := range in.Forms {
			p.pos = start
			if p.eat(form) {
				choices = append(choices, choice{ref: rawRef{text: form, origin: p.span(start), ids: []string{in.ID}}, end: p.pos})
			}
		}
	}
	for _, term := range p.v.Terms {
		if term.Category != "integer_concept" {
			continue
		}
		for _, form := range term.Forms {
			p.pos = start
			if p.eat(form) {
				choices = append(choices, choice{concept: &termUse{term: term, origin: p.span(start)}, end: p.pos})
			}
		}
	}
	// Only completed, preceding preparations are visible. Each result form is a
	// declaration, and all matching declarations participate in ambiguity.
	for i, prep := range p.preparations {
		for _, form := range prep.expression.concept.term.ResultForms {
			p.pos = start
			if p.eat(form) {
				choices = append(choices, choice{ref: rawRef{text: form, origin: p.span(start), prepared: i + 1}, end: p.pos})
			}
		}
	}
	p.pos = start
	if len(choices) != 1 {
		d := &Diagnostic{Category: "reference", Message: "integer operand needs exactly one visible declaration or integer concept phrase", Reference: p.tokens[start].text, At: p.at()}
		for _, c := range choices {
			if c.ref.prepared > 0 {
				prep := p.preparations[c.ref.prepared-1]
				d.Candidates = append(d.Candidates, Candidate{ID: prep.expression.concept.term.ID, Declaration: prep.resultOrigin})
			} else if len(c.ref.ids) == 1 {
				d.Candidates = append(d.Candidates, Candidate{ID: c.ref.ids[0], Declaration: Origin{Kind: "context", Path: "inputs." + c.ref.ids[0]}})
			}
		}
		if p.err == nil {
			p.err = d
		}
		return rawRef{origin: p.at()}
	}
	selected := choices[0]
	p.pos = selected.end
	if selected.concept == nil {
		return selected.ref
	}
	source := p.sequenceRef(false)
	return rawRef{text: selected.concept.term.Canonical, origin: p.span(start), integer: &rawInteger{concept: *selected.concept, source: source}}
}

func (r *resolver) conditionComparison(atom *rawTest, value Reference) (*Node, error) {
	compare := func(right Reference) *Node {
		return &Node{Kind: atom.term.Operation, Type: "boolean", Left: &value, Right: &right, Rule: &Commitment{"exact_int64", vo(atom.term)}, Origins: []Origin{atom.origin, vo(atom.term)}}
	}
	if atom.ref.prepared > 0 {
		if atom.ref.prepared > len(r.prepared) {
			return nil, &Diagnostic{Category: "scope", Message: "prepared integer result is not visible", Reference: atom.ref.text, At: atom.ref.origin}
		}
		right := r.prepared[atom.ref.prepared-1].reference
		right.Origin = atom.ref.origin
		return compare(right), nil
	}
	if atom.ref.integer == nil {
		right, err := r.input(atom.ref, "int64")
		if err != nil {
			return nil, err
		}
		return compare(right), nil
	}
	// The semantic consumer here is this comparison, not its surrounding traversal.
	// Isolate nested sequence bindings and restore pending outer producers even on
	// failure. IDs still come from the same resolver; nothing is cached or hoisted.
	outerBindings := r.sequenceBindings
	r.sequenceBindings = nil
	defer func() { r.sequenceBindings = outerBindings }()
	expression := atom.ref.integer
	source, err := r.participant(expression.source, "sequence<int64>")
	if err != nil {
		return nil, err
	}
	producer, err := r.instantiate(*expression.concept.term.Realization, map[string]Reference{"source": source}, expression.concept.origin)
	if err != nil {
		return nil, err
	}
	producer.Origins = append(producer.Origins, vo(expression.concept.term))
	binder := Binder{ID: r.id("integerResult"), Type: "int64", Origin: atom.ref.origin}
	right := Reference{ID: binder.ID, Type: binder.Type, Origin: atom.ref.origin, Via: []Origin{vo(expression.concept.term)}}
	comparison, err := r.consumeResult(producer, binder, compare(right), atom.ref.origin)
	if err != nil {
		return nil, err
	}
	return r.bindSequences(r.sequenceBindings, comparison)
}
