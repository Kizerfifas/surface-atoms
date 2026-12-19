package simulator

import (
	"math"
	"testing"

	"main/configs"
	randomx "main/internal/random"
)

func TestQuasiSteadyStopsBeforeRequestedTime(t *testing.T) {
	cfg := configs.Config{
		Constants: testConstants(),
		Elements:  []configs.Element{testElement()},
		Simulating: func() configs.Simulating {
			s := baseTestSimulating()
			s.LogPercent = 1
			s.StopOnQuasiSteady = true
			s.RequiredStableChecks = 3
			s.CheckParameters = []configs.CheckParameter{{
				Name: "densityF", Tolerance: 50, ValuesWindowSize: 5,
			}}
			s.MatrixLenX = 30
			s.MatrixLenY = 30
			return s
		}(),
	}
	requested := 1e-5
	randomx.EnableDeterministicRNG(42)
	defer randomx.DisableDeterministicRNG()

	sim := newTestSimulator(t, cfg, 300, requested)
	sim.Simulate()

	if !sim.StoppedByQuasiSteady() {
		t.Fatal("expected quasi-steady early stop")
	}
	if sim.PhysicalTime() >= requested {
		t.Fatalf("physical time %e should be below requested %e", sim.PhysicalTime(), requested)
	}
	if math.Abs(sim.LastRecordedSnapshotTime()-sim.PhysicalTime()) > 1e-12*requested {
		t.Fatalf("last snapshot %e != physical time %e", sim.LastRecordedSnapshotTime(), sim.PhysicalTime())
	}
}

func TestSimulateRecordsFinalSnapshotAtEnd(t *testing.T) {
	cfg := configs.Config{
		Constants:  testConstants(),
		Elements:   []configs.Element{testElement()},
		Simulating: baseTestSimulating(),
	}
	requested := 2e-7
	randomx.EnableDeterministicRNG(7)
	defer randomx.DisableDeterministicRNG()

	sim := newTestSimulator(t, cfg, 300, requested)
	sim.Simulate()

	if sim.StoppedByQuasiSteady() {
		t.Fatal("quasi-steady should be off")
	}
	if sim.PhysicalTime() < requested {
		t.Fatalf("expected physical time >= %e, got %e", requested, sim.PhysicalTime())
	}
	if sim.LastRecordedSnapshotTime() < requested*0.99 {
		t.Fatalf("last recorded time %e should reach requested time %e", sim.LastRecordedSnapshotTime(), requested)
	}
	if sim.LastRecordedSnapshotTime() < lastExcelSimulationTime(t, sim)*0.99 {
		t.Fatal("excel last row should match last snapshot time")
	}
}

func TestExcelLogInterval_matchesConfigSemantics(t *testing.T) {
	got := ExcelLogInterval(1e-6, 0.1)
	want := 1e-9
	if math.Abs(got-want) > 1e-18 {
		t.Fatalf("got interval %e want %e", got, want)
	}
	got10 := ExcelLogInterval(1e-6, 10)
	want10 := 1e-7
	if math.Abs(got10-want10) > 1e-18 {
		t.Fatalf("got interval %e want %e", got10, want10)
	}
}