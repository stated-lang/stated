package engineering

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func linearUse(d *Composition) *Node { return d.Body.Items[0].Items[2].Items[0].Test.Items[0] }
func definitionTraversal(t *testing.T, instance *Node) *Node {
	t.Helper()
	if instance.Kind != "definition_instance" || instance.Type != "boolean" || len(instance.Items) != 1 {
		t.Fatal("expected boolean source definition instance")
	}
	body := instance.Items[0]
	if body.Kind != "search" || body.ID == "check" || len(body.Items) != 1 {
		t.Fatal("expected fresh definition search scope")
	}
	seq := body.Items[0]
	if seq.Kind != "sequence" || len(seq.Items) != 1 || seq.Items[0].Kind != "traverse" {
		t.Fatal("expected standalone body's sequence and traversal")
	}
	return seq.Items[0]
}
func TestDefinitionSourceMigration(t *testing.T) {
	c, v, p := config(t, "two")
	body := v.Sources[v.Definitions[0].BodyFile]
	if body != fixture(t, "membership.txt") {
		t.Fatal("operational body must preserve standalone prose")
	}
	file, err := os.ReadFile("definitions/linear-membership.txt")
	if err != nil || string(file) != body {
		t.Fatal("declared operational source not loaded", err)
	}
	d, err := Compile(fixture(t, "shared-linear.txt"), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	instance := linearUse(d)
	tr := definitionTraversal(t, instance)
	outer := d.Body.Items[0].Items[2]
	test := tr.Items[0].Test
	if instance.Instance.Definition != "integer-sequence-membership" || instance.Instance.Contract != "signature_checked_property_conformance_trusted" {
		t.Fatal("source identity and honest contract status required")
	}
	if instance.Instance.Outcome.Property != "membership" || instance.Instance.Outcome.Participants[0].ID != outer.Binder.ID || instance.Instance.Outcome.Participants[1].ID != tr.Source.ID {
		t.Fatal("definition requested property must remain separate from its operational body")
	}
	if tr.Source.ID != d.Body.Items[0].Items[0].Store.ID || test.Left.ID != tr.Binder.ID || test.Right.ID != outer.Binder.ID {
		t.Fatal("source participant references must bind to caller store/current value")
	}
	if tr.Items[0].Then.Target != instance.Items[0].ID || outer.Items[0].Then.Target != "check" {
		t.Fatal("local and enclosing stops mixed")
	}
	if tr.Order.Origin.Kind != "source" || tr.Order.Origin.Path != v.Definitions[0].BodyFile {
		t.Fatal("body source must supply traversal order")
	}
	if test.Right.Origin.Path != v.Definitions[0].BodyFile || len(test.Right.Via) == 0 || test.Right.Via[len(test.Right.Via)-1].Kind != "source" {
		t.Fatal("formal and actual provenance missing")
	}
}
func renameDefinition(v *Vocabulary, p *Profile, old, new string) {
	for i := range v.Definitions {
		if v.Definitions[i].ID == old {
			v.Definitions[i].ID = new
		}
	}
	for i := range v.Terms {
		if x := v.Terms[i].Realization; x != nil && x.Definition == old {
			x.Definition = new
		}
	}
	for i := range p.Policies {
		if p.Policies[i].Realization.Definition == old {
			p.Policies[i].Realization.Definition = new
		}
	}
}
func TestFreshDefinitionIdentity(t *testing.T) {
	c, v, p := config(t, "two")
	renameDefinition(&v, &p, "integer-sequence-membership", "encounter-probe")
	d, err := Compile(fixture(t, "shared-linear.txt"), c, v, p)
	if err != nil {
		t.Fatal(err)
	}
	instance := linearUse(d)
	tr := definitionTraversal(t, instance)
	if instance.Instance.Definition != "encounter-probe" || tr.Items[0].Test.Right.ID != d.Body.Items[0].Items[2].Binder.ID || tr.Items[0].Then.Target != instance.Items[0].ID {
		t.Fatal("renaming must preserve binding and scope")
	}
}
func testResolver(t *testing.T, v Vocabulary, p Profile) *resolver {
	t.Helper()
	l, e := newDefinitionLibrary(v, p)
	if e != nil {
		t.Fatal(e)
	}
	if e = l.checkAll(); e != nil {
		t.Fatal(e)
	}
	return &resolver{v: v, profile: p, library: l, out: &Composition{Policies: []SelectedPolicy{}}}
}
func TestChangedBodyChangesMeaningMechanically(t *testing.T) {
	_, v, p := config(t, "single")
	def := Definition{ID: "parameterized-probe", Result: "boolean", BodyFile: "body-change.txt", Participants: []Formal{{ID: "candidate", Forms: []string{"the candidate"}, Type: "int64", Access: "value"}, {ID: "alternate", Forms: []string{"the alternate"}, Type: "int64", Access: "value"}, {ID: "input", Forms: []string{"the input sequence"}, Type: "sequence<int64>", Access: "read_only"}}}
	v.Definitions = append(v.Definitions, def)
	original := fixture(t, "membership.txt")
	x := Realization{Kind: "composed", Definition: def.ID, Bindings: []Binding{{"candidate", "first"}, {"alternate", "second"}, {"input", "items"}}}
	actuals := map[string]Reference{"first": {ID: "input:first-number", Type: "int64"}, "second": {ID: "input:second-number", Type: "int64"}, "items": {ID: "input:items", Type: "sequence<int64>"}}
	for _, tc := range []struct{ body, want string }{{original, "input:first-number"}, {strings.ReplaceAll(original, "equal to the candidate", "equal to the alternate"), "input:second-number"}} {
		v.Sources[def.BodyFile] = tc.body
		r := testResolver(t, v, p)
		instance, e := r.instantiate(x, actuals, Origin{Kind: "source", Path: "caller"})
		if e != nil {
			t.Fatal(e)
		}
		tr := definitionTraversal(t, instance)
		if tr.Items[0].Test.Right.ID != tc.want || tr.Source.ID != "input:items" || tr.Items[0].Then.Target != instance.Items[0].ID {
			t.Fatal("actual body text must determine compared participant")
		}
	}
	// Both bodies type-check; this deliberately does NOT assert both implement
	// membership of the header's candidate. Signature conformance is not proof.
}
func expectDefinitionError(t *testing.T, v Vocabulary, p Profile, category string) {
	t.Helper()
	c := Context{Inputs: []Input{{ID: "input", Forms: []string{"the input sequence"}, Type: "sequence<int64>"}}}
	_, err := Compile(fixture(t, "incremental-linear.txt"), c, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != category {
		t.Fatalf("wanted %s, got %v", category, err)
	}
}
func TestUnavailableDefinitionNeverFallsBack(t *testing.T) {
	_, v, p := config(t, "single")
	delete(v.Sources, v.Definitions[0].BodyFile)
	expectDefinitionError(t, v, p, "definition_source")
	_, v, p = config(t, "single")
	v.Definitions = nil
	expectDefinitionError(t, v, p, "definition")
	_, v, _ = config(t, "single")
	v.Definitions[0].BodyFile = "missing-body.txt"
	err := LoadDefinitionSources(&v, t.TempDir())
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "definition_source" {
		t.Fatal("missing file must not become deferred", err)
	}
}
func TestDefinitionParticipantDiagnostics(t *testing.T) {
	cases := []struct {
		name     string
		bindings []Binding
	}{{"missing", []Binding{{"candidate", "value"}}}, {"unknown formal", []Binding{{"candidate", "value"}, {"input", "store"}, {"extra", "value"}}}, {"duplicate", []Binding{{"candidate", "value"}, {"candidate", "value"}, {"input", "store"}}}, {"unknown actual", []Binding{{"candidate", "absent"}, {"input", "store"}}}, {"wrong types", []Binding{{"candidate", "store"}, {"input", "value"}}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, v, p := config(t, "single")
			p.Policies[1].Realization.Bindings = tc.bindings
			expectDefinitionError(t, v, p, "definition_binding")
		})
	}
	_, v, p := config(t, "single")
	v.Definitions[0].Participants[1].Access = "mutable"
	expectDefinitionError(t, v, p, "definition_type")
}
func TestTwoInstancesFreshAndCapabilityCompatible(t *testing.T) {
	_, v, p := config(t, "single")
	r := testResolver(t, v, p)
	use := Origin{Kind: "source", Path: "caller"}
	store, _ := r.create("sequence", use)
	x := p.Policies[1].Realization
	instances := []*Node{}
	sources := []Reference{{ID: "input:items", Type: "sequence<int64>", Origin: use}, {ID: store.ID, Type: store.Type, Origin: use}}
	seen := map[string]bool{}
	for i, src := range sources {
		value := Reference{ID: []string{"input:first-number", "input:second-number"}[i], Type: "int64", Origin: use}
		instance, e := r.instantiate(x, map[string]Reference{"value": value, "store": src}, use)
		if e != nil {
			t.Fatal(e)
		}
		instances = append(instances, instance)
		tr := definitionTraversal(t, instance)
		if tr.Source.ID != src.ID || tr.Items[0].Test.Right.ID != value.ID || tr.Items[0].Then.Target != instance.Items[0].ID {
			t.Fatal("actual participants or local stop incorrectly rebound")
		}
		ids := map[string]bool{}
		walk(instance, func(n *Node) {
			if n.ID != "" {
				ids[n.ID] = true
			}
			if n.Binder != nil {
				ids[n.Binder.ID] = true
			}
			if n.Store != nil {
				ids[n.Store.ID] = true
			}
		})
		for id := range ids {
			if seen[id] {
				t.Fatal("instances share a local identity", id)
			}
			seen[id] = true
		}
	}
	if instances[0].Items[0].ID == instances[1].Items[0].ID {
		t.Fatal("root search identities collide")
	}
	_, err := r.instantiate(x, map[string]Reference{"value": {ID: "input:n", Type: "int64"}, "store": {ID: "not-a-sequence", Type: "set<int64>"}}, use)
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "definition_binding" {
		t.Fatal("set must not acquire read-only sequence capability", err)
	}
}
func recursiveBody(lookup string) string {
	return "Determine whether the candidate belongs to the input sequence by building a collected sequence from the input sequence, then checking the input sequence in encounter order for membership in the collected sequence using " + lookup + ". Stop at the first matching value.\n"
}
func addDependentTerm(v *Vocabulary, id, spelling, definition string) {
	for _, term := range v.Terms {
		if term.Category == "lookup" {
			term.ID = id
			term.Canonical = spelling
			term.Forms = []string{spelling}
			x := *term.Realization
			x.Definition = definition
			term.Realization = &x
			v.Terms = append(v.Terms, term)
			return
		}
	}
}
func TestSourceDependencyCyclesAndMissingDependencies(t *testing.T) {
	_, v, p := config(t, "single")
	v.Sources[v.Definitions[0].BodyFile] = recursiveBody("linear search")
	expectDefinitionError(t, v, p, "definition_cycle")
	_, v, p = config(t, "single")
	other := v.Definitions[0]
	other.ID = "second-probe"
	other.BodyFile = "second-probe.txt"
	v.Definitions = append(v.Definitions, other)
	addDependentTerm(&v, "secondary", "secondary search", other.ID)
	v.Sources[v.Definitions[0].BodyFile] = recursiveBody("secondary search")
	v.Sources[other.BodyFile] = recursiveBody("linear search")
	expectDefinitionError(t, v, p, "definition_cycle")
	_, v, p = config(t, "single")
	addDependentTerm(&v, "missing", "missing search", "absent-definition")
	v.Sources[v.Definitions[0].BodyFile] = recursiveBody("missing search")
	expectDefinitionError(t, v, p, "definition")
}
func TestForwardSourceDependencyAndNestedFreshening(t *testing.T) {
	c, v, p := config(t, "two")
	other := v.Definitions[0]
	other.ID = "leaf-probe"
	other.BodyFile = "leaf-probe.txt"
	v.Definitions = append(v.Definitions, other)
	v.Sources[other.BodyFile] = fixture(t, "membership.txt")
	addDependentTerm(&v, "leaf", "leaf search", other.ID)
	v.Sources[v.Definitions[0].BodyFile] = recursiveBody("leaf search")
	d, e := Compile(fixture(t, "shared-linear.txt"), c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	locals := map[string]bool{}
	targets := []string{}
	walk(d.Body, func(n *Node) {
		if n.Instance != nil {
			count++
		}
		if n.ID != "" {
			if locals[n.ID] {
				t.Fatal("duplicate node identity", n.ID)
			}
			locals[n.ID] = true
		}
		if n.Kind == "stop" {
			targets = append(targets, n.Target)
		}
	})
	if count != 2 {
		t.Fatal("expected both source definitions incorporated")
	}
	for _, id := range targets {
		if !locals[id] {
			t.Fatal("stop target not freshened with owning scope", id)
		}
	}
	outer := linearUse(d)
	innerSearch := outer.Items[0].Items[0].Items[2]
	leaf := innerSearch.Items[0].Test.Items[0]
	leafTraversal := definitionTraversal(t, leaf)
	if leafTraversal.Source.ID != outer.Items[0].Items[0].Items[0].Store.ID || leafTraversal.Items[0].Test.Right.ID != innerSearch.Binder.ID {
		t.Fatal("nested formal relationships lost during outer freshening")
	}
}
func TestHashRemainsExplicitlyDeferred(t *testing.T) {
	d := compileFixture(t, "shared-hash", "two")
	lookup := d.Body.Items[0].Items[2].Items[0].Test
	if !lookup.Deferred || lookup.Implementation.Kind != "deferred" || len(lookup.Items) != 0 {
		t.Fatal("hash must not instantiate or execute a body")
	}
}

func TestBodyDiagnosticsAndFormalProvenance(t *testing.T) {
	c, v, p := config(t, "two")
	path := v.Definitions[0].BodyFile
	v.Sources[path] = strings.ReplaceAll(v.Sources[path], "equal to the candidate", "equal to the missing value")
	_, err := Compile(fixture(t, "shared-linear.txt"), c, v, p)
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "reference" || diag.At.Path != path || diag.At.Span == nil {
		t.Fatal("body diagnostic must identify its file and span", err)
	}
	c, v, p = config(t, "two")
	d, e := Compile(fixture(t, "shared-linear.txt"), c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	instance := linearUse(d)
	formal := instance.Instance.Commitments["input:input.type"].Origin
	if formal.Kind != "definition" || formal.Path != "definitions.integer-sequence-membership.participants.input.type" {
		t.Fatal("formal type provenance must not claim a caller context declaration", formal)
	}
}
