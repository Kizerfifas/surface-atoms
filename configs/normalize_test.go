package configs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeCenterPlacement(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"uniform", "uniform"},
		{"Uniform", "uniform"},
		{" random ", "random"},
		{"", "random"},
		{"grid", "random"},
	}
	for _, tc := range cases {
		if got := NormalizeCenterPlacement(tc.in); got != tc.want {
			t.Errorf("%q: got %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeAndEffectiveBlockedHop(t *testing.T) {
	if got := NormalizeBlockedHop(""); got != BlockedHopDesorb {
		t.Fatalf("empty: %q", got)
	}
	if got := NormalizeBlockedHop(" STAY "); got != BlockedHopStay {
		t.Fatalf("stay: %q", got)
	}
	sim := Simulating{BlockedHop: "stay"}
	if sim.EffectiveBlockedHop() != BlockedHopStay {
		t.Fatal("effective stay")
	}
	sim.BlockedHop = ""
	if sim.EffectiveBlockedHop() != BlockedHopDesorb {
		t.Fatal("effective legacy desorb")
	}
}

func TestEffectiveStickS(t *testing.T) {
	e := Element{}
	if e.EffectiveStickS() != 1 {
		t.Fatal("default stick S")
	}
	s := 0.3
	e.StickS = &s
	if e.EffectiveStickS() != 0.3 {
		t.Fatal("stickS")
	}
}

func TestApplyDerivedSiteDensities_skipsInvalid(t *testing.T) {
	cfg := Config{
		Constants: Constants{
			FDensity:                  1,
			SDensity:                  1,
			Fi:                        0.5,
			DeriveSiteDensitiesFromFi: false,
		},
	}
	cfg.ApplyDerivedSiteDensities()
	if cfg.Constants.SDensity != 1 {
		t.Fatal("disabled should not change")
	}
	cfg.Constants.DeriveSiteDensitiesFromFi = true
	cfg.Constants.Fi = 0
	cfg.ApplyDerivedSiteDensities()
	cfg.Constants.Fi = 1
	cfg.ApplyDerivedSiteDensities()
}

func TestWarnIfDensityInconsistent_doesNotPanic(t *testing.T) {
	WarnIfDensityInconsistent(Config{Constants: Constants{FDensity: 0, SDensity: 0}})
	WarnIfDensityInconsistent(Config{Constants: Constants{FDensity: 1e15, SDensity: 1e15, Fi: 0.5}})
}

func TestLoadConfigFromYAMLFields(t *testing.T) {
	content := `simulating:
  logPercent: 5
  matrixLenX: 12
  matrixLenY: 12
  floatPrecision: 4
  centerPlacement: uniform
  blockedHop: stay
  stopOnQuasiSteady: false
  graphicsToPlot: []
consts:
  fDensity: 1.5e15
  sDensity: 3e12
  fi: 0.002
  deriveSiteDensitiesFromFi: true
schemePath: configs/scheme_marinov.yaml
elements:
  - name: N
    mass: 14
    edes: 51000
    edif: 25500
    vdes: 1e15
    vdif: 1e13
    er: 14000
    erlh: 0
    erlhS: 12000
    erlhF: 11000
    stickF: 0.8
    stickS: 0.9
    agDensity: 8e14
    sort: 1
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Simulating.CenterPlacement != "uniform" || cfg.Simulating.BlockedHop != BlockedHopStay {
		t.Fatalf("placement/hop: %+v", cfg.Simulating)
	}
	if cfg.Simulating.LogPercent != 5 || cfg.Simulating.FloatPrecision != 4 {
		t.Fatal("log/float precision")
	}
	if !cfg.Constants.DeriveSiteDensitiesFromFi {
		t.Fatal("derive flag")
	}
	cfg.ApplyDerivedSiteDensities()
	total := 1.5e15 + 3e12
	expectS := 0.002 * total
	if relativeDiff(cfg.Constants.SDensity, expectS) > 1e-9 {
		t.Fatalf("derived sDensity %e", cfg.Constants.SDensity)
	}
	el := cfg.Elements[0]
	if el.EffectiveErlhS() != 12000 || el.EffectiveErlhF() != 11000 {
		t.Fatal("erlh overrides")
	}
	if el.EffectiveStickF() != 0.8 || el.EffectiveStickS() != 0.9 {
		t.Fatal("stick overrides")
	}
	if cfg.SchemePath != "configs/scheme_marinov.yaml" {
		t.Fatal("schemePath")
	}
}

func TestNew_invalidBlockedHopInFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(`simulating:
  blockedHop: jump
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
`), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	_ = os.Chdir(dir)
	t.Cleanup(func() { _ = os.Chdir(wd) })
	if _, err := New(); err == nil {
		t.Fatal("expected validation error")
	}
}