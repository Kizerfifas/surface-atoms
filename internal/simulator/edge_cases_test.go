package simulator

import (
	"testing"

	"main/configs"
	randomx "main/internal/random"
)

func TestZeroTotalRateGetProcessReturnsZeroDt(t *testing.T) {
	cfg := configs.Config{
		Constants: testConstants(),
		Elements: []configs.Element{{
			Name: "N", Mass: 14,
			Edes: 1e9, Edif: 1e9,
			Vdes: 0, Vdif: 0,
			Er: 1e9, Erlh: 1e9,
			AgDensity: 0, Sort: 1,
		}},
		Simulating: baseTestSimulating(),
	}
	randomx.EnableDeterministicRNG(0)
	defer randomx.DisableDeterministicRNG()

	sim := newTestSimulator(t, cfg, 300, 1e-12)
	et, el, dt := sim.getProcess()
	if et != "" || el != "" || dt != 0 {
		t.Fatalf("expected idle process, got %q %q dt=%e", et, el, dt)
	}
}

func TestVeryShortSimulationEnd(t *testing.T) {
	cfg := configs.Config{
		Constants:  testConstants(),
		Elements:   []configs.Element{testElement()},
		Simulating: baseTestSimulating(),
	}
	randomx.EnableDeterministicRNG(3)
	defer randomx.DisableDeterministicRNG()

	sim := newTestSimulator(t, cfg, 300, 1e-14)
	sim.Simulate()
	if sim.PhysicalTime() < 1e-14 {
		t.Fatalf("expected to reach t_end, got %e", sim.PhysicalTime())
	}
}