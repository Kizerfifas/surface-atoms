package simulator

import (
	"testing"

	"main/configs"
	randomx "main/internal/random"
)

func TestCoverageBoundedAndConservationAdsDes(t *testing.T) {
	cfg := configs.Config{
		Constants: testConstants(),
		Elements: []configs.Element{{
			Name: "N", Mass: 14, Edes: 40000, Edif: 1e9,
			Vdes: 1e12, Vdif: 0,
			Er: 1e9, Erlh: 1e9,
			AgDensity: 8e14, Sort: 1,
		}},
		Simulating: func() configs.Simulating {
			s := baseTestSimulating()
			s.LogPercent = 50
			return s
		}(),
	}
	randomx.EnableDeterministicRNG(11)
	defer randomx.DisableDeterministicRNG()

	sim := newTestSimulator(t, cfg, 400, 5e-8)
	sim.Simulate()

	info := sim.infoCollector.Info["N"]
	maxSites := float64(sim.atomsController.MatrixLimitX * sim.atomsController.MatrixLimitY)
	if info.Density < 0 || info.Density > 1.01 {
		t.Fatalf("density out of range: %f", info.Density)
	}
	if float64(info.AtomsOnSurface) > maxSites {
		t.Fatalf("too many atoms on surface: %d", info.AtomsOnSurface)
	}
	balance := info.AdsorbedAtoms - info.DesorbedAtoms
	if balance != info.AtomsOnSurface {
		t.Fatalf("adsorbed-desorbed=%d atomsOnSurface=%d", balance, info.AtomsOnSurface)
	}
}

func TestDeterministicReproducibilityWithSeed(t *testing.T) {
	run := func(seed int64) (time float64, atoms int) {
		randomx.EnableDeterministicRNG(seed)
		defer randomx.DisableDeterministicRNG()
		cfg := configs.Config{
			Constants:  testConstants(),
			Elements:   []configs.Element{testElement()},
			Simulating: baseTestSimulating(),
		}
		sim := newTestSimulator(t, cfg, 300, 1e-8)
		sim.Simulate()
		return sim.PhysicalTime(), sim.infoCollector.Info["N"].AtomsOnSurface
	}
	t1, a1 := run(12345)
	randomx.DisableDeterministicRNG()
	t2, a2 := run(12345)
	if t1 != t2 || a1 != a2 {
		t.Fatalf("runs differ: (%e,%d) vs (%e,%d)", t1, a1, t2, a2)
	}
}