package random

import "testing"

func TestRandMapAddGetRemoveLen(t *testing.T) {
	m := NewRandMap[string, int]()
	if _, ok := m.Get("missing"); ok {
		t.Fatal("expected missing key")
	}
	if m.Len() != 0 {
		t.Fatal("empty len")
	}

	m.Add("a", 1)
	m.Add("b", 2)
	m.Add("c", 3)
	if m.Len() != 3 {
		t.Fatalf("len %d", m.Len())
	}
	if v, ok := m.Get("b"); !ok || v != 2 {
		t.Fatalf("get b: %v %v", v, ok)
	}

	m.Remove("b")
	if m.Len() != 2 {
		t.Fatalf("after remove len %d", m.Len())
	}
	if _, ok := m.Get("b"); ok {
		t.Fatal("b should be gone")
	}
	m.Remove("b") // idempotent
}

func TestRandMapRandomAndPopRandom(t *testing.T) {
	m := NewRandMap[int, string]()
	for i := 0; i < 5; i++ {
		m.Add(i, "x")
	}
	_, _, ok := m.Random()
	if !ok {
		t.Fatal("random from non-empty")
	}
	m2 := NewRandMap[int, string]()
	if _, _, ok := m2.Random(); ok {
		t.Fatal("random from empty")
	}
	if _, ok := m2.PopRandom(); ok {
		t.Fatal("pop from empty")
	}

	val, ok := m.PopRandom()
	if !ok || val != "x" {
		t.Fatalf("pop %q %v", val, ok)
	}
	if m.Len() != 4 {
		t.Fatalf("len after pop %d", m.Len())
	}
	for m.Len() > 0 {
		if _, ok := m.PopRandom(); !ok {
			t.Fatal("pop failed")
		}
	}
	if m.Len() != 0 {
		t.Fatal("should drain")
	}
}