package engineering

import "math"

// Mutable scalar storage is private to its owning value-scope activation.
// Inputs and bound integer results are immutable scalar cells, never accumulators.
type runtimeAccumulator struct {
	id          string
	activation  uint64
	value       int64
	declaration *Node
}

func (e *evaluator) preflightScalar(n *Node) error {
	bad := func() error { return e.fail("execution_unsupported", "invalid scalar operation contract", n) }
	switch n.Kind {
	case "create_accumulator":
		if n.Type != "unit" || n.Binder == nil || n.Binder.ID == "" || n.Binder.Type != "int64" || n.Target == "" || n.Integer == nil || *n.Integer != 0 {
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
		accumulator := &runtimeAccumulator{id: n.Binder.ID, activation: id, value: *n.Integer, declaration: n}
		owner.values[accumulator.id] = cell{scalar: true, accumulator: accumulator}
		owner.accumulators = append(owner.accumulators, accumulator)
		e.emit(n, id, TraceEvent{Kind: "accumulator_initialize", Source: accumulator.id, SourceActivation: id, Value: intValue(accumulator.value), Target: n.Target, TargetActivation: owner.id})
		return flow{}, nil
	case "integer_literal":
		return flow{kind: integerResult, integer: *n.Integer}, nil
	case "integer_value", "return_integer":
		operand, err := e.scalar(n.Source, env, n)
		if err != nil {
			return flow{}, err
		}
		if n.Kind == "return_integer" {
			e.emit(n, id, TraceEvent{Kind: "integer_return", Source: operand.Source, SourceActivation: operand.SourceActivation, Value: intValue(operand.Value), ResultType: "int64"})
		}
		return flow{kind: integerResult, integer: operand.Value, scalarSource: operand.Source, scalarActivation: operand.SourceActivation}, nil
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
		if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
			return flow{}, e.fail("execution_overflow", "checked signed-int64 addition overflow", n)
		}
		result := a + b
		prior.accumulator.value = result
		e.emit(n, id, TraceEvent{Kind: "accumulator_update", Source: prior.accumulator.id, SourceActivation: prior.accumulator.activation, Left: &occurrence, Position: occurrence.Position, Prior: intValue(a), Contribution: intValue(b), Value: intValue(result)})
		return flow{}, nil
	}
	return flow{}, e.fail("execution_unsupported", "unknown scalar operation", n)
}
