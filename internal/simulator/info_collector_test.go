package simulator

import (
	"path/filepath"
	"testing"

	"github.com/tealeg/xlsx"

	"main/configs"
)

func TestElapsedTimeForExcel_preservesTinyValues(t *testing.T) {
	if got := elapsedTimeForExcel(1e-9, 8); got != 1e-9 {
		t.Fatalf("got %e", got)
	}
	if got := elapsedTimeForExcel(0.123456789, 4); got != 0.1235 {
		t.Fatalf("rounded %e", got)
	}
}

func TestInfoCollectorWriteInfo_columnsAndTinyTime(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "log.xlsx")
	el := testElement()
	col, err := NewInfoCollector(path, 8, []configs.Element{el}, nil)
	if err != nil {
		t.Fatal(err)
	}
	col.ElapsedTime = 1e-9
	col.TotalInfo = InfoWithCombinedAtoms{
		Info: Info{
			AtomsOnSurface:    3,
			AdsorbedAtoms:     5,
			DesorbedAtoms:     2,
			Density:           0.123456789,
			DensityF:          0.01,
			DensityS:          0.02,
			RecombEr:          1,
			RecombLhF:         2,
			RecombLhS:         3,
			MeanDiffusionHops: 4.5,
		},
	}
	col.WriteInfo()

	wb, err := xlsx.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sh := wb.Sheet["Sheet1"]
	if len(sh.Rows) < 3 {
		t.Fatal("expected header + placeholder + data row")
	}
	wantHeaders := []string{
		"Simulation time", "Qty atoms on surface", "Qty adsorbed atoms", "Qty desorbed atoms",
		"Surface coverage", "Density F", "Density S", "Recomb Er", "Recomb Lh F", "Recomb Lh S",
		"Mean diffusion hops",
	}
	for i, h := range wantHeaders {
		if sh.Rows[0].Cells[i].String() != h {
			t.Fatalf("header[%d]: %q", i, sh.Rows[0].Cells[i].String())
		}
	}
	tVal, err := sh.Rows[2].Cells[0].Float()
	if err != nil || tVal == 0 {
		t.Fatalf("simulation time should not round to zero, got %e (err=%v)", tVal, err)
	}
	if tVal != 1e-9 {
		t.Fatalf("want time 1e-9, got %e", tVal)
	}
}

func TestInfoCollector_multiElementRow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "log2.xlsx")
	els := []configs.Element{testElement(), {Name: "O", Mass: 16, Edes: 40000, Edif: 20000, Vdes: 1e15, Vdif: 1e13, Er: 10000, Erlh: 0, AgDensity: 8e14, Sort: 2}}
	col, err := NewInfoCollector(path, 2, els, nil)
	if err != nil {
		t.Fatal(err)
	}
	col.ElapsedTime = 1
	col.TotalInfo.AtomsOnSurface = 1
	col.Info["N"] = Info{AtomsOnSurface: 1}
	col.Info["O"] = Info{AtomsOnSurface: 2}
	col.WriteInfo()
	wb, err := xlsx.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	last := wb.Sheet["Sheet1"].Rows[len(wb.Sheet["Sheet1"].Rows)-1]
	if len(last.Cells) < 11+20 {
		t.Fatalf("expected per-element columns, got %d cells", len(last.Cells))
	}
}