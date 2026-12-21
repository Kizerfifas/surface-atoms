package random

import "testing"

func TestFloat64NonDeterministicInRange(t *testing.T) {
	DisableDeterministicRNG()
	v := Float64()
	if v < 0 || v >= 1 {
		t.Fatalf("float64 out of range: %v", v)
	}
}

func TestIntPositive(t *testing.T) {
	DisableDeterministicRNG()
	v := Int(100)
	if v < 0 || v > 99 {
		t.Fatalf("int out of range: %d", v)
	}
	EnableDeterministicRNG(99)
	defer DisableDeterministicRNG()
	a := Int(100)
	EnableDeterministicRNG(99)
	b := Int(100)
	if a != b {
		t.Fatalf("deterministic Int should repeat: %d vs %d", a, b)
	}
}