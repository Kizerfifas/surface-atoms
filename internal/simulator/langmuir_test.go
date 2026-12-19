package simulator

import (
	"math"
	"testing"

	"main/configs"
	randomx "main/internal/random"
)

func TestLangmuirEquilibriumCoverageF(t *testing.T) {
	if testing.Short() {
		t.Skip("statistical equilibrium test")
	}
	el := configs.Element{
		Name: "N", Mass: 14,
		Edes: 35000, Edif: 1e9,
		Vdes: 1e13, Vdif: 0,
		Er: 1e9, Erlh: 1e9,
		AgDensity: 8e14, Sort: 1,
	}
	c := testConstants()
	meta := Fill(el, c, 350)
	thetaEq := meta.r1 / (meta.r1 + meta.r2)

	cfg := configs.Config{
		Constants: c,
		Elements:  []configs.Element{el},
		Simulating: func() configs.Simulating {
			s := baseTestSimulating()
			s.MatrixLenX = 40
			s.MatrixLenY = 40
			s.LogPercent = 100
			s.StopOnQuasiSteady = false
			return s
		}(),
	}
	randomx.EnableDeterministicRNG(31415)
	defer randomx.DisableDeterministicRNG()

	sim := newTestSimulator(t, cfg, 350, 2e-6)
	sim.Simulate()

	got := sim.infoCollector.Info["N"].DensityF
	tol := 0.08
	if math.Abs(got-thetaEq) > tol {
		t.Fatalf("densityF %f, analytic theta %f (tol %f)", got, thetaEq, tol)
	}
}