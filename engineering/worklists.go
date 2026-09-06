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
	expansionSource, err := r.participant(w.expansionSource, "sequence<int64>")
	if err != nil {
		return err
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

	workRef := Reference{ID: work.ID, Type: "worklist<int64>", Origin: w.origin}
	loadSeeds, seedValue := r.traverse(seeds, w.origin, &w.origin)
	seedInsert := unit("worklist_insert", w.origin)
	seedInsert.Source, seedInsert.Left, seedInsert.Policy = &workRef, &seedValue, w.policy
	seedInsert.Rule = &Commitment{"append_pending_occurrence", w.origin}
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
	expansionInsert := unit("worklist_insert", w.origin)
	expansionInsert.Source, expansionInsert.Left, expansionInsert.Policy = &workRef, &expansionValue, w.policy
	expansionInsert.Rule = &Commitment{"append_pending_occurrence", w.origin}
	insertExpansion.Items = []*Node{expansionInsert}
	boundExpansion, err := r.consumeResult(producer, expansionBinder, insertExpansion, w.expansion.origin)
	if err != nil {
		return err
	}
	cycle := unit("sequence", w.origin)
	cycle.Rule = &Commitment{"complete_before_next", w.origin}
	cycle.Items = []*Node{appendResult, boundExpansion}
	boundRemoval, err := r.consumeResult(remove, removedBinder, cycle, w.origin)
	if err != nil {
		return err
	}
	branch := unit("branch", w.origin)
	branch.Test, branch.Then, branch.Else = empty, exit, boundRemoval
	repeat.Items = []*Node{branch, unit("sequence", w.origin)}
	repeat.Items[1].Rule = &Commitment{"complete_before_next", w.origin}

	ret := &Node{Kind: "return_value", Type: "sequence<int64>", Source: &Reference{ID: result.ID, Type: result.Type, Origin: w.origin}, Rule: &Commitment{"copy_on_return", w.origin}, Origins: []Origin{w.origin}}
	root.Items = []*Node{createWork, createResult, loadSeeds, repeat, ret}
	r.out.Body, err = r.bindSequences(r.sequenceBindings, root)
	if err != nil {
		return err
	}
	r.out.Outcome = Outcome{Property: "process_worklist", Participants: []Reference{seeds, expansionSource}, Origins: []Origin{w.origin}}
	r.out.Commitments["worklist_policy"] = Commitment{w.policy, w.origin}
	return r.enclosePreparations(d)
}
