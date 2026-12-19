package simulator

import (
	"math"
	"testing"

	"main/configs"
	"main/internal/scheme"
	randomx "main/internal/random"
)

func TestEventSelectionProportionalToRates(t *testing.T) {
	if testing.Short() {
		t.Skip("statistical test")
	}
	cfg := configs.Config{
		Constants: testConstants(),
		Elements: []configs.Element{{
			Name: "N", Mass: 14,
			Edes: 1e9, Edif: 1e9,
			Vdes: 0, Vdif: 0,
			Er: 1e9, Erlh: 1e9,
			AgDensity: 8e14, Sort: 1,
		}},
		Simulating: baseTestSimulating(),
	}
	randomx.EnableDeterministicRNG(99)
	defer randomx.DisableDeterministicRNG()

	sim := newTestSimulator(t, cfg, 300, 1e-9)
	meta := sim.meta["N"]
	// only adsorption on F/S should have positive lambda
	counts := map[string]int{}
	const trials = 8000
	for i := 0; i < trials; i++ {
		et, _, _ := sim.getProcess()
		counts[et]++
	}
	lamF := sim.calcLambdaAdsorptionF(meta)
	lamS := sim.calcLambdaAdsorptionS(meta)
	total := lamF + lamS
	fracF := float64(counts[scheme.EventAdsorptionF]) / float64(trials)
	wantF := lamF / total
	if math.Abs(fracF-wantF) > 0.04 {
		t.Fatalf("adsorption_F fraction %f want ~%f (counts=%v)", fracF, wantF, counts)
	}
}