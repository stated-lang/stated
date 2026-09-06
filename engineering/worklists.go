package engineering

// resolveWorklist lowers scheduling into ordinary graph relationships. The
// evaluator knows only the four representation primitives below; expansion is
// an ordinary definition instance visible in this tree.
func (r *resolver) resolveWorklist(d *rawDocument) error {
	w := d.worklist
	seeds, err := r.participant(w.seeds, "sequence<int64>")
	if err != nil {
		return err
	}
	_, expansionSourceType, _, ok := parameterizedSequenceParticipants(w.expansion.term)
	if !ok {
		return &Diagnostic{Category: "type", Message: "worklist expansion requires an int64 parameter, supported sequence source, and sequence<int64> result", At: w.expansion.origin}
	}
	expansionSource, err := r.participant(w.expansionSource, expansionSourceType)
	if err != nil {
		return err
	}
	var target Reference
	if w.stopping != nil {
		if w.stopping.kind != "equality" || w.stopping.term.Operation != "equality" {
			return &Diagnostic{Category: "term", Message: "worklist stopping requires exact integer equality", Reference: w.stopping.term.Canonical, At: w.stopping.origin}
		}
		target, err = r.scalar(w.stopping.ref)
		if err != nil {
			return err
		}
	}

	root := &Node{Kind: "value_scope", Type: "sequence<int64>", ID: r.id("worklistScope"), Rule: &Commitment{"copy_on_return", w.origin}, Origins: []Origin{w.origin}}
	work := &Worklist{ID: r.id("worklist"), Owner: root.ID, Policy: w.policy,
		Representation: Commitment{"append_array_with_fifo_head_index", w.origin},
		Lifetime:       Commitment{"private_until_scope_returns", w.origin}, Origin: w.origin}
	if w.policy == "lifo" {
		work.Representation.Value = "append_array_with_tail_removal"
	}
	createWork := unit("create_worklist", w.origin)
	createWork.Worklist = work

	result, createResult := r.create("sequence", w.origin)
	result.Owner = root.ID
	result.Lifetime = Commitment{"private_until_scope_returns", w.origin}
	var discovered *Store
	var createDiscovered *Node
	if w.admission != nil {
		discovered, createDiscovered = r.create("sequence", w.admission.origin)
		discovered.Owner = root.ID
		discovered.Lifetime = Commitment{"private_until_scope_returns", w.admission.origin}
	}

	workRef := Reference{ID: work.ID, Type: "worklist<int64>", Origin: w.origin}
	// admission constructs the same complete candidate attempt for seed and
	// expansion traversals. Membership remains an ordinary source definition;
	// recording and scheduling remain two separately charged operations.
	admission := func(candidate Reference, origin Origin) (*Node, error) {
		enqueue := unit("worklist_insert", origin)
		enqueue.Source, enqueue.Left, enqueue.Policy = &workRef, &candidate, w.policy
		enqueue.Rule = &Commitment{"append_pending_occurrence", origin}
		if w.admission == nil {
			return enqueue, nil
		}
		member, err := r.membership(candidate, discovered, w.admission)
		if err != nil {
			return nil, err
		}
		decision := Binder{ID: r.id("admissionDecision"), Type: "boolean", Origin: w.admission.origin}
		decisionRef := Reference{ID: decision.ID, Type: "boolean", Origin: w.admission.origin}
		consumeDecision := &Node{Kind: "boolean_value", Type: "boolean", Source: &decisionRef, Origins: []Origin{w.admission.origin}}
		record := r.update(discovered, candidate, w.admission.origin)
		record.Rule = &Commitment{"record_discovered_before_enqueue", w.admission.origin}
		accepted := unit("sequence", w.admission.origin)
		accepted.Rule = &Commitment{"complete_before_next", w.admission.origin}
		accepted.Items = []*Node{record, enqueue}
		rejected := unit("sequence", w.admission.origin)
		rejected.Rule = &Commitment{"complete_before_next", w.admission.origin}
		choice := unit("branch", w.admission.origin)
		choice.Test, choice.Then, choice.Else = consumeDecision, rejected, accepted
		return r.consumeResult(member, decision, choice, w.admission.origin)
	}
	loadSeeds, seedValue := r.traverse(seeds, w.origin, &w.origin)
	seedInsert, err := admission(seedValue, w.origin)
	if err != nil {
		return err
	}
	loadSeeds.Items = []*Node{seedInsert}

	repeat := unit("repeat", w.origin)
	repeat.ID = r.id("worklistRepeat")
	repeat.Rule = &Commitment{"pre_update_targeted_exit", w.origin}

	empty := &Node{Kind: "worklist_empty", Type: "boolean", ID: r.id("worklistEmpty"), Source: &workRef, Policy: w.policy, Rule: &Commitment{"observe_pending_extent", w.origin}, Origins: []Origin{w.origin}}
	exit := unit("exit_iteration", w.origin)
	exit.Target = repeat.ID

	remove := &Node{Kind: "worklist_remove", Type: "int64", ID: r.id("worklistRemove"), Source: &workRef, Policy: w.policy, Rule: &Commitment{"remove_one_pending_occurrence", w.origin}, Origins: []Origin{w.origin}}
	removedBinder := Binder{ID: r.id("removedOccurrence"), Type: "int64", Origin: w.origin}
	removed := Reference{ID: removedBinder.ID, Type: "int64", Projection: "value", Origin: w.origin}

	appendResult := r.update(result, removed, w.origin)
	producer, err := r.instantiate(*w.expansion.term.Realization, map[string]Reference{"parameter": removed, "source": expansionSource}, w.expansion.origin)
	if err != nil {
		return err
	}
	producer.Origins = append(producer.Origins, vo(w.expansion.term))
	expansionBinder := Binder{ID: r.id("expansionResult"), Type: "sequence<int64>", Origin: w.expansion.origin}
	expansionRef := Reference{ID: expansionBinder.ID, Type: expansionBinder.Type, Origin: w.expansion.origin, Via: []Origin{vo(w.expansion.term)}}
	insertExpansion, expansionValue := r.traverse(expansionRef, w.origin, &w.origin)
	expansionInsert, err := admission(expansionValue, w.origin)
	if err != nil {
		return err
	}
	insertExpansion.Items = []*Node{expansionInsert}
	boundExpansion, err := r.consumeResult(producer, expansionBinder, insertExpansion, w.expansion.origin)
	if err != nil {
		return err
	}
	cycle := unit("sequence", w.origin)
	cycle.Rule = &Commitment{"complete_before_next", w.origin}
	cycle.Items = []*Node{appendResult}
	if w.stopping != nil {
		comparison := equality(removed, target, w.stopping.origin, vo(w.stopping.term))
		stop := unit("exit_iteration", w.stopping.origin)
		stop.Target = repeat.ID
		decision := unit("branch", w.stopping.origin)
		decision.Test, decision.Then, decision.Else = comparison, stop, boundExpansion
		cycle.Items = append(cycle.Items, decision)
	} else {
		cycle.Items = append(cycle.Items, boundExpansion)
	}
	boundRemoval, err := r.consumeResult(remove, removedBinder, cycle, w.origin)
	if err != nil {
		return err
	}
	branch := unit("branch", w.origin)
	branch.Test, branch.Then, branch.Else = empty, exit, boundRemoval
	repeat.Items = []*Node{branch, unit("sequence", w.origin)}
	repeat.Items[1].Rule = &Commitment{"complete_before_next", w.origin}

	ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: result.ID, Type: result.Type, Origin: w.origin}, Rule: &Commitment{"copy_on_return", w.origin}, Origins: []Origin{w.origin}}
	root.Items = []*Node{createWork, createResult}
	if createDiscovered != nil {
		root.Items = append(root.Items, createDiscovered)
	}
	root.Items = append(root.Items, loadSeeds, repeat, ret)
	r.out.Body, err = r.bindSequences(r.sequenceBindings, root)
	if err != nil {
		return err
	}
	participants := []Reference{seeds, expansionSource}
	if w.stopping != nil {
		participants = append(participants, target)
	}
	r.out.Outcome = Outcome{Property: "process_worklist", Participants: participants, Origins: []Origin{w.origin}}
	r.out.Commitments["worklist_policy"] = Commitment{w.policy, w.origin}
	if w.admission != nil {
		r.out.Commitments["worklist_admission"] = Commitment{"absent_by_source_defined_linear_membership_then_record_then_schedule", w.admission.origin}
	}
	if w.stopping != nil {
		r.out.Commitments["worklist_stopping"] = Commitment{"append_then_exact_int64_equality_then_targeted_iteration_exit", w.stopping.origin}
	}
	return r.enclosePreparations(d)
}
