package simulator

import (
	"path/filepath"
	"testing"

	"main/configs"
	randomx "main/internal/random"
)

type runTotals struct {
	adsorbed, desorbed             int
	recombEr, recombLhF, recombLhS float64
	coverage                       float64
}

func sumRunInfo(sim *Simulator) runTotals {
	var tot runTotals
	cells := float64(sim.cfg.Simulating.MatrixLenX * sim.cfg.Simulating.MatrixLenY)
	for _, el := range sim.cfg.Elements {
		info := sim.infoCollector.Info[el.Name]
		tot.adsorbed += info.AdsorbedAtoms
		tot.desorbed += info.DesorbedAtoms
		tot.recombEr += info.RecombEr
		tot.recombLhF += info.RecombLhF
		tot.recombLhS += info.RecombLhS
	}
	tot.coverage = float64(len(sim.atomsController.AtomsOnSurface)) / cells
	return tot
}

func defaultCompareConfig(blockedHop string) configs.Config {
	return configs.Config{
		Constants: testConstants(),
		Elements:  []configs.Element{testElement()},
		SchemePath: filepath.Join("configs", "scheme_marinov.yaml"),
		Simulating: configs.Simulating{
			LogPercent:           100,
			MatrixLenX:           200,
			MatrixLenY:           200,
			FloatPrecision:       4,
			StopOnQuasiSteady:    false,
			RequiredStableChecks: 3,
			BlockedHop:           blockedHop,
			GraphicsToPlot: []configs.GraphicToPlot{
				{XAxis: "Simulation time", YAxis: "Surface coverage"},
			},
		},
	}
}

func TestBlockedHopCompare200x200(t *testing.T) {
	if testing.Short() {
		t.Skip("200x200 comparison")
	}
	const tEnd = 2e-7
	const T = 300

	run := func(blockedHop string, seed int64) runTotals {
		randomx.EnableDeterministicRNG(seed)
		t.Cleanup(randomx.DisableDeterministicRNG)
		cfg := defaultCompareConfig(blockedHop)
		sim := newTestSimulatorFromConfig(t, cfg, t.TempDir(), T, tEnd)
		sim.Simulate()
		return sumRunInfo(sim)
	}

	desorb := run(configs.BlockedHopDesorb, 4242)
	randomx.DisableDeterministicRNG()
	stay := run(configs.BlockedHopStay, 4242)

	t.Logf("200×200 T=%d t_end=%g seed=4242", T, tEnd)
	t.Logf("desorb: coverage=%.5f ads=%d des=%d Er=%.0f LhF=%.0f LhS=%.0f",
		desorb.coverage, desorb.adsorbed, desorb.desorbed, desorb.recombEr, desorb.recombLhF, desorb.recombLhS)
	t.Logf("stay:   coverage=%.5f ads=%d des=%d Er=%.0f LhF=%.0f LhS=%.0f",
		stay.coverage, stay.adsorbed, stay.desorbed, stay.recombEr, stay.recombLhF, stay.recombLhS)

	// Trajectories diverge once blocked-hop handling differs; table above is for manual comparison.
}