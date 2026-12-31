package yaml

import (
	"math"
	"testing"
)

type optionalPart struct{ Name string }

type withOptionalPart struct {
	*optionalPart
	*OptionalLimits
	Port int
}

type OptionalLimits struct{ Max int }

// A nil embedded pointer has no fields to write. Writing them used to fail
// for a struct passed by value and to allocate the pointer in a struct passed
// by pointer.
func TestMarshalNilEmbeddedPointer(t *testing.T) {
	v := &withOptionalPart{Port: 80}
	for _, in := range []any{*v, v} {
		b, err := Marshal(in)
		if err != nil || string(b) != "port: 80\n" {
			t.Errorf("Marshal(%T) = %q, %v", in, b, err)
		}
	}
	if v.OptionalLimits != nil || v.optionalPart != nil {
		t.Error("Marshal changed its argument")
	}

	v.OptionalLimits = &OptionalLimits{Max: 3}
	b, err := Marshal(v)
	if err != nil || string(b) != "max: 3\nport: 80\n" {
		t.Errorf("Marshal = %q, %v", b, err)
	}
}

func TestMarshalReadsBackSpecialText(t *testing.T) {
	for _, s := range []string{"<<", "\ufeffa", "a\ufeff"} {
		b, err := Marshal(map[string]string{s: s})
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]string
		if err := Unmarshal(b, &m); err != nil || len(m) != 1 || m[s] != s {
			t.Errorf("%q written as %q reads as %q, %v", s, b, m, err)
		}

		if b, err = Marshal(s); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := Unmarshal(b, &got); err != nil || got != s {
			t.Errorf("%q written as %q reads as %q, %v", s, b, got, err)
		}
	}
}

func TestLargeUnsigned(t *testing.T) {
	b, err := Marshal(uint64(math.MaxUint64))
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{string(b), "+18446744073709551615", "0xffffffffffffffff"} {
		var u uint64
		if err := UnmarshalString(in, &u); err != nil || u != math.MaxUint64 {
			t.Errorf("%q = %d, %v", in, u, err)
		}
	}

	var u uint64
	for _, in := range []string{"18446744073709551616", "-9223372036854775809", "1e19", `"18446744073709551615"`} {
		if err := UnmarshalString(in, &u); err == nil {
			t.Errorf("%q accepted as %d", in, u)
		}
	}
	var small uint32
	if err := UnmarshalString("18446744073709551615", &small); err == nil {
		t.Errorf("overflow accepted as %d", small)
	}
}
