package simulator

import (
	"main/configs"
	"testing"
)

func TestMatrixUniformPlacement_count(t *testing.T) {
	consts := configs.Constants{Fi: 0.002}
	m := NewMatrix(consts)
	m.Init(100, 100, "uniform")
	wantS := int(100 * 100 * 0.002)
	if m.NumOfSSites != wantS {
		t.Fatalf("NumOfSSites %d want %d", m.NumOfSSites, wantS)
	}
	if m.FreeCellsOfSCenters.Len() != wantS {
		t.Fatalf("placed S %d want %d", m.FreeCellsOfSCenters.Len(), wantS)
	}
	if m.FreeCellsOfFCenters.Len() != 100*100-wantS {
		t.Fatalf("F sites %d", m.FreeCellsOfFCenters.Len())
	}
}

func TestMatrixRandomPlacement_count(t *testing.T) {
	consts := configs.Constants{Fi: 0.01}
	m := NewMatrix(consts)
	m.Init(50, 50, "random")
	wantS := 25
	if m.NumOfSSites != wantS || m.FreeCellsOfSCenters.Len() != wantS {
		t.Fatalf("S sites got %d %d", m.NumOfSSites, m.FreeCellsOfSCenters.Len())
	}
}