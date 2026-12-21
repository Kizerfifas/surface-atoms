package generators

import "testing"

func TestIdGeneratorSequence(t *testing.T) {
	g := NewIdGenerator()
	for want := 1; want <= 5; want++ {
		if got := g.Generate(); got != want {
			t.Fatalf("step %d: got %d", want, got)
		}
	}
}