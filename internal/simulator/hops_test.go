package simulator

import (
	"path/filepath"
	"testing"

	"main/configs"
)

func TestMeanDiffusionHops_positiveAfterShortRun(t *testing.T) {
	cfg := configs.Config{
		Constants:  testConstants(),
		Elements:   []configs.Element{testElement()},
		SchemePath: filepath.Join("..", "..", "configs", "scheme_marinov.yaml"),
		Simulating: func() configs.Simulating {
			s := baseTestSimulating()
			s.MatrixLenX = 30
			s.MatrixLenY = 30
			s.LogPercent = 100
			s.StopOnQuasiSteady = false
			return s
		}(),
	}
	sim := newTestSimulator(t, cfg, 300, 2e-6)
	sim.Simulate()
	info := sim.infoCollector.Info["N"]
	if info.TerminalAtomCount == 0 {
		t.Fatal("expected some terminal events")
	}
	if info.MeanDiffusionHops <= 0 {
		t.Fatalf("mean hops %f", info.MeanDiffusionHops)
	}
}