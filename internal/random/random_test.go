package random

import "testing"

func TestDeterministicRNGIsReproducible(t *testing.T) {
	EnableDeterministicRNG(1)
	a := Float64()
	b := Int(10)
	EnableDeterministicRNG(1)
	a2 := Float64()
	b2 := Int(10)
	DisableDeterministicRNG()
	if a != a2 || b != b2 {
		t.Fatalf("expected same sequence: (%v,%d) vs (%v,%d)", a, b, a2, b2)
	}
}

func TestIntZeroOrNegative(t *testing.T) {
	if Int(0) != 0 || Int(-1) != 0 {
		t.Fatal("Int(n<=0) should return 0")
	}
}