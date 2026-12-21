package simulator

import (
	"testing"

	"main/configs"
	randomx "main/internal/random"
)

func testElementO() configs.Element {
	return configs.Element{
		Name: "O", Mass: 16, Edes: 51000, Edif: 25500,
		Vdes: 1e15, Vdif: 1e13, Er: 14000, Erlh: 0, AgDensity: 8e14, Sort: 2,
	}
}

func placeAtomOnFirstSCenter(t *testing.T, sim *Simulator, elementName string) int {
	t.Helper()
	for iy := range sim.matrix.cells {
		for ix := range sim.matrix.cells[iy] {
			cell := sim.matrix.cells[iy][ix]
			if cell.Center == 'S' && cell.IsFree {
				atom := Atom{
					X: cell.X, Y: cell.Y,
					OccupiedCentre: 'S',
					ElementName:    elementName,
				}
				sim.atomsController.AddAtomOnSurface(atom)
				return sim.atomsController.AtomsOnSurface[atom.Id].Id
			}
		}
	}
	t.Fatal("no free S cell")
	return 0
}

func TestRecombErRemovesOnlyEventElementOnS(t *testing.T) {
	cfg := configs.Config{
		Constants: func() configs.Constants {
			c := testConstants()
			c.Fi = 0.05
			c.DeriveSiteDensitiesFromFi = true
			return c
		}(),
		Elements: []configs.Element{testElement(), testElementO()},
		Simulating: func() configs.Simulating {
			s := baseTestSimulating()
			s.CenterPlacement = "uniform"
			return s
		}(),
	}
	randomx.EnableDeterministicRNG(0)
	defer randomx.DisableDeterministicRNG()

	sim := newTestSimulator(t, cfg, 300, 1e-9)
	placeAtomOnFirstSCenter(t, sim, "N")
	beforeN := sim.atomsController.AtomsOnSCenters["N"].Len()
	beforeO := sim.atomsController.AtomsOnSCenters["O"].Len()
	if beforeN != 1 || beforeO != 0 {
		t.Fatalf("setup: N on S=%d O on S=%d", beforeN, beforeO)
	}

	infoNBefore := sim.infoCollector.Info["N"]
	infoOBefore := sim.infoCollector.Info["O"]

	sim.RecombEr("N")

	if got := sim.atomsController.AtomsOnSCenters["N"].Len(); got != 0 {
		t.Fatalf("N on S after ER: %d", got)
	}
	if got := sim.atomsController.AtomsOnSCenters["O"].Len(); got != 0 {
		t.Fatalf("O on S after ER: %d", got)
	}
	infoN := sim.infoCollector.Info["N"]
	infoO := sim.infoCollector.Info["O"]
	if infoN.RecombEr != infoNBefore.RecombEr+1 {
		t.Fatalf("N RecombEr=%v", infoN.RecombEr)
	}
	if infoO.RecombEr != infoOBefore.RecombEr {
		t.Fatalf("O RecombEr should be unchanged, got %v", infoO.RecombEr)
	}
	if infoN.DesorbedAtoms != infoNBefore.DesorbedAtoms+1 {
		t.Fatalf("N DesorbedAtoms=%v", infoN.DesorbedAtoms)
	}
	if infoO.DesorbedAtoms != infoOBefore.DesorbedAtoms {
		t.Fatalf("O DesorbedAtoms should be unchanged, got %v", infoO.DesorbedAtoms)
	}
	if len(sim.atomsController.AtomsOnSurface) != 0 {
		t.Fatalf("surface still has %d atoms", len(sim.atomsController.AtomsOnSurface))
	}
}

func TestDesorbAtomNoOpWhenEmpty(t *testing.T) {
	cfg := configs.Config{
		Constants:  testConstants(),
		Elements:   []configs.Element{testElement()},
		Simulating: baseTestSimulating(),
	}
	sim := newTestSimulator(t, cfg, 300, 1e-9)
	sim.desorbAtom('S', "N")
	sim.desorbAtom('F', "N")
	if sim.infoCollector.Info["N"].DesorbedAtoms != 0 {
		t.Fatalf("unexpected desorbed count")
	}
}

func TestAdsorbAtomNoOpWhenNoFreeCells(t *testing.T) {
	cfg := configs.Config{
		Constants: func() configs.Constants {
			c := testConstants()
			c.Fi = 0
			return c
		}(),
		Elements: []configs.Element{testElement()},
		Simulating: func() configs.Simulating {
			s := baseTestSimulating()
			s.MatrixLenX = 2
			s.MatrixLenY = 2
			return s
		}(),
	}
	sim := newTestSimulator(t, cfg, 300, 1e-9)
	for sim.matrix.CountFreeCellsOfFCenters() > 0 {
		sim.adsorbAtom('F', "N")
	}
	before := len(sim.atomsController.AtomsOnSurface)
	sim.adsorbAtom('F', "N")
	if len(sim.atomsController.AtomsOnSurface) != before {
		t.Fatal("adsorb should not add atom when lattice is full")
	}
}