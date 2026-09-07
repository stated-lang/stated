package engineering

import (
	"fmt"
	"math"
)

func checkedInt64Add(a, b int64) (int64, bool) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, false
	}
	return a + b, true
}

func checkedInt64Subtract(a, b int64) (int64, bool) {
	if (b > 0 && a < math.MinInt64+b) || (b < 0 && a > math.MaxInt64+b) {
		return 0, false
	}
	return a - b, true
}

// Mutable accumulator storage is private to its owning value-scope activation.
// It contains one complete int64 or pair value; pair components are never
// independently mutable.
type runtimeAccumulator struct {
	id          string
	activation  uint64
	typ         string
	value       int64
	pair        Pair
	declaration *Node
}

func (e *evaluator) preflightScalar(n *Node) error {
	bad := func() error { return e.fail("execution_unsupported", "invalid scalar operation contract", n) }
	switch n.Kind {
	case "create_accumulator":
		if n.Type != "unit" || n.Binder == nil || n.Binder.ID == "" || (n.Binder.Type != "int64" && n.Binder.Type != "pair<int64,int64>") || n.Target == "" || (n.Integer == nil) == (n.Source == nil) || n.Source != nil && n.Source.Type != n.Binder.Type || n.Integer != nil && n.Binder.Type != "int64" {
			return bad()
		}
	case "replace_accumulator":
		if n.Type != "unit" || n.Source == nil || (n.Source.Type != "int64" && n.Source.Type != "pair<int64,int64>") || n.Right == nil || n.Right.Type != n.Source.Type || len(n.Items) != 0 {
			return bad()
		}
	case "checked_add_store":
		if n.Type != "unit" || n.Source == nil || n.Source.Type != "int64" || n.Left == nil || n.Left.Type != "int64" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Rule == nil || n.Rule.Value != "checked_int64_add" {
			return bad()
		}
	case "integer_literal":
		if n.Type != "int64" || n.Integer == nil {
			return bad()
		}
	case "integer_value", "return_integer":
		if n.Type != "int64" || n.Source == nil || n.Source.Type != "int64" {
			return bad()
		}
	case "return_pair":
		if n.Type != "pair<int64,int64>" || n.Source == nil || n.Source.Type != n.Type {
			return bad()
		}
	case "construct_pair":
		if n.Type != "pair<int64,int64>" || len(n.Items) != 2 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Items[1] == nil || n.Items[1].Type != "int64" {
			return bad()
		}
	case "first_component", "second_component":
		if n.Type != "int64" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "pair<int64,int64>" {
			return bad()
		}
	case "checked_add_value":
		if n.Type != "int64" || len(n.Items) != 2 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Items[1] == nil || n.Items[1].Type != "int64" || n.Rule == nil || n.Rule.Value != "checked_int64_add" {
			return bad()
		}
	case "checked_subtract_value":
		if n.Type != "int64" || len(n.Items) != 2 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Items[1] == nil || n.Items[1].Type != "int64" || n.Rule == nil || n.Rule.Value != "checked_int64_subtract" {
			return bad()
		}
	case "checked_divide_value":
		if n.Type != "int64" || len(n.Items) != 2 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Items[1] == nil || n.Items[1].Type != "int64" || n.Rule == nil || n.Rule.Value != "checked_int64_divide_toward_zero" {
			return bad()
		}
	case "indexed_read":
		if n.Type != "int64" || n.ID == "" || n.Source == nil || n.Source.Type != "sequence<int64>" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Rule == nil || n.Rule.Value != "zero_based_checked_read" {
			return bad()
		}
	case "row_read":
		if n.Type != "sequence<int64>" || n.ID == "" || n.Source == nil || n.Source.Type != "sequence<sequence<int64>>" || len(n.Items) != 1 || n.Items[0] == nil || n.Items[0].Type != "int64" || n.Rule == nil || n.Rule.Value != "zero_based_checked_row_selection" {
			return bad()
		}
	case "sequence_length":
		if n.Type != "int64" || n.ID == "" || n.Source == nil || n.Source.Type != "sequence<int64>" || len(n.Items) != 0 || n.Rule == nil || n.Rule.Value != "stored_sequence_length" {
			return bad()
		}
	}
	return nil
}

func (e *evaluator) evalScalar(n *Node, env *activation, id uint64) (flow, error) {
	switch n.Kind {
	case "create_accumulator":
		owner := env.target(n.Target)
		if owner == nil {
			return flow{}, e.fail("execution_state", "accumulator owner is not active", n)
		}
		if _, exists := owner.values[n.Binder.ID]; exists {
			return flow{}, e.fail("execution_state", "accumulator is already initialized", n)
		}
		value := int64(0)
		pair := Pair{}
		var initial TraceOperand
		if n.Integer != nil {
			value = *n.Integer
		} else if n.Binder.Type == "int64" {
			operand, err := e.scalar(n.Source, env, n)
			if err != nil {
				return flow{}, err
			}
			value = operand.Value
			initial = operand
		} else {
			var err error
			var source string
			var activation uint64
			pair, source, activation, err = e.pair(n.Source, env, n)
			if err != nil {
				return flow{}, err
			}
			initial = TraceOperand{Reference: n.Source.ID, ReferenceActivation: env.referenceActivation(n.Source.ID), Source: source, SourceActivation: activation}
		}
		accumulator := &runtimeAccumulator{id: n.Binder.ID, activation: id, typ: n.Binder.Type, value: value, pair: pair, declaration: n}
		owner.values[accumulator.id] = cell{scalar: n.Binder.Type == "int64", pairValue: n.Binder.Type == "pair<int64,int64>", accumulator: accumulator}
		owner.accumulators = append(owner.accumulators, accumulator)
		event := TraceEvent{Kind: "accumulator_initialize", Source: accumulator.id, SourceActivation: id, Target: n.Target, TargetActivation: owner.id}
		if n.Source != nil {
			event.Left = &initial
		}
		if accumulator.typ == "int64" {
			event.Value = intValue(accumulator.value)
		} else {
			event.Pair = pairPointer(accumulator.pair)
		}
		e.emit(n, id, event)
		return flow{}, nil
	case "replace_accumulator":
		prior, ok := env.lookup(n.Source.ID)
		if !ok || prior.accumulator == nil {
			return flow{}, e.fail("execution_state", "replacement requires a private accumulator", n)
		}
		if prior.accumulator.typ == "int64" {
			updated, err := e.scalar(n.Right, env, n)
			if err != nil {
				return flow{}, err
			}
			old := prior.accumulator.value
			prior.accumulator.value = updated.Value
			e.emit(n, id, TraceEvent{Kind: "accumulator_replace", Source: prior.accumulator.id, SourceActivation: prior.accumulator.activation, Prior: intValue(old), Value: intValue(updated.Value)})
		} else {
			updated, _, _, err := e.pair(n.Right, env, n)
			if err != nil {
				return flow{}, err
			}
			old := prior.accumulator.pair
			prior.accumulator.pair = updated
			e.emit(n, id, TraceEvent{Kind: "accumulator_replace", Source: prior.accumulator.id, SourceActivation: prior.accumulator.activation, Target: n.Right.ID, TargetActivation: env.referenceActivation(n.Right.ID), PriorPair: pairPointer(old), Pair: pairPointer(updated)})
		}
		return flow{}, nil
	case "integer_literal":
		return flow{kind: integerResult, integer: *n.Integer, scalarReference: n.ID, scalarSource: n.ID, scalarActivation: id}, nil
	case "integer_value", "return_integer":
		operand, err := e.scalar(n.Source, env, n)
		if err != nil {
			return flow{}, err
		}
		if n.Kind == "return_integer" {
			e.emit(n, id, TraceEvent{Kind: "integer_return", Source: operand.Source, SourceActivation: operand.SourceActivation, Value: intValue(operand.Value), Occurrence: operand.Occurrence, ResultType: "int64"})
		}
		return flow{kind: integerResult, integer: operand.Value, scalarReference: operand.Reference, scalarSource: operand.Source, scalarActivation: operand.SourceActivation, scalarPosition: operand.Position, scalarOccurrence: operand.Occurrence}, nil
	case "return_pair":
		value, source, activation, err := e.pair(n.Source, env, n)
		if err != nil {
			return flow{}, err
		}
		e.emit(n, id, TraceEvent{Kind: "pair_return", Source: source, SourceActivation: activation, Pair: pairPointer(value), ResultType: n.Type})
		return flow{kind: pairResult, pair: value, scalarSource: source, scalarActivation: activation}, nil
	case "construct_pair":
		first, err := e.eval(n.Items[0], env)
		if err != nil {
			return flow{}, err
		}
		if first.kind != integerResult {
			return flow{}, e.fail("execution_state", "first pair component must return integer", n)
		}
		second, err := e.eval(n.Items[1], env)
		if err != nil {
			return flow{}, err
		}
		if second.kind != integerResult {
			return flow{}, e.fail("execution_state", "second pair component must return integer", n)
		}
		pair := Pair{First: first.integer, Second: second.integer}
		e.emit(n, id, TraceEvent{Kind: "pair_construct", Pair: pairPointer(pair), ResultType: n.Type,
			Left:  &TraceOperand{Reference: first.scalarReference, Value: first.integer, Source: first.scalarSource, SourceActivation: first.scalarActivation},
			Right: &TraceOperand{Reference: second.scalarReference, Value: second.integer, Source: second.scalarSource, SourceActivation: second.scalarActivation}})
		return flow{kind: pairResult, pair: pair, scalarSource: n.ID, scalarActivation: id}, nil
	case "first_component", "second_component":
		operand, err := e.eval(n.Items[0], env)
		if err != nil {
			return flow{}, err
		}
		if operand.kind != pairResult {
			return flow{}, e.fail("execution_state", "projection operand must return pair", n)
		}
		value := operand.pair.First
		if n.Kind == "second_component" {
			value = operand.pair.Second
		}
		e.emit(n, id, TraceEvent{Kind: n.Kind, Source: operand.scalarSource, SourceActivation: operand.scalarActivation, Value: intValue(value), Pair: pairPointer(operand.pair), ResultType: "int64"})
		return flow{kind: integerResult, integer: value, scalarReference: n.ID, scalarSource: n.ID, scalarActivation: id}, nil
	case "checked_add_value":
		left, err := e.eval(n.Items[0], env)
		if err != nil {
			return flow{}, err
		}
		if left.kind != integerResult {
			return flow{}, e.fail("execution_state", "left checked-add operand must return integer", n)
		}
		right, err := e.eval(n.Items[1], env)
		if err != nil {
			return flow{}, err
		}
		if right.kind != integerResult {
			return flow{}, e.fail("execution_state", "right checked-add operand must return integer", n)
		}
		result, ok := checkedInt64Add(left.integer, right.integer)
		if !ok {
			return flow{}, e.fail("execution_overflow", "checked signed-int64 addition overflow", n)
		}
		e.emit(n, id, TraceEvent{Kind: "checked_addition", Left: &TraceOperand{Value: left.integer, Source: left.scalarSource, SourceActivation: left.scalarActivation}, Right: &TraceOperand{Value: right.integer, Source: right.scalarSource, SourceActivation: right.scalarActivation}, Value: intValue(result), ResultType: "int64"})
		return flow{kind: integerResult, integer: result, scalarReference: n.ID, scalarSource: n.ID, scalarActivation: id}, nil
	case "checked_subtract_value", "checked_divide_value":
		left, err := e.eval(n.Items[0], env)
		if err != nil {
			return flow{}, err
		}
		if left.kind != integerResult {
			return flow{}, e.fail("execution_state", "left checked-arithmetic operand must return integer", n)
		}
		right, err := e.eval(n.Items[1], env)
		if err != nil {
			return flow{}, err
		}
		if right.kind != integerResult {
			return flow{}, e.fail("execution_state", "right checked-arithmetic operand must return integer", n)
		}
		// A distinct validation charge follows both completed operands. A budget may
		// therefore interrupt before validation and successful event publication.
		if err := e.charge(n); err != nil {
			return flow{}, err
		}
		var result int64
		kind := "checked_subtraction"
		if n.Kind == "checked_subtract_value" {
			var ok bool
			result, ok = checkedInt64Subtract(left.integer, right.integer)
			if !ok {
				return flow{}, e.fail("execution_overflow", "checked signed-int64 subtraction overflow", n)
			}
		} else {
			kind = "checked_division"
			if right.integer == 0 {
				return flow{}, e.fail("execution_division_by_zero", "checked signed-int64 division by zero", n)
			}
			if left.integer == math.MinInt64 && right.integer == -1 {
				return flow{}, e.fail("execution_overflow", "checked signed-int64 division overflow", n)
			}
			result = left.integer / right.integer
		}
		e.emit(n, id, TraceEvent{Kind: kind, Left: &TraceOperand{Reference: left.scalarReference, Value: left.integer, Source: left.scalarSource, SourceActivation: left.scalarActivation}, Right: &TraceOperand{Reference: right.scalarReference, Value: right.integer, Source: right.scalarSource, SourceActivation: right.scalarActivation}, Value: intValue(result), ResultType: "int64"})
		return flow{kind: integerResult, integer: result, scalarReference: n.ID, scalarSource: n.ID, scalarActivation: id}, nil
	case "indexed_read":
		positionResult, err := e.eval(n.Items[0], env)
		if err != nil {
			return flow{}, err
		}
		if positionResult.kind != integerResult {
			return flow{}, e.fail("execution_state", "indexed-read position must return integer", n)
		}
		// The scalar node's ordinary charge covers position-expression entry. This
		// second charge is the foundational random access itself, giving budgets a
		// boundary after the position has completed and before source access.
		if err := e.charge(n); err != nil {
			return flow{}, err
		}
		source, err := e.source(n.Source, env, n)
		if err != nil {
			return flow{}, err
		}
		attempted := positionResult.integer
		if attempted < 0 || attempted >= int64(len(source.values)) {
			return flow{}, e.fail("execution_bounds", fmt.Sprintf("indexed-read position %d is outside sequence length %d", attempted, len(source.values)), n)
		}
		index := int(attempted)
		value := source.values[index]
		if e.options.Trace {
			operand := TraceOperand{Reference: positionResult.scalarReference, ReferenceActivation: env.referenceActivation(positionResult.scalarReference), Value: attempted, Source: positionResult.scalarSource, SourceActivation: positionResult.scalarActivation, Position: positionResult.scalarPosition}
			e.emit(n, id, TraceEvent{Kind: "indexed_read", Source: source.id, SourceActivation: source.activation, Position: position(index), Length: position(len(source.values)), Value: intValue(value), Left: &operand, ResultType: "int64"})
		}
		return flow{kind: integerResult, integer: value, scalarReference: n.ID, scalarSource: n.ID, scalarActivation: id}, nil
	case "row_read":
		positionResult, err := e.eval(n.Items[0], env)
		if err != nil {
			return flow{}, err
		}
		if positionResult.kind != integerResult {
			return flow{}, e.fail("execution_state", "row-selection position must return integer", n)
		}
		// Position completes before this separately charged constant-time access.
		if err := e.charge(n); err != nil {
			return flow{}, err
		}
		source, err := e.nestedSource(n.Source, env, n)
		if err != nil {
			return flow{}, err
		}
		attempted := positionResult.integer
		if attempted < 0 || attempted >= int64(len(source.rows)) {
			return flow{}, e.fail("execution_bounds", fmt.Sprintf("row-selection position %d is outside outer sequence length %d", attempted, len(source.rows)), n)
		}
		index := int(attempted)
		row := &runtimeSequence{id: fmt.Sprintf("%s/row/%d", source.id, index), activation: id, values: source.rows[index]}
		if e.options.Trace {
			e.execution.rowSnapshots++
			contents := make([]int64, len(row.values))
			copy(contents, row.values)
			event := TraceEvent{Kind: "row_read", Source: source.id, SourceActivation: source.activation, Position: position(index), Length: position(len(row.values)), ResultType: "sequence<int64>", Contents: &contents, Left: &TraceOperand{Reference: positionResult.scalarReference, ReferenceActivation: env.referenceActivation(positionResult.scalarReference), Value: attempted, Source: positionResult.scalarSource, SourceActivation: positionResult.scalarActivation, Position: positionResult.scalarPosition, Occurrence: positionResult.scalarOccurrence}}
			e.emit(n, id, event)
		}
		return flow{kind: sequenceResult, sequence: row}, nil
	case "sequence_length":
		// Node entry and this representation-observation charge form the entire
		// operation cost. Neither depends on the number of stored elements.
		if err := e.charge(n); err != nil {
			return flow{}, err
		}
		source, err := e.source(n.Source, env, n)
		if err != nil {
			return flow{}, err
		}
		value := int64(len(source.values))
		e.emit(n, id, TraceEvent{Kind: "sequence_length", Source: source.id, SourceActivation: source.activation, Length: position(len(source.values)), Value: intValue(value), ResultType: "int64"})
		return flow{kind: integerResult, integer: value, scalarReference: n.ID, scalarSource: n.ID, scalarActivation: id}, nil
	case "checked_add_store":
		prior, ok := env.lookup(n.Source.ID)
		if !ok || prior.accumulator == nil {
			return flow{}, e.fail("execution_state", "update requires a private accumulator", n)
		}
		contribution, err := e.eval(n.Items[0], env)
		if err != nil {
			return flow{}, err
		}
		if contribution.kind != integerResult {
			return flow{}, e.fail("execution_state", "contribution must return integer", n)
		}
		occurrence, err := e.scalar(n.Left, env, n)
		if err != nil {
			return flow{}, err
		}
		a, b := prior.accumulator.value, contribution.integer
		// The bound subtraction is safe for the corresponding sign of b. Perform
		// the addition only after checking, preserving sequential overflow behavior.
		result, ok := checkedInt64Add(a, b)
		if !ok {
			return flow{}, e.fail("execution_overflow", "checked signed-int64 addition overflow", n)
		}
		prior.accumulator.value = result
		e.emit(n, id, TraceEvent{Kind: "accumulator_update", Source: prior.accumulator.id, SourceActivation: prior.accumulator.activation, Left: &occurrence, Position: occurrence.Position, Prior: intValue(a), Contribution: intValue(b), Value: intValue(result)})
		return flow{}, nil
	}
	return flow{}, e.fail("execution_unsupported", "unknown scalar operation", n)
}
