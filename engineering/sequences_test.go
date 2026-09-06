package engineering

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

func sequenceConfig(t *testing.T) (Context, Vocabulary, Profile) {
	t.Helper()
	_, _, p := config(t, "single")
	var c Context
	var v Vocabulary
	for _, x := range []struct {
		name string
		dst  any
	}{{"context.json", &c}, {"vocabulary.json", &v}} {
		b, err := os.ReadFile("../docs/checkpoints/checkpoint-6/" + x.name)
		if err != nil {
			t.Fatal(err)
		}
		if err := Decode(b, x.dst); err != nil {
			t.Fatal(err)
		}
	}
	if err := LoadDefinitionSources(&v, "../docs/checkpoints/checkpoint-6"); err != nil {
		t.Fatal(err)
	}
	return c, v, p
}
func sequenceSource(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../docs/checkpoints/checkpoint-6/" + name + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func sequenceCompile(t *testing.T, source string, c Context, v Vocabulary, p Profile) *Composition {
	t.Helper()
	d, err := Compile(source, c, v, p)
	if err != nil {
		t.Fatal(source, err)
	}
	return d
}
func sequenceInputs(xs []int64, candidate int64) map[string]RuntimeValue {
	return map[string]RuntimeValue{"input": RuntimeSequence(xs), "candidate": RuntimeInt(candidate)}
}

// Match resolved binder identities and returned storage activations, rather than
// guessing which comparison belongs to the consumer from values or trace order.
func finalSequenceSearch(t *testing.T, d *Composition) *Node {
	t.Helper()
	var found *Node
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "search" && n.ID == "check" {
			found = n
		}
	})
	if found == nil {
		t.Fatal("missing final search")
	}
	return found.Items[0].Items[0]
}
func comparedBy(x Execution, binder string) []int64 {
	out := []int64{}
	for _, e := range x.Trace {
		if e.Kind == "equality" && e.Left.Reference == binder {
			out = append(out, e.Left.Value)
		}
	}
	return out
}
func sequenceProducers(d *Composition) []*Node {
	out := []*Node{}
	visitNodes(d.Body, func(n *Node) {
		if n.Kind == "definition_instance" && n.Type == "sequence<int64>" {
			out = append(out, n)
		}
	})
	return out
}

func TestSequenceConceptPublicComposition(t *testing.T) {
	c, v, p := sequenceConfig(t)
	specimens := []struct {
		name, phrase, ref string
		definitions       []string
		lengths           []int
		compared          []int64
	}{
		{"distinct", "the distinct values of the input sequence", "those values", []string{"stable-integer-collection"}, []int{3}, []int64{4, 7, 8}},
		{"copy", "a copy of the input sequence", "that copy", []string{"integer-sequence-copy"}, []int{5}, []int64{4, 7, 4, 8, 7}},
		{"nested", "a copy of the distinct values of the input sequence", "that copy", []string{"stable-integer-collection", "integer-sequence-copy"}, []int{3, 3}, []int64{4, 7, 8}},
	}
	for _, tc := range specimens {
		t.Run(tc.name, func(t *testing.T) {
			source := sequenceSource(t, tc.name)
			exact := "Determine whether the candidate belongs to " + tc.phrase + " by searching " + tc.ref + " in encounter order for a value equal to the candidate. Stop at the first matching value.\n"
			if source != exact {
				t.Fatal("approved specimen changed")
			}
			d := sequenceCompile(t, source, c, v, p)
			consumer := finalSequenceSearch(t, d)
			// The reference has its own span and preserves the declaration and vocabulary origins.
			if source[consumer.Source.Origin.Span.Start:consumer.Source.Origin.Span.End] != tc.ref || len(consumer.Source.Via) < 2 {
				t.Fatal("missing result reference provenance", consumer.Source)
			}
			if consumer.Source.ID != d.Outcome.Participants[1].ID {
				t.Fatal("reference did not reuse outcome result")
			}
			producers := sequenceProducers(d)
			gotIDs := []string{}
			for _, n := range producers {
				gotIDs = append(gotIDs, n.Instance.Definition)
				if len(n.Origins) < 3 || n.Items[0].Origins[0].Path == "" {
					t.Fatal("missing use/vocabulary/body origins")
				}
			}
			if !reflect.DeepEqual(gotIDs, tc.definitions) {
				t.Fatal(gotIDs)
			}
			// No local identity may be reused even when definitions have identical locals.
			localIDs := map[string]bool{}
			visitNodes(d.Body, func(n *Node) {
				ids := []string{n.ID}
				if n.Binder != nil {
					ids = append(ids, n.Binder.ID)
				}
				if n.Store != nil {
					ids = append(ids, n.Store.ID)
				}
				for _, id := range ids {
					if id == "" {
						continue
					}
					if localIDs[id] {
						t.Fatal("duplicate local identity", id)
					}
					localIDs[id] = true
				}
			})
			for _, empty := range []bool{false, true} {
				for _, candidate := range []int64{99, 4} {
					xs := []int64{4, 7, 4, 8, 7}
					if empty {
						xs = []int64{}
					}
					original := append([]int64{}, xs...)
					x := runComposition(t, d, sequenceInputs(xs, candidate), true)
					repeat := runComposition(t, d, sequenceInputs(xs, candidate), true)
					quiet := runComposition(t, d, sequenceInputs(xs, candidate), false)
					if !reflect.DeepEqual(x, repeat) || *quiet.Result != *x.Result || quiet.Steps != x.Steps || len(quiet.Trace) != 0 || !reflect.DeepEqual(xs, original) {
						t.Fatal("state/trace/input preservation")
					}
					want := tc.compared
					if candidate == 4 {
						want = []int64{4}
					}
					if empty {
						want = []int64{}
					}
					if *x.Result != (candidate == 4 && !empty) || !reflect.DeepEqual(comparedBy(x, consumer.Binder.ID), want) {
						t.Fatal("final comparison strategy", x.Result, comparedBy(x, consumer.Binder.ID), want)
					}
					internalComparisons := len(events(x, "equality")) - len(want)
					expectedInternal := 6
					if tc.name == "copy" || empty {
						expectedInternal = 0
					}
					if internalComparisons != expectedInternal {
						t.Fatal("producer comparisons", internalComparisons)
					}
					entered := map[string]int{}
					returned := map[string]int{}
					active := map[string]uint64{}
					lastReturn := -1
					binds := map[string]TraceEvent{}
					searchIndex := -1
					lengths := []int{}
					completed := 0
					released := 0
					for i, e := range x.Trace {
						if e.Kind == "collection_complete" {
							completed++
							lengths = append(lengths, *e.Length)
						}
						if e.Kind == "store_release" {
							released++
						}
						for j, n := range producers {
							if e.SemanticID != n.ID {
								continue
							}
							if e.Kind == "definition_enter" {
								entered[n.ID]++
								active[n.ID] = e.Activation
								if j > 0 && lastReturn < 0 {
									t.Fatal("producer ran before previous completion")
								}
							}
							if e.Kind == "definition_return" {
								returned[n.ID]++
								if active[n.ID] != e.Activation || e.ResultType != "sequence<int64>" {
									t.Fatal("wrong producer activation/type")
								}
								lastReturn = i
							}
						}
						if e.Kind == "result_bind" {
							binds[e.SemanticID] = e
							if lastReturn < 0 || lastReturn >= i {
								t.Fatal("bound before producer return")
							}
						}
						if e.Kind == "search_enter" && e.SemanticID == "check" {
							searchIndex = i
							if lastReturn < 0 || lastReturn >= i || completed != len(producers) || released != len(producers) {
								t.Fatal("consumer ran before complete construction and cleanup")
							}
						}
						if e.Kind == "equality" && e.Left.Reference == consumer.Binder.ID {
							b, ok := binds[consumer.Source.ID]
							if !ok || searchIndex < 0 || e.Left.Source != b.Source || e.Left.SourceActivation != b.SourceActivation || e.Right.Value != candidate {
								t.Fatal("consumer not reading bound returned storage")
							}
						}
					}
					expectedLengths := tc.lengths
					if empty {
						expectedLengths = make([]int, len(tc.lengths))
					}
					if !reflect.DeepEqual(lengths, expectedLengths) || len(binds) != len(producers) {
						t.Fatal("intermediate lengths/bind counts", lengths, len(binds))
					}
					for _, n := range producers {
						if entered[n.ID] != 1 || returned[n.ID] != 1 {
							t.Fatal("producer evaluated more/less than once")
						}
					}
					// Independently assert producer visits, including full construction on early success.
					for j, n := range producers {
						tr := n.Items[0].Items[1]
						visits := []int64{}
						positions := []int{}
						for _, e := range x.Trace {
							if e.Kind == "visit" && e.SemanticID == tr.Binder.ID {
								visits = append(visits, *e.Value)
								positions = append(positions, *e.Position)
								if j > 0 {
									b := binds[tr.Source.ID]
									if e.Source != b.Source || e.SourceActivation != b.SourceActivation {
										t.Fatal("nested producer did not receive previous result")
									}
								}
							}
						}
						expected := []int64{4, 7, 4, 8, 7}
						expectedPositions := []int{0, 1, 2, 3, 4}
						if j > 0 {
							expected = []int64{4, 7, 8}
							expectedPositions = []int{0, 1, 2}
						}
						if empty {
							expected = []int64{}
							expectedPositions = []int{}
						}
						if !reflect.DeepEqual(visits, expected) || !reflect.DeepEqual(positions, expectedPositions) {
							t.Fatal("producer traversal", visits, positions)
						}
					}
					if len(x.Trace) > int(2*x.Steps) {
						t.Fatal("trace bound")
					}
				}
			}
		})
	}
}

func TestSequenceConceptMetadataAndSourceDriveExecution(t *testing.T) {
	for _, change := range []string{"rename", "fresh identity", "body replacement"} {
		t.Run(change, func(t *testing.T) {
			c, v, p := sequenceConfig(t)
			source := sequenceSource(t, "nested")
			want := []int64{4, 7, 8}
			switch change {
			case "rename":
				for i := range v.Terms {
					n := &v.Terms[i]
					if n.Category == "sequence_concept" {
						phrase, ref := "the retained values of", "those retained values"
						if n.ID == "sequence-copy" {
							phrase, ref = "a duplicate of", "that duplicate"
						}
						source = strings.ReplaceAll(source, n.Canonical, phrase)
						source = strings.ReplaceAll(source, n.ResultForms[0], ref)
						n.Canonical = phrase
						n.Forms = []string{phrase}
						n.ResultForms = []string{ref}
					}
				}
			case "fresh identity":
				for i := range v.Definitions {
					if v.Definitions[i].ID == "stable-integer-collection" {
						v.Definitions[i].ID = "new-source-identity"
					}
				}
				for i := range v.Terms {
					if v.Terms[i].ID == "distinct-values" {
						v.Terms[i].Realization.Definition = "new-source-identity"
					}
				}
			case "body replacement":
				v.Sources["../checkpoint-5/conditional.txt"] = collectionSource(t, "unconditional")
				want = []int64{4, 7, 4, 8, 7}
			}
			d := sequenceCompile(t, source, c, v, p)
			x := runComposition(t, d, sequenceInputs([]int64{4, 7, 4, 8, 7}, 99), true)
			if *x.Result || !reflect.DeepEqual(comparedBy(x, finalSequenceSearch(t, d).Binder.ID), want) {
				t.Fatal("source/metadata did not drive execution")
			}
			if change == "body replacement" && len(events(x, "equality")) != 5 {
				t.Fatal("replaced body still deduplicates")
			}
		})
	}
}

func TestSequenceConceptRejections(t *testing.T) {
	c, v, p := sequenceConfig(t)
	source := sequenceSource(t, "distinct")
	cases := []struct{ name, source, category string }{
		{"unknown term", strings.Replace(source, "the distinct values of", "the mysterious values of", 1), "reference"},
		{"missing source", strings.Replace(source, "of the input sequence", "of", 1), "reference"},
		{"unresolved", strings.Replace(source, "those values", "that copy", 1), "reference"},
		{"inner hidden", strings.Replace(sequenceSource(t, "nested"), "searching that copy", "searching those values", 1), "reference"},
		{"trailing", source + "Unexpected material.", "syntax"},
		{"incompatible input", strings.Replace(source, "of the input sequence", "of the candidate", 1), "type"},
		{"incompatible outcome", strings.Replace(source, "the candidate belongs", "a copy of the input sequence belongs", 1), "type"},
		{"ambiguous", "Determine whether a copy of the input sequence and a copy of the input sequence share a value by searching that copy in encounter order for a value equal to the candidate. Stop at the first matching value.", "reference"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compile(tc.source, c, v, p)
			var d *Diagnostic
			if !errors.As(err, &d) || d.Category != tc.category {
				t.Fatal(err)
			}
			if tc.name == "ambiguous" && (len(d.Candidates) != 2 || d.Candidates[0].ID == d.Candidates[1].ID) {
				t.Fatal("missing competing results", d)
			}
		})
	}
	for _, change := range []string{"boolean result", "wrong binding", "missing realization", "overlap"} {
		t.Run(change, func(t *testing.T) {
			c, v, p := sequenceConfig(t)
			for i := range v.Terms {
				if v.Terms[i].ID == "distinct-values" {
					switch change {
					case "boolean result":
						v.Terms[i].Realization.Definition = "integer-sequence-membership"
					case "wrong binding":
						v.Terms[i].Realization.Bindings[0].Actual = "missing"
					case "missing realization":
						v.Terms[i].Realization = nil
					case "overlap":
						c.Inputs[1].Forms = append(c.Inputs[1].Forms, "the distinct values of")
					}
				}
			}
			_, err := Compile(source, c, v, p)
			var diag *Diagnostic
			want := map[string]string{"boolean result": "definition_type", "wrong binding": "definition_binding", "missing realization": "metadata", "overlap": "reference"}[change]
			if !errors.As(err, &diag) || diag.Category != want {
				t.Fatal(err)
			}
		})
	}
}

func TestSequenceConceptBudgetPreflight(t *testing.T) {
	c, v, p := sequenceConfig(t)
	for _, name := range []string{"distinct", "copy", "nested"} {
		d := sequenceCompile(t, sequenceSource(t, name), c, v, p)
		full := runComposition(t, d, sequenceInputs([]int64{4, 7, 4, 8, 7}, 4), true)
		budgets := []uint64{5}
		// Also fail inside the second producer, after the first result was bound.
		if name == "nested" {
			for _, e := range full.Trace {
				if e.Kind == "definition_enter" && e.Definition == "integer-sequence-copy" {
					budgets = append(budgets, e.Step+2)
				}
			}
		}
		for _, budget := range budgets {
			for _, trace := range []bool{true, false} {
				x, err := Execute(d, sequenceInputs([]int64{4, 7, 4, 8, 7}, 4), ExecutionOptions{budget, trace})
				var diag *Diagnostic
				if !errors.As(err, &diag) || diag.Category != "execution_budget" || x.Result != nil || x.Collection != nil || x.Steps != budget {
					t.Fatal(x, err)
				}
				for _, e := range x.Trace {
					if e.Kind == "search_enter" && e.SemanticID == "check" {
						t.Fatal("consumer ran on failed producer")
					}
				}
				if trace && len(events(x, "store_create")) != len(events(x, "store_release")) {
					t.Fatal("failed producer leaked")
				}
			}
		}
		after := runComposition(t, d, sequenceInputs([]int64{4, 7, 4, 8, 7}, 4), true)
		if !reflect.DeepEqual(full, after) {
			t.Fatal("failed run changed state")
		}
	}
	// A deferred lookup selected in vocabulary propagates through the ordinary
	// source-defined producer and is rejected before even an empty execution.
	for i := range v.Terms {
		if v.Terms[i].Category == "lookup" {
			v.Terms[i].Realization = &Realization{Kind: "deferred"}
		}
	}
	d := sequenceCompile(t, sequenceSource(t, "nested"), c, v, p)
	x, err := Execute(d, sequenceInputs(nil, 99), ExecutionOptions{DefaultStepBudget, true})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "execution_deferred" || x.Steps != 0 || len(x.Trace) != 0 || x.Result != nil || x.Collection != nil {
		t.Fatal(x, err)
	}

}

func TestSequenceConceptOtherSequenceParticipants(t *testing.T) {
	c, v, p := sequenceConfig(t)
	// Existing constructions, comparisons, and traversals share the same sequence
	// participant rule. These exercise existing operations, not new algorithms.
	cases := []struct {
		source        string
		result        bool
		collection    []int64
		producerCount int
	}{
		{"Check for duplicates in a copy of the input sequence by comparing each element with every later element. Stop at the first equal pair.", true, nil, 1},
		{"Determine whether the candidate belongs to the input sequence by searching a copy of the input sequence in encounter order for a value equal to the candidate. Stop at the first matching value.", true, nil, 1},
		{"Determine whether the candidate belongs to the distinct values of the input sequence by searching a copy of those values in encounter order for a value equal to the candidate. Stop at the first matching value.", true, nil, 2},
		{"Determine whether the input sequence and the input sequence share a value by collecting a copy of the input sequence's values, then searching the input sequence for membership in the collected sequence using linear search. Stop at the first matching value.", true, nil, 1},
		{"Collect a copy of the input sequence values in encounter order into a fresh sequence. Retain every occurrence.", false, []int64{4, 7, 4, 8, 7}, 1},
		{"Determine whether a copy of the input sequence and a copy of that copy share a value by collecting the input sequence's values, then searching the input sequence for membership in the collected sequence using linear search. Stop at the first matching value.", true, nil, 2},
	}
	for _, tc := range cases {
		d := sequenceCompile(t, tc.source, c, v, p)
		x, err := Execute(d, sequenceInputs([]int64{4, 7, 4, 8, 7}, 4), ExecutionOptions{DefaultStepBudget, true})
		if err != nil {
			t.Fatal(err)
		}
		if tc.collection != nil {
			if x.Collection == nil || !reflect.DeepEqual(*x.Collection, tc.collection) {
				t.Fatal(x)
			}
		} else if x.Result == nil || *x.Result != tc.result {
			t.Fatal(x)
		}
		count := 0
		for _, e := range x.Trace {
			if e.Kind == "definition_return" && e.ResultType == "sequence<int64>" {
				count++
			}
		}
		if count != tc.producerCount {
			t.Fatal("wrong evaluation count", count)
		}
	}
	// A source-defined producer may itself use sequence composition. Its cloned
	// result binders, operational body, and borrowed actuals must remain connected.
	v.Sources["../checkpoint-5/conditional.txt"] = "Collect a copy of the input values in encounter order into a fresh sequence. Retain every occurrence."
	d := sequenceCompile(t, sequenceSource(t, "distinct"), c, v, p)
	x := runComposition(t, d, sequenceInputs([]int64{4, 7, 4, 8, 7}, 99), true)
	if !reflect.DeepEqual(comparedBy(x, finalSequenceSearch(t, d).Binder.ID), []int64{4, 7, 4, 8, 7}) {
		t.Fatal("nested body binding was not freshened")
	}
	// Operational definition recursion remains rejected by the existing library.
	v.Sources["../checkpoint-5/unconditional.txt"] = "Collect a copy of the input values in encounter order into a fresh sequence. Retain every occurrence."
	_, err := Compile(sequenceSource(t, "copy"), c, v, p)
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Category != "definition_cycle" {
		t.Fatal(err)
	}
}
