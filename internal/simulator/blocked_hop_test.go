package simulator

import (
	"testing"

	"main/configs"
	"main/internal/scheme"
)

func fillAllFCenters(t *testing.T, sim *Simulator, elementName string) {
	t.Helper()
	for iy := range sim.matrix.cells {
		for ix := range sim.matrix.cells[iy] {
			cell := sim.matrix.cells[iy][ix]
			if cell.Center != 'F' || !cell.IsFree {
				continue
			}
			sim.atomsController.AddAtomOnSurface(Atom{
				X: cell.X, Y: cell.Y, OccupiedCentre: 'F', ElementName: elementName,
			})
		}
	}
}

func metaNoLh(temperature int) SimulationMeta {
	el := testElement()
	el.Erlh = 1e12
	el.ErlhS = nil
	el.ErlhF = nil
	return Fill(el, testConstants(), float64(temperature))
}

func TestBlockedHopDesorbRemovesAtomOnOccupiedTarget(t *testing.T) {
	cfg := configs.Config{
		Constants: func() configs.Constants {
			c := testConstants()
			c.Fi = 0
			return c
		}(),
		Elements:   []configs.Element{testElement()},
		Simulating: baseTestSimulating(),
	}
	sim := newTestSimulator(t, cfg, 300, 1e-9)
	fillAllFCenters(t, sim, "N")
	total := len(sim.atomsController.AtomsOnSurface)
	meta := metaNoLh(300)

	sim.moveRandomAtom("N", meta)

	if got := len(sim.atomsController.AtomsOnSurface); got != total-1 {
		t.Fatalf("desorb mode: surface atoms %d, want %d", got, total-1)
	}
	if sim.infoCollector.Info["N"].DesorbedAtoms != 1 {
		t.Fatalf("DesorbedAtoms=%v", sim.infoCollector.Info["N"].DesorbedAtoms)
	}
}

func TestBlockedHopStayKeepsAtomOnOccupiedTarget(t *testing.T) {
	cfg := configs.Config{
		Constants: func() configs.Constants {
			c := testConstants()
			c.Fi = 0
			return c
		}(),
		Elements: []configs.Element{testElement()},
		Simulating: func() configs.Simulating {
			s := baseTestSimulating()
			s.BlockedHop = configs.BlockedHopStay
			return s
		}(),
	}
	sim := newTestSimulator(t, cfg, 300, 1e-9)
	fillAllFCenters(t, sim, "N")
	total := len(sim.atomsController.AtomsOnSurface)
	meta := metaNoLh(300)

	sim.moveRandomAtom("N", meta)

	if got := len(sim.atomsController.AtomsOnSurface); got != total {
		t.Fatalf("stay mode: surface atoms %d, want %d", got, total)
	}
	if sim.infoCollector.Info["N"].DesorbedAtoms != 0 {
		t.Fatalf("DesorbedAtoms=%v", sim.infoCollector.Info["N"].DesorbedAtoms)
	}
	if sim.infoCollector.Info["N"].TerminalAtomCount != 0 {
		t.Fatalf("terminal count should be 0 on stay")
	}
}

func TestSCentersNoDiffusionOrThermalDesorptionEvents(t *testing.T) {
	cfg := configs.Config{
		Constants: func() configs.Constants {
			c := testConstants()
			c.Fi = 0.05
			c.DeriveSiteDensitiesFromFi = true
			return c
		}(),
		Elements:   []configs.Element{testElement()},
		Simulating: baseTestSimulating(),
	}
	sim := newTestSimulator(t, cfg, 300, 1e-9)
	placeAtomOnFirstSCenter(t, sim, "N")
	meta := sim.meta["N"]

	if lam := sim.calcBuiltinEventLambda(scheme.EventDiffusion, "r5", "N", meta); lam != 0 {
		t.Fatalf("diffusion lambda with zero F atoms: %e", lam)
	}
	if lam := sim.calcBuiltinEventLambda(scheme.EventDesorptionF, "r2", "N", meta); lam != 0 {
		t.Fatalf("F desorption lambda with zero F atoms: %e", lam)
	}
	for _, ev := range scheme.DefaultEvents() {
		if ev.EventType == "desorption_S" {
			t.Fatal("unexpected desorption_S event")
		}
	}
}