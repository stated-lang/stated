package engineering

import (
	"strconv"
	"strings"
)

type token struct {
	text string
	span Span
}

func lex(s string) ([]token, error) {
	out := []token{}
	line, col := 1, 1
	for i := 0; i < len(s); {
		if s[i] == ' ' || s[i] == '\t' || s[i] == '\r' || s[i] == '\n' {
			if s[i] == '\n' {
				line++
				col = 1
			} else {
				col++
			}
			i++
			continue
		}
		start := i
		at := Span{Start: i, Line: line, Column: col}
		if s[i] >= 'A' && s[i] <= 'Z' || s[i] >= 'a' && s[i] <= 'z' {
			for i < len(s) && (s[i] >= 'A' && s[i] <= 'Z' || s[i] >= 'a' && s[i] <= 'z' || s[i] == '-' && i+1 < len(s) && (s[i+1] >= 'A' && s[i+1] <= 'Z' || s[i+1] >= 'a' && s[i+1] <= 'z')) {
				i++
			}
		} else if strings.ContainsRune(".,;'", rune(s[i])) {
			i++
		} else {
			at.End = i + 1
			return nil, &Diagnostic{Category: "syntax", Message: "unsupported character", At: Origin{Kind: "source", Span: &at}}
		}
		col += i - start
		at.End = i
		out = append(out, token{strings.ToLower(s[start:i]), at})
	}
	out = append(out, token{"<eof>", Span{len(s), len(s), line, col}})
	return out, nil
}

type termUse struct {
	term   Term
	origin Origin
}

// lexicalTermMatch is deliberately signature-blind. A construction first
// chooses the grammatical categories admitted at its current position, then
// collects every declaration whose phrase matches. Only a unique declaration
// may proceed to construction-specific signature validation.
//
// Forms are aliases of one declaration, not separate declarations. Preserve
// the vocabulary's established form order when aliases of the same declaration
// overlap, while never using declaration order or match length to choose among
// distinct declarations.
type lexicalTermMatch struct {
	term Term
	end  int
}

func (p *parser) lexicalTermMatches(start int, eligible func(Term) bool) []lexicalTermMatch {
	matches := []lexicalTermMatch{}
	for _, term := range p.v.Terms {
		if !eligible(term) {
			continue
		}
		for _, form := range term.Forms {
			p.pos = start
			if p.eat(form) {
				matches = append(matches, lexicalTermMatch{term: term, end: p.pos})
				break
			}
		}
	}
	p.pos = start
	return matches
}

func categoryEligible(category string) func(Term) bool {
	return func(term Term) bool { return term.Category == category }
}

type rawRef struct {
	integer    *rawInteger
	prepared   int
	expr       *rawSequence
	occurrence bool
	text       string
	origin     Origin
	ids        []string
	storeKind  string
	scope      string
}

func (d *rawDocument) scalarReturnOrigin() (Origin, bool) {
	if d == nil {
		return Origin{}, false
	}
	if d.scalarReturn != nil {
		return d.origin, true
	}
	if d.conditional != nil {
		if origin, ok := d.conditional.thenDoc.scalarReturnOrigin(); ok {
			return origin, true
		}
		return d.conditional.elseDoc.scalarReturnOrigin()
	}
	return Origin{}, false
}

type rawTest struct {
	kind   string
	origin Origin
	term   Term
	ref    rawRef
	lookup *termUse
}
type rawCondition struct {
	origin      Origin
	atoms       []*rawTest
	kind        string
	comparisons []rawComparison
	connectors  []coordinationConnector
}

type rawComparison struct {
	origin      Origin
	relation    Term
	left, right *rawScalar
}

type rawActivity struct {
	condition   *rawCondition
	kind        string
	link        *Origin
	origin      Origin
	term        Term
	source      rawRef
	order       *Origin
	current     Origin
	first       Origin
	later       Origin
	storage     *termUse
	test        *rawTest
	stop        *Origin
	stopKind    string
	update      *Origin
	updateValue rawRef
	updateStore rawRef
	transform   *rawScalar
}
type rawDocument struct {
	preparations []rawPreparation
	prepBase     int
	conditional  *rawChoice
	aggregation  *termUse
	production   *termUse
	retention    *termUse
	scalarReturn *rawScalar
	accumulation *rawAccumulation
	repetition   *rawRepetition
	worklist     *rawWorklist
	tabulation   *rawTabulation
	outcome      Term
	origin       Origin
	inputs       []rawRef
	activities   []*rawActivity
}

// rawTabulation records only the general append-only relationship. The
// recurrence term supplies behavior through its ordinary definition; its
// vocabulary identity is never interpreted by the resolver or evaluator.
type rawTabulation struct {
	seeds            rawRef
	length           rawRef
	recurrence       termUse
	external         *rawRef
	finalObservation *rawScalar
	tableDeclaration Origin
	origin           Origin
}

// rawWorklist retains the grammatical relationships needed by lowering. In
// particular, the expansion parameter is structural and is never rediscovered from
// the authored spelling "that value".
type rawWorklist struct {
	seeds, expansionSource rawRef
	policy                 string
	expansion              termUse
	admission              *rawTest
	stopping               *rawTest
	origin                 Origin
}

// rawRepetition is the source form for a state-driven transition. Unlike
// accumulation it has no occurrence source: the returned state supplies the
// next transition input. The optional explicit source is a fixed read-only
// participant of the bounded sequence transition frame. The optional fixed
// parameter belongs only to the bounded parameterized pair-state frame.
type rawRepetition struct {
	initial           *rawScalar
	transition        termUse
	sequence          *rawRef
	parameter         *rawRef
	stop              *rawAccumulationStop
	guard             *rawRepetitionGuard
	prefix            bool
	finalObservation  *rawScalar
	prefixObservation *rawScalar
}

// rawRepetitionGuard is the pre-update control policy. Unlike the historical
// post-update stop, both sides admit the existing bounded scalar grammar.
type rawRepetitionGuard struct {
	origin      Origin
	left, right *rawScalar
	relation    termUse
}

// rawAccumulation is the data-driven sequential state-transition form. Its
// update is an ordinary binary integer concept; prefix only selects publication.
type rawAccumulation struct {
	source            rawRef
	initial           *rawScalar
	update            termUse
	stop              *rawAccumulationStop
	prefix            bool
	finalObservation  *rawScalar
	prefixObservation *rawScalar
}

// rawAccumulationStop keeps the accumulator operand structural. It is never
// rediscovered later from its source spelling.
type rawAccumulationStop struct {
	origin   Origin
	left     *rawScalar
	relation termUse
	limit    rawRef
}
type rawChoice struct {
	origin    Origin
	condition *rawCondition
	thenDoc   *rawDocument
	elseDoc   *rawDocument
}
type parser struct {
	tokens       []token
	pos          int
	v            Vocabulary
	c            Context
	err          error
	preparations []rawPreparation
	boundary     string
	choiceDepth  int
	scoped       []scopedSequenceDeclaration
}

// scopedSequenceDeclaration is a construction-owned lexical declaration. It
// participates in ordinary sequence-reference ambiguity but is neither a
// context input nor globally visible vocabulary.
type scopedSequenceDeclaration struct {
	id, form, scope string
	origin          Origin
}

type rawPreparation struct {
	expression   rawRef
	scalar       *rawScalar
	resultType   string
	resultForms  []string
	term         Term
	origin       Origin
	resultOrigin Origin
	diagnosticID string
}

func distinctForms(groups ...[]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, group := range groups {
		for _, form := range group {
			key, _ := phraseKey(form)
			if !seen[key] {
				seen[key] = true
				out = append(out, form)
			}
		}
	}
	return out
}

func distinctCandidates(candidates []Candidate) []Candidate {
	seen := map[string]bool{}
	out := []Candidate{}
	for _, candidate := range candidates {
		key := candidate.ID + "\x00" + candidate.Declaration.Kind + "\x00" + candidate.Declaration.Path
		if !seen[key] {
			seen[key] = true
			out = append(out, candidate)
		}
	}
	return out
}

// preparationExpression preserves the existing concept-specific preparation
// forms and additionally admits the bounded scalar-expression grammar. Scalar
// preparations export a generic vocabulary-declared form, plus any forms of a
// top-level concept; sequence preparations retain only their concept forms.
func (p *parser) preparationExpression() rawPreparation {
	start := p.pos
	// Construction preparation has one deliberately bounded public result form.
	// Parsing still goes through sequenceRef so matching context, concept, and
	// result-reference declarations compete before any type is considered.
	if p.matches("an empty sequence") || p.matches("the sequence consisting of") {
		ref := p.sequenceRef(false)
		if p.err != nil {
			return rawPreparation{}
		}
		if ref.expr == nil || !ref.expr.construction {
			p.fail("type", "constructed-sequence preparation requires a sequence construction", ref.text, ref.origin)
			return rawPreparation{}
		}
		return rawPreparation{expression: ref, resultType: "sequence<int64>", resultForms: []string{"that constructed sequence"}, resultOrigin: ref.origin}
	}
	choices := p.lexicalTermMatches(start, func(term Term) bool {
		return term.Category == "sequence_concept" || term.Category == "integer_concept"
	})
	// Probe the scalar interpretation independently of concept discovery. Before
	// checkpoint 29, any concept-shaped prefix prevented scalar candidate
	// collection, so a valid overlap was silently resolved by parser priority.
	// Only complete preparation expressions (immediately followed by the authored
	// sentence delimiter) participate in this cross-grammar ambiguity check.
	if len(choices) > 0 && len(p.v.ScalarPreparationForms) > 0 {
		probe := *p
		probe.pos, probe.err = start, nil
		scalar := probe.scalarExpression(false)
		scalarCandidates := []Candidate{}
		scalarComplete := probe.err == nil && probe.matches(".")
		if scalarComplete {
			switch {
			case scalar.ref != nil && scalar.ref.prepared > 0:
				prepared := p.preparations[scalar.ref.prepared-1]
				scalarCandidates = append(scalarCandidates, Candidate{ID: prepared.diagnosticID, Declaration: prepared.resultOrigin})
			case scalar.ref != nil && len(scalar.ref.ids) == 1:
				scalarCandidates = append(scalarCandidates, Candidate{ID: scalar.ref.ids[0], Declaration: Origin{Kind: "context", Path: "inputs." + scalar.ref.ids[0]}})
			case scalar.concept != nil:
				scalarCandidates = append(scalarCandidates, Candidate{ID: scalar.concept.term.ID, Declaration: vo(scalar.concept.term)})
			default:
				scalarCandidates = append(scalarCandidates, Candidate{ID: "scalar-expression", Declaration: scalar.origin})
			}
		} else if diagnostic, ok := probe.err.(*Diagnostic); ok && diagnostic.Category == "reference" {
			// A family-local ambiguity is still evidence that the scalar grammar
			// has candidates. Retain only declarations whose matched phrase forms
			// a complete preparation expression at this boundary.
			for _, candidate := range p.scalarChoices(start) {
				q := *p
				q.pos, q.err = candidate.end, nil
				if q.matches(".") {
					scalarComplete = true
					if candidate.ref.prepared > 0 {
						prepared := p.preparations[candidate.ref.prepared-1]
						scalarCandidates = append(scalarCandidates, Candidate{ID: prepared.diagnosticID, Declaration: prepared.resultOrigin})
					} else if len(candidate.ref.ids) == 1 {
						scalarCandidates = append(scalarCandidates, Candidate{ID: candidate.ref.ids[0], Declaration: Origin{Kind: "context", Path: "inputs." + candidate.ref.ids[0]}})
					}
				}
			}
			// Integer-concept ambiguity is declaration ambiguity before any
			// operand type is known. A concept-specific preparation candidate
			// proves this phrase reaches the preparation boundary; retain the
			// scalar grammar's competing concept declarations as well.
			if len(diagnostic.Candidates) > 1 {
				scalarComplete = true
				scalarCandidates = append(scalarCandidates, diagnostic.Candidates...)
			}
		}
		if scalarComplete {
			conceptCandidates := []Candidate{}
			for _, candidate := range choices {
				q := *p
				q.pos, q.err = candidate.end, nil
				if candidate.term.Category == "integer_concept" {
					q.sequenceRef(false)
				} else {
					if candidate.term.Operation == "parameterized_produce" {
						q.scalarRef()
						q.need("in")
					}
					q.sequenceRef(false)
				}
				if q.err == nil && q.matches(".") {
					conceptCandidates = append(conceptCandidates, Candidate{ID: candidate.term.ID, Declaration: vo(candidate.term)})
				}
			}
			candidates := distinctCandidates(append(conceptCandidates, scalarCandidates...))
			if len(candidates) > 1 {
				d := &Diagnostic{Category: "reference", Message: "preparation is ambiguous between scalar and concept interpretations", Reference: p.tokens[start].text, At: p.at(), Candidates: candidates}
				p.err = d
				return rawPreparation{}
			}
		}
	}
	p.pos = start
	if len(choices) == 0 {
		p.pos = start
		expression := p.scalarExpression(false)
		if len(p.v.ScalarPreparationForms) == 0 {
			p.fail("metadata", "scalar preparation requires exactly one vocabulary result-reference declaration", "preparation_reference", expression.origin)
			return rawPreparation{}
		}
		forms := append([]string(nil), p.v.ScalarPreparationForms...)
		if expression.concept != nil {
			forms = distinctForms(forms, expression.concept.term.ResultForms)
		}
		return rawPreparation{scalar: expression, resultType: "int64", resultForms: forms, resultOrigin: expression.origin}
	}
	if len(choices) != 1 {
		diagnostic := &Diagnostic{Category: "reference", Message: "preparation requires exactly one admitted concept expression", Reference: p.tokens[start].text, At: p.at()}
		for _, match := range choices {
			diagnostic.Candidates = append(diagnostic.Candidates, Candidate{ID: match.term.ID, Declaration: vo(match.term)})
		}
		if p.err == nil {
			p.err = diagnostic
		}
		return rawPreparation{}
	}
	selected := choices[0]
	if selected.term.Category == "integer_concept" {
		if _, compatible := sequenceIntegerParticipant(selected.term); !compatible {
			p.pos = start
			expression := p.scalarExpression(false)
			forms := append([]string(nil), p.v.ScalarPreparationForms...)
			if expression.concept != nil {
				forms = distinctForms(forms, expression.concept.term.ResultForms)
			}
			return rawPreparation{scalar: expression, resultType: "int64", resultForms: forms, resultOrigin: expression.origin}
		}
	}
	p.pos = selected.end
	use := termUse{term: selected.term, origin: p.span(start)}
	var ref rawRef
	resultType := "sequence<int64>"
	if selected.term.Category == "integer_concept" {
		for _, participant := range selected.term.Participants {
			if participant.Name == "result" && participant.Type != "int64" {
				p.fail("type", "pair results cannot be prepared", selected.term.Canonical, use.origin)
				return rawPreparation{}
			}
		}
		resultType = "int64"
		ref = rawRef{text: selected.term.Canonical, integer: &rawInteger{concept: use, source: p.sequenceRef(false)}}
	} else {
		var parameter rawRef
		if selected.term.Operation == "parameterized_produce" {
			parameter = p.scalarRef()
			p.need("in")
		}
		ref = rawRef{text: selected.term.Canonical, expr: &rawSequence{concept: &use, parameter: parameter, source: p.sequenceRef(false)}}
	}
	ref.origin = p.span(start)
	forms := append([]string(nil), selected.term.ResultForms...)
	if resultType == "int64" {
		forms = distinctForms(p.v.ScalarPreparationForms, forms)
	}
	return rawPreparation{expression: ref, resultType: resultType, resultForms: forms, term: selected.term, resultOrigin: ref.origin}
}

func (p *parser) at() Origin { s := p.tokens[p.pos].span; return Origin{Kind: "source", Span: &s} }
func (p *parser) span(start int) Origin {
	s := p.tokens[start].span
	if p.pos > start {
		s.End = p.tokens[p.pos-1].span.End
	}
	return Origin{Kind: "source", Span: &s}
}
func (p *parser) fail(category, msg, ref string, at Origin) {
	if p.err == nil {
		p.err = &Diagnostic{Category: category, Message: msg, Reference: ref, At: at}
	}
}
func (p *parser) matches(phrase string) bool {
	ts, e := lex(phrase)
	if e != nil {
		return false
	}
	if p.pos+len(ts)-1 > len(p.tokens) {
		return false
	}
	for i, t := range ts[:len(ts)-1] {
		if p.tokens[p.pos+i].text != t.text {
			return false
		}
	}
	return true
}
func (p *parser) eat(phrase string) bool {
	if p.err != nil || !p.matches(phrase) {
		return false
	}
	ts, _ := lex(phrase)
	p.pos += len(ts) - 1
	return true
}
func (p *parser) need(phrase string) {
	if !p.eat(phrase) {
		p.fail("syntax", "expected "+phrase, p.tokens[p.pos].text, p.at())
	}
}
func (p *parser) term(category string, required bool) *termUse {
	if p.err != nil {
		return nil
	}
	start := p.pos
	for _, t := range p.v.Terms {
		if t.Category == category {
			for _, f := range t.Forms {
				if p.eat(f) {
					return &termUse{t, p.span(start)}
				}
			}
		}
	}
	if required {
		p.fail("term", "expected declared "+category, p.tokens[p.pos].text, p.at())
	}
	return nil
}

func (p *parser) binaryIntegerTerm(required bool) *termUse {
	if p.err != nil {
		return nil
	}
	start := p.pos
	matches := p.lexicalTermMatches(start, categoryEligible("integer_concept"))
	if len(matches) != 1 {
		if required {
			d := &Diagnostic{Category: "reference", Message: "accumulation update needs exactly one declared binary integer concept", Reference: p.tokens[start].text, At: p.at()}
			for _, m := range matches {
				d.Candidates = append(d.Candidates, Candidate{ID: m.term.ID, Declaration: vo(m.term)})
			}
			if p.err == nil {
				p.err = d
			}
		}
		return nil
	}
	p.pos = matches[0].end
	return &termUse{matches[0].term, p.span(start)}
}

func (p *parser) stateTransitionTerm(required bool) *termUse {
	if p.err != nil {
		return nil
	}
	start := p.pos
	matches := p.lexicalTermMatches(start, categoryEligible("integer_concept"))
	if len(matches) != 1 {
		if required && p.err == nil {
			d := &Diagnostic{Category: "reference", Message: "iteration transition needs exactly one declared state concept", Reference: p.tokens[start].text, At: p.at()}
			for _, m := range matches {
				d.Candidates = append(d.Candidates, Candidate{ID: m.term.ID, Declaration: vo(m.term)})
			}
			p.err = d
		}
		return nil
	}
	p.pos = matches[0].end
	return &termUse{matches[0].term, p.span(start)}
}
func (p *parser) ref(group bool) rawRef {
	start := p.pos
	matches := []rawRef{}
	ends := []int{}
	for _, in := range p.c.Inputs {
		for _, form := range in.Forms {
			p.pos = start
			if p.eat(form) {
				matches = append(matches, rawRef{text: form, origin: p.span(start), ids: []string{in.ID}})
				ends = append(ends, p.pos)
			}
		}
	}
	if group {
		for _, g := range p.c.Groups {
			p.pos = start
			if p.eat(g.Form) {
				matches = append(matches, rawRef{text: g.Form, origin: p.span(start), ids: g.Inputs})
				ends = append(ends, p.pos)
			}
		}
	}
	p.pos = start
	if len(matches) != 1 {
		d := &Diagnostic{Category: "reference", Message: "input reference needs exactly one declared phrase", Reference: p.tokens[start].text, At: p.at()}
		for _, r := range matches {
			for _, id := range r.ids {
				d.Candidates = append(d.Candidates, Candidate{id, Origin{Kind: "context", Path: "inputs." + id}})
			}
		}
		if p.err == nil {
			p.err = d
		}
		return rawRef{origin: p.at()}
	}
	p.pos = ends[0]
	return matches[0]
}
func (p *parser) storeRef() rawRef {
	u := p.term("store_reference", true)
	if u == nil {
		return rawRef{origin: p.at()}
	}
	return rawRef{text: u.term.Canonical, origin: u.origin, storeKind: u.term.Operation, scope: u.term.Scope}
}
func (p *parser) order() *Origin {
	start := p.pos
	if p.eat("from first to last") || p.eat("in encounter order") {
		o := p.span(start)
		return &o
	}
	return nil
}
func parse(source string, v Vocabulary, c Context) (*rawDocument, error) {
	ts, e := lex(source)
	if e != nil {
		return nil, e
	}
	p := &parser{tokens: ts, v: v, c: c}
	if ts[0].text == "define" {
		return nil, &Diagnostic{Category: "project_unsupported", Message: "named project source requires ResolveProject and the stated CLI", At: p.at()}
	}
	d, err := p.document()
	if err != nil {
		return nil, err
	}
	if p.tokens[p.pos].text != "<eof>" {
		return nil, &Diagnostic{Category: "syntax", Message: "unrecognized trailing material", Reference: p.tokens[p.pos].text, At: p.at()}
	}
	return d, nil
}

func (p *parser) document() (*rawDocument, error) {
	base := len(p.preparations)
	// Preparation is a bounded document relationship, not a sentence splitter:
	// every delimiter and continuation is consumed from the token stream.
	for p.err == nil && (p.matches("First compute") || p.matches("Then compute")) {
		start := p.pos
		if len(p.preparations) == base {
			p.need("First compute")
		} else {
			p.need("Then compute")
		}
		prep := p.preparationExpression()
		p.need(".")
		prep.origin = p.span(start)
		kind := prep.term.ID
		if prep.scalar != nil {
			kind = "scalar-expression"
		}
		prep.diagnosticID = "preparation" + strconv.Itoa(len(p.preparations)+1) + ":" + kind
		p.preparations = append(p.preparations, prep)
	}
	if len(p.preparations) > base {
		p.need("Then")
	}
	local := append([]rawPreparation(nil), p.preparations[base:]...)
	if p.eat("if") {
		start := p.pos - 1
		if p.choiceDepth > 0 {
			p.fail("syntax", "directly nested conditional computation is not supported", "if", p.span(start))
			return nil, p.err
		}
		parseComparison := func(q *parser, _ bool) rawComparison {
			itemStart := q.pos
			left := q.scalarExpression(false)
			relation := q.term("integer_relation", true)
			right := q.scalarExpression(false)
			comparison := rawComparison{origin: q.span(itemStart), left: left, right: right}
			if relation != nil {
				comparison.relation = relation.term
			}
			return comparison
		}
		coord := parseCoordination(p, parseComparison, coordinationSpec{
			Permitted: map[string]bool{"and": true, "or": true},
			Kind:      func(connector string) string { return connector },
			Boundary:  func(q *parser) bool { return q.matches("otherwise") },
			Context:   "Boolean conditions",
		})
		p.need(",")
		outer := append([]rawPreparation(nil), p.preparations...)
		p.boundary = "otherwise"
		p.choiceDepth++
		thenDoc, err := p.document()
		if err != nil {
			return nil, err
		}
		p.need("Otherwise")
		p.need(",")
		p.preparations = outer
		p.boundary = ""
		elseDoc, err := p.document()
		p.choiceDepth--
		if err != nil {
			return nil, err
		}
		d := &rawDocument{preparations: local, prepBase: base, origin: p.span(start)}
		d.conditional = &rawChoice{origin: p.span(start), condition: &rawCondition{origin: coord.Origin, kind: coord.Kind, comparisons: coord.Items, connectors: coord.Connectors}, thenDoc: thenDoc, elseDoc: elseDoc}
		return d, nil
	}
	d := &rawDocument{}
	start := p.pos
	if p.eat("Build a table from") {
		t := &rawTabulation{}
		t.tableDeclaration = p.span(start)
		t.seeds = p.sequenceRef(false)
		p.need("values in encounter order. Until its length reaches")
		t.length = p.scalarRef()
		p.need("length, extend it using")
		recurrenceStart := p.pos
		matches := p.lexicalTermMatches(recurrenceStart, categoryEligible("integer_concept"))
		if len(matches) != 1 {
			diagnostic := &Diagnostic{Category: "reference", Message: "tabulation extension needs exactly one declared sequence-plus-integer recurrence", Reference: p.tokens[p.pos].text, At: p.at()}
			for _, candidate := range matches {
				diagnostic.Candidates = append(diagnostic.Candidates, Candidate{candidate.term.ID, vo(candidate.term)})
			}
			if p.err == nil {
				p.err = diagnostic
			}
		} else {
			p.pos = matches[0].end
			t.recurrence = termUse{matches[0].term, p.span(recurrenceStart)}
			_, _, _, external := externallyParameterizedIntegerParticipants(matches[0].term)
			if external {
				p.need("over")
				source := p.sequenceRef(false)
				t.external = &source
			} else if p.eat("over") {
				source := p.sequenceRef(false)
				t.external = &source
			}
		}
		p.need(".")
		if p.eat("Return the completed table.") {
			// Preserve the historical whole-table clause as structural grammar.
		} else {
			p.need("Return")
			declaration := scopedSequenceDeclaration{id: "completed-table", form: "the completed table", scope: "tabulation", origin: t.tableDeclaration}
			p.scoped = append(p.scoped, declaration)
			t.finalObservation = p.scalarExpression(false)
			p.scoped = p.scoped[:len(p.scoped)-1]
			p.need(".")
		}
		t.origin = p.span(start)
		d.tabulation, d.origin = t, t.origin
		d.inputs = []rawRef{t.seeds, t.length}
		if t.external != nil {
			d.inputs = append(d.inputs, *t.external)
		}
		if p.err == nil && p.tokens[p.pos].text != "<eof>" && !(p.boundary == "otherwise" && p.matches("Otherwise")) {
			p.fail("syntax", "unrecognized trailing material", p.tokens[p.pos].text, p.at())
		}
		d.preparations, d.prepBase = local, base
		return d, p.err
	} else if p.eat("Process") {
		w := &rawWorklist{origin: p.span(start)}
		w.seeds = p.sequenceRef(false)
		if w.seeds.expr != nil || w.seeds.prepared > 0 {
			// A concept or prepared-result phrase already denotes a complete
			// sequence of values. Continue to accept the historical duplicated
			// noun, but do not require it.
			p.eat("values")
			p.need("using a")
		} else {
			p.need("values using a")
		}
		switch {
		case p.eat("first-in, first-out"):
			w.policy = "fifo"
		case p.eat("last-in, first-out"):
			w.policy = "lifo"
		default:
			p.fail("policy", "missing or unsupported worklist removal policy", p.tokens[p.pos].text, p.at())
		}
		p.need("worklist.")
		if p.eat("Admit a value only when it is absent from the") {
			storeStart := p.pos
			if !p.eat("discovered values") {
				p.fail("reference", "admission must reference the discovered values owned by this worklist scope", p.tokens[storeStart].text, p.at())
			}
			p.need(", using")
			lookupStart := p.pos
			type match struct {
				term Term
				end  int
			}
			var lookups []match
			for _, term := range p.v.Terms {
				if term.Category != "lookup" {
					continue
				}
				for _, form := range term.Forms {
					p.pos = lookupStart
					if p.eat(form) {
						lookups = append(lookups, match{term, p.pos})
					}
				}
			}
			p.pos = lookupStart
			if len(lookups) != 1 {
				diagnostic := &Diagnostic{Category: "reference", Message: "admission needs exactly one declared membership strategy", Reference: p.tokens[p.pos].text, At: p.at()}
				for _, candidate := range lookups {
					diagnostic.Candidates = append(diagnostic.Candidates, Candidate{candidate.term.ID, vo(candidate.term)})
				}
				if p.err == nil {
					p.err = diagnostic
				}
			} else {
				p.pos = lookups[0].end
				if lookups[0].term.Operation != "linear" {
					p.fail("policy", "unsupported worklist admission membership strategy", lookups[0].term.Canonical, p.span(lookupStart))
				}
				membership := Term{}
				for _, term := range p.v.Terms {
					if term.Category == "membership_relation" && term.Operation == "membership" {
						if membership.ID != "" {
							p.fail("reference", "admission needs exactly one declared membership relation", term.Canonical, p.span(storeStart))
							break
						}
						membership = term
					}
				}
				if membership.ID == "" {
					p.fail("reference", "admission needs a declared membership relation", "discovered values", p.span(storeStart))
				} else {
					w.admission = &rawTest{kind: "membership", origin: p.span(storeStart), term: membership, ref: rawRef{text: "the discovered values", origin: p.span(storeStart), storeKind: "sequence", scope: "worklist"}, lookup: &termUse{lookups[0].term, p.span(lookupStart)}}
				}
			}
			p.need(". Record each admitted value before adding it to the worklist.")
		} else if p.matches("Admit") || p.matches("Record") {
			p.fail("syntax", "incomplete worklist admission and recording clauses", p.tokens[p.pos].text, p.at())
		}
		p.need("After removing each value, append it to a fresh result sequence.")
		if p.eat("Stop processing if that value is") {
			stopStart := p.pos - 6
			relation := p.term("equality_relation", true)
			target := p.scalarRef()
			p.need(".")
			if relation != nil {
				w.stopping = &rawTest{kind: "equality", origin: p.span(stopStart), term: relation.term, ref: target}
			}
		}
		p.need("Add")
		expansionStart := p.pos
		type match struct {
			term Term
			end  int
		}
		var matches []match
		for _, term := range p.v.Terms {
			if term.Category != "sequence_concept" || term.Operation != "parameterized_produce" {
				continue
			}
			for _, form := range term.Forms {
				p.pos = expansionStart
				if p.eat(form) {
					matches = append(matches, match{term, p.pos})
				}
			}
		}
		p.pos = expansionStart
		if len(matches) != 1 {
			diagnostic := &Diagnostic{Category: "reference", Message: "worklist expansion needs exactly one declared parameterized sequence concept", Reference: p.tokens[p.pos].text, At: p.at()}
			for _, candidate := range matches {
				diagnostic.Candidates = append(diagnostic.Candidates, Candidate{candidate.term.ID, vo(candidate.term)})
			}
			if p.err == nil {
				p.err = diagnostic
			}
		} else {
			p.pos = matches[0].end
			w.expansion = termUse{matches[0].term, p.span(expansionStart)}
		}
		// This phrase denotes the removed occurrence by the enclosing worklist
		// grammar, not by the collection-transformation occurrence scope.
		p.need("that value in")
		w.expansionSource = p.sequenceRef(false)
		p.need("to the worklist in encounter order. Continue until the worklist is empty.")
		w.origin = p.span(start)
		d.worklist, d.origin = w, w.origin
		d.inputs = []rawRef{w.seeds, w.expansionSource}
		if w.stopping != nil {
			d.inputs = append(d.inputs, w.stopping.ref)
		}
		if p.err == nil && p.tokens[p.pos].text != "<eof>" && !(p.boundary == "otherwise" && p.matches("Otherwise")) {
			p.fail("syntax", "unrecognized trailing material", p.tokens[p.pos].text, p.at())
		}
		d.preparations, d.prepBase = local, base
		return d, p.err
	} else if p.eat("Return") {
		d.scalarReturn = p.scalarExpression(false)
		d.origin = p.span(start)
		p.need(".")
		if p.err == nil && p.tokens[p.pos].text != "<eof>" && !(p.boundary == "otherwise" && p.matches("Otherwise")) {
			p.fail("syntax", "unrecognized trailing material", p.tokens[p.pos].text, p.at())
		}
		d.preparations, d.prepBase = local, base
		return d, p.err
	} else if p.eat("Iterate from") {
		d.repetition = &rawRepetition{initial: p.scalarExpression(false)}
		p.need("using")
		if u := p.stateTransitionTerm(true); u != nil {
			d.repetition.transition = *u
			if _, _, _, _, takesParameter := parameterizedSequenceStateTransitionParticipants(u.term); takesParameter {
				p.need("in")
				source := p.sequenceRef(false)
				d.repetition.sequence = &source
				p.need("for")
				parameter := p.scalarRef()
				d.repetition.parameter = &parameter
			} else if _, _, _, takesSequence := sequenceStateTransitionParticipants(u.term); takesSequence {
				p.need("in")
				source := p.sequenceRef(false)
				d.repetition.sequence = &source
			} else if p.eat("in") {
				source := p.sequenceRef(false)
				d.repetition.sequence = &source
			}
		}
		p.need(".")
		controlStart := p.pos
		var historicalLimit rawRef
		if p.eat("After each update, stop if") {
			left := p.accumulationObservation()
			relation := p.term("integer_relation", true)
			historicalLimit = p.scalarRef()
			p.need(".")
			if relation != nil {
				d.repetition.stop = &rawAccumulationStop{origin: p.span(controlStart), left: left, relation: *relation, limit: historicalLimit}
			}
		} else if p.eat("Before each update, continue only when") {
			left := p.accumulationObservation()
			relation := p.term("integer_relation", true)
			right := p.accumulationObservation()
			p.need(".")
			if relation != nil {
				d.repetition.guard = &rawRepetitionGuard{origin: p.span(controlStart), left: left, relation: *relation, right: right}
			}
		} else {
			p.fail("syntax", "iteration requires exactly one control policy", p.tokens[p.pos].text, p.at())
		}
		if p.eat("Return the final accumulated value") {
		} else if p.eat("Collect each updated accumulated value into a fresh sequence") {
			d.repetition.prefix = true
		} else if p.eat("Return") {
			if p.accumulationObservationStart() {
				d.repetition.finalObservation = p.accumulationObservation()
			} else {
				p.fail("syntax", "expected an iteration result policy", p.tokens[p.pos].text, p.at())
			}
		} else if p.eat("Collect") {
			d.repetition.prefix = true
			if p.accumulationObservationStart() {
				d.repetition.prefixObservation = p.accumulationObservation()
			} else {
				p.fail("syntax", "expected an iteration observation", p.tokens[p.pos].text, p.at())
			}
			p.need("after each update into a fresh sequence")
		} else {
			p.fail("syntax", "expected an iteration result policy", p.tokens[p.pos].text, p.at())
		}
		p.need(".")
		d.origin = p.span(start)
		if d.repetition.initial != nil && d.repetition.initial.ref != nil {
			d.inputs = []rawRef{*d.repetition.initial.ref}
		}
		if d.repetition.sequence != nil {
			d.inputs = append(d.inputs, *d.repetition.sequence)
		}
		if d.repetition.parameter != nil {
			d.inputs = append(d.inputs, *d.repetition.parameter)
		}
		if d.repetition.stop != nil {
			d.inputs = append(d.inputs, historicalLimit)
		}
		if p.err == nil && p.tokens[p.pos].text != "<eof>" && !(p.boundary == "otherwise" && p.matches("Otherwise")) {
			p.fail("syntax", "unrecognized trailing material", p.tokens[p.pos].text, p.at())
		}
		d.preparations, d.prepBase = local, base
		return d, p.err
	} else if p.eat("Accumulate") {
		d.accumulation = &rawAccumulation{}
		d.accumulation.source = p.sequenceRef(false)
		p.term("values", d.accumulation.source.expr == nil && d.accumulation.source.prepared == 0)
		p.need("in encounter order, starting from")
		d.accumulation.initial = p.scalarExpression(false)
		p.need(", using")
		if u := p.binaryIntegerTerm(true); u != nil {
			d.accumulation.update = *u
		}
		p.need(".")
		if p.matches("After") {
			stopStart := p.pos
			p.need("After each update, stop if")
			left := p.accumulationObservation()
			relation := p.term("integer_relation", true)
			limit := p.scalarRef()
			p.need(".")
			if relation != nil {
				d.accumulation.stop = &rawAccumulationStop{origin: p.span(stopStart), left: left, relation: *relation, limit: limit}
			}
		}
		if p.eat("Return the final accumulated value") {
			d.accumulation.prefix = false
		} else if p.eat("Collect each updated accumulated value into a fresh sequence") {
			d.accumulation.prefix = true
		} else if p.eat("Return") {
			if p.accumulationObservationStart() {
				d.accumulation.finalObservation = p.accumulationObservation()
			} else {
				p.fail("syntax", "expected an accumulation result policy", p.tokens[p.pos].text, p.at())
			}
		} else if p.eat("Collect") {
			d.accumulation.prefix = true
			if p.accumulationObservationStart() {
				d.accumulation.prefixObservation = p.accumulationObservation()
			} else {
				p.fail("syntax", "expected an accumulation observation", p.tokens[p.pos].text, p.at())
			}
			p.need("after each update into a fresh sequence")
		} else {
			p.fail("syntax", "expected an accumulation result policy", p.tokens[p.pos].text, p.at())
		}
		p.need(".")
		d.origin = p.span(start)
		d.inputs = []rawRef{d.accumulation.source}
		if d.accumulation.initial != nil && d.accumulation.initial.ref != nil {
			d.inputs = append(d.inputs, *d.accumulation.initial.ref)
		}
		if d.accumulation.stop != nil {
			d.inputs = append(d.inputs, d.accumulation.stop.limit)
		}
		if p.err == nil && p.tokens[p.pos].text != "<eof>" && !(p.boundary == "otherwise" && p.matches("Otherwise")) {
			p.fail("syntax", "unrecognized trailing material", p.tokens[p.pos].text, p.at())
		}
		d.preparations, d.prepBase = local, base
		return d, p.err
	} else if u := p.term("production", false); u != nil {
		d, e := p.production(u, start)
		if d != nil {
			d.preparations, d.prepBase = local, base
		}
		return d, e
	} else if u := p.term("aggregation", false); u != nil {
		d, e := p.aggregation(u, start)
		if d != nil {
			d.preparations, d.prepBase = local, base
		}
		return d, e
	} else if p.eat("Check for") {
		t := p.term("outcome_unary", true)
		if t != nil {
			d.outcome = t.term
		}
		p.need("in")
		d.inputs = append(d.inputs, p.sequenceRef(false))
	} else if p.eat("Determine whether") {
		r := p.sequenceRef(true)
		d.inputs = append(d.inputs, r)
		if len(r.ids) == 2 {
			t := p.term("outcome_binary", true)
			if t != nil {
				d.outcome = t.term
			}
		} else if p.eat("and") {
			d.inputs = append(d.inputs, p.sequenceRef(false))
			t := p.term("outcome_binary", true)
			if t != nil {
				d.outcome = t.term
			}
		} else {
			t := p.term("membership_relation", true)
			if t != nil {
				d.outcome = t.term
			}
			d.inputs = append(d.inputs, p.sequenceRef(false))
		}
	} else {
		p.fail("syntax", "expected an outcome-oriented check", p.tokens[p.pos].text, p.at())
	}
	d.origin = p.span(start)
	p.need("by")
	d.activities = append(d.activities, p.activity())
	for p.err == nil && p.matches(", then") {
		b := p.pos
		p.need(", then")
		link := p.span(b)
		a := p.activity()
		a.link = &link
		d.activities = append(d.activities, a)
	}
	p.need(".")
	if p.eat("Stop") {
		a := d.activities[len(d.activities)-1]
		p.stop(a)
		p.need(".")
	}
	if p.err == nil && p.tokens[p.pos].text != "<eof>" && !(p.boundary == "otherwise" && p.matches("Otherwise")) {
		p.fail("syntax", "unrecognized trailing material", p.tokens[p.pos].text, p.at())
	}
	if p.err != nil {
		return nil, p.err
	}
	d.preparations, d.prepBase = local, base
	return d, nil
}
func (p *parser) activity() *rawActivity {
	a := &rawActivity{}
	start := p.pos
	if u := p.term("comparison", false); u != nil {
		a.kind = "pairs"
		a.term = u.term
		p.need("each")
		b := p.pos
		p.term("occurrence", true)
		a.first = p.span(b)
		p.need("with every later")
		b = p.pos
		p.term("occurrence", true)
		a.later = p.span(b)
	} else if u := p.term("construction", false); u != nil {
		a.kind = "build"
		a.term = u.term
		if u.term.Operation == "build" {
			p.need("a")
			a.storage = p.term("storage", true)
			p.need("from")
			a.source = p.sequenceRef(false)
			a.order = p.order()
		} else {
			a.source = p.sequenceRef(false)
			p.need("'s")
			p.term("values", true)
			a.order = p.order()
		}
	} else if u := p.term("traversal", true); u != nil {
		a.kind = "traverse"
		a.term = u.term
		if !p.matches("from first to last") {
			a.source = p.sequenceRef(false)
		}
		a.order = p.order()
		if p.eat("and keeping previously encountered") {
			p.term("values", true)
			p.need("in a")
			a.storage = p.term("storage", true)
		}
		if p.eat("and stopping") {
			p.stop(a)
		} else if p.eat("for") {
			if t := p.term("membership_noun", false); t != nil {
				p.need("in")
				r := p.storeRef()
				a.test = &rawTest{kind: "membership", term: t.term, origin: t.origin, ref: r}
			} else {
				p.need("a")
				p.term("value", true)
				t := p.term("equality_relation", true)
				r := p.scalarRef()
				if t != nil {
					a.test = &rawTest{kind: "equality", term: t.term, origin: t.origin, ref: r}
				}
			}
			if p.eat("using") && a.test != nil {
				a.test.lookup = p.term("lookup", true)
			}
		}
	}
	a.origin = p.span(start)
	return a
}
func (p *parser) stop(a *rawActivity) {
	start := p.pos
	if a.stop != nil {
		p.fail("scope", "activity already has a stopping rule", "Stop", p.at())
		return
	}
	if p.eat("when") {
		if a.test != nil {
			p.fail("scope", "stopping condition would replace an already specified test", "when", p.at())
			return
		}
		p.need("the current")
		t := p.term("value", true)
		if t != nil {
			a.current = t.origin
		}
		u := p.term("present", true)
		if u != nil {
			a.test = &rawTest{kind: "membership", term: u.term, origin: u.origin, ref: rawRef{text: u.term.Canonical, origin: u.origin, scope: "maintained"}}
		}
		a.stopKind = "value"
		if p.eat(";") {
			p.need("otherwise")
			b := p.pos
			p.term("update", true)
			o := p.span(b)
			a.update = &o
			b = p.pos
			p.need("it")
			a.updateValue = rawRef{text: "it", origin: p.span(b)}
			p.need("to")
			a.updateStore = p.storeRef()
		}
	} else {
		p.need("at the first")
		if u := p.term("pair_match", false); u != nil {
			a.stopKind = "pair"
		} else if u := p.term("value_match", false); u != nil {
			a.stopKind = "value"
		} else {
			if a.test != nil {
				p.fail("scope", "stopping condition would replace an already specified test", "that", p.at())
				return
			}
			p.term("value", true)
			p.need("that")
			u := p.term("membership_relation", true)
			r := p.storeRef()
			if u != nil {
				a.test = &rawTest{kind: "membership", term: u.term, origin: u.origin, ref: r}
			}
			a.stopKind = "value"
		}
	}
	o := p.span(start)
	a.stop = &o
}

// production composes a source traversal, destination, and attached retention
// clause. No requested property or complete sentence selects a strategy.
func (p *parser) production(u *termUse, start int) (*rawDocument, error) {
	d := &rawDocument{production: u, outcome: u.term}
	a := &rawActivity{kind: "produce", term: u.term}
	valuesBeforeSource := p.eat("the values in")
	a.source = p.sequenceRef(false)
	// A concept phrase already denotes values; bare input production keeps its noun.
	if !valuesBeforeSource {
		p.term("values", a.source.expr == nil && a.source.prepared == 0)
	}
	a.order = p.order()
	p.need("into a fresh")
	a.storage = p.term("storage", true)
	a.origin = p.span(start)
	d.origin = a.origin
	d.inputs = []rawRef{a.source}
	p.need(".")
	d.retention = p.term("retention", true)
	a.condition = p.inclusion()
	p.need(".")
	if p.eat("Replace each retained value with") {
		a.transform = p.scalarExpression(true)
		p.need("before appending it")
		p.need(".")
	}
	if p.err == nil && p.tokens[p.pos].text != "<eof>" && !(p.boundary == "otherwise" && p.matches("Otherwise")) {
		p.fail("syntax", "unrecognized trailing material", p.tokens[p.pos].text, p.at())
	}
	d.activities = []*rawActivity{a}
	if p.err != nil {
		return nil, p.err
	}
	return d, nil
}

// An atom consumes its own lookup modifier. Only the enclosing repeated
// relationship consumes conjunction separators, independent of atom kind.
func (p *parser) retentionAtom() *rawTest {
	if relation := p.term("integer_relation", false); relation != nil {
		return &rawTest{kind: "integer_comparison", term: relation.term, origin: relation.origin, ref: p.integerRef()}
	}
	absent := p.term("absence", true)
	p.need("from")
	ref := p.term("retention_reference", true)
	p.need(", using")
	lookup := p.term("lookup", true)
	if absent == nil || ref == nil {
		return nil
	}
	return &rawTest{kind: "membership", term: absent.term, origin: absent.origin,
		ref: rawRef{text: ref.term.Canonical, origin: ref.origin, storeKind: ref.term.Operation, scope: "result"}, lookup: lookup}
}

// Collection retention and scalar inclusion share the complete condition grammar.
func (p *parser) inclusion() *rawCondition {
	if p.eat("every") {
		p.term("occurrence", true)
		// Unconditional selection uses the same occurrence binder as conditional retention.
	} else {
		p.need("each")
		p.term("value", true)
		p.need("only when it")
		parseAtom := func(q *parser, initial bool) *rawTest {
			if !initial {
				q.need("it")
			}
			return q.retentionAtom()
		}
		coord := parseCoordination(p, parseAtom, coordinationSpec{
			Permitted: map[string]bool{"and": true, "or": true},
			Kind:      func(connector string) string { return connector },
			Boundary:  func(q *parser) bool { return q.matches(".") },
			Context:   "Boolean conditions",
		})
		return &rawCondition{origin: coord.Origin, atoms: coord.Items, kind: coord.Kind, connectors: coord.Connectors}
	}
	return nil
}
func (p *parser) aggregation(u *termUse, start int) (*rawDocument, error) {
	d := &rawDocument{aggregation: u, outcome: u.term}
	a := &rawActivity{kind: "aggregate", term: u.term}
	a.source = p.sequenceRef(false)
	p.term("values", a.source.expr == nil && a.source.prepared == 0)
	a.order = p.order()
	a.origin = p.span(start)
	d.origin = a.origin
	d.inputs = []rawRef{a.source}
	p.need(".")
	d.retention = p.term("inclusion", true)
	a.condition = p.inclusion()
	p.need(".")
	if p.err == nil && p.tokens[p.pos].text != "<eof>" && !(p.boundary == "otherwise" && p.matches("Otherwise")) {
		p.fail("syntax", "unrecognized trailing material", p.tokens[p.pos].text, p.at())
	}
	d.activities = []*rawActivity{a}
	if p.err != nil {
		return nil, p.err
	}
	return d, nil
}
