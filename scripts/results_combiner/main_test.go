package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"main/configs"
)

func writeTestExcel(t *testing.T, path string) {
	t.Helper()
	f := excelize.NewFile()
	_ = f.SetCellValue("Sheet1", "A1", "Simulation time")
	_ = f.SetCellValue("Sheet1", "B1", "Surface coverage")
	_ = f.SetCellValue("Sheet1", "C1", "T300K - Surface coverage")
	_ = f.SetCellValue("Sheet1", "A2", 0.0)
	_ = f.SetCellValue("Sheet1", "B2", 0.1)
	_ = f.SetCellValue("Sheet1", "A3", 1.0)
	_ = f.SetCellValue("Sheet1", "B3", 0.2)
	_ = f.SetCellValue("Sheet1", "C3", 0.25)
	if err := f.SaveAs(path); err != nil {
		t.Fatal(err)
	}
}

func TestReadExcel_extractsConfiguredColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.xlsx")
	writeTestExcel(t, path)
	plots := []configs.GraphicToPlot{
		{XAxis: "Simulation time", YAxis: "Surface coverage"},
	}
	cols, err := readExcel(path, plots)
	if err != nil {
		t.Fatal(err)
	}
	if len(cols["Simulation time"]) != 2 || len(cols["Surface coverage"]) != 2 {
		t.Fatalf("columns: %#v", cols)
	}
	if cols["Simulation time"][1] != 1.0 {
		t.Fatal("time value")
	}
}

func TestGenerateXYItems_and_plotGraph(t *testing.T) {
	items := generateXYItems([]float64{0, 1}, []float64{2, 3, 9})
	if len(items) != 2 {
		t.Fatalf("len %d", len(items))
	}
	data := []FileData{{
		FileName: "result_T300K.xlsx",
		ColumnValues: map[string][]float64{
			"Simulation time":               {0, 1},
			"Surface coverage":              {0.1, 0.2},
			"T300K - Surface coverage":      {0.5, 0.6},
		},
	}}
	line := plotGraph(data, "Simulation time", "Surface coverage")
	if line == nil {
		t.Fatal("nil line")
	}
}

func TestReadExcel_noData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.xlsx")
	f := excelize.NewFile()
	_ = f.SetCellValue("Sheet1", "A1", "Simulation time")
	if err := f.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	_, err := readExcel(path, []configs.GraphicToPlot{{XAxis: "Simulation time", YAxis: "Surface coverage"}})
	if err == nil || !strings.Contains(err.Error(), "no data") {
		t.Fatalf("expected no data err, got %v", err)
	}
}

func TestMain_combinedHTML_smoke(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: runs results_combiner main path")
	}
	dir := t.TempDir()
	resultDir := filepath.Join(dir, "result_test")
	if err := os.MkdirAll(resultDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestExcel(t, filepath.Join(resultDir, "run.xlsx"))

	cfgContent := `simulating:
  graphicsToPlot:
    - xAxis: Simulation time
      yAxis: Surface coverage
consts:
  fDensity: 1
  sDensity: 1
  fi: 0.5
elements:
  - name: N
    mass: 14
    edes: 1
    edif: 1
    vdes: 1
    vdif: 1
    er: 1
    erlh: 0
    agDensity: 1
    sort: 1
`
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(cfgContent), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	main()
	out := filepath.Join(dir, "combined_results.html")
	st, err := os.Stat(out)
	if err != nil || st.Size() < 200 {
		t.Fatalf("html output: err=%v size=%d", err, st.Size())
	}
}