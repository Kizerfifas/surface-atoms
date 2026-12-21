package simulator

import (
	"path/filepath"
	"testing"

	"main/configs"
	"main/internal/scheme"
)

func TestFillFromScheme_erlhSAndF_independent(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "scheme_marinov.yaml")
	sch, err := scheme.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	consts := configs.Constants{FDensity: 1.5e15, SDensity: 3e12}
	T := 300.0

	erlhS := 5000.0
	erlhF := 20000.0
	el := configs.Element{
		Name: "N", Mass: 14, Edes: 51000, Edif: 25500,
		Vdes: 1e15, Vdif: 1e13, Er: 14000, Erlh: 0,
		ErlhS: &erlhS, ErlhF: &erlhF, AgDensity: 8e14,
	}
	meta, err := FillFromScheme(sch, el, consts, T)
	if err != nil {
		t.Fatal(err)
	}
	pS := meta.recombinationProbabilityOnSSite
	pF := meta.recombinationProbabilityOnFSite
	if pS <= pF {
		t.Fatalf("expected lower ErlhS to give larger pS, got pS=%e pF=%e", pS, pF)
	}
}

func TestFill_stickingScalesR1R3(t *testing.T) {
	consts := configs.Constants{FDensity: 1.5e15, SDensity: 3e12}
	el := configs.Element{
		Name: "N", Mass: 14, Edes: 51000, Edif: 25500,
		Vdes: 1e15, Vdif: 1e13, Er: 14000, Erlh: 0, AgDensity: 8e14,
	}
	base := Fill(el, consts, 300)
	stick := 0.25
	el.StickF = &stick
	el.StickS = &stick
	scaled := Fill(el, consts, 300)
	if scaled.r1/base.r1 != 0.25 || scaled.r3/base.r3 != 0.25 {
		t.Fatalf("r1 ratio %e r3 ratio %e", scaled.r1/base.r1, scaled.r3/base.r3)
	}
}