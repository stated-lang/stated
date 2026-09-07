package engineering

// resolveTabulation composes existing general relationships into one
// append-only schedule. The private table is also passed as a read-only
// sequence capability to the ordinary recurrence definition. No copy is
// required at that boundary: definition source has no syntax that can mutate
// an input sequence, while the append remains outside the invocation.
func (r *resolver) resolveTabulation(d *rawDocument) error {
	t := d.tabulation
	seeds, err := r.participant(t.seeds, "sequence<int64>")
	if err != nil {
		return err
	}
	requested, err := r.scalar(t.length)
	if err != nil {
		return err
	}
	parameterRole, sourceRole, oldFrame := parameterizedIntegerParticipants(t.recurrence.term)
	externalParameterRole, externalSourceRole, inputRole, externalFrame := externallyParameterizedIntegerParticipants(t.recurrence.term)
	if (!oldFrame && !externalFrame) || t.recurrence.term.Realization == nil {
		return &Diagnostic{Category: "type", Message: "tabulation recurrence must consume a sequence source and int64 parameter and return int64", At: t.recurrence.origin}
	}
	if oldFrame && t.external != nil {
		return &Diagnostic{Category: "type", Message: "historical tabulation recurrence does not accept an external source", At: t.external.origin}
	}
	var external Reference
	if externalFrame {
		if t.external == nil {
			return &Diagnostic{Category: "participant", Message: "external-source recurrence requires an explicit sequence", At: t.recurrence.origin}
		}
		parameterRole, sourceRole = externalParameterRole, externalSourceRole
		external, err = r.participant(*t.external, "sequence<int64>")
		if err != nil {
			return err
		}
	}

	resultType, property := "sequence<int64>", "append_only_tabulation"
	if t.finalObservation != nil {
		resultType, property = "int64", "tabulation_final_observation"
	}
	root := &Node{Kind: "value_scope", Type: resultType, ID: r.id("tabulationScope"), Rule: &Commitment{"copy_on_return", d.origin}, Origins: []Origin{d.origin}}
	if t.finalObservation != nil {
		root.Rule = &Commitment{"copy_value", d.origin}
	}
	participants := []Reference{seeds, requested}
	if externalFrame {
		participants = append(participants, external)
	}
	r.out.Outcome = Outcome{Property: property, Participants: participants, Origins: []Origin{d.origin, vo(t.recurrence.term)}}

	table, create := r.create("sequence", d.origin)
	table.Owner = root.ID
	table.Lifetime = Commitment{"private_until_scope_returns", d.origin}
	tableRef := Reference{ID: table.ID, Type: "sequence<int64>", Origin: d.origin}

	copySeeds, seedValue := r.traverse(seeds, t.seeds.origin, &t.seeds.origin)
	copySeeds.Items = []*Node{r.update(table, seedValue, t.seeds.origin)}

	repeat := unit("repeat", d.origin)
	repeat.ID = r.id("tabulation")
	repeat.Rule = &Commitment{"pre_update_targeted_exit", d.origin}

	lengthNode := &Node{Kind: "sequence_length", Type: "int64", ID: r.id("tableLength"), Source: &tableRef, Rule: &Commitment{"stored_sequence_length", d.origin}, Origins: []Origin{d.origin}}
	lengthBinder := Binder{ID: r.id("nextPosition"), Type: "int64", Origin: d.origin}
	lengthRef := Reference{ID: lengthBinder.ID, Type: "int64", Origin: d.origin}

	guard := &Node{Kind: "greater_than", Type: "boolean", Left: &requested, Right: &lengthRef, Rule: &Commitment{"exact_int64", d.origin}, Origins: []Origin{d.origin}}
	branch := unit("branch", d.origin)
	branch.Test = guard

	actuals := map[string]Reference{sourceRole: tableRef, parameterRole: lengthRef}
	if externalFrame {
		actuals[inputRole] = external
	}
	instance, err := r.instantiate(*t.recurrence.term.Realization, actuals, t.recurrence.origin)
	if err != nil {
		return err
	}
	instance.Origins = append(instance.Origins, vo(t.recurrence.term))
	resultBinder := Binder{ID: r.id("recurrenceResult"), Type: "int64", Origin: t.recurrence.origin}
	resultRef := Reference{ID: resultBinder.ID, Type: "int64", Origin: t.recurrence.origin}
	appendResult := r.update(table, resultRef, t.recurrence.origin)
	appendResult.Origins = append(appendResult.Origins, vo(t.recurrence.term))
	boundResult, err := r.consumeResult(instance, resultBinder, appendResult, t.recurrence.origin)
	if err != nil {
		return err
	}
	branch.Then = boundResult
	branch.Else = unit("exit_iteration", d.origin)
	branch.Else.Target = repeat.ID
	guarded, err := r.consumeResult(lengthNode, lengthBinder, branch, d.origin)
	if err != nil {
		return err
	}
	repeat.Items = []*Node{guarded}

	var ret *Node
	if t.finalObservation == nil {
		ret = &Node{Kind: "return_value", Type: "sequence<int64>", Source: &tableRef, Rule: &Commitment{"copy_on_return", d.origin}, Origins: []Origin{d.origin}}
	} else {
		outerBindings := r.sequenceBindings
		r.sequenceBindings = nil
		outerScoped := r.scopedSequences
		r.scopedSequences = map[string]Reference{"tabulation": tableRef}
		observation, observationErr := r.resolveObservation(t.finalObservation, nil, "final", "tabulation")
		r.scopedSequences = outerScoped
		if observationErr != nil {
			r.sequenceBindings = outerBindings
			return observationErr
		}
		ret, err = r.consumeObservation(observation, t.finalObservation.origin, func(observed Reference) *Node {
			return &Node{Kind: "return_integer", Type: "int64", Source: &observed, Origins: []Origin{t.finalObservation.origin}}
		})
		if err != nil {
			r.sequenceBindings = outerBindings
			return err
		}
		ret, err = r.bindSequences(r.sequenceBindings, ret)
		r.sequenceBindings = outerBindings
		if err != nil {
			return err
		}
	}
	root.Items = []*Node{create, copySeeds, repeat, ret}
	r.out.Body, err = r.bindSequences(r.sequenceBindings, root)
	if err != nil {
		return err
	}
	return r.enclosePreparations(d)
}
