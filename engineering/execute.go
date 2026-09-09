package engineering

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

const DefaultStepBudget uint64 = 100000

// RuntimeValue deliberately keeps inputs separate from internal mutable stores.
type RuntimeValue struct {
	typ      string
	integer  int64
	pair     Pair
	sequence []int64
	nested   [][]int64
}

func RuntimeInt(n int64) RuntimeValue { return RuntimeValue{typ: "int64", integer: n} }
func RuntimePair(first, second int64) RuntimeValue {
	return RuntimeValue{typ: "pair<int64,int64>", pair: Pair{First: first, Second: second}}
}
func RuntimeSequence(values []int64) RuntimeValue {
	return RuntimeValue{typ: "sequence<int64>", sequence: values}
}
func RuntimeNestedSequence(values [][]int64) RuntimeValue {
	return RuntimeValue{typ: "sequence<sequence<int64>>", nested: values}
}

// Pair is the one bounded immutable product value supported by the runtime.
type Pair struct {
	First  int64
	Second int64
}

func (p Pair) MarshalJSON() ([]byte, error) { return json.Marshal([2]int64{p.First, p.Second}) }

type ExecutionOptions struct {
	StepBudget uint64
	Trace      bool
}
type Execution struct {
	// Exactly one result field is non-nil on success; all are nil on error.
	// Collection owns its mutable API slice independently of inputs/other runs.
	Result     *bool        `json:"result,omitempty"`
	Collection *[]int64     `json:"-"`
	Integer    *int64       `json:"-"`
	Pair       *Pair        `json:"-"`
	Steps      uint64       `json:"steps"`
	Trace      []TraceEvent `json:"trace,omitempty"`
	// Package-private counters make trace-allocation tests execution-local.
	pendingSnapshots uint64
	rowSnapshots     uint64
}

// MarshalJSON preserves historical boolean/sequence shapes and gives integer
// and pair values explicit stable result-type tags.
func (x Execution) MarshalJSON() ([]byte, error) {
	if x.Pair != nil {
		return json.Marshal(struct {
			ResultType string       `json:"result_type"`
			Result     Pair         `json:"result"`
			Steps      uint64       `json:"steps"`
			Trace      []TraceEvent `json:"trace,omitempty"`
		}{"pair<int64,int64>", *x.Pair, x.Steps, x.Trace})
	}
	if x.Integer != nil {
		return json.Marshal(struct {
			ResultType string       `json:"result_type"`
			Result     int64        `json:"result"`
			Steps      uint64       `json:"steps"`
			Trace      []TraceEvent `json:"trace,omitempty"`
		}{"int64", *x.Integer, x.Steps, x.Trace})
	}
	type legacy Execution
	if x.Collection == nil {
		return json.Marshal(legacy(x))
	}
	return json.Marshal(struct {
		ResultType string       `json:"result_type"`
		Result     []int64      `json:"result"`
		Steps      uint64       `json:"steps"`
		Trace      []TraceEvent `json:"trace,omitempty"`
	}{"sequence<int64>", *x.Collection, x.Steps, x.Trace})
}

type TraceOperand struct {
	Reference           string `json:"reference"`
	ReferenceActivation uint64 `json:"reference_activation,omitempty"`
	Value               int64  `json:"value"`
	Source              string `json:"source,omitempty"`
	SourceActivation    uint64 `json:"source_activation,omitempty"`
	Position            *int   `json:"position,omitempty"`
	Occurrence          uint64 `json:"occurrence,omitempty"`
}
type TraceEvent struct {
	Prior            *int64         `json:"prior,omitempty"`
	PriorPair        *Pair          `json:"prior_pair,omitempty"`
	Contribution     *int64         `json:"contribution,omitempty"`
	Step             uint64         `json:"step"`
	Kind             string         `json:"kind"`
	ResultType       string         `json:"result_type,omitempty"`
	Length           *int           `json:"length,omitempty"`
	Node             string         `json:"node"`
	SemanticID       string         `json:"semantic_id,omitempty"`
	Activation       uint64         `json:"activation"`
	Origin           Origin         `json:"origin"`
	Source           string         `json:"source,omitempty"`
	SourceActivation uint64         `json:"source_activation,omitempty"`
	Position         *int           `json:"position,omitempty"`
	Value            *int64         `json:"value,omitempty"`
	Pair             *Pair          `json:"pair,omitempty"`
	Left             *TraceOperand  `json:"left,omitempty"`
	Right            *TraceOperand  `json:"right,omitempty"`
	Result           *bool          `json:"result,omitempty"`
	Target           string         `json:"target,omitempty"`
	TargetActivation uint64         `json:"target_activation,omitempty"`
	Definition       string         `json:"definition,omitempty"`
	Reason           string         `json:"reason,omitempty"`
	Policy           string         `json:"policy,omitempty"`
	Occurrence       uint64         `json:"occurrence,omitempty"`
	Pending          *[]int64       `json:"pending,omitempty"`
	Contents         *[]int64       `json:"contents,omitempty"`
	Bindings         []TraceBinding `json:"bindings,omitempty"`
}

// TraceBinding records the actual value or sequence identity received by an
// ordinary definition activation. It is observational only and performs no
// evaluator operation or charge.
type TraceBinding struct {
	Formal           string `json:"formal"`
	Actual           string `json:"actual"`
	ActualActivation uint64 `json:"actual_activation,omitempty"`
	Type             string `json:"type"`
	Value            *int64 `json:"value,omitempty"`
	Source           string `json:"source,omitempty"`
	SourceActivation uint64 `json:"source_activation,omitempty"`
	Occurrence       uint64 `json:"occurrence,omitempty"`
}

// DecodeRuntimeInputs validates JSON against declared input IDs/types without
// passing integer payloads through interface{} or float64.
func DecodeRuntimeInputs(data []byte, inputs []Input) (map[string]RuntimeValue, error) {
	raw := map[string]json.RawMessage{}
	if err := Decode(data, &raw); err != nil {
		return nil, &Diagnostic{Category: "runtime_input", Message: err.Error(), At: Origin{Kind: "runtime_input"}}
	}
	out := map[string]RuntimeValue{}
	declared := map[string]Input{}
	for _, in := range inputs {
		declared[in.ID] = in
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		in, ok := declared[key]
		if !ok {
			return nil, inputError(key, "unknown runtime input")
		}
		b := bytes.TrimSpace(raw[key])
		if len(b) == 0 || bytes.Equal(b, []byte("null")) {
			return nil, inputError(key, "null is not a supported typed value")
		}
		switch in.Type {
		case "int64":
			var n int64
			if err := json.Unmarshal(b, &n); err != nil {
				return nil, inputError(key, "expected signed 64-bit integer")
			}
			out[key] = RuntimeInt(n)
		case "pair<int64,int64>":
			var elements []json.RawMessage
			if b[0] != '[' || json.Unmarshal(b, &elements) != nil || len(elements) != 2 {
				return nil, inputError(key, "expected exactly two signed 64-bit integers")
			}
			var values [2]int64
			for i, element := range elements {
				if bytes.Equal(bytes.TrimSpace(element), []byte("null")) || json.Unmarshal(element, &values[i]) != nil {
					return nil, inputError(key, fmt.Sprintf("component %d must be a signed 64-bit integer", i))
				}
			}
			out[key] = RuntimePair(values[0], values[1])
		case "sequence<int64>":
			// Decode elements individually: encoding/json otherwise accepts null as zero.
			var elements []json.RawMessage
			if b[0] != '[' || json.Unmarshal(b, &elements) != nil {
				return nil, inputError(key, "expected integer sequence")
			}
			values := make([]int64, len(elements))
			for i, element := range elements {
				if bytes.Equal(bytes.TrimSpace(element), []byte("null")) || json.Unmarshal(element, &values[i]) != nil {
					return nil, inputError(key, fmt.Sprintf("element %d must be a signed 64-bit integer", i))
				}
			}
			out[key] = RuntimeSequence(values)
		case "sequence<sequence<int64>>":
			var rows []json.RawMessage
			if b[0] != '[' || json.Unmarshal(b, &rows) != nil {
				return nil, inputError(key, "expected sequence of integer sequences")
			}
			values := make([][]int64, len(rows))
			for i, row := range rows {
				trimmed := bytes.TrimSpace(row)
				var elements []json.RawMessage
				if len(trimmed) == 0 || trimmed[0] != '[' || json.Unmarshal(trimmed, &elements) != nil {
					return nil, inputError(key, fmt.Sprintf("row %d must be an integer sequence", i))
				}
				values[i] = make([]int64, len(elements))
				for j, element := range elements {
					if bytes.Equal(bytes.TrimSpace(element), []byte("null")) || json.Unmarshal(element, &values[i][j]) != nil {
						return nil, inputError(key, fmt.Sprintf("row %d element %d must be a signed 64-bit integer", i, j))
					}
				}
			}
			out[key] = RuntimeNestedSequence(values)
		default:
			return nil, inputError(key, "unsupported runtime input type: "+in.Type)
		}
	}
	for _, in := range inputs {
		if _, ok := out[in.ID]; !ok {
			return nil, inputError(in.ID, "missing runtime input")
		}
	}
	return out, nil
}
func inputError(id, msg string) *Diagnostic {
	return &Diagnostic{Category: "runtime_input", Message: msg, Reference: id, At: Origin{Kind: "runtime_input", Path: id}}
}

type runtimeSequence struct {
	id          string
	activation  uint64
	values      []int64
	mutable     bool
	declaration *Node
}
type runtimeNestedSequence struct {
	id         string
	activation uint64
	rows       [][]int64
}
type pendingOccurrence struct {
	id     uint64
	value  int64
	source TraceOperand
}
type runtimeWorklist struct {
	id          string
	activation  uint64
	policy      string
	pending     []pendingOccurrence
	head        int
	next        uint64
	declaration *Node
}
type cell struct {
	accumulator      *runtimeAccumulator
	scalarSource     string
	scalarActivation uint64
	integer          int64
	scalar           bool
	pair             Pair
	pairValue        bool
	sequence         *runtimeSequence
	nested           *runtimeNestedSequence
	position         *int
	occurrence       uint64
	worklist         *runtimeWorklist
	boolean          bool
	booleanValue     bool
}
type activation struct {
	parent       *activation
	values       map[string]cell
	scope        string
	id           uint64
	owned        []*runtimeSequence
	accumulators []*runtimeAccumulator
	worklists    []*runtimeWorklist
}

func (a *activation) lookup(id string) (cell, bool) {
	for f := a; f != nil; f = f.parent {
		if v, ok := f.values[id]; ok {
			return v, true
		}
	}
	return cell{}, false
}
func (a *activation) referenceActivation(id string) uint64 {
	for f := a; f != nil; f = f.parent {
		if _, ok := f.values[id]; ok {
			return f.id
		}
	}
	return 0
}
func (a *activation) target(id string) *activation {
	for f := a; f != nil; f = f.parent {
		if f.scope == id {
			return f
		}
	}
	return nil
}

type flowKind uint8

const (
	continuation flowKind = iota
	booleanResult
	sequenceResult
	integerResult
	pairResult
	targetedStop
)

type flow struct {
	integer          int64
	pair             Pair
	scalarReference  string
	scalarSource     string
	scalarActivation uint64
	scalarPosition   *int
	scalarOccurrence uint64
	sequence         *runtimeSequence
	kind             flowKind
	value            bool
	target           *activation
}
type evaluator struct {
	options   ExecutionOptions
	execution Execution
	paths     map[*Node]string
	next      uint64
}

func nodeOrigin(n *Node) Origin {
	if n != nil && len(n.Origins) > 0 {
		return n.Origins[0]
	}
	return Origin{Kind: "composition"}
}
func runtimeError(category, msg string, n *Node, path string) *Diagnostic {
	return &Diagnostic{Category: category, Message: msg, Reference: path, At: nodeOrigin(n)}
}
func (e *evaluator) fail(category, msg string, n *Node) error {
	return runtimeError(category, msg, n, e.paths[n])
}
func (e *evaluator) charge(n *Node) error {
	if e.execution.Steps >= e.options.StepBudget {
		return e.fail("execution_budget", fmt.Sprintf("execution step budget exhausted after %d steps", e.execution.Steps), n)
	}
	e.execution.Steps++
	return nil
}
func (e *evaluator) emit(n *Node, act uint64, event TraceEvent) {
	if !e.options.Trace {
		return
	}
	event.Step = e.execution.Steps
	event.Node = e.paths[n]
	event.Activation = act
	event.Origin = nodeOrigin(n)
	event.SemanticID = n.ID
	if event.SemanticID == "" && n.Binder != nil {
		event.SemanticID = n.Binder.ID
	}
	if event.SemanticID == "" && n.Store != nil {
		event.SemanticID = n.Store.ID
	}
	e.execution.Trace = append(e.execution.Trace, event)
}

// emitWorklist is deliberately responsible for snapshot construction. Calling
// emit with an already-built snapshot would allocate even when tracing is off.
func (e *evaluator) emitWorklist(n *Node, act uint64, event TraceEvent, work *runtimeWorklist) {
	if !e.options.Trace {
		return
	}
	event.Pending = e.pendingSnapshot(work)
	e.emit(n, act, event)
}
func boolValue(v bool) *bool   { return &v }
func intValue(v int64) *int64  { return &v }
func pairPointer(v Pair) *Pair { return &v }
func position(v int) *int      { return &v }

// Execute creates all state locally. The composition and supplied slices are read-only.
func Execute(c *Composition, inputs map[string]RuntimeValue, options ExecutionOptions) (Execution, error) {
	if c != nil && c.ProjectFunction != "" {
		return Execution{}, &Diagnostic{Category: "project_unsupported", Message: "named functions require CompileGoProject; single-body execution is unsupported", Reference: c.ProjectFunction, At: Origin{Kind: "composition"}}
	}
	e := &evaluator{options: options, paths: map[*Node]string{}}
	if options.StepBudget == 0 {
		return e.execution, &Diagnostic{Category: "execution_budget", Message: "step budget must be positive", At: Origin{Kind: "execution_options"}}
	}
	if c == nil || c.Body == nil {
		return e.execution, runtimeError("execution_unsupported", "missing compiled body", nil, "body")
	}
	root := &activation{values: map[string]cell{}}
	declared := map[string]bool{}
	var nestedInputActivation uint64
	for _, in := range c.Inputs {
		declared[in.ID] = true
		v, ok := inputs[in.ID]
		if !ok {
			return e.execution, inputError(in.ID, "missing runtime input")
		}
		if v.typ != in.Type {
			return e.execution, inputError(in.ID, "expected "+in.Type+", got "+v.typ)
		}
		switch v.typ {
		case "int64":
			root.values["input:"+in.ID] = cell{integer: v.integer, scalar: true}
		case "pair<int64,int64>":
			root.values["input:"+in.ID] = cell{pair: v.pair, pairValue: true}
		case "sequence<int64>":
			root.values["input:"+in.ID] = cell{sequence: &runtimeSequence{id: "input:" + in.ID, values: v.sequence}}
		case "sequence<sequence<int64>>":
			nestedInputActivation++
			root.values["input:"+in.ID] = cell{nested: &runtimeNestedSequence{id: "input:" + in.ID, activation: nestedInputActivation, rows: v.nested}}
		default:
			return e.execution, inputError(in.ID, "unsupported input type")
		}
	}
	extra := []string{}
	for name := range inputs {
		if !declared[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		return e.execution, inputError(extra[0], "unknown runtime input")
	}
	if err := validateControlExitTargets(c.Body, nil, nil, map[*Node]bool{}); err != nil {
		return e.execution, err
	}
	if err := e.preflight(c.Body, "body"); err != nil {
		return e.execution, err
	}
	result, err := e.eval(c.Body, root)
	if err != nil {
		return e.execution, err
	}
	switch {
	case result.kind == booleanResult && c.Body.Type == "boolean":
		e.execution.Result = boolValue(result.value)
	case result.kind == integerResult && c.Body.Type == "int64":
		e.execution.Integer = intValue(result.integer)
	case result.kind == pairResult && c.Body.Type == "pair<int64,int64>":
		pair := result.pair
		e.execution.Pair = &pair
	case result.kind == sequenceResult && c.Body.Type == "sequence<int64>":
		e.execution.Collection = &result.sequence.values
	default:
		return e.execution, e.fail("execution_state", "root did not return its declared value type", c.Body)
	}
	return e.execution, nil
}

// validateControlExitTargets proves targeted control relationships from graph
// structure before execution. Definition instances establish a hard boundary.
func validateControlExitTargets(n *Node, traversals, repetitions map[string]bool, seen map[*Node]bool) error {
	if n == nil {
		return nil
	}
	if seen[n] {
		// The ordinary preflight reports non-tree graphs. Avoid recursing a
		// cycle here before that existing diagnostic gets its turn.
		return nil
	}
	seen[n] = true
	nextTraversals, nextRepetitions := traversals, repetitions
	if n.Kind == "traverse" && n.ID != "" {
		nextTraversals = make(map[string]bool, len(traversals)+1)
		for id := range traversals {
			nextTraversals[id] = true
		}
		nextTraversals[n.ID] = true
	}
	if n.Kind == "repeat" && n.ID != "" {
		nextRepetitions = make(map[string]bool, len(repetitions)+1)
		for id := range repetitions {
			nextRepetitions[id] = true
		}
		nextRepetitions[n.ID] = true
	}
	if n.Kind == "exit_traversal" && !traversals[n.Target] {
		return runtimeError("execution_unsupported", "traversal exit target is not an enclosing traversal", n, "body")
	}
	if n.Kind == "exit_iteration" && !repetitions[n.Target] {
		return runtimeError("execution_unsupported", "iteration exit target is not an enclosing iteration", n, "body")
	}
	for _, child := range n.Items {
		childTraversals, childRepetitions := nextTraversals, nextRepetitions
		// A definition body has its own control boundary. Its exits may not
		// name a traversal belonging to the caller.
		if n.Kind == "definition_instance" {
			childTraversals, childRepetitions = nil, nil
		}
		if err := validateControlExitTargets(child, childTraversals, childRepetitions, seen); err != nil {
			return err
		}
	}
	for _, child := range []*Node{n.Test, n.Then, n.Else} {
		if err := validateControlExitTargets(child, nextTraversals, nextRepetitions, seen); err != nil {
			return err
		}
	}
	return nil
}

func (e *evaluator) preflight(n *Node, path string) error {
	if n == nil {
		return runtimeError("execution_unsupported", "missing executable node", n, path)
	}
	if _, ok := e.paths[n]; ok {
		return runtimeError("execution_unsupported", "body must be a compiler-produced tree", n, path)
	}
	e.paths[n] = path
	if n.Deferred || n.Implementation != nil && n.Implementation.Kind == "deferred" {
		return e.fail("execution_deferred", "deferred realization cannot execute", n)
	}
	unsupported := func(msg string) error { return e.fail("execution_unsupported", msg, n) }
	switch n.Kind {
	case "value_scope":
		if n.ID == "" || n.Rule == nil || !((n.Type == "sequence<int64>" && n.Rule.Value == "copy_on_return") || ((n.Type == "int64" || n.Type == "pair<int64,int64>") && n.Rule.Value == "copy_value")) {
			return unsupported("unsupported value scope")
		}
	case "create_accumulator", "replace_accumulator", "checked_add_store", "checked_add_value", "checked_subtract_value", "checked_divide_value", "indexed_read", "row_read", "sequence_length", "integer_literal", "integer_value", "return_integer", "return_pair", "construct_pair", "first_component", "second_component":
		if err := e.preflightScalar(n); err != nil {
			return err
		}
	case "return_value":
		if n.Source == nil || n.Source.Type != "sequence<int64>" || n.Type != n.Source.Type || n.Rule == nil || n.Rule.Value != "copy_on_return" {
			return unsupported("unsupported value return")
		}
	case "bind_result":
		if n.Binder == nil || len(n.Items) != 2 || (n.Binder.Type != "sequence<int64>" && n.Binder.Type != "int64" && n.Binder.Type != "boolean" && n.Binder.Type != "pair<int64,int64>") || n.Items[0].Type != n.Binder.Type || n.Items[1].Type != n.Type {
			return unsupported("incompatible result binding")
		}
	case "boolean_value":
		if n.Type != "boolean" || n.Source == nil || n.Source.Type != "boolean" {
			return unsupported("invalid boolean reference")
		}
	case "search":
		if n.ID == "" || n.Exhaustion == nil {
			return unsupported("search needs identity and exhaustion result")
		}
		if _, ok := n.Exhaustion.Value.(bool); !ok {
			return unsupported("search exhaustion must be boolean")
		}
	case "sequence":
		if n.Rule == nil || n.Rule.Value != "complete_before_next" {
			return unsupported("unsupported sequence ordering")
		}
	case "traverse":
		if n.Source == nil || n.Binder == nil || n.Order == nil || n.Order.Value != "increasing_position" {
			return unsupported("unsupported traversal")
		}
		if n.Relative != nil && n.Relative.Relation.Value != "strictly_greater_position_same_source" {
			return unsupported("unsupported relative-position relation")
		}
	case "repeat":
		if n.ID == "" || n.Type != "unit" || len(n.Items) < 1 || n.Rule == nil || (n.Rule.Value != "post_update_targeted_exit" && n.Rule.Value != "pre_update_targeted_exit") {
			return unsupported("iteration requires identity, ordered work, and a supported targeted exit policy")
		}
	case "create_store":
		if n.Store == nil {
			return unsupported("missing store declaration")
		}
		if n.Store.Type != "sequence<int64>" {
			return e.fail("execution_deferred", "only collected-sequence storage has a runtime realization", n)
		}
		if n.Store.Owner == "" || n.Store.Initial.Value != "empty" || n.Store.Update.Value != "append_all_occurrences" || (n.Store.Lifetime.Value != "private_until_check_returns" && n.Store.Lifetime.Value != "private_until_scope_returns") {
			return unsupported("unsupported collected-sequence policy")
		}
	case "create_worklist":
		if n.Type != "unit" || n.Worklist == nil || n.Worklist.ID == "" || n.Worklist.Owner == "" || (n.Worklist.Policy != "fifo" && n.Worklist.Policy != "lifo") || n.Worklist.Lifetime.Value != "private_until_scope_returns" {
			return unsupported("unsupported worklist declaration")
		}
		want := "append_array_with_fifo_head_index"
		if n.Worklist.Policy == "lifo" {
			want = "append_array_with_tail_removal"
		}
		if n.Worklist.Representation.Value != want {
			return unsupported("unsupported worklist representation")
		}
	case "worklist_insert":
		if n.Type != "unit" || n.Source == nil || n.Source.Type != "worklist<int64>" || n.Left == nil || n.Left.Type != "int64" || (n.Policy != "fifo" && n.Policy != "lifo") || n.Rule == nil || n.Rule.Value != "append_pending_occurrence" {
			return unsupported("invalid worklist insertion")
		}
	case "worklist_empty":
		if n.Type != "boolean" || n.ID == "" || n.Source == nil || n.Source.Type != "worklist<int64>" || (n.Policy != "fifo" && n.Policy != "lifo") || n.Rule == nil || n.Rule.Value != "observe_pending_extent" {
			return unsupported("invalid worklist emptiness observation")
		}
	case "worklist_remove":
		if n.Type != "int64" || n.ID == "" || n.Source == nil || n.Source.Type != "worklist<int64>" || (n.Policy != "fifo" && n.Policy != "lifo") || n.Rule == nil || n.Rule.Value != "remove_one_pending_occurrence" {
			return unsupported("invalid worklist removal")
		}
	case "insert":
		if n.Source == nil || n.Left == nil || n.Rule == nil || (n.Rule.Value != "synchronous_before_advance" && n.Rule.Value != "record_discovered_before_enqueue") {
			return unsupported("unsupported insertion")
		}
	case "equality", "greater_than":
		if n.Left == nil || n.Right == nil || n.Rule == nil || n.Rule.Value != "exact_int64" {
			return unsupported("unsupported comparison")
		}
	case "not", "and", "or":
		if n.Type != "boolean" || (n.Kind == "not" && len(n.Items) != 1) || ((n.Kind == "and" || n.Kind == "or") && len(n.Items) < 2) {
			return unsupported("invalid boolean condition arity or result type")
		}
		for _, child := range n.Items {
			if child == nil || child.Type != "boolean" {
				return unsupported("condition requires boolean operands")
			}
		}
	case "branch":
		if n.Test == nil || n.Test.Type != "boolean" || n.Then == nil || (n.Type != "unit" && n.Else == nil) || n.Then.Type != n.Type || (n.Else != nil && n.Else.Type != n.Type) {
			return unsupported("branch requires a test and true path")
		}
	case "stop":
		if n.Target == "" || n.Value == nil {
			return unsupported("stop needs target and result")
		}
	case "exit_traversal":
		if n.Target == "" || n.Value != nil || n.Type != "unit" {
			return unsupported("traversal exit needs one target and no result")
		}
	case "exit_iteration":
		if n.Target == "" || n.Value != nil || n.Type != "unit" {
			return unsupported("iteration exit needs one target and no result")
		}
	case "definition_instance":
		if n.Instance == nil || len(n.Items) != 1 || n.Items[0].Type != n.Type || (n.Type != "boolean" && n.Type != "sequence<int64>" && n.Type != "int64" && n.Type != "pair<int64,int64>") {
			return unsupported("definition instance requires one resolved body")
		}
	case "membership":
		if n.ID == "" || n.Type != "boolean" || n.Source == nil || n.Source.Type != "sequence<int64>" || n.Left == nil || n.Left.Type != "int64" || n.Lookup == nil || n.Lookup.Value != "linear" || n.Implementation == nil || n.Implementation.Kind != "composed" || len(n.Items) != 1 || n.Items[0].Type != "boolean" {
			return unsupported("membership requires a composed body")
		}
	default:
		return unsupported("unsupported node kind: " + n.Kind)
	}
	for i, child := range n.Items {
		if err := e.preflight(child, fmt.Sprintf("%s.items[%d]", path, i)); err != nil {
			return err
		}
	}
	for _, child := range []struct {
		name string
		node *Node
	}{{"test", n.Test}, {"then", n.Then}, {"else", n.Else}} {
		if child.node != nil {
			if err := e.preflight(child.node, path+"."+child.name); err != nil {
				return err
			}
		}
	}
	return nil
}
func (e *evaluator) scalar(ref *Reference, env *activation, n *Node) (TraceOperand, error) {
	if ref == nil {
		return TraceOperand{}, e.fail("execution_state", "missing scalar reference", n)
	}
	v, ok := env.lookup(ref.ID)
	if !ok || !v.scalar {
		return TraceOperand{}, e.fail("execution_state", "unbound integer reference: "+ref.ID, n)
	}
	operand := TraceOperand{Reference: ref.ID, ReferenceActivation: env.referenceActivation(ref.ID), Value: v.integer, Position: v.position, Occurrence: v.occurrence, Source: v.scalarSource, SourceActivation: v.scalarActivation}
	if operand.Source == "" {
		operand.Source = ref.ID
	}
	if v.accumulator != nil {
		operand.Value = v.accumulator.value
		operand.Source = v.accumulator.id
		operand.SourceActivation = v.accumulator.activation
	}
	if v.sequence != nil {
		operand.Source = v.sequence.id
		operand.SourceActivation = v.sequence.activation
	}
	return operand, nil
}

// scalarInteger reads the semantic value without collecting trace provenance.
// Worklist enqueue uses this on trace-off runs so instrumentation does not add
// activation lookups or retain a TraceOperand in each pending occurrence.
func (e *evaluator) scalarInteger(ref *Reference, env *activation, n *Node) (int64, error) {
	if ref == nil {
		return 0, e.fail("execution_state", "missing scalar reference", n)
	}
	v, ok := env.lookup(ref.ID)
	if !ok || !v.scalar {
		return 0, e.fail("execution_state", "unbound integer reference: "+ref.ID, n)
	}
	if v.accumulator != nil {
		return v.accumulator.value, nil
	}
	return v.integer, nil
}
func (e *evaluator) pair(ref *Reference, env *activation, n *Node) (Pair, string, uint64, error) {
	if ref == nil {
		return Pair{}, "", 0, e.fail("execution_state", "missing pair reference", n)
	}
	v, ok := env.lookup(ref.ID)
	if !ok || !v.pairValue {
		return Pair{}, "", 0, e.fail("execution_state", "unbound pair reference: "+ref.ID, n)
	}
	value, source, activation := v.pair, v.scalarSource, v.scalarActivation
	if v.accumulator != nil {
		value = v.accumulator.pair
		source = v.accumulator.id
		activation = v.accumulator.activation
	}
	return value, source, activation, nil
}
func (e *evaluator) source(ref *Reference, env *activation, n *Node) (*runtimeSequence, error) {
	if ref == nil {
		return nil, e.fail("execution_state", "missing sequence reference", n)
	}
	v, ok := env.lookup(ref.ID)
	if !ok || v.sequence == nil || v.scalar {
		return nil, e.fail("execution_state", "unbound sequence reference: "+ref.ID, n)
	}
	return v.sequence, nil
}

func (e *evaluator) nestedSource(ref *Reference, env *activation, n *Node) (*runtimeNestedSequence, error) {
	if ref == nil {
		return nil, e.fail("execution_state", "missing nested-sequence reference", n)
	}
	v, ok := env.lookup(ref.ID)
	if !ok || v.nested == nil {
		return nil, e.fail("execution_state", "unbound nested-sequence reference: "+ref.ID, n)
	}
	return v.nested, nil
}

// evaluateItems sequences activities and propagates returned values or control.
func (e *evaluator) evaluateItems(items []*Node, env *activation) (flow, error) {
	for _, child := range items {
		out, err := e.eval(child, env)
		if err != nil || out.kind == targetedStop {
			return out, err
		}
		if out.kind != continuation {
			return out, nil
		}
	}
	return flow{}, nil
}
func (e *evaluator) scoped(n *Node, parent *activation, id uint64, composed bool) (out flow, err error) {
	frame := &activation{parent: parent, values: map[string]cell{}, scope: n.ID, id: id}
	entered := TraceEvent{Kind: "search_enter"}
	if composed && e.options.Trace {
		entered.Source = n.Source.ID
		if store, sourceErr := e.source(n.Source, parent, n); sourceErr == nil {
			entered.SourceActivation = store.activation
		}
		if candidate, candidateErr := e.scalar(n.Left, parent, n); candidateErr == nil {
			entered.Left = &candidate
		}
	}
	e.emit(n, id, entered)
	defer func() {
		e.release(frame, n)
		event := TraceEvent{Kind: "search_complete"}
		if err != nil {
			event.Reason = "error"
		} else if out.kind == booleanResult {
			event.Result = boolValue(out.value)
			event.Reason = "return"
			if composed && e.options.Trace {
				event.Source = n.Source.ID
				if store, sourceErr := e.source(n.Source, parent, n); sourceErr == nil {
					event.SourceActivation = store.activation
				}
				if candidate, candidateErr := e.scalar(n.Left, parent, n); candidateErr == nil {
					event.Left = &candidate
				}
			}
		} else {
			event.Reason = "propagated_stop"
		}
		e.emit(n, id, event)
	}()
	if composed {
		out, err = e.eval(n.Items[0], frame)
	} else {
		out, err = e.evaluateItems(n.Items, frame)
	}
	if err != nil {
		return out, err
	}
	if out.kind == targetedStop {
		if out.target == frame {
			return flow{kind: booleanResult, value: out.value, scalarSource: n.ID, scalarActivation: id}, nil
		}
		return out, nil
	}
	if composed {
		if out.kind != booleanResult {
			return flow{}, e.fail("execution_state", "composed membership body must return boolean", n)
		}
		out.scalarSource, out.scalarActivation = n.ID, id
		return out, nil
	}
	if out.kind != continuation {
		return flow{}, e.fail("execution_state", "search activity must continue or stop", n)
	}
	return flow{kind: booleanResult, value: n.Exhaustion.Value.(bool)}, nil
}
func (e *evaluator) eval(n *Node, env *activation) (flow, error) {
	if err := e.charge(n); err != nil {
		return flow{}, err
	}
	e.next++
	id := e.next
	switch n.Kind {
	case "create_accumulator", "replace_accumulator", "checked_add_store", "checked_add_value", "checked_subtract_value", "checked_divide_value", "indexed_read", "row_read", "sequence_length", "integer_literal", "integer_value", "return_integer", "return_pair", "construct_pair", "first_component", "second_component":
		return e.evalScalar(n, env, id)
	case "value_scope":
		frame := &activation{parent: env, values: map[string]cell{}, scope: n.ID, id: id}
		defer e.release(frame, n)
		e.emit(n, id, TraceEvent{Kind: "value_scope_enter"})
		out, err := e.evaluateItems(n.Items, frame)
		if err != nil || out.kind == targetedStop {
			return out, err
		}
		if n.Type == "int64" {
			if out.kind != integerResult {
				return flow{}, e.fail("execution_state", "value scope must return integer", n)
			}
			e.emit(n, id, TraceEvent{Kind: "integer_complete", ResultType: n.Type, Value: intValue(out.integer)})
			return out, nil
		}
		if n.Type == "pair<int64,int64>" {
			if out.kind != pairResult {
				return flow{}, e.fail("execution_state", "value scope must return pair", n)
			}
			e.emit(n, id, TraceEvent{Kind: "pair_complete", ResultType: n.Type, Pair: &out.pair})
			return out, nil
		}
		if out.kind != sequenceResult {
			return flow{}, e.fail("execution_state", "value scope must return sequence", n)
		}
		e.emit(n, id, TraceEvent{Kind: "collection_complete", ResultType: n.Type, Length: position(len(out.sequence.values))})
		return out, nil
	case "return_value":
		src, err := e.source(n.Source, env, n)
		if err != nil {
			return flow{}, err
		}
		values := make([]int64, len(src.values))
		for i, v := range src.values {
			if err := e.charge(n); err != nil {
				return flow{}, err
			}
			values[i] = v
		}
		result := &runtimeSequence{id: n.Source.ID + "/returned", activation: id, values: values}
		e.emit(n, id, TraceEvent{Kind: "value_return", Source: src.id, SourceActivation: src.activation, ResultType: n.Type, Length: position(len(values))})
		return flow{kind: sequenceResult, sequence: result}, nil
	case "bind_result":
		out, err := e.eval(n.Items[0], env)
		if err != nil || out.kind == targetedStop {
			return out, err
		}
		if n.Binder.Type == "int64" {
			if out.kind != integerResult {
				return flow{}, e.fail("execution_state", "binding requires integer result", n)
			}
			frame := &activation{parent: env, values: map[string]cell{n.Binder.ID: {integer: out.integer, scalar: true, scalarSource: out.scalarSource, scalarActivation: out.scalarActivation, position: out.scalarPosition, occurrence: out.scalarOccurrence}}, id: id}
			e.emit(n, id, TraceEvent{Kind: "result_bind", Source: out.scalarSource, SourceActivation: out.scalarActivation, ResultType: "int64", Value: intValue(out.integer), Occurrence: out.scalarOccurrence})
			return e.eval(n.Items[1], frame)
		}
		if n.Binder.Type == "pair<int64,int64>" {
			if out.kind != pairResult {
				return flow{}, e.fail("execution_state", "binding requires pair result", n)
			}
			frame := &activation{parent: env, values: map[string]cell{n.Binder.ID: {pair: out.pair, pairValue: true, scalarSource: out.scalarSource, scalarActivation: out.scalarActivation}}, id: id}
			e.emit(n, id, TraceEvent{Kind: "result_bind", Source: out.scalarSource, SourceActivation: out.scalarActivation, ResultType: n.Binder.Type, Pair: &out.pair})
			return e.eval(n.Items[1], frame)
		}
		if n.Binder.Type == "boolean" {
			if out.kind != booleanResult {
				return flow{}, e.fail("execution_state", "binding requires boolean result", n)
			}
			frame := &activation{parent: env, values: map[string]cell{n.Binder.ID: {boolean: out.value, booleanValue: true}}, id: id}
			e.emit(n, id, TraceEvent{Kind: "result_bind", Source: n.Items[0].ID, SourceActivation: out.scalarActivation, ResultType: "boolean", Result: boolValue(out.value)})
			return e.eval(n.Items[1], frame)
		}
		if out.kind != sequenceResult {
			return flow{}, e.fail("execution_state", "binding requires sequence result", n)
		}
		frame := &activation{parent: env, values: map[string]cell{n.Binder.ID: {sequence: out.sequence}}, id: id}
		e.emit(n, id, TraceEvent{Kind: "result_bind", Source: out.sequence.id, SourceActivation: out.sequence.activation, ResultType: n.Binder.Type, Length: position(len(out.sequence.values))})
		return e.eval(n.Items[1], frame)
	case "search":
		return e.scoped(n, env, id, false)
	case "membership":
		return e.scoped(n, env, id, true)
	case "sequence":
		return e.evaluateItems(n.Items, env)
	case "definition_instance":
		if e.options.Trace {
			entered := TraceEvent{Kind: "definition_enter", Definition: n.Instance.Definition}
			for _, binding := range n.Instance.Bindings {
				trace := TraceBinding{Formal: binding.Formal, Actual: binding.Actual.ID, ActualActivation: env.referenceActivation(binding.Actual.ID), Type: binding.Actual.Type}
				if binding.Actual.Type == "int64" {
					if operand, err := e.scalar(&binding.Actual, env, n); err == nil {
						trace.Value, trace.Source, trace.SourceActivation, trace.Occurrence = intValue(operand.Value), operand.Source, operand.SourceActivation, operand.Occurrence
					}
				} else if binding.Actual.Type == "sequence<int64>" {
					if source, err := e.source(&binding.Actual, env, n); err == nil {
						trace.Source, trace.SourceActivation = source.id, source.activation
					}
				} else if binding.Actual.Type == "sequence<sequence<int64>>" {
					if source, err := e.nestedSource(&binding.Actual, env, n); err == nil {
						trace.Source, trace.SourceActivation = source.id, source.activation
					}
				}
				entered.Bindings = append(entered.Bindings, trace)
			}
			e.emit(n, id, entered)
		}
		frame := &activation{parent: env, values: map[string]cell{}, id: id}
		out, err := e.eval(n.Items[0], frame)
		event := TraceEvent{Kind: "definition_return", Definition: n.Instance.Definition}
		if err != nil {
			event.Reason = "error"
		} else if out.kind == booleanResult && n.Type == "boolean" {
			event.Result = boolValue(out.value)
		} else if out.kind == integerResult && n.Type == "int64" {
			event.ResultType = n.Type
			event.Value = intValue(out.integer)
			event.Source = out.scalarSource
			event.SourceActivation = out.scalarActivation
		} else if out.kind == pairResult && n.Type == "pair<int64,int64>" {
			event.ResultType = n.Type
			event.Pair = &out.pair
		} else if out.kind == sequenceResult && n.Type == "sequence<int64>" {
			event.ResultType = n.Type
			event.Length = position(len(out.sequence.values))
			event.Source = out.sequence.id
			event.SourceActivation = out.sequence.activation
		} else if out.kind == targetedStop {
			event.Reason = "propagated_stop"
		} else {
			err = e.fail("execution_state", "definition body must return its declared type", n)
			event.Reason = "error"
		}
		e.emit(n, id, event)
		return out, err
	case "traverse":
		src, err := e.source(n.Source, env, n)
		if err != nil {
			return flow{}, err
		}
		start := 0
		if n.Relative != nil {
			earlier, ok := env.lookup(n.Relative.Earlier)
			if !ok || earlier.position == nil || earlier.sequence != src {
				return flow{}, e.fail("execution_state", "relative traversal lacks earlier occurrence of same source", n)
			}
			start = *earlier.position + 1
		}
		frame := &activation{parent: env, values: map[string]cell{}, scope: n.ID, id: id}
		length := len(src.values)
		for i := start; i < length; i++ {
			if err := e.charge(n); err != nil {
				return flow{}, err
			}
			v := src.values[i]
			frame.values[n.Binder.ID] = cell{integer: v, scalar: true, sequence: src, position: position(i)}
			e.emit(n, id, TraceEvent{Kind: "visit", Source: src.id, SourceActivation: src.activation, Position: position(i), Value: intValue(v)})
			out, err := e.evaluateItems(n.Items, frame)
			if err != nil {
				return out, err
			}
			if out.kind == targetedStop {
				if out.target == frame {
					return flow{}, nil
				}
				return out, nil
			}
			if out.kind != continuation {
				return out, nil
			}
		}
		return flow{}, nil
	case "repeat":
		frame := &activation{parent: env, values: map[string]cell{}, scope: n.ID, id: id}
		e.emit(n, id, TraceEvent{Kind: "iteration_enter"})
		for {
			// The cycle charge guarantees progress even if a transition body is
			// otherwise replaced by the smallest possible identity definition.
			if err := e.charge(n); err != nil {
				return flow{}, err
			}
			e.emit(n, id, TraceEvent{Kind: "iteration_begin"})
			out, err := e.evaluateItems(n.Items, frame)
			if err != nil {
				return out, err
			}
			if out.kind == targetedStop {
				if out.target == frame {
					e.emit(n, id, TraceEvent{Kind: "iteration_complete"})
					return flow{}, nil
				}
				return out, nil
			}
			if out.kind != continuation {
				return flow{}, e.fail("execution_state", "iteration work must continue or exit", n)
			}
		}
	case "create_store":
		owner := env.target(n.Store.Owner)
		if owner == nil {
			return flow{}, e.fail("execution_state", "store owner scope is not active", n)
		}
		if _, exists := owner.values[n.Store.ID]; exists {
			return flow{}, e.fail("execution_state", "store declaration already active in owning scope", n)
		}
		store := &runtimeSequence{id: n.Store.ID, activation: id, mutable: true, declaration: n}
		owner.values[store.id] = cell{sequence: store}
		owner.owned = append(owner.owned, store)
		e.emit(n, id, TraceEvent{Kind: "store_create", Source: store.id, SourceActivation: id, Target: owner.scope, TargetActivation: owner.id})
		return flow{}, nil
	case "create_worklist":
		owner := env.target(n.Worklist.Owner)
		if owner == nil {
			return flow{}, e.fail("execution_state", "worklist owner scope is not active", n)
		}
		if _, exists := owner.values[n.Worklist.ID]; exists {
			return flow{}, e.fail("execution_state", "worklist declaration already active in owning scope", n)
		}
		work := &runtimeWorklist{id: n.Worklist.ID, activation: id, policy: n.Worklist.Policy, declaration: n}
		owner.values[work.id] = cell{worklist: work}
		owner.worklists = append(owner.worklists, work)
		if e.options.Trace {
			e.emitWorklist(n, id, TraceEvent{Kind: "worklist_create", Source: work.id, SourceActivation: id, Target: owner.scope, TargetActivation: owner.id, Policy: work.policy}, work)
		}
		return flow{}, nil
	case "worklist_insert":
		cell, ok := env.lookup(n.Source.ID)
		if !ok || cell.worklist == nil {
			return flow{}, e.fail("execution_state", "insertion requires a private worklist", n)
		}
		work := cell.worklist
		if work.policy != n.Policy {
			return flow{}, e.fail("execution_state", "worklist insertion policy mismatch", n)
		}
		var scalar int64
		var provenance TraceOperand
		if e.options.Trace {
			value, err := e.scalar(n.Left, env, n)
			if err != nil {
				return flow{}, err
			}
			scalar, provenance = value.Value, value
		} else {
			value, err := e.scalarInteger(n.Left, env, n)
			if err != nil {
				return flow{}, err
			}
			scalar = value
		}
		work.next++
		occurrence := pendingOccurrence{id: work.next, value: scalar, source: provenance}
		work.pending = append(work.pending, occurrence)
		if e.options.Trace {
			e.emitWorklist(n, id, TraceEvent{Kind: "worklist_insert", Source: work.id, SourceActivation: work.activation, Policy: work.policy, Occurrence: occurrence.id, Value: intValue(scalar), Left: &provenance}, work)
		}
		return flow{}, nil
	case "worklist_empty":
		cell, ok := env.lookup(n.Source.ID)
		if !ok || cell.worklist == nil {
			return flow{}, e.fail("execution_state", "emptiness observation requires a private worklist", n)
		}
		work := cell.worklist
		if work.policy != n.Policy {
			return flow{}, e.fail("execution_state", "worklist observation policy mismatch", n)
		}
		empty := work.head >= len(work.pending)
		if e.options.Trace {
			e.emitWorklist(n, id, TraceEvent{Kind: "worklist_empty", Source: work.id, SourceActivation: work.activation, Policy: work.policy, Result: boolValue(empty)}, work)
		}
		return flow{kind: booleanResult, value: empty}, nil
	case "worklist_remove":
		cell, ok := env.lookup(n.Source.ID)
		if !ok || cell.worklist == nil {
			return flow{}, e.fail("execution_state", "removal requires a private worklist", n)
		}
		work := cell.worklist
		if work.policy != n.Policy {
			return flow{}, e.fail("execution_state", "worklist removal policy mismatch", n)
		}
		if work.head >= len(work.pending) {
			return flow{}, e.fail("execution_state", "cannot remove from an empty worklist", n)
		}
		index := work.head
		if work.policy == "lifo" {
			index = len(work.pending) - 1
		}
		removed := work.pending[index]
		if work.policy == "fifo" {
			work.head++
		} else {
			work.pending = work.pending[:index]
		}
		if e.options.Trace {
			e.emitWorklist(n, id, TraceEvent{Kind: "worklist_remove", Source: work.id, SourceActivation: work.activation, Policy: work.policy, Occurrence: removed.id, Value: intValue(removed.value), Left: &removed.source}, work)
		}
		return flow{kind: integerResult, integer: removed.value, scalarReference: n.ID, scalarSource: work.id, scalarActivation: work.activation, scalarOccurrence: removed.id}, nil
	case "boolean_value":
		value, ok := env.lookup(n.Source.ID)
		if !ok || !value.booleanValue {
			return flow{}, e.fail("execution_state", "unbound boolean reference: "+n.Source.ID, n)
		}
		e.emit(n, id, TraceEvent{Kind: "boolean_value", Source: n.Source.ID, SourceActivation: env.referenceActivation(n.Source.ID), Result: boolValue(value.boolean)})
		return flow{kind: booleanResult, value: value.boolean}, nil
	case "insert":
		store, err := e.source(n.Source, env, n)
		if err != nil {
			return flow{}, err
		}
		if !store.mutable {
			return flow{}, e.fail("execution_state", "cannot mutate an input sequence", n)
		}
		value, err := e.scalar(n.Left, env, n)
		if err != nil {
			return flow{}, err
		}
		at := len(store.values)
		store.values = append(store.values, value.Value)
		event := TraceEvent{Kind: "insert", Source: store.id, SourceActivation: store.activation, Position: position(at), Value: intValue(value.Value), Left: &value}
		if e.options.Trace && n.Rule.Value == "record_discovered_before_enqueue" {
			values := append([]int64(nil), store.values...)
			event.Contents = &values
		}
		e.emit(n, id, event)
		return flow{}, nil
	case "equality", "greater_than":
		left, err := e.scalar(n.Left, env, n)
		if err != nil {
			return flow{}, err
		}
		right, err := e.scalar(n.Right, env, n)
		if err != nil {
			return flow{}, err
		}
		result := left.Value == right.Value
		if n.Kind == "greater_than" {
			result = left.Value > right.Value
		}
		e.emit(n, id, TraceEvent{Kind: n.Kind, Left: &left, Right: &right, Result: boolValue(result)})
		return flow{kind: booleanResult, value: result}, nil
	case "not", "and", "or":
		for _, child := range n.Items {
			condition, err := e.eval(child, env)
			if err != nil {
				return flow{}, err
			}
			if condition.kind != booleanResult {
				return flow{}, e.fail("execution_state", "condition did not return boolean", n)
			}
			if n.Kind == "not" {
				return flow{kind: booleanResult, value: !condition.value}, nil
			}
			if n.Kind == "and" && !condition.value {
				return flow{kind: booleanResult, value: false}, nil
			}
			if n.Kind == "or" && condition.value {
				return flow{kind: booleanResult, value: true}, nil
			}
		}
		return flow{kind: booleanResult, value: n.Kind == "and"}, nil
	case "branch":
		condition, err := e.eval(n.Test, env)
		if err != nil || condition.kind == targetedStop {
			return condition, err
		}
		if condition.kind != booleanResult {
			return flow{}, e.fail("execution_state", "branch condition is not boolean", n)
		}
		child := n.Else
		if condition.value {
			child = n.Then
		}
		if child == nil {
			return flow{}, nil
		}
		return e.eval(child, env)
	case "stop":
		target := env.target(n.Target)
		if target == nil {
			return flow{}, e.fail("execution_state", "stop target is not active: "+n.Target, n)
		}
		e.emit(n, id, TraceEvent{Kind: "stop", Target: n.Target, TargetActivation: target.id, Result: boolValue(*n.Value)})
		return flow{kind: targetedStop, value: *n.Value, target: target}, nil
	case "exit_traversal":
		target := env.target(n.Target)
		if target == nil {
			return flow{}, e.fail("execution_state", "traversal exit target is not active: "+n.Target, n)
		}
		e.emit(n, id, TraceEvent{Kind: "traversal_exit", Target: n.Target, TargetActivation: target.id})
		return flow{kind: targetedStop, target: target}, nil
	case "exit_iteration":
		target := env.target(n.Target)
		if target == nil {
			return flow{}, e.fail("execution_state", "iteration exit target is not active: "+n.Target, n)
		}
		e.emit(n, id, TraceEvent{Kind: "iteration_exit", Target: n.Target, TargetActivation: target.id})
		return flow{kind: targetedStop, target: target}, nil
	default:
		return flow{}, e.fail("execution_unsupported", "unsupported executable node", n)
	}
}

// Only owned temporary stores are cleared. return_value copies contents before
// this cleanup; borrowed inputs and escaped read-only result cells are not owned.
func (e *evaluator) release(frame *activation, n *Node) {
	for _, accumulator := range frame.accumulators {
		delete(frame.values, accumulator.id)
		e.emit(accumulator.declaration, accumulator.activation, TraceEvent{Kind: "accumulator_release", Source: accumulator.id, SourceActivation: accumulator.activation, Target: n.ID, TargetActivation: frame.id})
	}
	frame.accumulators = nil
	for _, work := range frame.worklists {
		delete(frame.values, work.id)
		work.pending = nil
		e.emit(work.declaration, work.activation, TraceEvent{Kind: "worklist_release", Source: work.id, SourceActivation: work.activation, Target: n.ID, TargetActivation: frame.id, Policy: work.policy})
	}
	frame.worklists = nil
	for _, store := range frame.owned {
		delete(frame.values, store.id)
		store.values = nil
		e.emit(store.declaration, store.activation, TraceEvent{Kind: "store_release", Source: store.id, SourceActivation: store.activation, Target: n.ID, TargetActivation: frame.id})
	}
}

func pendingValues(work *runtimeWorklist) []int64 {
	values := make([]int64, 0, len(work.pending)-work.head)
	for i := work.head; i < len(work.pending); i++ {
		values = append(values, work.pending[i].value)
	}
	return values
}

func (e *evaluator) pendingSnapshot(work *runtimeWorklist) *[]int64 {
	e.execution.pendingSnapshots++
	values := pendingValues(work)
	return &values
}
