package language

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"testing"
)

func demo(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../examples/choose.ce")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func compileOK(t *testing.T, source string) *Program {
	t.Helper()
	p, err := Compile(source)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func result(t *testing.T, p *Program, name string, args []Value, want Value) {
	t.Helper()
	got, err := p.Run(name, args)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%s(%v) = %v; want %v", name, args, got, want)
	}
}
func def(name, params, typ, body string) string {
	return fmt.Sprintf("define `%s` accepting (%s) returning %s. Its result is %s.\n", name, params, typ, body)
}

func TestDemonstration(t *testing.T) {
	p := compileOK(t, demo(t))
	for _, tc := range []struct {
		a, b bool
		want int64
	}{{true, false, 10}, {false, true, 20}, {false, false, 30}, {true, true, 10}} {
		result(t, p, "choose among three", []Value{Bool(tc.a), Bool(tc.b), Int(10), Int(20), Int(30)}, Int(tc.want))
	}
	// Verify identities in the actual compiled representation, not source names.
	e := p.definitions[1].body
	if e.kind != "call" || e.index != 0 || e.children[2].kind != "call" || e.children[2].index != 0 || e.children[0].index != 0 {
		t.Fatal("calls and parameters were not resolved")
	}
}

func TestCompositionForms(t *testing.T) {
	source := def("main", "", "integer", "if the result of `flag` with () then the result of `identity` with (if false then 3 otherwise 7) otherwise 9") +
		def("identity", "`n` as integer", "integer", "`n`") +
		def("flag", "", "boolean", "the result of `bool choice` with (true, false)") +
		def("bool choice", "`a` as boolean, `b` as boolean", "boolean", "if `a` then true otherwise `b`")
	p := compileOK(t, source)
	result(t, p, "main", nil, Int(7))
	result(t, p, "flag", nil, Bool(true))
	result(t, p, "bool choice", []Value{Bool(false), Bool(false)}, Bool(false))
}

func TestReorderingRenamingFreshCallerAndBodyMeaning(t *testing.T) {
	original := demo(t)
	split := strings.Index(original, "define `choose among three`")
	variants := []struct {
		name, source, entry string
		want                int64
	}{
		{"forward reference", original[split:] + "\n" + original[:split], "choose among three", 20},
		{"rename", strings.NewReplacer("choose among three", "merge sort", "choose integer", "quicksort", "prefer first", "alpha", "prefer second", "beta", "condition", "switch", "first", "x", "second", "y", "third", "z").Replace(original), "merge sort", 20},
		{"callee changed", strings.Replace(original, "if `condition` then `first` otherwise `second`", "if `condition` then `second` otherwise `first`", 1), "choose among three", 10},
	}
	for _, tc := range variants {
		t.Run(tc.name, func(t *testing.T) {
			p := compileOK(t, tc.source)
			result(t, p, tc.entry, []Value{Bool(false), Bool(true), Int(10), Int(20), Int(30)}, Int(tc.want))
		})
	}
	fresh := original + def("fresh caller", "", "integer", "the result of `choose among three` with (false, false, 101, 202, 303)")
	result(t, compileOK(t, fresh), "fresh caller", nil, Int(303))
	a := def("A", "", "boolean", "true")
	b := def("B", "", "integer", "42")
	for _, source := range []string{a + b, b + a} {
		p := compileOK(t, source)
		result(t, p, "A", nil, Bool(true))
		result(t, p, "B", nil, Int(42))
	}
}

func TestGeneratedChoices(t *testing.T) {
	// A fixed seed exercises diverse int64 payloads; this truth table is the oracle.
	rng := rand.New(rand.NewSource(20260905))
	p := compileOK(t, demo(t))
	for n := 0; n < 100; n++ {
		a, b, c := int64(rng.Uint64()), int64(rng.Uint64()), int64(rng.Uint64())
		for _, tc := range []struct {
			x, y bool
			want int64
		}{{false, false, c}, {false, true, b}, {true, false, a}, {true, true, a}} {
			result(t, p, "choose among three", []Value{Bool(tc.x), Bool(tc.y), Int(a), Int(b), Int(c)}, Int(tc.want))
		}
	}
}

func TestInvalidPrograms(t *testing.T) {
	valid := def("ok", "", "integer", "1")
	cases := []struct{ name, source, category string }{
		{"empty", "", "syntax"}, {"trailing", valid + "garbage", "syntax"}, {"eof word", valid + "eof", "syntax"},
		{"unquoted name", "define name accepting () returning integer. Its result is 1.", "syntax"},
		{"missing period", strings.TrimSpace(valid)[:len(strings.TrimSpace(valid))-1], "syntax"},
		{"keyword boundary", def("f", "", "boolean", "trueValue"), "syntax"},
		{"integer boundary", def("f", "", "integer", "12abc"), "syntax"},
		{"plus", def("f", "", "integer", "+1"), "syntax"},
		{"float", def("f", "", "integer", "1.2"), "syntax"},
		{"comment", valid + "# comment", "syntax"},
		{"wrong phrase", strings.Replace(valid, "Its result is", "its result is", 1), "syntax"},
		{"wrong type", def("f", "", "float", "1"), "syntax"},
		{"trailing parameter comma", def("f", "`x` as integer,", "integer", "1"), "syntax"},
		{"trailing argument comma", valid + def("f", "", "integer", "the result of `ok` with (1,)"), "syntax"},
		{"unknown parameter", def("f", "", "integer", "`x`"), "unknown_parameter"},
		{"bare global", valid + def("f", "", "integer", "`ok`"), "unknown_parameter"},
		{"separate scope", def("f", "`x` as integer", "integer", "`x`") + def("g", "", "integer", "`x`"), "unknown_parameter"},
		{"unknown callee", def("f", "", "integer", "the result of `absent` with ()"), "unknown_definition"},
		{"parameter is not callee", def("f", "`x` as integer", "integer", "the result of `x` with ()"), "unknown_definition"},
		{"duplicate globals", valid + valid, "duplicate_definition"},
		{"duplicate params", def("f", "`x` as integer, `x` as boolean", "integer", "1"), "duplicate_parameter"},
		{"too many args", valid + def("f", "", "integer", "the result of `ok` with (1)"), "arity"},
		{"too few args", def("id", "`x` as integer", "integer", "`x`") + def("f", "", "integer", "the result of `id` with ()"), "arity"},
		{"wrong argument type", def("id", "`x` as integer", "integer", "`x`") + def("f", "", "integer", "the result of `id` with (false)"), "type"},
		{"nonboolean condition", def("f", "", "integer", "if 1 then 2 otherwise 3"), "type"},
		{"branch mismatch", def("f", "", "integer", "if true then 2 otherwise false"), "type"},
		{"return mismatch", def("f", "", "boolean", "1"), "type"},
		{"invalid unused definition", valid + def("bad", "", "boolean", "1"), "type"},
		{"unselected false branch", def("f", "", "integer", "if true then 2 otherwise `missing`"), "unknown_parameter"},
		{"unselected true branch", def("f", "", "integer", "if false then the result of `missing` with () otherwise 2"), "unknown_definition"},
		{"direct cycle", def("f", "", "integer", "the result of `f` with ()"), "cycle"},
		{"indirect cycle", def("f", "", "integer", "the result of `g` with ()") + def("g", "", "integer", "the result of `f` with ()"), "cycle"},
		{"unreachable cycle", valid + def("f", "", "integer", "if false then the result of `f` with () otherwise 1"), "cycle"},
		{"overflow", def("f", "", "integer", "9223372036854775808"), "integer_range"},
		{"underflow", def("f", "", "integer", "-9223372036854775809"), "integer_range"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compile(tc.source)
			var d *Diagnostic
			if !errors.As(err, &d) {
				t.Fatalf("expected diagnostic, got %v", err)
			}
			if d.Category != tc.category || d.Message == "" || d.Location.Line < 1 || d.Location.Column < 1 || d.Location.Offset < 0 || d.Location.Offset > len(tc.source) {
				t.Fatalf("bad diagnostic: %+v", d)
			}
		})
	}
}

func TestNamesWhitespaceAndIntegers(t *testing.T) {
	for _, name := range []string{"", " leading", "trailing ", "double  space", "with\ttab", "with\nnewline", "with\\escape", "under_score", "1start", "é"} {
		t.Run(name, func(t *testing.T) {
			if _, err := Compile(def(name, "", "integer", "1")); err == nil {
				t.Fatal("accepted invalid name")
			}
		})
	}
	for _, n := range []int64{math.MinInt64, math.MaxInt64, 0, -1} {
		source := def("A1 b2", "", "integer", fmt.Sprint(n))
		result(t, compileOK(t, source), "A1 b2", nil, Int(n))
	}
	source := "define\t`f`\naccepting(`X` as integer,`x` as integer)returning\ninteger.Its\tresult\nis\t`X`."
	result(t, compileOK(t, source), "f", []Value{Int(1), Int(2)}, Int(1))
	result(t, compileOK(t, def("f", "", "integer", "-0002")), "f", nil, Int(-2))
	p := compileOK(t, def("A", "", "integer", "1")+def("a", "", "integer", "2"))
	result(t, p, "A", nil, Int(1))
	result(t, p, "a", nil, Int(2))
	if _, err := Compile("define `unterminated"); err == nil {
		t.Fatal("accepted unterminated name")
	}
}

func TestDiagnosticLocation(t *testing.T) {
	source := "define `f` accepting () returning integer.\nIts result is `missing`."
	_, err := Compile(source)
	var d *Diagnostic
	if !errors.As(err, &d) || d.Location != (Location{strings.Index(source, "`missing`"), 2, 15}) {
		t.Fatalf("wrong source location: %+v", err)
	}
}

func TestEntryErrors(t *testing.T) {
	p := compileOK(t, def("f", "`x` as integer", "integer", "`x`"))
	for _, tc := range []struct {
		name     string
		args     []Value
		category string
	}{{"missing", nil, "entry"}, {"f", nil, "argument"}, {"f", []Value{Bool(true)}, "argument"}, {"f", []Value{{}}, "argument"}, {"f", []Value{Int(1), Int(2)}, "argument"}} {
		_, err := p.Run(tc.name, tc.args)
		var d *Diagnostic
		if !errors.As(err, &d) || d.Category != tc.category || d.Message == "" || d.Location.Line < 1 {
			t.Fatalf("bad error: %v", err)
		}
	}
	var absent *Program
	if _, err := absent.Run("x", nil); err == nil {
		t.Fatal("nil program should report an error")
	}
}
