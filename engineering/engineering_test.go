package engineering

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("testdata/" + name)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func config(t *testing.T, context string) (Context, Vocabulary, Profile) {
	t.Helper()
	var c Context
	var v Vocabulary
	var p Profile
	for _, x := range []struct {
		name string
		dst  any
	}{{context + ".context.json", &c}, {"vocabulary.json", &v}, {"profile.json", &p}} {
		if e := Decode([]byte(fixture(t, x.name)), x.dst); e != nil {
			t.Fatal(e)
		}
	}
	if e := LoadDefinitionSources(&v, "testdata"); e != nil {
		t.Fatal(e)
	}
	return c, v, p
}
func compileFixture(t *testing.T, name, context string) *Composition {
	t.Helper()
	c, v, p := config(t, context)
	d, e := Compile(fixture(t, name+".txt"), c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func TestPairBindingFirstCheck(t *testing.T) {
	d := compileFixture(t, "pairwise", "single")
	outer := d.Body.Items[0].Items[0]
	inner := outer.Items[0]
	branch := inner.Items[0]
	if outer.Kind != "traverse" || inner.Kind != "traverse" || outer.Binder.ID == inner.Binder.ID {
		t.Fatal("need two distinct traversals/binders")
	}
	if inner.Relative.Earlier != outer.Binder.ID || inner.Relative.Relation.Value != "strictly_greater_position_same_source" {
		t.Fatal("later binder lost relative position")
	}
	if outer.Rule.Value != "earlier_then_later" || outer.Order.Value != "increasing_position" || inner.Order.Value != "increasing_position" {
		t.Fatal("wrong pair order")
	}
	if branch.Test.Kind != "equality" || branch.Test.Left.ID != outer.Binder.ID || branch.Test.Right.ID != inner.Binder.ID {
		t.Fatal("wrong equality participants")
	}
	if branch.Then.Kind != "stop" || branch.Then.Target != "check" || !*branch.Then.Value {
		t.Fatal("pair success must terminate enclosing check")
	}
}

func TestApprovedStructures(t *testing.T) {
	for _, name := range []string{"incremental", "incremental-linear"} {
		d := compileFixture(t, name, "single")
		items := d.Body.Items[0].Items
		if len(items) != 2 || items[0].Kind != "create_store" || items[1].Kind != "traverse" {
			t.Fatalf("%s: expected create then traversal", name)
		}
		s := items[0].Store
		tr := items[1]
		b := tr.Items[0]
		if s.Initial.Value != "empty" || s.Lifetime.Value != "private_until_check_returns" {
			t.Fatal("wrong store lifecycle")
		}
		if b.Kind != "branch" || b.Test.Kind != "membership" || b.Test.Source.ID != s.ID || b.Test.Left.ID != tr.Binder.ID {
			t.Fatal("test must read current occurrence and maintained store")
		}
		if b.Then.Kind != "stop" || b.Then.Target != "check" || b.Else.Kind != "insert" || b.Else.Source.ID != s.ID || b.Else.Left.ID != tr.Binder.ID {
			t.Fatal("must stop on true and insert same value/store only on false")
		}
		if b.Else.Rule.Value != "synchronous_before_advance" {
			t.Fatal("update timing missing")
		}
		if b.Test.ID == b.Then.Target || b.Test.Target != b.Test.ID {
			t.Fatal("membership and enclosing check scopes must differ")
		}
		if name == "incremental" {
			if !b.Test.Deferred || b.Test.Lookup.Value != "bucket_chain" {
				t.Fatal("hash body must remain deferred")
			}
		} else {
			instance := b.Test.Items[0]
			if instance.Kind != "definition_instance" {
				t.Fatal("linear lookup must instantiate a source definition")
			}
			body := instance.Items[0]
			inner := body.Items[0].Items[0]
			if inner.Kind != "traverse" || inner.Source.ID != s.ID || inner.Items[0].Test.Kind != "equality" || inner.Items[0].Then.Target != body.ID || body.ID == "check" {
				t.Fatal("source-defined membership must preserve traversal/equality/local stopping")
			}
		}
	}
	for _, name := range []string{"shared-hash", "shared-linear"} {
		d := compileFixture(t, name, "two")
		seq := d.Body.Items[0]
		items := seq.Items
		if len(items) != 3 || items[0].Kind != "create_store" || items[1].Kind != "traverse" || items[2].Kind != "traverse" || seq.Rule.Value != "complete_before_next" {
			t.Fatal("expected completed build before search")
		}
		if items[1].Source.ID != "input:first" || items[2].Source.ID != "input:second" {
			t.Fatal("phase sources lost")
		}
		if items[1].Items[0].Kind != "insert" || items[1].Items[0].Source.ID != items[0].Store.ID {
			t.Fatal("build must insert every occurrence without conditional stopping")
		}
		b := items[2].Items[0]
		if b.Test.Source.ID != items[0].Store.ID || b.Else != nil || b.Then.Target != "check" {
			t.Fatal("search must reuse built store read-only and stop outer check")
		}
		if name == "shared-linear" {
			if items[0].Store.Type != "sequence<int64>" || b.Test.Lookup.Value != "linear" || b.Test.Lookup.Origin.Kind != "source" {
				t.Fatal("explicit linear lookup lost")
			}
		} else if items[0].Store.Type != "set<int64>" || b.Test.Lookup.Value != "bucket_chain" {
			t.Fatal("hash storage lost")
		}
	}
}
func TestStandaloneMembership(t *testing.T) {
	d := compileFixture(t, "membership", "membership")
	items := d.Body.Items[0].Items
	if d.Outcome.Property != "membership" || len(items) != 1 || items[0].Kind != "traverse" {
		t.Fatal("standalone membership must reuse traversal without a build")
	}
	tr := items[0]
	b := tr.Items[0]
	if tr.Source.ID != "input:input" || b.Test.Kind != "equality" || b.Test.Left.ID != tr.Binder.ID || b.Test.Right.ID != "input:candidate" || b.Then.Target != "check" {
		t.Fatal("wrong standalone equality/search structure")
	}
	if len(d.Policies) != 0 {
		t.Fatal("standalone linear traversal needs no storage allocation policy")
	}
}

func TestFrozenSource(t *testing.T) {
	b, e := os.ReadFile("../proposals/checkpoint-2-replacement/REVIEW.md")
	if e != nil {
		t.Fatal(e)
	}
	descriptions := regexp.MustCompile(`(?m)^> (.+)$`).FindAllStringSubmatch(string(b), -1)
	if len(descriptions) != 4 {
		t.Fatal("approved description inventory changed")
	}
	for i, name := range []string{"pairwise", "incremental", "shared-hash", "shared-linear"} {
		if fixture(t, name+".txt") != descriptions[i][1]+"\n" {
			t.Fatalf("%s no longer verbatim", name)
		}
	}
}
func assertSharedPhases(t *testing.T, d *Composition, first, second, policy, lookup string) {
	t.Helper()
	seq := d.Body.Items[0]
	if seq.Kind != "sequence" || seq.Rule.Value != "complete_before_next" || len(seq.Items) != 3 {
		t.Fatal("wrong phase structure")
	}
	create, build, search := seq.Items[0], seq.Items[1], seq.Items[2]
	if create.Kind != "create_store" || build.Kind != "traverse" || search.Kind != "traverse" || build.Source.ID != "input:"+first || search.Source.ID != "input:"+second {
		t.Fatal("wrong sources or phase kinds")
	}
	if build.Order.Value != "increasing_position" || search.Order.Value != "increasing_position" {
		t.Fatal("wrong traversal ordering")
	}
	if build.Items[0].Kind != "insert" || build.Items[0].Source.ID != create.Store.ID || search.Items[0].Test.Source.ID != create.Store.ID {
		t.Fatal("store must cross phase boundary")
	}
	if create.Store.Storage.Value != policy || search.Items[0].Test.Lookup.Value != lookup {
		t.Fatal("wrong selected storage/lookup")
	}
	if search.Items[0].Then.Target != "check" || search.Items[0].Else != nil {
		t.Fatal("search must stop, without updating built store")
	}
}
func TestVocabularyOnlyExtension(t *testing.T) {
	c, v, p := config(t, "two")
	for i := range v.Terms {
		if v.Terms[i].ID == "hash-set" {
			fresh := v.Terms[i]
			fresh.ID = "novel-tracker"
			fresh.Canonical = "integer tracker"
			fresh.Forms = []string{"integer tracker"}
			v.Terms = append(v.Terms, fresh)
			break
		}
	}
	source := strings.ReplaceAll(fixture(t, "shared-hash.txt"), "hash set", "integer tracker")
	d, e := Compile(source, c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	assertSharedPhases(t, d, "first", "second", "fixed-chained-integer-hash-set", "bucket_chain")
	if d.Outcome.Property != "shared_property" {
		t.Fatal("vocabulary extension changed outcome")
	}
	found := false
	for _, o := range d.Body.Items[0].Items[0].Origins {
		if o.Kind == "vocabulary" && o.Path == "terms.novel-tracker" {
			found = true
		}
	}
	if !found {
		t.Fatal("new vocabulary declaration not recorded")
	}
}
func TestRenameInputs(t *testing.T) {
	c, v, p := config(t, "two")
	c.Inputs[0].ID = "incoming"
	c.Inputs[0].Forms = []string{"the incoming records"}
	c.Inputs[1].ID = "archived"
	c.Inputs[1].Forms = []string{"the archived records"}
	c.Groups = nil
	source := strings.NewReplacer("the first sequence", "the incoming records", "the second sequence", "the archived records").Replace(fixture(t, "shared-hash.txt"))
	d, e := Compile(source, c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	assertSharedPhases(t, d, "incoming", "archived", "fixed-chained-integer-hash-set", "bucket_chain")
	if d.Outcome.Participants[0].ID != "input:incoming" || d.Outcome.Participants[1].ID != "input:archived" {
		t.Fatal("outcome references not renamed")
	}
}
func TestProfileOnlyPolicyChange(t *testing.T) {
	c, v, p := config(t, "two")
	alternate := p.Policies[0]
	alternate.ID = "wide-fixed-chained-integer-hash-set"
	alternate.Choices = map[string]string{}
	for k, value := range p.Policies[0].Choices {
		alternate.Choices[k] = value
	}
	alternate.Choices["bucket_count"] = "512"
	p.Policies = append(p.Policies, alternate)
	p.Storage["set"] = alternate.ID
	d, e := Compile(fixture(t, "shared-hash.txt"), c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	assertSharedPhases(t, d, "first", "second", alternate.ID, "bucket_chain")
	if len(d.Policies) != 1 || d.Policies[0].Policy.Choices["bucket_count"] != "512" {
		t.Fatal("changed policy snapshot missing")
	}
}
func TestEmptyInputContracts(t *testing.T) {
	for _, tc := range []struct{ name, context string }{{"pairwise", "single"}, {"incremental", "single"}, {"shared-hash", "two"}, {"shared-linear", "two"}, {"membership", "membership"}} {
		d := compileFixture(t, tc.name, tc.context)
		if d.Body.Success.Value != true || d.Body.Exhaustion.Value != false || d.Body.Exhaustion.Origin.Kind != "vocabulary" {
			t.Fatal("witness outcomes not represented")
		}
		walk(d.Body, func(n *Node) {
			if n.Kind == "traverse" && n.Exhaustion.Value != "no_activity_on_empty" {
				t.Fatal("empty traversal must do no work")
			}
			if n.Kind == "membership" && (n.Success.Value != true || n.Exhaustion.Value != false) {
				t.Fatal("membership empty/exhausted must be false")
			}
		})
		if strings.HasPrefix(tc.name, "shared-") {
			if len(d.Body.Items[0].Items) != 3 {
				t.Fatal("empty inputs must not erase build/search phases")
			}
		}
	}
}
func walk(n *Node, f func(*Node)) {
	if n == nil {
		return
	}
	f(n)
	for _, child := range n.Items {
		walk(child, f)
	}
	walk(n.Test, f)
	walk(n.Then, f)
	walk(n.Else, f)
}
func TestRejections(t *testing.T) {
	ambiguous := "Determine whether the first sequence and the second sequence share a value by building a hash set from the first sequence, then building a hash set from the second sequence, then searching the second sequence in encounter order and stopping at the first value that belongs to that set."
	cases := []struct {
		name, source, context, category, reference string
		candidates                                 int
	}{
		{"unresolved store", strings.ReplaceAll(fixture(t, "incremental.txt"), "the set.", "that set."), "single", "reference", "that set", 0},
		{"ambiguous stores", ambiguous, "two", "reference", "that set", 2},
		{"wrong type", fixture(t, "pairwise.txt"), "single", "type", "the input sequence", 1},
		{"unsupported term", strings.ReplaceAll(fixture(t, "incremental.txt"), "hash set", "tree index"), "single", "term", "tree", 0},
		{"missing store participant", strings.ReplaceAll(fixture(t, "shared-hash.txt"), "belongs to that set", "belongs to"), "two", "term", ".", 0},
		{"trailing", fixture(t, "pairwise.txt") + "Please optimize it.", "single", "syntax", "please", 0},
		{"missing stopping", strings.Split(fixture(t, "pairwise.txt"), " Stop")[0], "single", "participant", "", 0},
		{"unsupported modifier", strings.ReplaceAll(fixture(t, "incremental.txt"), "scanning from", "scanning quickly from"), "single", "reference", "quickly", 0},
		{"current in pair scope", strings.Split(fixture(t, "pairwise.txt"), " Stop")[0] + " Stop when the current value is already present.", "single", "reference", "current value", 2},
		{"no maintained store", "Check for duplicates in the input sequence by scanning from first to last. Stop when the current value is already present.", "single", "reference", "is already present", 0},
		{"missing otherwise update", strings.Split(fixture(t, "incremental.txt"), "; otherwise")[0] + ".", "single", "participant", "", 0},
		{"incompatible lookup", strings.ReplaceAll(fixture(t, "shared-linear.txt"), "collecting the first sequence's values in encounter order", "building a hash set from the first sequence"), "two", "reference", "the collected sequence", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := config(t, tc.context)
			if tc.name == "wrong type" {
				c.Inputs[0].Type = "boolean"
			}
			_, e := Compile(tc.source, c, v, p)
			var d *Diagnostic
			if !errors.As(e, &d) {
				t.Fatalf("wanted diagnostic, got %v", e)
			}
			if d.Category != tc.category || d.Reference != tc.reference || len(d.Candidates) != tc.candidates {
				t.Fatalf("unexpected diagnostic: %+v", d)
			}
			if d.At.Span == nil || d.At.Span.Start < 0 || d.At.Span.End > len(tc.source) {
				t.Fatal("diagnostic must have local span")
			}
			for _, cand := range d.Candidates {
				if cand.Declaration.Kind == "source" && cand.Declaration.Span == nil {
					t.Fatal("missing candidate declaration span")
				}
			}
		})
	}
}
func TestDeterministicJSONAndOrigins(t *testing.T) {
	c, v, p := config(t, "two")
	source := fixture(t, "shared-linear.txt")
	a, e := Compile(source, c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Compile(source, c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	one, _ := json.Marshal(a)
	two, _ := json.Marshal(b)
	if string(one) != string(two) {
		t.Fatal("JSON not deterministic")
	}
	var data any
	if e := json.Unmarshal(one, &data); e != nil {
		t.Fatal(e)
	}
	kinds := map[string]bool{}
	var visit func(any)
	visit = func(x any) {
		switch x := x.(type) {
		case map[string]any:
			if kind, ok := x["kind"].(string); ok && (kind == "source" || kind == "vocabulary" || kind == "profile" || kind == "context") {
				kinds[kind] = true
				if kind == "source" {
					span := x["span"].(map[string]any)
					start, end := int(span["start"].(float64)), int(span["end"].(float64))
					originSource := source
					if path, ok := x["path"].(string); ok && path != "" {
						originSource = v.Sources[path]
					}
					if start < 0 || end <= start || end > len(originSource) {
						t.Fatalf("bad span %v", span)
					}
				} else if x["path"] == nil {
					t.Fatal("missing metadata origin")
				}
			}
			for _, child := range x {
				visit(child)
			}
		case []any:
			for _, child := range x {
				visit(child)
			}
		}
	}
	visit(data)
	if !reflect.DeepEqual(kinds, map[string]bool{"source": true, "vocabulary": true, "profile": true, "context": true}) {
		t.Fatal("origin distinctions missing")
	}
	seq := a.Body.Items[0]
	found := false
	for _, o := range seq.Origins {
		if o.Kind == "source" && source[o.Span.Start:o.Span.End] == ", then" {
			found = true
		}
	}
	if !found {
		t.Fatal("explicit phase-link span missing")
	}
}
func TestMetadataSealing(t *testing.T) {
	var v Vocabulary
	for _, source := range []string{`{"id":"x","id":"y"}`, `{"id":"x","callbacks":[]}`, `{} {}`} {
		if Decode([]byte(source), &v) == nil {
			t.Fatal("accepted invalid metadata", source)
		}
	}
	c, v, p := config(t, "single")
	v.Terms[0].Participants[0].Type = "boolean"
	if _, e := Compile(fixture(t, "pairwise.txt"), c, v, p); e == nil {
		t.Fatal("accepted incompatible frame")
	}
	c, v, p = config(t, "single")
	v.Terms[0].Operation = "whole_algorithm"
	if _, e := Compile(fixture(t, "pairwise.txt"), c, v, p); e == nil {
		t.Fatal("accepted unsealed operation")
	}
	c, v, p = config(t, "single")
	p.Policies[0].Deferred = nil
	if _, e := Compile(fixture(t, "pairwise.txt"), c, v, p); e == nil {
		t.Fatal("accepted hash policy without deferral")
	}
}

func TestSealRejectsMissingSemanticDependencies(t *testing.T) {
	for _, id := range []string{"witness", "accumulate", "relative"} {
		c, v, p := config(t, "single")
		kept := []Term{}
		for _, term := range v.Terms {
			if term.ID != id {
				kept = append(kept, term)
			}
		}
		v.Terms = kept
		_, err := Compile(fixture(t, "pairwise.txt"), c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != "metadata" {
			t.Fatal("missing dependency must produce a diagnostic", id, err)
		}
	}
	c, v, p := config(t, "single")
	for i := range v.Terms {
		if v.Terms[i].ID == "build" {
			v.Terms[i].Canonical = "scanning"
			v.Terms[i].Forms = []string{"scanning"}
		}
	}
	if _, e := Compile(fixture(t, "pairwise.txt"), c, v, p); e == nil {
		t.Fatal("overlapping grammatical categories must be rejected")
	}
}
func TestReferenceSpans(t *testing.T) {
	source := fixture(t, "incremental.txt")
	d := compileFixture(t, "incremental", "single")
	branch := d.Body.Items[0].Items[1].Items[0]
	for _, tc := range []struct {
		ref  *Reference
		text string
	}{{branch.Else.Left, "it"}, {branch.Else.Source, "the set"}, {branch.Test.Source, "is already present"}} {
		s := tc.ref.Origin.Span
		if s == nil || source[s.Start:s.End] != tc.text {
			t.Fatalf("reference span must locate %q", tc.text)
		}
	}
}
func TestTruncatedDescriptions(t *testing.T) {
	for _, tc := range []struct{ name, context string }{{"pairwise", "single"}, {"incremental", "single"}, {"shared-hash", "two"}, {"shared-linear", "two"}} {
		c, v, p := config(t, tc.context)
		source := fixture(t, tc.name+".txt")
		for i := 0; i < len(strings.TrimSpace(source)); i++ {
			if i > 0 && source[i-1] != ' ' && source[i-1] != '.' && source[i-1] != ';' {
				continue
			}
			if _, err := Compile(source[:i], c, v, p); err == nil {
				t.Fatalf("accepted incomplete description %s at %d", tc.name, i)
			}
		}
	}
}

func TestNoDiscardedTestClause(t *testing.T) {
	c, v, p := config(t, "membership")
	source := strings.ReplaceAll(fixture(t, "membership.txt"), "Stop at the first matching value.", "Stop when the current value is already present.")
	_, err := Compile(source, c, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "scope" {
		t.Fatal("a second test must not silently overwrite the first", err)
	}
}
func TestExplicitLookupCompatibility(t *testing.T) {
	c, v, p := config(t, "two")
	source := "Determine whether the first sequence and the second sequence share a value by building a hash set from the first sequence, then checking the second sequence in encounter order for membership in that set using linear search. Stop at the first matching value."
	_, err := Compile(source, c, v, p)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Category != "policy" {
		t.Fatal("explicit lookup must agree with selected representation", err)
	}
}

func TestMetadataPhrasesCannotHideParticipants(t *testing.T) {
	for _, phrase := range []string{"", " \t", "the input.", "the input 1"} {
		c, v, p := config(t, "single")
		c.Inputs[0].Forms = []string{phrase}
		_, err := Compile(fixture(t, "pairwise.txt"), c, v, p)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != "metadata" {
			t.Fatalf("invalid phrase %q: %v", phrase, err)
		}
	}
	c, v, p := config(t, "single")
	c.Inputs[0].Forms = append(c.Inputs[0].Forms, "the  input sequence")
	if _, err := Compile(fixture(t, "pairwise.txt"), c, v, p); err == nil {
		t.Fatal("token-identical aliases must be rejected")
	}
	c, v, p = config(t, "single")
	p.Policies[0].Deferred = []string{"backend_realization"}
	if _, err := Compile(fixture(t, "pairwise.txt"), c, v, p); err == nil {
		t.Fatal("incomplete deferred-body contract must be rejected")
	}
}
