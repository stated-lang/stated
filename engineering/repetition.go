package engineering

// resolveRepetition lowers state-driven repetition through the same private
// accumulator, definition-result binding, observation, and prefix-store nodes
// used by sequential accumulation. Only the repeat control relationship is new.
func (r *resolver) resolveRepetition(d *rawDocument) error {
	a := d.repetition
	initial, err := r.valueReference(a.initial)
	if err != nil {
		return err
	}
	role, stateType, ok := stateTransitionParticipant(a.transition.term)
	if !ok || a.transition.term.Realization == nil || initial.Type != stateType {
		return &Diagnostic{Category: "type", Message: "iteration transition must consume and return the initial state type", At: a.transition.origin}
	}
	if a.stop == nil {
		return &Diagnostic{Category: "syntax", Message: "iteration requires a post-update stop clause", At: d.origin}
	}
	if a.stop.relation.term.Operation != "greater_than" {
		return &Diagnostic{Category: "term", Message: "iteration stopping requires strict greater-than", Reference: a.stop.relation.term.Canonical, At: a.stop.relation.origin}
	}
	limit, err := r.scalar(a.stop.limit)
	if err != nil {
		return err
	}

	resultType, property := stateType, "iterate_final"
	if a.prefix {
		resultType, property = "sequence<int64>", "iterate_prefix"
	} else if a.finalObservation != nil {
		resultType = "int64"
	}
	root := &Node{Kind: "value_scope", Type: resultType, ID: r.id("iterationScope"), Origins: []Origin{d.origin, vo(a.transition.term)}}
	if a.prefix {
		root.Rule = &Commitment{"copy_on_return", d.origin}
	} else {
		root.Rule = &Commitment{"copy_value", d.origin}
	}
	r.out.Outcome = Outcome{Property: property, Participants: []Reference{initial, limit}, Origins: root.Origins}

	acc := Binder{ID: r.id("accumulator"), Type: stateType, Origin: a.initial.origin}
	accRef := Reference{ID: acc.ID, Type: stateType, Origin: a.initial.origin}
	observe := func(x *rawScalar, position string) (*Node, error) {
		n, e := r.resolveScalarExpressionWithState(x, nil, &accRef)
		if e != nil {
			return nil, e
		}
		if n.Type != "int64" {
			return nil, &Diagnostic{Category: "type", Message: position + " iteration observation must return int64", At: x.origin}
		}
		return n, nil
	}
	var prefixObservation, finalObservation *Node
	if a.prefixObservation != nil {
		prefixObservation, err = observe(a.prefixObservation, "prefix")
		if err != nil {
			return err
		}
	} else if a.prefix && stateType != "int64" {
		return &Diagnostic{Category: "type", Message: "whole-state prefix output requires int64 state", At: d.origin}
	}
	if a.finalObservation != nil {
		finalObservation, err = observe(a.finalObservation, "final")
		if err != nil {
			return err
		}
	}
	var stopObservation *Node
	if a.stop.left.state {
		if stateType != "int64" {
			return &Diagnostic{Category: "type", Message: "whole-state stopping requires int64 state", At: a.stop.left.origin}
		}
	} else {
		stopObservation, err = observe(a.stop.left, "stopping")
		if err != nil {
			return err
		}
	}

	createAcc := &Node{Kind: "create_accumulator", Type: "unit", Binder: &acc, Target: root.ID, Source: &initial, Origins: root.Origins}
	repeat := unit("repeat", d.origin)
	repeat.ID = r.id("iteration")
	repeat.Rule = &Commitment{"post_update_targeted_exit", a.stop.origin}
	transition, err := r.instantiate(*a.transition.term.Realization, map[string]Reference{role: accRef}, a.transition.origin)
	if err != nil {
		return err
	}
	transition.Origins = append(transition.Origins, vo(a.transition.term))
	updated := Binder{ID: r.id("updatedResult"), Type: stateType, Origin: a.transition.origin}
	updatedRef := Reference{ID: updated.ID, Type: stateType, Origin: a.transition.origin}
	replace := &Node{Kind: "replace_accumulator", Type: "unit", Source: &accRef, Right: &updatedRef, Origins: []Origin{a.transition.origin, vo(a.transition.term)}}
	boundUpdate, err := r.consumeResult(transition, updated, replace, a.transition.origin)
	if err != nil {
		return err
	}
	repeat.Items = []*Node{boundUpdate}

	root.Items = []*Node{createAcc}
	if a.prefix {
		s, createStore := r.create("sequence", d.origin)
		s.Owner, s.Lifetime = root.ID, Commitment{"private_until_scope_returns", d.origin}
		appendUpdated := r.update(s, accRef, d.origin)
		if prefixObservation != nil {
			binder := Binder{ID: r.id("prefixObservationResult"), Type: "int64", Origin: a.prefixObservation.origin}
			observed := Reference{ID: binder.ID, Type: "int64", Origin: a.prefixObservation.origin}
			appendUpdated = r.update(s, observed, a.prefixObservation.origin)
			appendUpdated, err = r.consumeResult(prefixObservation, binder, appendUpdated, a.prefixObservation.origin)
			if err != nil {
				return err
			}
		}
		repeat.Items = append(repeat.Items, appendUpdated)
		ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: s.ID, Type: s.Type, Origin: d.origin}, Rule: &Commitment{"copy_on_return", d.origin}, Origins: root.Origins}
		root.Items = append(root.Items, createStore, repeat, ret)
	} else {
		kind := "return_integer"
		if stateType == "pair<int64,int64>" {
			kind = "return_pair"
		}
		ret := &Node{Kind: kind, Type: stateType, Source: &accRef, Origins: root.Origins}
		if finalObservation != nil {
			ret = finalObservation
		}
		root.Items = append(root.Items, repeat, ret)
	}

	left := accRef
	comparison := &Node{Kind: "greater_than", Type: "boolean", Left: &left, Right: &limit, Rule: &Commitment{"exact_int64", vo(a.stop.relation.term)}, Origins: []Origin{a.stop.origin, a.stop.left.origin, vo(a.stop.relation.term)}}
	if stopObservation != nil {
		binder := Binder{ID: r.id("stopObservationResult"), Type: "int64", Origin: a.stop.left.origin}
		observed := Reference{ID: binder.ID, Type: "int64", Origin: a.stop.left.origin}
		comparison.Left = &observed
		comparison, err = r.consumeResult(stopObservation, binder, comparison, a.stop.left.origin)
		if err != nil {
			return err
		}
	}
	branch := unit("branch", a.stop.origin)
	branch.Test = comparison
	branch.Then = unit("exit_iteration", a.stop.origin)
	branch.Then.Target = repeat.ID
	repeat.Items = append(repeat.Items, branch)

	r.out.Body, err = r.bindSequences(r.sequenceBindings, root)
	if err != nil {
		return err
	}
	return r.enclosePreparations(d)
}
