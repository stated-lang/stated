package engineering

import (
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func checkpoint40Term(t *testing.T, v *Vocabulary, id string) *Term {
	t.Helper()
	for i := range v.Terms {
		if v.Terms[i].ID == id {
			return &v.Terms[i]
		}
	}
	t.Fatalf("missing term %q", id)
	return nil
}

func checkpoint40Collide(t *testing.T, v *Vocabulary, phrase string, ids ...string) {
	t.Helper()
	for _, id := range ids {
		term := *checkpoint40Term(t, v, id)
		term.ID = "checkpoint40-" + id
		term.Canonical, term.Forms = phrase, []string{phrase}
		v.Terms = append(v.Terms, term)
	}
}

func checkpoint40Ambiguity(t *testing.T, source string, c Context, v Vocabulary, p Profile, want ...string) *Diagnostic {
	t.Helper()
	composition, err := Compile(source, c, v, p)
	if composition != nil {
		t.Fatalf("ambiguous compilation returned a composition")
	}
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" {
		t.Fatalf("ambiguity = %#v", err)
	}
	got := make([]string, 0, len(diagnostic.Candidates))
	for _, candidate := range diagnostic.Candidates {
		got = append(got, candidate.ID)
		if candidate.Declaration.Kind != "vocabulary" || candidate.Declaration.Path != "terms."+candidate.ID {
			t.Fatalf("candidate location = %#v", candidate)
		}
	}
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("candidates = %v want %v", got, want)
	}
	return diagnostic
}

func checkpoint40Swap(v *Vocabulary, first, second string) {
	a, b := -1, -1
	for i := range v.Terms {
		if v.Terms[i].ID == first {
			a = i
		}
		if v.Terms[i].ID == second {
			b = i
		}
	}
	v.Terms[a], v.Terms[b] = v.Terms[b], v.Terms[a]
}

func TestCheckpoint40ScalarAmbiguityBeforeSignatureAndType(t *testing.T) {
	c, v, p := checkpoint16Config(t)
	phrase := "the contested scalar of"
	checkpoint40Collide(t, &v, phrase, "doubled-value", "sequence-number")
	scalar := "Return " + phrase + " the threshold."
	pairConsumer := "Return the pair consisting of " + phrase + " the threshold and one."
	checkpoint40Ambiguity(t, scalar, c, v, p, "checkpoint40-doubled-value", "checkpoint40-sequence-number")
	checkpoint40Ambiguity(t, pairConsumer, c, v, p, "checkpoint40-doubled-value", "checkpoint40-sequence-number")
	checkpoint40Swap(&v, "checkpoint40-doubled-value", "checkpoint40-sequence-number")
	checkpoint40Ambiguity(t, scalar, c, v, p, "checkpoint40-doubled-value", "checkpoint40-sequence-number")

	// With no compatible competitor, the sequence-consuming declaration is
	// known but is still invalid in the scalar application construction.
	incompatible := checkpoint40Term(t, &v, "checkpoint40-sequence-number")
	v.Terms = append(v.Terms[:len(v.Terms)-2], *incompatible)
	v.Sources["double.txt"] = "Return " + phrase + " the input value."
	_, err := Compile(doublingCollection, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "type" {
		t.Fatalf("incompatible scalar = %#v", err)
	}
	c, v, p = checkpoint16Config(t)
	v.Sources["double.txt"] = "Return the unknown contested scalar of the input value."
	_, err = Compile(doublingCollection, c, v, p)
	if !errors.As(err, &diagnostic) || diagnostic.Category != "reference" || len(diagnostic.Candidates) != 0 {
		t.Fatalf("unknown scalar = %#v", err)
	}
}

func TestCheckpoint40ParameterizedAndUnaryAmbiguity(t *testing.T) {
	c, v, p := checkpoint33Config(t)
	phrase := "the contested position of"
	checkpoint40Collide(t, &v, phrase, "lower-bound-position", "doubled-value")
	source := "Return " + phrase + " the candidate in the reference sequence."
	checkpoint40Ambiguity(t, source, c, v, p, "checkpoint40-doubled-value", "checkpoint40-lower-bound-position")
	checkpoint40Swap(&v, "checkpoint40-lower-bound-position", "checkpoint40-doubled-value")
	checkpoint40Ambiguity(t, source, c, v, p, "checkpoint40-doubled-value", "checkpoint40-lower-bound-position")
}

func TestCheckpoint40TransitionAndAccumulationAmbiguityIgnoresStateType(t *testing.T) {
	c, v, p := checkpoint22Config(t)
	checkpoint40Collide(t, &v, "contested transition", "doubling-transition", "fibonacci-progression")
	intSource := strings.Replace(doublingFinal22, "doubling", "contested transition", 1)
	pairSource := strings.Replace(fibonacciFinal22, "Fibonacci progression", "contested transition", 1)
	checkpoint40Ambiguity(t, intSource, c, v, p, "checkpoint40-doubling-transition", "checkpoint40-fibonacci-progression")
	checkpoint40Ambiguity(t, pairSource, c, v, p, "checkpoint40-doubling-transition", "checkpoint40-fibonacci-progression")
	checkpoint40Swap(&v, "checkpoint40-doubling-transition", "checkpoint40-fibonacci-progression")
	checkpoint40Ambiguity(t, intSource, c, v, p, "checkpoint40-doubling-transition", "checkpoint40-fibonacci-progression")

	c, v, p = checkpoint20Config(t)
	checkpoint40Collide(t, &v, "contested update", "running-addition", "sum-and-count")
	intSource = strings.Replace(runningFinal18, "running addition", "contested update", 1)
	pairSource = strings.Replace(sumCount20, "sum and count", "contested update", 1)
	checkpoint40Ambiguity(t, intSource, c, v, p, "checkpoint40-running-addition", "checkpoint40-sum-and-count")
	checkpoint40Ambiguity(t, pairSource, c, v, p, "checkpoint40-running-addition", "checkpoint40-sum-and-count")
	checkpoint40Swap(&v, "checkpoint40-running-addition", "checkpoint40-sum-and-count")
	checkpoint40Ambiguity(t, intSource, c, v, p, "checkpoint40-running-addition", "checkpoint40-sum-and-count")
}

func TestCheckpoint40HistoricalAndExternalRecurrenceAmbiguity(t *testing.T) {
	c, v, p := checkpoint39Config(t)
	checkpoint40Collide(t, &v, "contested recurrence", "fibonacci", "nonadjacent-continuation")
	source := strings.Replace(fibonacci38, "Fibonacci continuation", "contested recurrence", 1)
	checkpoint40Ambiguity(t, source, c, v, p, "checkpoint40-fibonacci", "checkpoint40-nonadjacent-continuation")
	checkpoint40Swap(&v, "checkpoint40-fibonacci", "checkpoint40-nonadjacent-continuation")
	checkpoint40Ambiguity(t, source, c, v, p, "checkpoint40-fibonacci", "checkpoint40-nonadjacent-continuation")
}

func TestCheckpoint40InlineOperandPreparationBranchesAndUnusedCollision(t *testing.T) {
	c, v, p := integerConfig(t)
	v.Definitions = append(v.Definitions, Definition{ID: "contested-unary-body", Result: "int64", BodyFile: "contested-unary.txt", Participants: []Formal{{ID: "value", Forms: []string{"the input value"}, Type: "int64", Access: "read_only"}}})
	v.Sources["contested-unary.txt"] = "Return the input value."
	v.Terms = append(v.Terms, Term{ID: "contested-unary", Canonical: "the contested operand of", Forms: []string{"the contested operand of"}, Category: "integer_concept", Operation: "produce", Participants: []Participant{{Name: "value", Type: "int64"}, {Name: "result", Type: "int64"}}, Definition: "Test unary collision.", Realization: &Realization{Kind: "composed", Definition: "contested-unary-body", Bindings: []Binding{{Formal: "value", Actual: "value"}}}})
	count := *countConcept(&v)
	count.ID, count.Canonical, count.Forms = "checkpoint40-sequence-number", "the contested operand of", []string{"the contested operand of"}
	v.Terms = append(v.Terms, count)
	inline := strings.Replace(integerSource(t, "count"), "the number of values in", "the contested operand of", 1)
	checkpoint40Ambiguity(t, inline, c, v, p, "checkpoint40-sequence-number", "contested-unary")
	checkpoint40Swap(&v, "checkpoint40-sequence-number", "contested-unary")
	checkpoint40Ambiguity(t, inline, c, v, p, "checkpoint40-sequence-number", "contested-unary")
	for i := range v.Terms {
		if v.Terms[i].ID == "checkpoint40-sequence-number" {
			v.Terms = append(v.Terms[:i], v.Terms[i+1:]...)
			break
		}
	}
	_, err := Compile(inline, c, v, p)
	var diagnostic *Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Category != "type" {
		t.Fatalf("incompatible inline operand = %#v", err)
	}

	c, v, p = checkpoint29Config(t)
	checkpoint40Collide(t, &v, "the contested preparation of", "doubled-value", "sequence-number")
	preparation := "First compute the contested preparation of the reference sequence. Then Return one."
	checkpoint40Ambiguity(t, preparation, c, v, p, "checkpoint40-doubled-value", "checkpoint40-sequence-number")
	checkpoint40Swap(&v, "checkpoint40-doubled-value", "checkpoint40-sequence-number")
	checkpoint40Ambiguity(t, preparation, c, v, p, "checkpoint40-doubled-value", "checkpoint40-sequence-number")
	// The same valid declarations may coexist while the phrase is unused.
	if result, err := Compile(doublingCollection, c, v, p); err != nil || result == nil {
		t.Fatalf("unused collision = %v", err)
	}

	selected := "if the threshold is greater than the cutoff, Return the contested preparation of the threshold. Otherwise, Return one."
	unselected := "if the cutoff is greater than the threshold, Return one. Otherwise, Return the contested preparation of the threshold."
	checkpoint40Ambiguity(t, selected, c, v, p, "checkpoint40-doubled-value", "checkpoint40-sequence-number")
	checkpoint40Ambiguity(t, unselected, c, v, p, "checkpoint40-doubled-value", "checkpoint40-sequence-number")

	// Definition sources are validated independently of whether the requested
	// outer body uses the phrase.
	for i := range v.Definitions {
		if v.Definitions[i].ID == "integer-half" {
			v.Sources[v.Definitions[i].BodyFile] = "Return the contested preparation of the input value."
			break
		}
	}
	checkpoint40Ambiguity(t, doublingCollection, c, v, p, "checkpoint40-doubled-value", "checkpoint40-sequence-number")
}

func TestCheckpoint40OneDeclarationMultipleFormsIsOneCandidate(t *testing.T) {
	for _, tc := range []struct {
		name, first, second, category string
	}{
		{"complete form first", "the aliased value of", "the aliased value", ""},
		{"prefix form first", "the aliased value", "the aliased value of", "reference"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, v, p := checkpoint16Config(t)
			term := *checkpoint40Term(t, &v, "doubled-value")
			term.ID = "checkpoint40-aliased-value"
			term.Canonical = "the aliased value of"
			term.Forms = []string{tc.first, tc.second}
			v.Terms = append(v.Terms, term)
			v.Sources["quadruple.txt"] = "Return the aliased value of the input value."
			composition, err := Compile(quadruplingCollection, c, v, p)
			if tc.category == "" {
				if err != nil || composition == nil {
					t.Fatalf("one declaration aliases = %v", err)
				}
				return
			}
			var diagnostic *Diagnostic
			if !errors.As(err, &diagnostic) || diagnostic.Category != tc.category || composition != nil {
				t.Fatalf("prefix-first aliases = %#v", err)
			}
		})
	}
}

func TestCheckpoint40OverlappingPrefixesRemainAmbiguous(t *testing.T) {
	c, v, p := checkpoint16Config(t)
	short := *checkpoint40Term(t, &v, "doubled-value")
	short.ID, short.Canonical, short.Forms = "checkpoint40-short-prefix", "the overlapping value", []string{"the overlapping value"}
	long := *countConcept(&v)
	long.ID, long.Canonical, long.Forms = "checkpoint40-long-prefix", "the overlapping value of", []string{"the overlapping value of"}
	v.Terms = append(v.Terms, short, long)
	checkpoint40Ambiguity(t, "Return the overlapping value of the threshold.", c, v, p, "checkpoint40-long-prefix", "checkpoint40-short-prefix")
}
