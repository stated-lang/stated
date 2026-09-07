package engineering

// rawScalar is the deliberately bounded value-result grammar used by ordinary
// definition returns and integer collection transformations. Its only compound
// value is pair<int64,int64>.
type rawScalar struct {
	origin      Origin
	ref         *rawRef
	sequence    *rawRef
	observation string
	state       bool
	literal     *int64
	concept     *termUse
	operand     *rawScalar
	left        *rawScalar
	right       *rawScalar
	pair        bool
	project     string
	arithmetic  string
}

func unaryIntegerParticipant(t Term) (string, bool) {
	if t.Category != "integer_concept" || len(t.Participants) != 2 {
		return "", false
	}
	var input string
	for _, p := range t.Participants {
		if p.Name == "result" {
			if p.Type != "int64" {
				return "", false
			}
		} else if p.Type == "int64" && input == "" {
			input = p.Name
		} else {
			return "", false
		}
	}
	return input, input != ""
}

// sequenceIntegerParticipant recognizes the historical integer concept used
// by explicit preparations and inline comparison operands. It is intentionally
// called only after lexical declaration ambiguity has been resolved.
func sequenceIntegerParticipant(t Term) (string, bool) {
	if t.Category != "integer_concept" || t.Operation != "produce" || len(t.Participants) != 2 {
		return "", false
	}
	roles := map[string]string{}
	for _, participant := range t.Participants {
		if _, duplicate := roles[participant.Name]; duplicate {
			return "", false
		}
		roles[participant.Name] = participant.Type
	}
	if roles["source"] != "sequence<int64>" || roles["result"] != "int64" {
		return "", false
	}
	return "source", true
}

// parameterizedIntegerParticipants recognizes the bounded scalar concept
// frame added at checkpoint 33. Semantic role names, rather than phrase text,
// declaration order, definition identity, or formal names, select arguments.
func parameterizedIntegerParticipants(t Term) (string, string, bool) {
	if t.Category != "integer_concept" || t.Operation != "parameterized_produce" || len(t.Participants) != 3 {
		return "", "", false
	}
	roles := map[string]string{}
	for _, participant := range t.Participants {
		if _, duplicate := roles[participant.Name]; duplicate {
			return "", "", false
		}
		roles[participant.Name] = participant.Type
	}
	if roles["parameter"] != "int64" || roles["source"] != "sequence<int64>" || roles["result"] != "int64" {
		return "", "", false
	}
	return "parameter", "source", true
}

// externallyParameterizedIntegerParticipants is the one bounded extension of
// the tabulation recurrence frame. It adds a distinct read-only problem input;
// semantic role names, not declaration order or phrase spelling, map values.
func externallyParameterizedIntegerParticipants(t Term) (string, string, string, bool) {
	if t.Category != "integer_concept" || t.Operation != "parameterized_produce" || len(t.Participants) != 4 {
		return "", "", "", false
	}
	roles := map[string]string{}
	for _, participant := range t.Participants {
		if _, duplicate := roles[participant.Name]; duplicate {
			return "", "", "", false
		}
		roles[participant.Name] = participant.Type
	}
	if roles["parameter"] != "int64" || roles["source"] != "sequence<int64>" || roles["input"] != "sequence<int64>" || roles["result"] != "int64" {
		return "", "", "", false
	}
	return "parameter", "source", "input", true
}

// stateTransitionParticipant recognizes the two bounded unary state -> state
// frames.
// The role name is metadata, not vocabulary spelling or an assumed formal ID.
func stateTransitionParticipant(t Term) (string, string, bool) {
	if t.Category != "integer_concept" || t.Operation != "produce" || len(t.Participants) != 2 {
		return "", "", false
	}
	var role, typ string
	for _, p := range t.Participants {
		if p.Name == "result" {
			typ = p.Type
		} else if role == "" {
			role = p.Name
		} else {
			return "", "", false
		}
	}
	if role == "" || (typ != "int64" && typ != "pair<int64,int64>") {
		return "", "", false
	}
	for _, p := range t.Participants {
		if p.Name == role && p.Type == typ {
			return role, typ, true
		}
	}
	return "", "", false
}

// sequenceStateTransitionParticipants recognizes the two bounded explicit-data
// repetition frames: supported state plus a read-only sequence<int64> produces
// the same state type. The semantic role names are fixed; participant order,
// definition identity, formal names, and realization binding order are not.
func sequenceStateTransitionParticipants(t Term) (string, string, string, bool) {
	if t.Category != "integer_concept" || t.Operation != "produce" || len(t.Participants) != 3 {
		return "", "", "", false
	}
	roles := map[string]string{}
	for _, p := range t.Participants {
		if _, duplicate := roles[p.Name]; duplicate {
			return "", "", "", false
		}
		roles[p.Name] = p.Type
	}
	state := roles["state"]
	if (state != "int64" && state != "pair<int64,int64>") || roles["source"] != "sequence<int64>" || roles["result"] != state {
		return "", "", "", false
	}
	return "state", "source", state, true
}

// parameterizedSequenceStateTransitionParticipants recognizes the single
// checkpoint-30 extension to repetition: an existing state and read-only
// sequence plus one fixed int64 parameter produce the same state type. Roles
// are semantic metadata and therefore independent of declaration order.
func parameterizedSequenceStateTransitionParticipants(t Term) (string, string, string, string, bool) {
	if t.Category != "integer_concept" || t.Operation != "produce" || len(t.Participants) != 4 {
		return "", "", "", "", false
	}
	roles := map[string]string{}
	for _, p := range t.Participants {
		if _, duplicate := roles[p.Name]; duplicate {
			return "", "", "", "", false
		}
		roles[p.Name] = p.Type
	}
	state := roles["state"]
	if state != "pair<int64,int64>" || roles["source"] != "sequence<int64>" || roles["parameter"] != "int64" || roles["result"] != state {
		return "", "", "", "", false
	}
	return "state", "source", "parameter", state, true
}

// binaryIntegerParticipants recognizes exactly the bounded accumulation frame.
// Names are semantic roles, so metadata order cannot alter argument mapping.
func binaryIntegerParticipants(t Term) (map[string]string, bool) {
	roles, typ, ok := accumulationUpdateParticipants(t)
	return roles, ok && typ == "int64"
}

func accumulationUpdateParticipants(t Term) (map[string]string, string, bool) {
	if t.Category != "integer_concept" || t.Operation != "produce" || len(t.Participants) != 3 {
		return nil, "", false
	}
	seen := map[string]string{}
	for _, p := range t.Participants {
		seen[p.Name] = p.Type
	}
	state := seen["accumulated"]
	if (state != "int64" && state != "pair<int64,int64>") || seen["current"] != "int64" || seen["result"] != state {
		return nil, "", false
	}
	return map[string]string{"accumulated": "accumulated", "current": "current"}, state, true
}

func (p *parser) scalarExpression(current bool) *rawScalar {
	return p.scalarExpressionInScope(current, false)
}

// accumulationObservation reuses the bounded scalar grammar with one extra
// structural declaration: the private state of the enclosing accumulation.
func (p *parser) accumulationObservation() *rawScalar {
	return p.scalarExpressionInScope(false, true)
}

func (p *parser) accumulationObservationStart() bool {
	if p.matches("the value at position") || p.matches("the length of") || p.matches("the") || p.matches("one") || len(p.scalarChoices(p.pos)) != 0 {
		return true
	}
	start := p.pos
	defer func() { p.pos = start }()
	for _, term := range p.v.Terms {
		if term.Category != "integer_concept" {
			continue
		}
		for _, form := range term.Forms {
			p.pos = start
			if p.eat(form) {
				return true
			}
		}
	}
	return false
}

func (p *parser) scalarExpressionInScope(current, accumulated bool) *rawScalar {
	start := p.pos
	if p.eat("the length of") {
		sequence := p.sequenceRef(false)
		return &rawScalar{origin: p.span(start), sequence: &sequence, observation: "length"}
	}
	if p.eat("the value at position") {
		position := p.scalarExpressionInScope(current, accumulated)
		p.need("in")
		sequence := p.sequenceRef(false)
		return &rawScalar{origin: p.span(start), operand: position, sequence: &sequence, observation: "indexed_read"}
	}
	if p.eat("the pair consisting of") {
		first := p.scalarExpressionInScope(current, accumulated)
		p.need("and")
		second := p.scalarExpressionInScope(current, accumulated)
		return &rawScalar{origin: p.span(start), left: first, right: second, pair: true}
	}
	if p.eat("the first component of") {
		return &rawScalar{origin: p.span(start), operand: p.scalarExpressionInScope(current, accumulated), project: "first"}
	}
	if p.eat("the second component of") {
		return &rawScalar{origin: p.span(start), operand: p.scalarExpressionInScope(current, accumulated), project: "second"}
	}
	if p.eat("one") {
		one := int64(1)
		return &rawScalar{origin: p.span(start), literal: &one}
	}
	if p.eat("the sum of") {
		left := p.scalarExpressionInScope(current, accumulated)
		p.need("and")
		right := p.scalarExpressionInScope(current, accumulated)
		p.need("using checked addition")
		return &rawScalar{origin: p.span(start), left: left, right: right, arithmetic: "addition"}
	}
	if p.eat("the difference of") {
		left := p.scalarExpressionInScope(current, accumulated)
		p.need("and")
		right := p.scalarExpressionInScope(current, accumulated)
		p.need("using checked subtraction")
		return &rawScalar{origin: p.span(start), left: left, right: right, arithmetic: "subtraction"}
	}
	if p.eat("the quotient of") {
		left := p.scalarExpressionInScope(current, accumulated)
		p.need("and")
		right := p.scalarExpressionInScope(current, accumulated)
		p.need("using checked division")
		return &rawScalar{origin: p.span(start), left: left, right: right, arithmetic: "division"}
	}
	type choice struct {
		ref     *rawRef
		concept *termUse
		state   bool
		end     int
	}
	var choices []choice
	if accumulated {
		p.pos = start
		if p.eat("the accumulated value") {
			choices = append(choices, choice{state: true, end: p.pos})
		}
	}
	if current {
		p.pos = start
		if p.eat("that value") {
			r := rawRef{text: "that value", origin: p.span(start), occurrence: true}
			choices = append(choices, choice{ref: &r, end: p.pos})
		}
	}
	for _, s := range p.scalarChoices(start) {
		r := s.ref
		choices = append(choices, choice{ref: &r, end: s.end})
	}
	for _, match := range p.lexicalTermMatches(start, categoryEligible("integer_concept")) {
		p.pos = match.end
		choices = append(choices, choice{concept: &termUse{term: match.term, origin: p.span(start)}, end: match.end})
	}
	p.pos = start
	if len(choices) != 1 {
		d := &Diagnostic{Category: "reference", Message: "scalar expression needs exactly one visible declaration or unary integer concept", Reference: p.tokens[start].text, At: p.at()}
		for _, choice := range choices {
			switch {
			case choice.ref != nil && choice.ref.prepared > 0:
				prep := p.preparations[choice.ref.prepared-1]
				d.Candidates = append(d.Candidates, Candidate{ID: prep.diagnosticID, Declaration: prep.resultOrigin})
			case choice.ref != nil && len(choice.ref.ids) == 1:
				d.Candidates = append(d.Candidates, Candidate{ID: choice.ref.ids[0], Declaration: Origin{Kind: "context", Path: "inputs." + choice.ref.ids[0]}})
			case choice.concept != nil:
				d.Candidates = append(d.Candidates, Candidate{ID: choice.concept.term.ID, Declaration: vo(choice.concept.term)})
			}
		}
		if p.err == nil {
			p.err = d
		}
		return &rawScalar{origin: p.at()}
	}
	c := choices[0]
	p.pos = c.end
	if c.state {
		return &rawScalar{origin: p.span(start), state: true}
	}
	if c.ref != nil {
		return &rawScalar{origin: p.span(start), ref: c.ref}
	}
	if _, _, parameterized := parameterizedIntegerParticipants(c.concept.term); parameterized {
		parameter := p.scalarExpressionInScope(current, accumulated)
		p.need("in")
		sequence := p.sequenceRef(false)
		return &rawScalar{origin: p.span(start), concept: c.concept, operand: parameter, sequence: &sequence}
	}
	return &rawScalar{origin: p.span(start), concept: c.concept, operand: p.scalarExpressionInScope(current, accumulated)}
}

// Integer expressions are admitted only in retention/inclusion comparison
// operands. Other scalar positions retain their existing reference-only grammar.
type rawInteger struct {
	concept termUse
	source  rawRef
}

type scalarChoice struct {
	ref rawRef
	end int
}

func (p *parser) scalarChoices(start int) []scalarChoice {
	choices := []scalarChoice{}
	for _, in := range p.c.Inputs {
		for _, form := range in.Forms {
			p.pos = start
			if p.eat(form) {
				choices = append(choices, scalarChoice{rawRef{text: form, origin: p.span(start), ids: []string{in.ID}}, p.pos})
			}
		}
	}
	for i, prep := range p.preparations {
		for _, form := range prep.resultForms {
			p.pos = start
			if p.eat(form) {
				choices = append(choices, scalarChoice{rawRef{text: form, origin: p.span(start), prepared: i + 1}, p.pos})
			}
		}
	}
	p.pos = start
	return choices
}

func (p *parser) scalarRef() rawRef {
	if p.err != nil {
		return rawRef{origin: p.at()}
	}
	start := p.pos
	choices := p.scalarChoices(start)
	if len(choices) != 1 {
		p.scalarReferenceError(start, choices)
		return rawRef{origin: p.at()}
	}
	p.pos = choices[0].end
	return choices[0].ref
}

func (p *parser) scalarReferenceError(start int, choices []scalarChoice) {
	d := &Diagnostic{Category: "reference", Message: "scalar reference needs exactly one visible declaration", Reference: p.tokens[start].text, At: p.at()}
	for _, choice := range choices {
		if choice.ref.prepared > 0 {
			prep := p.preparations[choice.ref.prepared-1]
			d.Candidates = append(d.Candidates, Candidate{ID: prep.diagnosticID, Declaration: prep.resultOrigin})
		} else if len(choice.ref.ids) == 1 {
			d.Candidates = append(d.Candidates, Candidate{ID: choice.ref.ids[0], Declaration: Origin{Kind: "context", Path: "inputs." + choice.ref.ids[0]}})
		}
	}
	if p.err == nil {
		p.err = d
	}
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
	// Scalar declarations share parsing across all int64 participant positions.
	// This existing position additionally admits computed integer concepts.
	for _, scalar := range p.scalarChoices(start) {
		choices = append(choices, choice{ref: scalar.ref, end: scalar.end})
	}
	for _, match := range p.lexicalTermMatches(start, categoryEligible("integer_concept")) {
		p.pos = match.end
		choices = append(choices, choice{concept: &termUse{term: match.term, origin: p.span(start)}, end: match.end})
	}
	p.pos = start
	if len(choices) != 1 {
		d := &Diagnostic{Category: "reference", Message: "integer operand needs exactly one visible declaration or integer concept phrase", Reference: p.tokens[start].text, At: p.at()}
		for _, c := range choices {
			if c.ref.prepared > 0 {
				prep := p.preparations[c.ref.prepared-1]
				d.Candidates = append(d.Candidates, Candidate{ID: prep.diagnosticID, Declaration: prep.resultOrigin})
			} else if len(c.ref.ids) == 1 {
				d.Candidates = append(d.Candidates, Candidate{ID: c.ref.ids[0], Declaration: Origin{Kind: "context", Path: "inputs." + c.ref.ids[0]}})
			} else if c.concept != nil {
				d.Candidates = append(d.Candidates, Candidate{ID: c.concept.term.ID, Declaration: vo(c.concept.term)})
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
	if atom.ref.integer == nil {
		right, err := r.scalar(atom.ref)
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
	sourceRole, compatible := sequenceIntegerParticipant(expression.concept.term)
	if !compatible || expression.concept.term.Realization == nil {
		return nil, &Diagnostic{Category: "type", Message: "integer comparison operand requires a sequence-consuming integer concept", At: expression.concept.origin}
	}
	source, err := r.participant(expression.source, "sequence<int64>")
	if err != nil {
		return nil, err
	}
	producer, err := r.instantiate(*expression.concept.term.Realization, map[string]Reference{sourceRole: source}, expression.concept.origin)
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
