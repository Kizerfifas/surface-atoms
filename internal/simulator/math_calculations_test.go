package simulator

import (
	"math"
	"testing"

	randomx "main/internal/random"
)

func TestCalcTimeMeanExponential(t *testing.T) {
	if testing.Short() {
		t.Skip("statistical test")
	}
	randomx.EnableDeterministicRNG(2024)
	defer randomx.DisableDeterministicRNG()

	lambda := 3.5e6
	const n = 20000
	var sum float64
	for i := 0; i < n; i++ {
		sum += CalcTime(lambda)
	}
	mean := sum / n
	expected := 1.0 / lambda
	tol := 0.02 * expected
	if math.Abs(mean-expected) > tol {
		t.Fatalf("mean dt %e, expected %e ± %e", mean, expected, tol)
	}
}