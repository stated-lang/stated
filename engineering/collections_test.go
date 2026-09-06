package engineering

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func collectionSource(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("../docs/checkpoints/checkpoint-5/" + name + ".txt")
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func collectionConfig(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, _, p := config(t, "single")
	var c Context
	var v Vocabulary
	for _, x := range []struct {
		path string
		dst  any
	}{{"context.json", &c}, {"vocabulary.json", &v}} {
		b, e := os.ReadFile("../docs/checkpoints/checkpoint-5/" + x.path)
		if e != nil {
			t.Fatal(e)
		}
		if e = Decode(b, x.dst); e != nil {
			t.Fatal(e)
		}
	}
	if e := LoadDefinitionSources(&v, "../docs/checkpoints/checkpoint-5"); e != nil {
		t.Fatal(e)
	}
	return c, v, p
}
func compileCollection(t *testing.T, name string) *Composition {
	t.Helper()
	c, v, p := collectionConfig(t)
	d, e := Compile(collectionSource(t, name), c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func runCollection(t *testing.T, d *Composition, xs []int64, trace bool) Execution {
	t.Helper()
	r, e := Execute(d, scalarInputs(xs), ExecutionOptions{DefaultStepBudget, trace})
	if e != nil {
		t.Fatal(e)
	}
	if r.Collection == nil || r.Result != nil || *r.Collection == nil {
		t.Fatal("missing/non-sequence result", r)
	}
	return r
}
func TestCollectionFirstCheckAndStrategy(t *testing.T) {
	// Approved text is frozen independently of the fixtures and vocabulary.
	if strings.TrimSpace(collectionSource(t, "conditional")) != "Collect the input values in encounter order into a fresh sequence. Retain each value only when it is absent from the collected sequence, using linear search." {
		t.Fatal("conditional wording changed")
	}
	if strings.TrimSpace(collectionSource(t, "unconditional")) != "Collect the input values in encounter order into a fresh sequence. Retain every occurrence." {
		t.Fatal("unconditional wording changed")
	}
	xs := []int64{4, 7, 4, 8, 7}
	for _, name := range []string{"conditional", "unconditional"} {
		t.Run(name, func(t *testing.T) {
			d := compileCollection(t, name)
			r := runCollection(t, d, xs, true)
			want := []int64{4, 7, 8}
			if name == "unconditional" {
				want = xs
			}
			if !reflect.DeepEqual(*r.Collection, want) {
				t.Fatal(*r.Collection, want)
			}
			root := d.Body
			if root.Kind != "value_scope" || root.Items[0].Kind != "create_store" || root.Items[1].Kind != "traverse" || root.Items[2].Kind != "return_value" {
				t.Fatal("production must expose its composed children")
			}
			positions := []int{}
			actions := []string{}
			for _, e := range r.Trace {
				switch e.Kind {
				case "visit":
					if e.Source == "input:input" {
						positions = append(positions, *e.Position)
						actions = append(actions, fmt.Sprintf("visit %d", *e.Position))
					}
				case "definition_return":
					actions = append(actions, fmt.Sprintf("membership %t", *e.Result))
				case "insert":
					actions = append(actions, fmt.Sprintf("insert %d", *e.Value))
				case "equality":
					actions = append(actions, fmt.Sprintf("query %d stored %d %t", e.Right.Value, e.Left.Value, *e.Result))
				}
			}
			if !reflect.DeepEqual(positions, []int{0, 1, 2, 3, 4}) {
				t.Fatal("must visit all positions", positions)
			}
			expected := []string{"visit 0", "membership false", "insert 4", "visit 1", "query 7 stored 4 false", "membership false", "insert 7", "visit 2", "query 4 stored 4 true", "membership true", "visit 3", "query 8 stored 4 false", "query 8 stored 7 false", "membership false", "insert 8", "visit 4", "query 7 stored 4 false", "query 7 stored 7 true", "membership true"}
			if name == "unconditional" {
				expected = []string{"visit 0", "insert 4", "visit 1", "insert 7", "visit 2", "insert 4", "visit 3", "insert 8", "visit 4", "insert 7"}
				if len(events(r, "definition_enter")) != 0 || len(events(r, "equality")) != 0 {
					t.Fatal("copy must not query membership")
				}
			}
			if !reflect.DeepEqual(actions, expected) {
				t.Fatalf("actions\n%v\nwant\n%v", actions, expected)
			}
			for _, stop := range events(r, "stop") {
				if stop.Target == root.ID {
					t.Fatal("duplicate stopped production")
				}
			}
			if len(events(r, "store_create")) != 1 || len(events(r, "store_release")) != 1 || len(events(r, "collection_complete")) != 1 {
				t.Fatal("wrong lifecycle")
			}
			if r.Trace[0].Kind != "value_scope_enter" || r.Trace[1].Kind != "store_create" || r.Trace[len(r.Trace)-1].Kind != "store_release" {
				t.Fatal("wrong lifecycle order")
			}
		})
	}
}
func TestCollectionEdgesRepeatAndOwnership(t *testing.T) {
	cases := []struct{ in, unique []int64 }{
		{[]int64{}, []int64{}}, {[]int64{3}, []int64{3}}, {[]int64{2, 2, 2}, []int64{2}},
		{[]int64{9, -1, 0}, []int64{9, -1, 0}}, {[]int64{math.MinInt64, math.MaxInt64, math.MinInt64}, []int64{math.MinInt64, math.MaxInt64}},
	}
	for _, name := range []string{"conditional", "unconditional"} {
		d := compileCollection(t, name)
		for _, tc := range cases {
			original := append([]int64{}, tc.in...)
			a := runCollection(t, d, tc.in, true)
			b := runCollection(t, d, tc.in, true)
			quiet := runCollection(t, d, tc.in, false)
			want := tc.unique
			if name == "unconditional" {
				want = tc.in
			}
			if !reflect.DeepEqual(*a.Collection, want) || !reflect.DeepEqual(a, b) || !reflect.DeepEqual(*quiet.Collection, want) || quiet.Steps != a.Steps || len(quiet.Trace) != 0 {
				t.Fatal("result/repeat/trace", name, tc, a, b)
			}
			if len(*a.Collection) > 0 {
				(*a.Collection)[0] = 42
				if !reflect.DeepEqual(*b.Collection, want) || !reflect.DeepEqual(tc.in, original) {
					t.Fatal("result aliases input or another run")
				}
			}
			if len(a.Trace) > int(2*a.Steps) {
				t.Fatal("trace bound")
			}
		}
	}
}

// Internal composition test: no new application prose. Instances are resolved
// from their metadata signatures and source bodies by the normal library.
func collectionInstance(t *testing.T, r *resolver, id string) *Node {
	t.Helper()
	n, e := r.instantiate(Realization{Kind: "composed", Definition: id, Bindings: []Binding{{"input", "source"}}}, map[string]Reference{"source": {ID: "input:input", Type: "sequence<int64>"}}, Origin{Kind: "internal_test"})
	if e != nil {
		t.Fatal(e)
	}
	return n
}
func TestCollectionDefinitionCallerAndSourceChange(t *testing.T) {
	c, v, p := collectionConfig(t)
	// A fresh identity must be enough; no production whitelist is involved.
	v.Definitions[1].ID = "fresh-collection-definition"
	for _, name := range []string{"conditional", "unconditional"} {
		v.Sources[v.Definitions[1].BodyFile] = collectionSource(t, name)
		r := testResolver(t, v, p)
		producer := collectionInstance(t, r, "fresh-collection-definition")
		direct := &Composition{Inputs: c.Inputs, Body: producer}
		result := runCollection(t, direct, []int64{4, 7, 4, 8, 7}, true)
		want := []int64{4, 7, 8}
		if name == "unconditional" {
			want = []int64{4, 7, 4, 8, 7}
		}
		if !reflect.DeepEqual(*result.Collection, want) {
			t.Fatal("source body did not determine result", *result.Collection)
		}
		// instantiate the same definition a second time to audit local renaming.
		second := collectionInstance(t, r, "fresh-collection-definition")
		ids := map[string]bool{}
		visitNodes(producer, func(n *Node) {
			if n.ID != "" {
				ids[n.ID] = true
			}
			if n.Store != nil {
				ids[n.Store.ID] = true
			}
			if n.Binder != nil {
				ids[n.Binder.ID] = true
			}
		})
		visitNodes(second, func(n *Node) {
			if n.ID != "" && ids[n.ID] {
				t.Fatal("instance identity reused", n.ID)
			}
			if n.Store != nil && ids[n.Store.ID] {
				t.Fatal("store identity reused")
			}
			if n.Binder != nil && ids[n.Binder.ID] {
				t.Fatal("binder identity reused")
			}
		})
		binding := Binder{ID: r.id("returned"), Type: "sequence<int64>", Origin: Origin{Kind: "internal_test"}}
		use := Origin{Kind: "internal_test"}
		consumer, e := r.instantiate(Realization{Kind: "composed", Definition: "integer-sequence-membership", Bindings: []Binding{{"candidate", "query"}, {"input", "collection"}}}, map[string]Reference{"query": {ID: "input:candidate", Type: "int64"}, "collection": {ID: binding.ID, Type: binding.Type}}, use)
		if e != nil {
			t.Fatal(e)
		}
		joined, e := r.consumeResult(second, binding, consumer, use)
		if e != nil {
			t.Fatal(e)
		}
		program := &Composition{Inputs: append(append([]Input{}, c.Inputs...), Input{ID: "candidate", Type: "int64"}), Body: joined}
		for _, candidate := range []int64{8, 99} {
			inputs := scalarInputs([]int64{4, 7, 4, 8, 7})
			inputs["candidate"] = RuntimeInt(candidate)
			x := runComposition(t, program, inputs, true)
			if *x.Result != (candidate == 8) {
				t.Fatal("caller consumed wrong contents")
			}
			complete, release, bind, search := -1, -1, -1, -1
			callerCompared := []int64{}
			for i, e := range x.Trace {
				if e.Kind == "collection_complete" {
					complete = i
				}
				if e.Kind == "store_release" {
					release = i
				}
				if e.Kind == "result_bind" {
					bind = i
				}
				if e.Kind == "definition_enter" && e.SemanticID == consumer.ID {
					search = i
				}
				if strings.HasPrefix(e.Node, "body.items[1]") && e.Kind == "equality" {
					callerCompared = append(callerCompared, e.Left.Value)
				}
			}
			if !(complete >= 0 && complete < release && release < bind && bind < search) {
				t.Fatal("callee must finish and clean up before consumer starts", complete, release, bind, search)
			}
			expected := want
			if candidate == 8 && name == "unconditional" {
				expected = []int64{4, 7, 4, 8}
			}
			if !reflect.DeepEqual(callerCompared, expected) {
				t.Fatal("returned values did not survive cleanup", callerCompared, expected)
			}
		}
	}
}
func TestCollectionTypeAndBindingRejections(t *testing.T) {
	for _, declared := range []string{"boolean", "sequence<int64>"} {
		c, v, p := collectionConfig(t)
		if declared == "boolean" {
			v.Definitions[1].Result = "boolean"
		} else {
			v.Definitions[1].Participants = v.Definitions[0].Participants
			v.Sources[v.Definitions[1].BodyFile] = fixture(t, "membership.txt")
		}
		_, e := Compile(collectionSource(t, "unconditional"), c, v, p)
		var d *Diagnostic
		if !errors.As(e, &d) || d.Category != "definition_type" || !strings.Contains(d.Message, "differs from body result") {
			t.Fatal("expected result type mismatch", e)
		}
	}
	_, v, p := collectionConfig(t)
	r := testResolver(t, v, p)
	_, e := r.consumeResult(&Node{Type: "boolean"}, Binder{Type: "sequence<int64>"}, &Node{Type: "boolean"}, Origin{Kind: "internal_test"})
	var d *Diagnostic
	if !errors.As(e, &d) || d.Category != "definition_binding" {
		t.Fatal("boolean result binding accepted", e)
	}
	// The normal formal binder independently rejects a boolean actual for a sequence.
	_, e = r.instantiate(Realization{Kind: "composed", Definition: "stable-integer-collection", Bindings: []Binding{{"input", "source"}}}, map[string]Reference{"source": {ID: "computed", Type: "boolean"}}, Origin{Kind: "internal_test"})
	if !errors.As(e, &d) || d.Category != "definition_binding" {
		t.Fatal(e)
	}
}
func TestCollectionBudgetAndDeferredPreflight(t *testing.T) {
	for _, name := range []string{"conditional", "unconditional"} {
		d := compileCollection(t, name)
		xs := []int64{4, 7, 4, 8, 7}
		full := runCollection(t, d, xs, true)
		for _, budget := range []uint64{5, full.Steps - 1} {
			for _, trace := range []bool{false, true} {
				x, e := Execute(d, scalarInputs(xs), ExecutionOptions{budget, trace})
				var diag *Diagnostic
				if !errors.As(e, &diag) || diag.Category != "execution_budget" || x.Result != nil || x.Collection != nil || x.Steps != budget {
					t.Fatal("partial result escaped", x, e)
				}
				if trace && len(events(x, "store_create")) != len(events(x, "store_release")) {
					t.Fatal("failure leaked local storage")
				}
				if len(x.Trace) > int(2*x.Steps) {
					t.Fatal("trace bound on failure")
				}
			}
		}
		if after := runCollection(t, d, xs, true); !reflect.DeepEqual(full, after) {
			t.Fatal("failed run affected subsequent run")
		}
	}
	c, v, p := collectionConfig(t)
	// Deferred body nested inside the source-defined collection is rejected even
	// on empty input. No deferred runtime fallback is allowed.
	v.Definitions[1].Participants[0].Forms = []string{"the input sequence"}
	v.Definitions[1].Result = "boolean"
	v.Sources[v.Definitions[1].BodyFile] = fixture(t, "incremental.txt")
	r := testResolver(t, v, p)
	n := collectionInstance(t, r, "stable-integer-collection")
	x, e := Execute(&Composition{Inputs: c.Inputs, Body: n}, scalarInputs(nil), ExecutionOptions{DefaultStepBudget, true})
	var diag *Diagnostic
	if !errors.As(e, &diag) || diag.Category != "execution_deferred" || x.Steps != 0 || x.Result != nil || x.Collection != nil || len(x.Trace) != 0 {
		t.Fatal("deferred nested body ran", x, e)
	}
	// Unknown/deferred nodes in the unselected retention path also fail preflight.
	for _, deferred := range []bool{false, true} {
		d := compileCollection(t, "conditional")
		n := d.Body.Items[1].Items[0].Then
		if deferred {
			n.Deferred = true
		} else {
			n.Kind = "future_operation"
		}
		x, e := Execute(d, scalarInputs(nil), ExecutionOptions{DefaultStepBudget, true})
		if e == nil || x.Steps != 0 || len(x.Trace) != 0 {
			t.Fatal("unreachable operation escaped preflight")
		}
	}
}
func TestCollectionSeededOracles(t *testing.T) {
	a := compileCollection(t, "conditional")
	b := compileCollection(t, "unconditional")
	random := rand.New(rand.NewSource(20260906))
	for trial := 0; trial < 80; trial++ {
		xs := make([]int64, random.Intn(12))
		expected := []int64{}
		seen := map[int64]bool{}
		for i := range xs {
			xs[i] = int64(random.Intn(9) - 4)
			if !seen[xs[i]] {
				seen[xs[i]] = true
				expected = append(expected, xs[i])
			}
		}
		unique := runCollection(t, a, xs, false)
		copy := runCollection(t, b, xs, false)
		if !reflect.DeepEqual(*unique.Collection, expected) || !reflect.DeepEqual(*copy.Collection, xs) {
			t.Fatal(trial, xs, *unique.Collection, expected, *copy.Collection)
		}
	}
}
func TestCollectionVocabularyAndSyntax(t *testing.T) {
	c, v, p := collectionConfig(t)
	// Change technical spellings without parser changes.
	source := collectionSource(t, "conditional")
	for i := range v.Terms {
		replacements := map[string]string{"production": "gather", "retention": "keep", "absence": "is missing", "destination-reference": "the destination", "linear": "sequential lookup"}
		if form, ok := replacements[v.Terms[i].ID]; ok {
			old := v.Terms[i].Canonical
			v.Terms[i].Canonical = form
			v.Terms[i].Forms = []string{form}
			source = regexp.MustCompile(`\b`+regexp.QuoteMeta(old)+`\b`).ReplaceAllString(strings.ToLower(source), form)
		}
	}
	// Registered definition continues to use original spelling, so migrate its
	// source too; this is vocabulary/source data, not a compiler callback.
	v.Sources[v.Definitions[1].BodyFile] = source
	d, e := Compile(source, c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	if got := runCollection(t, d, []int64{1, 1, 2}, true); !reflect.DeepEqual(*got.Collection, []int64{1, 2}) {
		t.Fatal(got)
	}
	c, v, p = collectionConfig(t)
	source = collectionSource(t, "conditional")
	for i := range source {
		if source[i] == ' ' || source[i] == '.' {
			if _, e := Compile(source[:i], c, v, p); e == nil {
				t.Fatal("accepted incomplete production", source[:i])
			}
		}
	}
	for _, s := range []string{strings.Replace(source, "sequence.", "hash set.", 1), source + "Stop at the first matching value.", strings.Replace(source, "is absent", "is magical", 1)} {
		if _, e := Compile(s, c, v, p); e == nil {
			t.Fatal("accepted unsupported clause", s)
		}
	}
	// A successful empty result is an explicit typed [] on the wire.
	empty := runCollection(t, compileCollection(t, "unconditional"), nil, false)
	data, e := json.Marshal(empty)
	if e != nil {
		t.Fatal(e)
	}
	var wire struct {
		ResultType string          `json:"result_type"`
		Result     json.RawMessage `json:"result"`
	}
	if json.Unmarshal(data, &wire) != nil || wire.ResultType != "sequence<int64>" || string(wire.Result) != "[]" {
		t.Fatal(string(data))
	}
}

func TestCollectionCalleeBorrowsCallerStore(t *testing.T) {
	c, v, p := collectionConfig(t)
	// Internal lifetime test: build a caller-owned copy, give that local collection
	// to the ordinary definition, then return the caller's original local contents.
	outer, e := Compile(collectionSource(t, "unconditional"), c, v, p)
	if e != nil {
		t.Fatal(e)
	}
	r := testResolver(t, v, p)
	use := Origin{Kind: "internal_test"}
	store := outer.Body.Items[0].Store
	producer, e := r.instantiate(Realization{Kind: "composed", Definition: "stable-integer-collection", Bindings: []Binding{{"input", "source"}}}, map[string]Reference{"source": {ID: store.ID, Type: store.Type}}, use)
	if e != nil {
		t.Fatal(e)
	}
	binding := Binder{ID: "internal-returned", Type: "sequence<int64>", Origin: use}
	joined, e := r.consumeResult(producer, binding, outer.Body.Items[2], use)
	if e != nil {
		t.Fatal(e)
	}
	outer.Body.Items[2] = joined
	xs := []int64{4, 7, 4, 8, 7}
	result := runCollection(t, outer, xs, true)
	if !reflect.DeepEqual(*result.Collection, xs) {
		t.Fatal("callee changed/released caller collection", *result.Collection)
	}
	releases := events(result, "store_release")
	if len(releases) != 2 || releases[0].Source == store.ID || releases[1].Source != store.ID {
		t.Fatal("wrong owners/release order", releases)
	}
	for _, event := range result.Trace {
		if event.Kind == "store_create" && event.Source != store.ID {
			failed, err := Execute(outer, scalarInputs(xs), ExecutionOptions{event.Step + 2, true})
			var d *Diagnostic
			if !errors.As(err, &d) || d.Category != "execution_budget" || failed.Collection != nil || failed.Result != nil || len(events(failed, "store_release")) != 2 {
				t.Fatal("nested failure cleanup", failed, err)
			}
			break
		}
	}
	after := runCollection(t, outer, xs, true)
	if !reflect.DeepEqual(result, after) {
		t.Fatal("nested failure damaged next run")
	}
}
