package simulator

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"main/configs"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestQuasiSteadyDefaultParameters_stopsEarly(t *testing.T) {
	if testing.Short() {
		t.Skip("integration quasi-steady")
	}
	root := repoRoot(t)
	wd, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	cfg, err := configs.New()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Simulating.MatrixLenX = 60
	cfg.Simulating.MatrixLenY = 60
	cfg.Simulating.LogPercent = 0.1
	if cfg.SchemePath != "" && !filepath.IsAbs(cfg.SchemePath) {
		cfg.SchemePath = filepath.Join(root, cfg.SchemePath)
	}

	dir := t.TempDir()
	sim := newTestSimulatorFromConfig(t, cfg, dir, 300, 1e-6)
	sim.Simulate()

	if !sim.StoppedByQuasiSteady() {
		t.Fatalf("expected quasi-steady stop with repo config; ran to %e s", sim.PhysicalTime())
	}
	t.Logf("quasi-steady at physical time %e s (requested 1e-6)", sim.PhysicalTime())
	if sim.PhysicalTime() > 2e-6 {
		t.Fatalf("stop time unusually late: %e", sim.PhysicalTime())
	}
}