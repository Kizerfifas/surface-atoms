package configs

import "testing"

func TestDensityConsistency_defaultConfig(t *testing.T) {
	c := Constants{
		FDensity: 1.5e15,
		SDensity: 3e12,
		Fi:       0.002,
	}
	if msg := DensityConsistencyMessage(c); msg != "ok" {
		t.Fatalf("expected consistent default-ish densities, got %q", msg)
	}
}

func TestDensityConsistency_inconsistent(t *testing.T) {
	c := Constants{
		FDensity: 1e15,
		SDensity: 1e15,
		Fi:       0.002,
	}
	if msg := DensityConsistencyMessage(c); msg == "ok" {
		t.Fatal("expected inconsistency")
	}
}

func TestApplyDerivedSiteDensities(t *testing.T) {
	cfg := Config{
		Constants: Constants{
			FDensity:                  1.5e15,
			SDensity:                  1e10, // inconsistent on purpose
			Fi:                        0.002,
			DeriveSiteDensitiesFromFi: true,
		},
	}
	cfg.ApplyDerivedSiteDensities()
	total := 1.5e15 + 1e10
	expectS := 0.002 * total
	if rel := relativeDiff(cfg.Constants.SDensity, expectS); rel > 1e-6 {
		t.Fatalf("derived sDensity %e expected %e", cfg.Constants.SDensity, expectS)
	}
}

func TestElementEffectiveLHAndStick(t *testing.T) {
	e := Element{Erlh: 100, Er: 50}
	if e.EffectiveErlhS() != 100 || e.EffectiveErlhF() != 100 {
		t.Fatal("fallback to erlh")
	}
	s := 200.0
	e.ErlhS = &s
	if e.EffectiveErlhS() != 200 {
		t.Fatal("erlhS override")
	}
	if e.EffectiveStickF() != 1 {
		t.Fatal("default stick 1")
	}
	f := 0.5
	e.StickF = &f
	if e.EffectiveStickF() != 0.5 {
		t.Fatal("stickF")
	}
}

func TestValidateBlockedHop(t *testing.T) {
	cfg := Config{Simulating: Simulating{BlockedHop: "fly"}}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error")
	}
	cfg.Simulating.BlockedHop = BlockedHopStay
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.Simulating.BlockedHop = ""
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}