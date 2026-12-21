package simulator

import (
	"path/filepath"
	"testing"

	"main/configs"
	randomx "main/internal/random"
)

// Reports relative recombination channel counts at T=300 K (see PR description).
func TestRecombinationChannelCounts_defaultVsErZero(t *testing.T) {
	if testing.Short() {
		t.Skip("channel statistics")
	}
	schemePath := filepath.Join("..", "..", "configs", "scheme_marinov.yaml")

	run := func(er float64) (erN, lhF, lhS float64) {
		el := testElement()
		el.Er = er
		cfg := configs.Config{
			Constants:  testConstants(),
			Elements:   []configs.Element{el},
			SchemePath: schemePath,
			Simulating: func() configs.Simulating {
				s := baseTestSimulating()
				s.MatrixLenX = 200
				s.MatrixLenY = 200
				s.LogPercent = 100
				s.StopOnQuasiSteady = false
				return s
			}(),
		}
		randomx.EnableDeterministicRNG(42)
		defer randomx.DisableDeterministicRNG()
		sim := newTestSimulator(t, cfg, 300, 2e-6)
		sim.Simulate()
		info := sim.infoCollector.Info["N"]
		return info.RecombEr, info.RecombLhF, info.RecombLhS
	}

	erDef, lhFDef, lhSDef := run(14000)
	er0, lhF0, lhS0 := run(0)
	t.Logf("default Er=14000: RecombEr=%.0f RecombLhF=%.0f RecombLhS=%.0f (LH total=%.0f)", erDef, lhFDef, lhSDef, lhFDef+lhSDef)
	t.Logf("Er=0: RecombEr=%.0f RecombLhF=%.0f RecombLhS=%.0f (LH total=%.0f)", er0, lhF0, lhS0, lhF0+lhS0)

	if lhFDef+lhSDef < 1 {
		t.Fatal("expected measurable LH under default params")
	}
	if er0 <= erDef {
		t.Logf("note: Er=0 did not exceed default ER counts (er0=%.0f erDef=%.0f); check r4=per(Er)*r3 scaling", er0, erDef)
	}
}