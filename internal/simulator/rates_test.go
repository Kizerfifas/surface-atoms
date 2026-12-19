package simulator

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"main/configs"
	"main/internal/scheme"
)

func TestArrheniusTemperatureDependence(t *testing.T) {
	el := testElement()
	c := testConstants()
	r300 := calcR2(el, 300)
	r400 := calcR2(el, 400)
	if r400 <= r300 {
		t.Fatalf("desorption rate should increase with T: r300=%e r400=%e", r300, r400)
	}
	ratio := r400 / r300
	expected := math.Exp(-el.Edes/8.31*(1.0/400-1.0/300))
	if math.Abs(ratio-expected) > 1e-9*expected {
		t.Fatalf("ratio %e expected %e", ratio, expected)
	}
	_ = c
}

func TestAtomFluxIncreasesWithTemperature(t *testing.T) {
	el := testElement()
	f300 := calculateAtomFlux(el, 300)
	f500 := calculateAtomFlux(el, 500)
	if f500 <= f300 {
		t.Fatalf("flux at 500K should exceed 300K")
	}
}

func TestConfigYamlLoads(t *testing.T) {
	root := filepath.Join("..", "..")
	wd, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	cfg, err := configs.New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Simulating.MatrixLenX <= 0 || cfg.SchemePath == "" {
		t.Fatalf("unexpected config: %+v", cfg.Simulating)
	}
	if cfg.Simulating.StopOnQuasiSteady != true {
		t.Fatal("expected default stopOnQuasiSteady true in repo config.yaml")
	}
}

func TestSchemeMarinovLoadsAndValidates(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "scheme_marinov.yaml")
	sch, err := scheme.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(sch.Events) < 5 {
		t.Fatalf("expected events, got %d", len(sch.Events))
	}
}