package language

import "testing"

func TestFirstSlice(t *testing.T) {
	p, err := Compile("define `identity` accepting (`value` as integer) returning integer. Its result is `value`.")
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.Run("identity", []Value{Int(42)})
	if err != nil || got != Int(42) {
		t.Fatalf("got %v, %v", got, err)
	}
}
