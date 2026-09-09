package engineering

import "fmt"

type resolver struct {
	sequenceBindings []sequenceBinding
	visibleSequences []visibleSequence
	v                Vocabulary
	profile          Profile
	context          Context
	out              *Composition
	next             int
	completed        []*Store
	maintained       []*Store
	library          *definitionLibrary
	prepared         []resolvedPreparation
	scopedSequences  map[string]Reference
}

type resolvedPreparation struct {
	producer     *Node
	binder       Binder
	reference    Reference
	origin       Origin
	diagnosticID string
}

func Compile(source string, context Context, vocabulary Vocabulary, profile Profile) (*Composition, error) {
	if e := validate(vocabulary, profile, context); e != nil {
		return nil, e
	}
	library, e := newDefinitionLibrary(vocabulary, profile)
	if e != nil {
		return nil, e
	}
	if e = library.checkAll(); e != nil {
		return nil, e
	}
	return compileSource(source, context, vocabulary, profile, library, false)
}
func compileSource(source string, context Context, vocabulary Vocabulary, profile Profile, library *definitionLibrary, definitionBody bool) (*Composition, error) {
	raw, e := parse(source, vocabulary, context)
	if e != nil {
		return nil, e
	}
	return resolveDocument(raw, context, vocabulary, profile, library, definitionBody)
}

func resolveDocument(raw *rawDocument, context Context, vocabulary Vocabulary, profile Profile, library *definitionLibrary, definitionBody bool) (*Composition, error) {
	if origin, found := raw.scalarReturnOrigin(); found && !definitionBody {
		return nil, &Diagnostic{Category: "syntax", Message: "scalar return is admitted only in an ordinary definition body", At: origin}
	}
	r := &resolver{library: library, v: vocabulary, profile: profile, context: context, out: &Composition{Version: "engineering-composition-v1", Vocabulary: vocabulary.ID, Profile: profile.ID, Inputs: context.Inputs, Commitments: map[string]Commitment{}, Policies: []SelectedPolicy{}}}
	for _, key := range []string{"input_preservation", "resources"} {
		r.out.Commitments[key] = r.defaultChoice(key)
	}
	for _, in := range context.Inputs {
		r.out.Commitments["input:"+in.ID+".type"] = Commitment{in.Type, Origin{Kind: "context", Path: "inputs." + in.ID + ".type"}}
	}
	if err := r.resolve(raw); err != nil {
		return nil, err
	}
	return r.out, nil
}
func (r *resolver) id(prefix string) string { r.next++; return fmt.Sprintf("%s%d", prefix, r.next) }
func vo(t Term) Origin                      { return Origin{Kind: "vocabulary", Path: "terms." + t.ID} }
func (r *resolver) meaning(operation string) Origin {
	for _, t := range r.v.Terms {
		if t.Operation == operation {
			return vo(t)
		}
	}
	panic("validated vocabulary missing operation")
}
func (r *resolver) defaultChoice(key string) Commitment {
	return Commitment{r.profile.Defaults[key], Origin{Kind: "profile", Path: r.profile.ID + ".defaults." + key}}
}
func (r *resolver) input(ref rawRef, want string) (Reference, error) {
	if len(ref.ids) != 1 {
		return Reference{}, &Diagnostic{Category: "reference", Message: "expected one input participant", Reference: ref.text, At: ref.origin}
	}
	for _, in := range r.context.Inputs {
		if in.ID == ref.ids[0] {
			if in.Type != want {
				return Reference{}, &Diagnostic{Category: "type", Message: "expected " + want + ", got " + in.Type, Reference: ref.text, At: ref.origin, Candidates: []Candidate{{in.ID, Origin{Kind: "context", Path: "inputs." + in.ID}}}}
			}
			return Reference{ID: "input:" + in.ID, Type: in.Type, Origin: ref.origin}, nil
		}
	}
	return Reference{}, &Diagnostic{Category: "reference", Message: "unknown input", Reference: ref.text, At: ref.origin}
}

// scalar is the single resolver for declared int64 references. Computed
// integer expressions remain a separate, placement-sensitive lowering path.
func (r *resolver) scalar(ref rawRef) (Reference, error) {
	if ref.prepared > 0 {
		return r.preparationReference(ref, "int64")
	}
	return r.input(ref, "int64")
}

// valueReference resolves the two bounded immutable value types admitted in
// ordinary definitions and accumulation state. Preparations remain int64-only.
func (r *resolver) valueReference(ref rawRef) (Reference, error) {
	if ref.prepared > 0 {
		return r.preparationReference(ref, "int64")
	}
	if len(ref.ids) != 1 {
		return Reference{}, &Diagnostic{Category: "reference", Message: "expected one value participant", Reference: ref.text, At: ref.origin}
	}
	for _, in := range r.context.Inputs {
		if in.ID == ref.ids[0] {
			if in.Type != "int64" && in.Type != "pair<int64,int64>" {
				return Reference{}, &Diagnostic{Category: "type", Message: "expected int64 or pair<int64,int64>, got " + in.Type, Reference: ref.text, At: ref.origin, Candidates: []Candidate{{in.ID, Origin{Kind: "context", Path: "inputs." + in.ID}}}}
			}
			return Reference{ID: "input:" + in.ID, Type: in.Type, Origin: ref.origin}, nil
		}
	}
	return Reference{}, &Diagnostic{Category: "reference", Message: "unknown input", Reference: ref.text, At: ref.origin}
}

func (r *resolver) preparationReference(ref rawRef, want string) (Reference, error) {
	resolved, candidate, err := r.preparedDeclaration(ref)
	if err != nil {
		return Reference{}, err
	}
	if resolved.Type != want {
		return Reference{}, &Diagnostic{Category: "type", Message: "prepared " + resolved.Type + " result cannot supply " + want, Reference: ref.text, At: ref.origin,
			Candidates: []Candidate{candidate}}
	}
	resolved.Origin = ref.origin
	return resolved, nil
}

// preparedDeclaration discovers a visible declaration without filtering it by
// the consumer's requested type. Candidate cardinality is decided before type
// compatibility wherever prepared and completed results share a phrase.
func (r *resolver) preparedDeclaration(ref rawRef) (Reference, Candidate, error) {
	if ref.prepared <= 0 || ref.prepared > len(r.prepared) {
		return Reference{}, Candidate{}, &Diagnostic{Category: "scope", Message: "prepared result is not visible", Reference: ref.text, At: ref.origin}
	}
	p := r.prepared[ref.prepared-1]
	return p.reference, Candidate{ID: p.diagnosticID, Declaration: p.binder.Origin}, nil
}
func unit(kind string, origin Origin) *Node {
	return &Node{Kind: kind, Type: "unit", Origins: []Origin{origin}}
}
func (r *resolver) search(id string, origin Origin) *Node {
	return &Node{Kind: "search", Type: "boolean", ID: id, Origins: []Origin{origin, r.meaning("witness")}, Success: &Commitment{true, r.meaning("witness")}, Exhaustion: &Commitment{false, r.meaning("witness")}}
}
func (r *resolver) stop(target string, o Origin) *Node {
	b := true
	n := unit("stop", o)
	n.Target = target
	n.Value = &b
	n.Origins = append(n.Origins, r.meaning("witness"))
	return n
}
func traversalExit(target string, o Origin) *Node {
	n := unit("exit_traversal", o)
	n.Target = target
	return n
}
func (r *resolver) traverse(src Reference, origin Origin, order *Origin) (*Node, Reference) {
	n := unit("traverse", origin)
	n.Origins = append(n.Origins, r.meaning("traverse"))
	n.Exhaustion = &Commitment{"no_activity_on_empty", r.meaning("traverse")}
	n.Source = &src
	n.Binder = &Binder{r.id("occurrence"), "occurrence<int64>", origin}
	c := r.defaultChoice("traversal_order")
	if order != nil {
		c = Commitment{"increasing_position", *order}
	}
	n.Order = &c
	return n, Reference{ID: n.Binder.ID, Type: "int64", Projection: "value", Origin: origin}
}
func (r *resolver) policy(kind string) (Policy, Origin) {
	id := r.profile.Storage[kind]
	o := Origin{Kind: "profile", Path: r.profile.ID + ".storage." + kind}
	for _, p := range r.profile.Policies {
		if p.ID == id {
			found := false
			for _, used := range r.out.Policies {
				if used.Policy.ID == id {
					found = true
				}
			}
			if !found {
				r.out.Policies = append(r.out.Policies, SelectedPolicy{p, Origin{Kind: "profile", Path: r.profile.ID + ".policies." + id}})
			}
			return p, o
		}
	}
	panic("validated profile missing policy")
}
func (r *resolver) create(kind string, o Origin) (*Store, *Node) {
	p, selection := r.policy(kind)
	s := &Store{Owner: "check", ID: r.id("store"), Type: kind + "<int64>", Storage: Commitment{p.ID, selection}, Lookup: Commitment{p.Lookup, Origin{Kind: "profile", Path: r.profile.ID + ".policies." + p.ID + ".lookup"}}, Initial: Commitment{"empty", r.meaning("accumulate")}, Lifetime: r.defaultChoice("store_lifetime"), Update: Commitment{p.Choices["insert"], Origin{Kind: "profile", Path: r.profile.ID + ".policies." + p.ID + ".choices.insert"}}, Origin: o}
	n := unit("create_store", o)
	n.Store = s
	return s, n
}
func (r *resolver) store(ref rawRef) (*Store, error) {
	candidates := r.completed
	if ref.scope == "maintained" {
		candidates = r.maintained
	}
	eligible := []*Store{}
	for _, s := range candidates {
		if ref.storeKind == "" || s.Type == ref.storeKind+"<int64>" {
			eligible = append(eligible, s)
		}
	}
	if len(eligible) != 1 {
		d := &Diagnostic{Category: "reference", Message: "store reference needs exactly one declaration in its applicable scope", Reference: ref.text, At: ref.origin}
		for _, s := range eligible {
			d.Candidates = append(d.Candidates, Candidate{s.ID, s.Origin})
		}
		return nil, d
	}
	return eligible[0], nil
}
func equality(left, right Reference, o Origin, sem Origin) *Node {
	return &Node{Kind: "equality", Type: "boolean", Origins: []Origin{o, sem}, Left: &left, Right: &right, Rule: &Commitment{"exact_int64", sem}}
}
func (r *resolver) membership(value Reference, s *Store, t *rawTest) (*Node, error) {
	pol, _ := r.policy(storeKind(s))
	if t.lookup != nil && t.lookup.term.Operation != pol.Lookup {
		return nil, &Diagnostic{Category: "policy", Message: "explicit lookup is incompatible with selected storage policy", At: t.lookup.origin}
	}
	sid := r.id("membership")
	n := r.search(sid, t.origin)
	n.Kind = "membership"
	n.Target = sid
	n.Lookup = &Commitment{pol.Lookup, Origin{Kind: "profile", Path: r.profile.ID + ".policies." + pol.ID + ".lookup"}}
	n.Left = &value
	n.Source = &Reference{ID: s.ID, Type: s.Type, Origin: t.ref.origin}
	n.Policy = pol.ID
	n.Origins = append(n.Origins, vo(t.term))
	if t.lookup != nil {
		n.Origins = append(n.Origins, t.lookup.origin, vo(t.lookup.term))
		n.Lookup = &Commitment{pol.Lookup, t.lookup.origin}
	}
	impl := pol.Realization
	if t.lookup != nil && t.lookup.term.Realization != nil {
		impl = *t.lookup.term.Realization
	}
	n.Implementation = &impl
	n.Contract = &Commitment{"body_conformance_trusted_not_proved", vo(t.term)}
	switch impl.Kind {
	case "composed":
		body, err := r.instantiate(impl, map[string]Reference{"value": value, "store": *n.Source}, t.origin)
		if err != nil {
			return nil, err
		}
		n.Items = []*Node{body}
	case "deferred":
		n.Contract = &Commitment{"abstract_contract_realization_explicitly_deferred", vo(t.term)}
		n.Deferred = true
		n.Rule = &Commitment{"policy_lookup_contract_only", Origin{Kind: "profile", Path: r.profile.ID + ".policies." + pol.ID + ".deferred"}}
	default:
		return nil, metadataError("realization", "lookup must select composed or explicitly deferred meaning")
	}

	return n, nil
}
func storeKind(s *Store) string {
	if s.Type == "set<int64>" {
		return "set"
	}
	return "sequence"
}
func (r *resolver) update(s *Store, v Reference, o Origin) *Node {
	n := unit("insert", o)
	n.Source = &Reference{ID: s.ID, Type: s.Type, Origin: o}
	n.Left = &v
	n.Policy = s.Storage.Value.(string)
	n.Rule = &Commitment{"synchronous_before_advance", r.meaning("accumulate")}
	return n
}
func (r *resolver) resolve(d *rawDocument) error {
	if err := r.resolvePreparations(d); err != nil {
		return err
	}
	if d.conditional != nil {
		return r.resolveConditional(d)
	}
	if d.accumulation != nil {
		return r.resolveSequentialAccumulation(d)
	}
	if d.repetition != nil {
		return r.resolveRepetition(d)
	}
	if d.tabulation != nil {
		return r.resolveTabulation(d)
	}
	if d.worklist != nil {
		return r.resolveWorklist(d)
	}
	if d.aggregation != nil {
		return r.resolveAggregation(d)
	}
	if d.production != nil {
		return r.resolveProduction(d)
	}
	if d.scalarReturn != nil {
		return r.resolveScalarReturn(d)
	}
	r.out.Outcome = Outcome{Property: d.outcome.Operation, Origins: []Origin{d.origin, vo(d.outcome)}}
	flat := []rawRef{}
	for _, ref := range d.inputs {
		if ref.expr != nil || ref.prepared > 0 {
			flat = append(flat, ref)
			continue
		}
		for _, id := range ref.ids {
			rr := ref
			rr.ids = []string{id}
			flat = append(flat, rr)
		}
	}
	if len(flat) != len(d.outcome.Participants)-1 {
		return &Diagnostic{Category: "participant", Message: "outcome participant count does not match vocabulary frame", At: d.origin}
	}
	for i, ref := range flat {
		want := d.outcome.Participants[i].Type
		if want == "integer_store" {
			want = "sequence<int64>"
		}
		in, e := r.participant(ref, want)
		if e != nil {
			return e
		}
		r.out.Outcome.Participants = append(r.out.Outcome.Participants, in)
		if ref.expr != nil && ref.expr.concept != nil {
			r.visibleSequences = append(r.visibleSequences, visibleSequence{ref.expr.concept.term.ID, in})
		}
	}
	outcomeBindings := r.sequenceBindings
	r.sequenceBindings = nil
	root := r.search("check", d.origin)
	r.out.Body = root
	seq := unit("sequence", d.origin)
	phase := r.defaultChoice("phase_order")
	seq.Rule = &phase
	root.Items = []*Node{seq}
	for i, a := range d.activities {
		activityStart := len(seq.Items)
		r.maintained = nil
		if a.link != nil {
			seq.Origins = append(seq.Origins, *a.link)
		}
		var src Reference
		var err error
		if len(a.source.ids) == 0 && a.source.expr == nil {
			sources := []Reference{}
			for _, p := range r.out.Outcome.Participants {
				if p.Type == "sequence<int64>" {
					sources = append(sources, p)
				}
			}
			if len(sources) != 1 {
				return &Diagnostic{Category: "participant", Message: "implicit traversal source requires a unique outcome sequence", At: a.origin}
			}
			src = sources[0]
		} else {
			src, err = r.participant(a.source, "sequence<int64>")
			if err != nil {
				return err
			}
		}
		if a.kind == "build" {
			if a.stop != nil {
				return &Diagnostic{Category: "scope", Message: "a build is exhaustive; stopping requires a witness traversal", At: *a.stop}
			}
			kind := "sequence"
			origin := a.origin
			if a.storage != nil {
				kind = a.storage.term.Operation
				origin = a.storage.origin
			}
			s, create := r.create(kind, origin)
			create.Origins = append(create.Origins, a.origin, vo(a.term))
			if a.storage != nil {
				create.Origins = append(create.Origins, vo(a.storage.term))
			}
			tr, v := r.traverse(src, a.origin, a.order)
			tr.Items = []*Node{r.update(s, v, a.origin)}
			seq.Items = append(seq.Items, create, tr)
			r.completed = append(r.completed, s)
			if err := r.finishSequenceActivity(seq, activityStart); err != nil {
				return err
			}
			continue
		}
		if i != len(d.activities)-1 {
			return &Diagnostic{Category: "scope", Message: "witness traversal must be the final activity; only completed builds export stores", At: a.origin}
		}
		if a.stop == nil {
			return &Diagnostic{Category: "participant", Message: "witness traversal requires a stopping instruction", At: a.origin}
		}
		tr, v := r.traverse(src, a.origin, a.order)
		tr.Origins = append(tr.Origins, vo(a.term))
		if a.current.Span != nil {
			v.Origin = a.current
		}
		var test *Node
		var step *Node = tr
		if a.kind == "pairs" {
			if a.stopKind != "pair" || a.test != nil {
				return &Diagnostic{Category: "reference", Message: "pair scope requires an equal-pair reference; no singular current value exists", Reference: "current value", At: *a.stop, Candidates: []Candidate{{tr.Binder.ID, a.first}, {"later occurrence", a.later}}}
			}
			tr.Binder.Origin = a.first
			v.Origin = a.first
			inner, w := r.traverse(src, a.later, nil)
			inner.Relative = &Relative{tr.Binder.ID, Commitment{"strictly_greater_position_same_source", r.meaning("relative")}}
			pairOrder := r.defaultChoice("pair_order")
			tr.Rule = &pairOrder
			test = equality(v, w, a.origin, vo(a.term))
			tr.Items = []*Node{inner}
			step = inner
		} else {
			if a.stopKind != "value" {
				return &Diagnostic{Category: "reference", Message: "equal-pair reference requires two occurrence declarations", At: *a.stop}
			}
			if a.storage != nil {
				s, create := r.create(a.storage.term.Operation, a.storage.origin)
				create.Origins = append(create.Origins, vo(a.storage.term))
				seq.Items = append(seq.Items, create)
				r.maintained = append(r.maintained, s)
			}
			if a.test == nil {
				return &Diagnostic{Category: "participant", Message: "matching value requires a declared test", At: *a.stop}
			}
			if a.test.kind == "equality" {
				right, e := r.scalar(a.test.ref)
				if e != nil {
					return e
				}
				test = equality(v, right, a.test.origin, vo(a.test.term))
				if a.test.lookup != nil {
					return &Diagnostic{Category: "policy", Message: "lookup modifier requires a membership test", At: a.test.lookup.origin}
				}
			} else {
				s, e := r.store(a.test.ref)
				if e != nil {
					return e
				}
				test, e = r.membership(v, s, a.test)
				if e != nil {
					return e
				}
				if a.update != nil {
					dest, e := r.store(a.updateStore)
					if e != nil {
						return e
					}
					if dest.ID != s.ID || len(r.maintained) != 1 || r.maintained[0].ID != s.ID {
						return &Diagnostic{Category: "scope", Message: "otherwise update must target the store tested in this maintained traversal", Reference: a.updateStore.text, At: a.updateStore.origin}
					}
				}
			}
			if a.storage != nil && a.update == nil {
				return &Diagnostic{Category: "participant", Message: "maintaining previous values requires an otherwise update", At: a.storage.origin}
			}
		}
		branch := unit("branch", *a.stop)
		branch.Test = test
		branch.Then = r.stop(root.ID, *a.stop)
		if a.update != nil {
			if len(r.maintained) != 1 {
				return &Diagnostic{Category: "reference", Message: "it requires the conditioned value of a maintained traversal", Reference: "it", At: a.updateValue.origin}
			}
			vv := v
			vv.Origin = a.updateValue.origin
			branch.Else = r.update(r.maintained[0], vv, *a.update)
			branch.Else.Source.Origin = a.updateStore.origin
		}
		step.Items = []*Node{branch}
		seq.Items = append(seq.Items, tr)
		if err := r.finishSequenceActivity(seq, activityStart); err != nil {
			return err
		}
	}
	if len(d.activities) == 0 || d.activities[len(d.activities)-1].kind == "build" {
		return &Diagnostic{Category: "participant", Message: "check requires a final witness search", At: d.origin}
	}
	var err error
	r.out.Body, err = r.bindSequences(outcomeBindings, root)
	if err != nil {
		return err
	}
	return r.enclosePreparations(d)
}

func (r *resolver) resolveSequentialAccumulation(d *rawDocument) error {
	a := d.accumulation
	src, err := r.participant(a.source, "sequence<int64>")
	if err != nil {
		return err
	}
	r.exposeCompletedSequence(a.source, src)
	var limit Reference
	if a.stop != nil {
		limit, err = r.scalar(a.stop.limit)
		if err != nil {
			return err
		}
		if a.stop.relation.term.Operation != "greater_than" {
			return &Diagnostic{Category: "term", Message: "accumulation stopping requires strict greater-than", Reference: a.stop.relation.term.Canonical, At: a.stop.relation.origin}
		}
	}
	roles, stateType, ok := accumulationUpdateParticipants(a.update.term)
	if !ok || a.update.term.Realization == nil {
		return &Diagnostic{Category: "type", Message: "accumulation update must consume and return the initial state type with an int64 current value", At: a.update.origin}
	}
	initial, initializer, err := r.resolveInitialState(a.initial, stateType, "accumulation")
	if err != nil {
		return err
	}
	resultType, property := stateType, "accumulate_final"
	if a.prefix {
		resultType, property = "sequence<int64>", "accumulate_prefix"
	} else if a.finalObservation != nil {
		resultType = "int64"
	}
	root := &Node{Kind: "value_scope", Type: resultType, ID: r.id("accumulation"), Origins: []Origin{d.origin, vo(a.update.term)}}
	if a.prefix {
		root.Rule = &Commitment{"copy_on_return", d.origin}
	} else {
		root.Rule = &Commitment{"copy_value", d.origin}
	}
	participants := []Reference{src, initial}
	if a.stop != nil {
		participants = append(participants, limit)
	}
	r.out.Outcome = Outcome{Property: property, Participants: participants, Origins: root.Origins}
	acc := Binder{ID: r.id("accumulator"), Type: stateType, Origin: a.initial.origin}
	accRef := Reference{ID: acc.ID, Type: stateType, Origin: a.initial.origin}
	var finalObservation, prefixObservation, stopObservation *Node
	if a.finalObservation != nil {
		finalObservation, err = r.resolveObservation(a.finalObservation, &accRef, "final", "accumulation")
		if err != nil {
			return err
		}
	}
	if a.prefixObservation != nil {
		prefixObservation, err = r.resolveObservation(a.prefixObservation, &accRef, "prefix", "accumulation")
		if err != nil {
			return err
		}
	} else if a.prefix && stateType != "int64" {
		return &Diagnostic{Category: "type", Message: "whole-state prefix output requires int64 state", At: d.origin}
	}
	if a.stop != nil {
		if a.stop.left.state {
			if stateType != "int64" {
				return &Diagnostic{Category: "type", Message: "whole-state stopping requires int64 state", At: a.stop.left.origin}
			}
		} else {
			stopObservation, err = r.resolveObservation(a.stop.left, &accRef, "stopping", "accumulation")
			if err != nil {
				return err
			}
		}
	}
	createAcc := &Node{Kind: "create_accumulator", Type: "unit", Binder: &acc, Target: root.ID, Source: &initial, Origins: root.Origins}
	initialization := createAcc
	if initializer != nil {
		initialBinder := Binder{ID: initial.ID, Type: initial.Type, Origin: a.initial.origin}
		initialization, err = r.consumeResult(initializer, initialBinder, createAcc, a.initial.origin)
		if err != nil {
			return err
		}
	}
	tr, current := r.traverse(src, d.origin, nil)
	if a.stop != nil {
		tr.ID = r.id("traversal")
	}
	update, err := r.instantiate(*a.update.term.Realization, map[string]Reference{roles["accumulated"]: accRef, roles["current"]: current}, a.update.origin)
	if err != nil {
		return err
	}
	update.Origins = append(update.Origins, vo(a.update.term))
	updated := Binder{ID: r.id("updatedResult"), Type: stateType, Origin: a.update.origin}
	updatedRef := Reference{ID: updated.ID, Type: stateType, Origin: a.update.origin}
	replace := &Node{Kind: "replace_accumulator", Type: "unit", Source: &accRef, Right: &updatedRef, Origins: []Origin{a.update.origin, vo(a.update.term)}}
	boundUpdate, err := r.consumeResult(update, updated, replace, a.update.origin)
	if err != nil {
		return err
	}
	root.Items = []*Node{initialization}
	stopBranch := func() (*Node, error) {
		left := accRef
		comparison := &Node{Kind: "greater_than", Type: "boolean", Left: &left, Right: &limit, Rule: &Commitment{"exact_int64", vo(a.stop.relation.term)}, Origins: []Origin{a.stop.origin, a.stop.left.origin, vo(a.stop.relation.term)}}
		if stopObservation != nil {
			var e error
			comparison, e = r.consumeObservation(stopObservation, a.stop.left.origin, func(observed Reference) *Node {
				comparison.Left = &observed
				return comparison
			})
			if e != nil {
				return nil, e
			}
		}
		branch := unit("branch", a.stop.origin)
		branch.Test = comparison
		branch.Then = traversalExit(tr.ID, a.stop.origin)
		return branch, nil
	}
	if a.prefix {
		s, createStore := r.create("sequence", d.origin)
		s.Owner = root.ID
		s.Lifetime = Commitment{"private_until_scope_returns", d.origin}
		observationOrigin := d.origin
		if a.prefixObservation != nil {
			observationOrigin = a.prefixObservation.origin
		}
		appendUpdated, err := r.prefixPublication(s, accRef, prefixObservation, observationOrigin)
		if err != nil {
			return err
		}
		step := unit("sequence", d.origin)
		phase := r.defaultChoice("phase_order")
		step.Rule = &phase
		step.Items = []*Node{boundUpdate, appendUpdated}
		if a.stop != nil {
			stop, e := stopBranch()
			if e != nil {
				return e
			}
			step.Items = append(step.Items, stop)
		}
		tr.Items = []*Node{step}
		ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: s.ID, Type: s.Type, Origin: d.origin}, Rule: &Commitment{"copy_on_return", d.origin}, Origins: root.Origins}
		root.Items = append(root.Items, createStore, tr, ret)
	} else {
		tr.Items = []*Node{boundUpdate}
		if a.stop != nil {
			stop, e := stopBranch()
			if e != nil {
				return e
			}
			tr.Items = append(tr.Items, stop)
		}
		returnKind := "return_integer"
		if stateType == "pair<int64,int64>" {
			returnKind = "return_pair"
		}
		ret := &Node{Kind: returnKind, Type: stateType, Source: &accRef, Origins: root.Origins}
		if finalObservation != nil {
			ret = finalObservation
		}
		root.Items = append(root.Items, tr, ret)
	}
	r.out.Body, err = r.bindSequences(r.sequenceBindings, root)
	if err != nil {
		return err
	}
	return r.enclosePreparations(d)
}

func (r *resolver) resolveProduction(d *rawDocument) error {
	a := d.activities[0]
	src, err := r.participant(a.source, "sequence<int64>")
	if err != nil {
		return err
	}
	r.exposeCompletedSequence(a.source, src)
	if a.storage.term.Operation != "sequence" {
		return &Diagnostic{Category: "type", Message: "collection production requires sequence storage", At: a.storage.origin}
	}
	root := &Node{Kind: "value_scope", Type: "sequence<int64>", ID: r.id("production"), Origins: []Origin{d.origin, vo(d.production.term)}}
	r.out.Body = root
	r.out.Outcome = Outcome{Property: "produce", Participants: []Reference{src}, Origins: root.Origins}
	s, create := r.create("sequence", a.storage.origin)
	s.Owner = root.ID
	s.Lifetime = Commitment{"private_until_scope_returns", vo(d.production.term)}
	root.Rule = &Commitment{"copy_on_return", vo(d.production.term)}
	tr, value := r.traverse(src, a.origin, a.order)
	appendValue := value
	insert := r.update(s, appendValue, d.retention.origin)
	insert.Origins = append(insert.Origins, vo(d.retention.term))
	if a.transform != nil {
		producer, e := r.resolveScalarExpression(a.transform, &value)
		if e != nil {
			return e
		}
		binder := Binder{ID: r.id("transformedResult"), Type: "int64", Origin: a.transform.origin}
		appendValue = Reference{ID: binder.ID, Type: "int64", Origin: a.transform.origin}
		insert = r.update(s, appendValue, a.transform.origin)
		insert.Origins = append(insert.Origins, vo(d.retention.term))
		insert, e = r.consumeResult(producer, binder, insert, a.transform.origin)
		if e != nil {
			return e
		}
	}
	tr.Items = []*Node{insert}
	if a.condition != nil {
		test, e := r.retentionCondition(a.condition, value, s)
		if e != nil {
			return e
		}
		tr.Items = []*Node{r.conditionalActivity(test, insert, d.retention.origin)}
	}

	ret := &Node{Kind: "return_value", Type: s.Type, Source: &Reference{ID: s.ID, Type: s.Type, Origin: d.origin},
		Rule: &Commitment{"copy_on_return", vo(d.production.term)}, Origins: root.Origins}
	root.Items = []*Node{create, tr, ret}
	r.out.Body, err = r.bindSequences(r.sequenceBindings, root)
	if err != nil {
		return err
	}
	return r.enclosePreparations(d)
}

func (r *resolver) resolveScalarReturn(d *rawDocument) error {
	producer, err := r.resolveScalarExpression(d.scalarReturn, nil)
	if err != nil {
		return err
	}
	root := &Node{Kind: "value_scope", Type: producer.Type, ID: r.id("scalar"), Rule: &Commitment{"copy_value", d.origin}, Origins: []Origin{d.origin}}
	root.Items = []*Node{producer}
	r.out.Body = root
	r.out.Outcome = Outcome{Property: "return_scalar", Origins: []Origin{d.origin}}
	return r.enclosePreparations(d)
}

// resolveScalarExpression returns an int64- or pair-producing node. Nested
// concepts are ordinary instantiated definitions; result binding is the only
// local naming.
func (r *resolver) resolveScalarExpression(x *rawScalar, current *Reference) (*Node, error) {
	return r.resolveScalarExpressionWithState(x, current, nil)
}

// resolveInitialState shares the ordinary scalar-expression grammar while
// preserving the historical direct-reference graph. Computed values receive a
// fresh result binding that the caller places immediately around accumulator
// creation; unchanged references need no producer or binding node.
func (r *resolver) resolveInitialState(x *rawScalar, want, construct string) (Reference, *Node, error) {
	if x == nil {
		return Reference{}, nil, &Diagnostic{Category: "syntax", Message: "missing " + construct + " initializer expression", At: Origin{Kind: "source"}}
	}
	if x.ref != nil && !x.ref.occurrence {
		ref, err := r.valueReference(*x.ref)
		if err != nil {
			return Reference{}, nil, err
		}
		if ref.Type != want {
			return Reference{}, nil, &Diagnostic{Category: "type", Message: construct + " initializer must return " + want, At: x.origin}
		}
		return ref, nil, nil
	}
	producer, err := r.resolveScalarExpression(x, nil)
	if err != nil {
		return Reference{}, nil, err
	}
	if producer.Type != want {
		return Reference{}, nil, &Diagnostic{Category: "type", Message: construct + " initializer must return " + want, At: x.origin}
	}
	ref := Reference{ID: r.id("initializerResult"), Type: want, Origin: x.origin}
	return ref, producer, nil
}

// resolveObservation is the shared typed boundary for accumulation and
// repetition observations. Control construction and evaluation placement stay
// with their respective lowerers.
func (r *resolver) resolveObservation(x *rawScalar, state *Reference, position, construct string) (*Node, error) {
	n, err := r.resolveScalarExpressionWithState(x, nil, state)
	if err != nil {
		return nil, err
	}
	if n.Type != "int64" {
		return nil, &Diagnostic{Category: "type", Message: position + " " + construct + " observation must return int64", At: x.origin}
	}
	return n, nil
}

// consumeObservation gives a completed integer observation one fresh binding
// around its semantic consumer. It is shared by prefix publication and stop
// comparison without merging their distinct schedules.
func (r *resolver) consumeObservation(producer *Node, origin Origin, consumer func(Reference) *Node) (*Node, error) {
	binder := Binder{ID: r.id("observationResult"), Type: "int64", Origin: origin}
	observed := Reference{ID: binder.ID, Type: "int64", Origin: origin}
	return r.consumeResult(producer, binder, consumer(observed), origin)
}

// comparisonOperand can preserve the historical zero-work conditional path for
// an existing immutable int64 reference. Repetition guards request their older
// bind-all policy. Every authored computation always returns a node that must
// execute and bind before its consumer.
func (r *resolver) comparisonOperand(expression *rawScalar, state *Reference, position, construct string, bindReferences bool) (*Node, *Reference, error) {
	if !bindReferences && expression != nil && expression.ref != nil && !expression.ref.occurrence {
		ref, err := r.valueReference(*expression.ref)
		if err != nil {
			return nil, nil, err
		}
		if ref.Type != "int64" {
			return nil, nil, &Diagnostic{Category: "type", Message: construct + " " + position + " operand must return int64", At: expression.origin}
		}
		return nil, &ref, nil
	}
	producer, err := r.resolveScalarExpressionWithState(expression, nil, state)
	if err != nil {
		return nil, nil, err
	}
	if producer.Type != "int64" {
		return nil, nil, &Diagnostic{Category: "type", Message: construct + " " + position + " operand must return int64", At: expression.origin}
	}
	return producer, nil, nil
}

// resolveScalarComparison is the shared complete-computation relationship for
// conditional and repetition guards. Computed operands complete and bind from
// left to right. The caller selects its established reference-binding policy.
func (r *resolver) resolveScalarComparison(leftExpr, rightExpr *rawScalar, state *Reference, relation Term, origin Origin, construct string, bindReferences bool) (*Node, error) {
	left, leftRef, err := r.comparisonOperand(leftExpr, state, "left", construct, bindReferences)
	if err != nil {
		return nil, err
	}
	right, rightRef, err := r.comparisonOperand(rightExpr, state, "right", construct, bindReferences)
	if err != nil {
		return nil, err
	}
	var leftBinder, rightBinder *Binder
	if leftRef == nil {
		b := Binder{ID: r.id("comparisonLeft"), Type: "int64", Origin: leftExpr.origin}
		leftBinder, leftRef = &b, &Reference{ID: b.ID, Type: "int64", Origin: leftExpr.origin}
	}
	if rightRef == nil {
		b := Binder{ID: r.id("comparisonRight"), Type: "int64", Origin: rightExpr.origin}
		rightBinder, rightRef = &b, &Reference{ID: b.ID, Type: "int64", Origin: rightExpr.origin}
	}
	comparison := &Node{Kind: relation.Operation, Type: "boolean", ID: r.id("comparison"), Left: leftRef, Right: rightRef, Rule: &Commitment{"exact_int64", vo(relation)}, Origins: []Origin{origin, leftExpr.origin, rightExpr.origin, vo(relation)}}
	consumer := comparison
	if rightBinder != nil {
		consumer, err = r.consumeResult(right, *rightBinder, consumer, rightExpr.origin)
		if err != nil {
			return nil, err
		}
	}
	if leftBinder != nil {
		consumer, err = r.consumeResult(left, *leftBinder, consumer, leftExpr.origin)
	}
	return consumer, err
}

func (r *resolver) prefixPublication(store *Store, fallback Reference, observation *Node, origin Origin) (*Node, error) {
	if observation == nil {
		return r.update(store, fallback, origin), nil
	}
	return r.consumeObservation(observation, origin, func(observed Reference) *Node {
		return r.update(store, observed, origin)
	})
}

// resolveScalarExpressionWithState is the shared typed observation lowering.
// State is supplied only by an accumulation boundary and remains structural.
func (r *resolver) resolveScalarExpressionWithState(x *rawScalar, current, state *Reference) (*Node, error) {
	if x == nil {
		return nil, &Diagnostic{Category: "syntax", Message: "missing scalar expression", At: Origin{Kind: "source"}}
	}
	if x.state {
		if state == nil {
			return nil, &Diagnostic{Category: "scope", Message: "the accumulated value is only visible in an accumulation observation", At: x.origin}
		}
		ref := *state
		ref.Origin = x.origin
		kind := "return_integer"
		if ref.Type == "pair<int64,int64>" {
			kind = "return_pair"
		}
		return &Node{Kind: kind, Type: ref.Type, Source: &ref, Origins: []Origin{x.origin}}, nil
	}
	if x.ref != nil {
		var ref Reference
		var err error
		if x.ref.occurrence {
			if current == nil {
				return nil, &Diagnostic{Category: "scope", Message: "that value is only visible in a collection transformation", At: x.origin}
			}
			ref = *current
			ref.Origin = x.origin
		} else {
			ref, err = r.valueReference(*x.ref)
			if err != nil {
				return nil, err
			}
		}
		kind := "return_integer"
		if ref.Type == "pair<int64,int64>" {
			kind = "return_pair"
		}
		return &Node{Kind: kind, Type: ref.Type, Source: &ref, Origins: []Origin{x.origin}}, nil
	}
	if x.literal != nil {
		return &Node{Kind: "integer_literal", Type: "int64", ID: r.id("integerLiteral"), Integer: x.literal, Origins: []Origin{x.origin}}, nil
	}
	if x.concept != nil {
		parameterRole, sourceRole, parameterized := parameterizedIntegerParticipants(x.concept.term)
		if parameterized {
			if x.concept.term.Realization == nil {
				return nil, &Diagnostic{Category: "realization", Message: "parameterized integer concept requires an ordinary realization", At: x.concept.origin}
			}
			parameter, err := r.resolveScalarExpressionWithState(x.operand, current, state)
			if err != nil {
				return nil, err
			}
			if parameter.Type != "int64" {
				return nil, &Diagnostic{Category: "type", Message: "parameterized integer concept parameter must return int64", At: x.operand.origin}
			}
			if x.sequence == nil {
				return nil, &Diagnostic{Category: "syntax", Message: "parameterized integer concept requires a sequence source", At: x.origin}
			}
			binder := Binder{ID: r.id("integerParameter"), Type: "int64", Origin: x.operand.origin}
			actual := Reference{ID: binder.ID, Type: "int64", Origin: x.operand.origin}
			consumer, err := r.consumeSequenceAtScalar(*x.sequence, func(source Reference, _ bool) (*Node, error) {
				instance, instantiateErr := r.instantiate(*x.concept.term.Realization, map[string]Reference{parameterRole: actual, sourceRole: source}, x.concept.origin)
				if instantiateErr != nil {
					return nil, instantiateErr
				}
				instance.Origins = append(instance.Origins, vo(x.concept.term))
				return instance, nil
			})
			if err != nil {
				return nil, err
			}
			return r.consumeResult(parameter, binder, consumer, x.origin)
		}
	}
	if x.sequence != nil {
		if x.observation == "length" {
			return r.consumeSequenceAtScalar(*x.sequence, func(source Reference, _ bool) (*Node, error) {
				return &Node{Kind: "sequence_length", Type: "int64", ID: r.id("sequenceLength"), Source: &source, Rule: &Commitment{"stored_sequence_length", x.origin}, Origins: []Origin{x.origin}}, nil
			})
		}
		position, err := r.resolveScalarExpressionWithState(x.operand, current, state)
		if err != nil {
			return nil, err
		}
		if position.Type != "int64" {
			return nil, &Diagnostic{Category: "type", Message: "indexed-read position must return int64", At: x.operand.origin}
		}
		var positionBinder *Binder
		consumer, err := r.consumeSequenceAtScalar(*x.sequence, func(source Reference, produced bool) (*Node, error) {
			positionNode := position
			if produced {
				binder := Binder{ID: r.id("indexedPosition"), Type: "int64", Origin: x.operand.origin}
				positionBinder = &binder
				positionRef := Reference{ID: binder.ID, Type: "int64", Origin: x.operand.origin}
				positionNode = &Node{Kind: "return_integer", Type: "int64", Source: &positionRef, Origins: []Origin{x.operand.origin}}
			}
			return &Node{Kind: "indexed_read", Type: "int64", ID: r.id("indexedRead"), Source: &source, Items: []*Node{positionNode}, Rule: &Commitment{"zero_based_checked_read", x.origin}, Origins: []Origin{x.origin}}, nil
		})
		if err != nil {
			return nil, err
		}
		if positionBinder == nil {
			return consumer, nil
		}
		return r.consumeResult(position, *positionBinder, consumer, x.origin)
	}
	if x.pair {
		first, err := r.resolveScalarExpressionWithState(x.left, current, state)
		if err != nil {
			return nil, err
		}
		second, err := r.resolveScalarExpressionWithState(x.right, current, state)
		if err != nil {
			return nil, err
		}
		if first.Type != "int64" || second.Type != "int64" {
			return nil, &Diagnostic{Category: "type", Message: "pair components must both be int64", At: x.origin}
		}
		return &Node{Kind: "construct_pair", Type: "pair<int64,int64>", ID: r.id("pair"), Items: []*Node{first, second}, Origins: []Origin{x.origin}}, nil
	}
	if x.project != "" {
		operand, err := r.resolveScalarExpressionWithState(x.operand, current, state)
		if err != nil {
			return nil, err
		}
		if operand.Type != "pair<int64,int64>" {
			return nil, &Diagnostic{Category: "type", Message: "component projection requires pair<int64,int64>", At: x.origin}
		}
		return &Node{Kind: x.project + "_component", Type: "int64", ID: r.id(x.project + "Component"), Items: []*Node{operand}, Origins: []Origin{x.origin}}, nil
	}
	if x.arithmetic != "" {
		left, err := r.resolveScalarExpressionWithState(x.left, current, state)
		if err != nil {
			return nil, err
		}
		right, err := r.resolveScalarExpressionWithState(x.right, current, state)
		if err != nil {
			return nil, err
		}
		if left.Type != "int64" || right.Type != "int64" {
			return nil, &Diagnostic{Category: "type", Message: "checked " + x.arithmetic + " requires int64 operands", At: x.origin}
		}
		kind, id, rule := "checked_add_value", "checkedAdd", "checked_int64_add"
		if x.arithmetic == "subtraction" {
			kind, id, rule = "checked_subtract_value", "checkedSubtract", "checked_int64_subtract"
		} else if x.arithmetic == "division" {
			kind, id, rule = "checked_divide_value", "checkedDivide", "checked_int64_divide_toward_zero"
		}
		return &Node{Kind: kind, Type: "int64", ID: r.id(id), Items: []*Node{left, right}, Rule: &Commitment{rule, x.origin}, Origins: []Origin{x.origin}}, nil
	}
	if x.concept != nil {
		role, ok := unaryIntegerParticipant(x.concept.term)
		if !ok || x.concept.term.Realization == nil {
			return nil, &Diagnostic{Category: "type", Message: "scalar application requires an int64 to int64 concept", At: x.origin}
		}
		operand, err := r.resolveScalarExpressionWithState(x.operand, current, state)
		if err != nil {
			return nil, err
		}
		binder := Binder{ID: r.id("scalarOperand"), Type: "int64", Origin: x.operand.origin}
		actual := Reference{ID: binder.ID, Type: "int64", Origin: x.operand.origin}
		instance, err := r.instantiate(*x.concept.term.Realization, map[string]Reference{role: actual}, x.concept.origin)
		if err != nil {
			return nil, err
		}
		instance.Origins = append(instance.Origins, vo(x.concept.term))
		return r.consumeResult(operand, binder, instance, x.origin)
	}
	return nil, &Diagnostic{Category: "syntax", Message: "invalid scalar expression", At: x.origin}
}

// consumeResult lowers the producer-consumer composition relationship. The
// producer completes once before a fresh sequence, scalar, boolean, or pair binding is visible.
// Both definitions still go through instantiate and its signature/source checks.
func (r *resolver) consumeResult(producer *Node, binder Binder, consumer *Node, use Origin) (*Node, error) {
	if producer.Type != binder.Type || (binder.Type != "sequence<int64>" && binder.Type != "int64" && binder.Type != "boolean" && binder.Type != "pair<int64,int64>") {
		return nil, &Diagnostic{Category: "definition_binding", Message: "returned value cannot satisfy typed result participant", At: use}
	}
	return &Node{Kind: "bind_result", Type: consumer.Type, Binder: &binder, Items: []*Node{producer, consumer}, Origins: []Origin{use}}, nil
}

// Every condition permits its single activity only after complete success.
func (r *resolver) conditionalActivity(test, activity *Node, origin Origin) *Node {
	branch := unit("branch", origin)
	branch.Origins = append(branch.Origins, test.Origins...)
	branch.Test = test
	skip := unit("sequence", origin)
	phase := r.defaultChoice("phase_order")
	skip.Rule = &phase
	branch.Then, branch.Else = activity, skip
	return branch
}

func (r *resolver) retentionCondition(c *rawCondition, value Reference, store *Store) (*Node, error) {
	items := []*Node{}
	for _, atom := range c.atoms {
		var test *Node
		if atom.kind == "integer_comparison" {
			var err error
			test, err = r.conditionComparison(atom, value)
			if err != nil {
				return nil, err
			}
		} else {
			if store == nil {
				return nil, &Diagnostic{Category: "scope", Message: "absence requires a collected destination; scalar accumulation has none", Reference: atom.ref.text, At: atom.ref.origin}
			}
			membership, err := r.membership(value, store, atom)
			if err != nil {
				return nil, err
			}
			test = &Node{Kind: "not", Type: "boolean", Items: []*Node{membership}, Origins: []Origin{atom.origin, vo(atom.term)}}
		}
		items = append(items, test)
	}
	if len(items) == 1 {
		return items[0], nil
	}
	kind := c.kind
	if kind == "" {
		kind = "and"
	}
	return &Node{Kind: kind, Type: "boolean", Items: items, Origins: conditionOrigins(c)}, nil
}

func conditionOrigins(c *rawCondition) []Origin {
	origins := []Origin{c.origin}
	for _, connector := range c.connectors {
		origins = append(origins, connector.Origin)
		if connector.Comma != nil {
			origins = append(origins, *connector.Comma)
		}
	}
	return origins
}

func (r *resolver) scalarCondition(c *rawCondition) (*Node, error) {
	items := make([]*Node, 0, len(c.comparisons))
	for _, comparison := range c.comparisons {
		test, err := r.resolveScalarComparison(comparison.left, comparison.right, nil, comparison.relation, comparison.origin, "conditional", false)
		if err != nil {
			return nil, err
		}
		items = append(items, test)
	}
	if len(items) == 1 {
		return items[0], nil
	}
	return &Node{Kind: c.kind, Type: "boolean", Items: items, Origins: conditionOrigins(c)}, nil
}

func (r *resolver) resolveAggregation(d *rawDocument) error {
	a := d.activities[0]
	src, err := r.participant(a.source, "sequence<int64>")
	if err != nil {
		return err
	}
	origin := vo(d.aggregation.term)
	root := &Node{Kind: "value_scope", Type: "int64", ID: r.id("aggregation"), Rule: &Commitment{"copy_value", origin}, Origins: []Origin{d.origin, origin}}
	r.out.Outcome = Outcome{Property: "accumulate_scalar", Participants: []Reference{src}, Origins: root.Origins}
	accumulator := Binder{ID: r.id("accumulator"), Type: "int64", Origin: d.origin}
	zero := int64(0)
	create := &Node{Kind: "create_accumulator", Type: "unit", Binder: &accumulator, Target: root.ID, Integer: &zero, Origins: root.Origins}
	ref := Reference{ID: accumulator.ID, Type: "int64", Origin: d.origin}
	tr, value := r.traverse(src, a.origin, a.order)
	contribution := &Node{Kind: "integer_value", Type: "int64", Source: &value, Origins: []Origin{d.origin, origin}}
	if d.aggregation.term.Accumulation.Contribution == "one" {
		one := int64(1)
		contribution = &Node{Kind: "integer_literal", Type: "int64", Integer: &one, Origins: []Origin{d.origin, origin}}
	}
	update := &Node{Kind: "checked_add_store", Type: "unit", Source: &ref, Left: &value, Items: []*Node{contribution}, Rule: &Commitment{"checked_int64_add", origin}, Origins: []Origin{d.retention.origin, vo(d.retention.term), origin}}
	tr.Items = []*Node{update}
	if a.condition != nil {
		test, err := r.retentionCondition(a.condition, value, nil)
		if err != nil {
			return err
		}
		tr.Items = []*Node{r.conditionalActivity(test, update, d.retention.origin)}
	}
	ret := &Node{Kind: "return_integer", Type: "int64", Source: &ref, Origins: root.Origins}
	root.Items = []*Node{create, tr, ret}
	r.out.Body, err = r.bindSequences(r.sequenceBindings, root)
	if err != nil {
		return err
	}
	return r.enclosePreparations(d)
}

// enclosePreparations folds typed preparation definitions and
// result bindings around the unchanged final computation in reverse, yielding
// written-order eager execution at runtime.
func (r *resolver) enclosePreparations(d *rawDocument) error {
	if len(d.preparations) == 0 {
		return nil
	}
	// Preparations must be resolved before condition references. Parsing already
	// establishes declarations, so resolve() calls this initializer first.
	consumer := r.out.Body
	for i := len(r.prepared) - 1; i >= d.prepBase; i-- {
		p := r.prepared[i]
		var err error
		consumer, err = r.consumeResult(p.producer, p.binder, consumer, p.origin)
		if err != nil {
			return err
		}
	}
	r.out.Body = consumer
	return nil
}

func (r *resolver) resolveConditional(d *rawDocument) error {
	c := d.conditional
	test, err := r.scalarCondition(c.condition)
	if err != nil {
		return err
	}
	compileBranch := func(doc *rawDocument) (*Node, error) {
		tmp := &Composition{Version: r.out.Version, Vocabulary: r.out.Vocabulary, Profile: r.out.Profile, Inputs: r.out.Inputs, Commitments: map[string]Commitment{}}
		rr := &resolver{library: r.library, v: r.v, profile: r.profile, context: r.context, out: tmp, next: r.next, prepared: append([]resolvedPreparation(nil), r.prepared...)}
		for k, v := range r.out.Commitments {
			tmp.Commitments[k] = v
		}
		if err := rr.resolve(doc); err != nil {
			return nil, err
		}
		r.next = rr.next
		for _, policy := range tmp.Policies {
			found := false
			for _, existing := range r.out.Policies {
				if existing.Policy.ID == policy.Policy.ID {
					found = true
				}
			}
			if !found {
				r.out.Policies = append(r.out.Policies, policy)
			}
		}
		return tmp.Body, nil
	}
	thenNode, err := compileBranch(c.thenDoc)
	if err != nil {
		return err
	}
	elseNode, err := compileBranch(c.elseDoc)
	if err != nil {
		return err
	}
	if thenNode.Type != elseNode.Type {
		return &Diagnostic{Category: "type", Message: "conditional alternatives must have the same result type: " + thenNode.Type + " and " + elseNode.Type, At: c.origin, Candidates: []Candidate{{ID: thenNode.Type, Declaration: nodeOrigin(thenNode)}, {ID: elseNode.Type, Declaration: nodeOrigin(elseNode)}}}
	}
	r.out.Body = &Node{Kind: "branch", Type: thenNode.Type, Test: test, Then: thenNode, Else: elseNode, Origins: []Origin{c.origin}}
	r.out.Outcome = Outcome{Property: "conditional", Origins: []Origin{c.origin}}
	return r.enclosePreparations(d)
}

func (r *resolver) resolvePreparations(d *rawDocument) error {
	for _, prep := range d.preparations {
		outer := r.sequenceBindings
		r.sequenceBindings = nil
		if prep.scalar != nil {
			producer, err := r.resolveScalarExpressionWithState(prep.scalar, nil, nil)
			if err != nil {
				r.sequenceBindings = outer
				return err
			}
			if producer.Type != "int64" {
				r.sequenceBindings = outer
				return &Diagnostic{Category: "type", Message: "scalar preparation requires an int64 result", At: prep.resultOrigin}
			}
			producer, err = r.bindSequences(r.sequenceBindings, producer)
			r.sequenceBindings = outer
			if err != nil {
				return err
			}
			binder := Binder{ID: r.id("preparedResult"), Type: "int64", Origin: prep.resultOrigin}
			ref := Reference{ID: binder.ID, Type: "int64", Origin: prep.resultOrigin}
			r.prepared = append(r.prepared, resolvedPreparation{producer: producer, binder: binder, reference: ref, origin: prep.origin, diagnosticID: prep.diagnosticID})
			continue
		}
		if prep.expression.expr != nil && prep.expression.expr.construction {
			_, err := r.participant(prep.expression, "sequence<int64>")
			if err != nil {
				r.sequenceBindings = outer
				return err
			}
			if len(r.sequenceBindings) != 1 {
				r.sequenceBindings = outer
				return &Diagnostic{Category: "definition_binding", Message: "constructed-sequence preparation requires one completed sequence result", At: prep.resultOrigin}
			}
			producer := r.sequenceBindings[0].producer
			r.sequenceBindings = outer
			binder := Binder{ID: r.id("preparedResult"), Type: "sequence<int64>", Origin: prep.resultOrigin}
			ref := Reference{ID: binder.ID, Type: binder.Type, Origin: prep.resultOrigin}
			r.prepared = append(r.prepared, resolvedPreparation{producer: producer, binder: binder, reference: ref, origin: prep.origin, diagnosticID: prep.diagnosticID})
			continue
		}
		var expressionSource rawRef
		var parameter rawRef
		if prep.expression.integer != nil {
			expressionSource = prep.expression.integer.source
		} else {
			expressionSource = prep.expression.expr.source
			parameter = prep.expression.expr.parameter
		}
		source, err := r.participant(expressionSource, "sequence<int64>")
		if err != nil {
			r.sequenceBindings = outer
			return err
		}
		actuals := map[string]Reference{"source": source}
		if prep.term.Operation == "parameterized_produce" {
			actuals["parameter"], err = r.scalar(parameter)
			if err != nil {
				r.sequenceBindings = outer
				return err
			}
		}
		producer, err := r.instantiate(*prep.term.Realization, actuals, prep.resultOrigin)
		if err != nil {
			r.sequenceBindings = outer
			return err
		}
		producer.Origins = append(producer.Origins, vo(prep.term))
		producer, err = r.bindSequences(r.sequenceBindings, producer)
		r.sequenceBindings = outer
		if err != nil {
			return err
		}
		binder := Binder{ID: r.id("preparedResult"), Type: prep.resultType, Origin: prep.resultOrigin}
		ref := Reference{ID: binder.ID, Type: prep.resultType, Origin: prep.resultOrigin, Via: []Origin{vo(prep.term)}}
		r.prepared = append(r.prepared, resolvedPreparation{producer: producer, binder: binder, reference: ref, origin: prep.origin, diagnosticID: prep.diagnosticID})
	}
	return nil
}
