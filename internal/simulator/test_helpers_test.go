package simulator

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/tealeg/xlsx"

	"main/configs"
)

func testElement() configs.Element {
	return configs.Element{
		Name: "N", Mass: 14, Edes: 51000, Edif: 25500,
		Vdes: 1e15, Vdif: 1e13, Er: 14000, Erlh: 0, AgDensity: 8e14, Sort: 1,
	}
}

func testConstants() configs.Constants {
	return configs.Constants{FDensity: 1.5e15, SDensity: 3e12, Fi: 0.002}
}

func baseTestSimulating() configs.Simulating {
	return configs.Simulating{
		LogPercent:           10,
		MatrixLenX:           20,
		MatrixLenY:             20,
		FloatPrecision:       6,
		StopOnQuasiSteady:     false,
		RequiredStableChecks: 3,
		GraphicsToPlot: []configs.GraphicToPlot{
			{XAxis: "Simulation time", YAxis: "Surface coverage"},
		},
	}
}

func simulatorTestRepoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func newTestSimulatorFromConfig(t *testing.T, cfg configs.Config, workDir string, temperature int, simulationTime float64) *Simulator {
	t.Helper()
	dir := workDir
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SchemePath != "" && !filepath.IsAbs(cfg.SchemePath) {
		cfg.SchemePath = filepath.Join(simulatorTestRepoRoot(), filepath.Base(cfg.SchemePath))
		if _, err := os.Stat(cfg.SchemePath); err != nil {
			cfg.SchemePath = filepath.Join(simulatorTestRepoRoot(), "configs", filepath.Base(cfg.SchemePath))
		}
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	return NewSimulator(cfg, temperature, simulationTime)
}

func newTestSimulator(t *testing.T, cfg configs.Config, temperature int, simulationTime float64) *Simulator {
	t.Helper()
	return newTestSimulatorFromConfig(t, cfg, t.TempDir(), temperature, simulationTime)
}

func lastExcelSimulationTime(t *testing.T, sim *Simulator) float64 {
	t.Helper()
	path := sim.infoCollector.fileName
	if !filepath.IsAbs(path) {
		if wd, err := os.Getwd(); err == nil {
			path = filepath.Join(wd, path)
		}
	}
	wb, err := xlsx.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sh := wb.Sheet["Sheet1"]
	if sh == nil || len(sh.Rows) < 2 {
		t.Fatalf("no data rows in %s", path)
	}
	lastRow := sh.Rows[len(sh.Rows)-1]
	if len(lastRow.Cells) == 0 {
		t.Fatal("empty last row")
	}
	val, err := lastRow.Cells[0].Float()
	if err != nil {
		t.Fatalf("parse time cell: %v", err)
	}
	return val
}