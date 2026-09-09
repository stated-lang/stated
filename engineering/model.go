// Package engineering resolves controlled descriptions and interprets supported
// compositions. It does not share checkpoint 1's expression interpreter.
package engineering

type Span struct {
	Start  int `json:"start"`
	End    int `json:"end"`
	Line   int `json:"line"`
	Column int `json:"column"`
}
type Origin struct {
	Kind string `json:"kind"`
	Path string `json:"path,omitempty"`
	Span *Span  `json:"span,omitempty"`
}
type Commitment struct {
	Value  any    `json:"value"`
	Origin Origin `json:"origin"`
}
type Candidate struct {
	ID          string `json:"id"`
	Declaration Origin `json:"declaration"`
}
type Diagnostic struct {
	Category   string      `json:"category"`
	Message    string      `json:"message"`
	Reference  string      `json:"reference,omitempty"`
	At         Origin      `json:"at"`
	Candidates []Candidate `json:"candidates,omitempty"`
}

func (d *Diagnostic) Error() string { return d.Category + ": " + d.Message }

type Reference struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Projection string   `json:"projection,omitempty"`
	Origin     Origin   `json:"origin"`
	Via        []Origin `json:"via,omitempty"`
}
type Binder struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Origin Origin `json:"origin"`
}
type Relative struct {
	Earlier  string     `json:"earlier"`
	Relation Commitment `json:"relation"`
}
type Store struct {
	ID       string     `json:"id"`
	Owner    string     `json:"owner"`
	Type     string     `json:"type"`
	Storage  Commitment `json:"storage"`
	Lookup   Commitment `json:"lookup"`
	Initial  Commitment `json:"initial"`
	Lifetime Commitment `json:"lifetime"`
	Update   Commitment `json:"update"`
	Origin   Origin     `json:"origin"`
}

// Worklist is private scheduling storage. It is deliberately distinct from a
// sequence result: it supports only insertion, emptiness observation, and
// policy-selected removal and can never be returned by a composition.
type Worklist struct {
	ID             string     `json:"id"`
	Owner          string     `json:"owner"`
	Policy         string     `json:"policy"`
	Representation Commitment `json:"representation"`
	Lifetime       Commitment `json:"lifetime"`
	Origin         Origin     `json:"origin"`
}

// Node is a closed tagged union constructed only by the resolver. See GRAMMAR.md
// for each kind's field contract. References and binders carry resolved types.
type Node struct {
	Integer        *int64         `json:"integer,omitempty"`
	Kind           string         `json:"kind"`
	Type           string         `json:"type"`
	ID             string         `json:"id,omitempty"`
	Origins        []Origin       `json:"origins"`
	Source         *Reference     `json:"source,omitempty"`
	Binder         *Binder        `json:"binder,omitempty"`
	Relative       *Relative      `json:"relative,omitempty"`
	Order          *Commitment    `json:"order,omitempty"`
	Store          *Store         `json:"store,omitempty"`
	Worklist       *Worklist      `json:"worklist,omitempty"`
	Items          []*Node        `json:"items,omitempty"`
	Test           *Node          `json:"test,omitempty"`
	Then           *Node          `json:"then,omitempty"`
	Else           *Node          `json:"else,omitempty"`
	Left           *Reference     `json:"left,omitempty"`
	Right          *Reference     `json:"right,omitempty"`
	Target         string         `json:"target,omitempty"`
	Value          *bool          `json:"value,omitempty"`
	Lookup         *Commitment    `json:"lookup,omitempty"`
	Policy         string         `json:"policy,omitempty"`
	Deferred       bool           `json:"deferred,omitempty"`
	Success        *Commitment    `json:"success,omitempty"`
	Exhaustion     *Commitment    `json:"exhaustion,omitempty"`
	Rule           *Commitment    `json:"rule,omitempty"`
	Instance       *Instantiation `json:"instance,omitempty"`
	Implementation *Realization   `json:"implementation,omitempty"`
	Contract       *Commitment    `json:"contract,omitempty"`
}
type Outcome struct {
	Property     string      `json:"property"`
	Participants []Reference `json:"participants"`
	Origins      []Origin    `json:"origins"`
}
type SelectedPolicy struct {
	Policy Policy `json:"policy"`
	Origin Origin `json:"origin"`
}
type Composition struct {
	// ProjectFunction marks a final computation owned by a named function.
	// Single-body consumers must not skip the enclosing function's calls.
	ProjectFunction string                `json:"project_function,omitempty"`
	Vocabulary      string                `json:"vocabulary"`
	Profile         string                `json:"profile"`
	Version         string                `json:"version"`
	Inputs          []Input               `json:"inputs"`
	Outcome         Outcome               `json:"outcome"`
	Body            *Node                 `json:"body"`
	Commitments     map[string]Commitment `json:"commitments"`
	Policies        []SelectedPolicy      `json:"policies"`
}
