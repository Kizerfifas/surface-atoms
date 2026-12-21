package simulator

import (
	"math"
	"testing"

	"main/configs"
)

func TestCalcProbabilityErSlhFlh(t *testing.T) {
	cfg := configs.Config{
		Constants: func() configs.Constants {
			c := testConstants()
			c.Fi = 0.05
			return c
		}(),
		Elements: []configs.Element{testElement()},
		Simulating: configs.Simulating{
			MatrixLenX: 20,
			MatrixLenY: 20,
		},
	}
	sim := NewSimulator(cfg, 300, 1e-9)
	meta := sim.meta["N"]
	placeOnFirstCenter := func(center rune) {
		for iy := range sim.matrix.cells {
			for ix := range sim.matrix.cells[iy] {
				cell := sim.matrix.cells[iy][ix]
				if cell.Center == center && cell.IsFree {
					sim.atomsController.AddAtomOnSurface(Atom{
						X: cell.X, Y: cell.Y, OccupiedCentre: center, ElementName: "N",
					})
					return
				}
			}
		}
		t.Fatalf("no free %c center", center)
	}
	placeOnFirstCenter('S')
	placeOnFirstCenter('F')

	pEr := sim.calcProbabilityEr(meta)
	if pEr <= 0 || math.IsNaN(pEr) {
		t.Fatalf("pEr %e", pEr)
	}
	pSLh := sim.calcProbabilitySLh(meta)
	pFLh := sim.calcProbabilityFLh(meta)
	if pSLh <= 0 || pFLh <= 0 {
		t.Fatalf("lh probs %e %e", pSLh, pFLh)
	}
}