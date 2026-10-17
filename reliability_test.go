package yaml

import (
	"math"
	"testing"
)

type recursiveEmbedded struct {
	*recursiveEmbedded
	Value string `yaml:"value"`
}

func TestRecursiveEmbeddedFields(t *testing.T) {
	var v recursiveEmbedded
	if err := UnmarshalString("value: safe", &v); err != nil {
		t.Fatal(err)
	}
	if v.Value != "safe" {
		t.Fatalf("value = %q", v.Value)
	}
	if _, err := Marshal(v); err != nil {
		t.Fatal(err)
	}
}

func TestNilInterfaceParser(t *testing.T) {
	var v any = "previous"
	if err := UnmarshalString("value", &v, WithParser(func(string) (any, error) { return nil, nil })); err != nil {
		t.Fatal(err)
	}
	if v != nil {
		t.Fatalf("value = %v", v)
	}
}

func TestFloat32Overflow(t *testing.T) {
	var v float32
	if err := UnmarshalString("1e100", &v); err == nil {
		t.Fatal("accepted overflow")
	}
	if err := UnmarshalString(".inf", &v); err != nil || !math.IsInf(float64(v), 1) {
		t.Fatalf("infinity = %v, %v", v, err)
	}
}

func TestCyclicInterfaceEncoding(t *testing.T) {
	var v any
	v = &v
	if _, err := Marshal(v); err == nil {
		t.Fatal("accepted cyclic interface")
	}
}

type encodedValue string

func (v *encodedValue) MarshalText() ([]byte, error) { return []byte(*v), nil }
func TestEncoderOverridesPointerTextMarshaler(t *testing.T) {
	v := encodedValue("original")
	got, err := MarshalString(&v, WithEncoder(func(encodedValue) (string, error) { return "custom", nil }))
	if err != nil || got != "custom\n" {
		t.Fatalf("got %q, %v", got, err)
	}
}
