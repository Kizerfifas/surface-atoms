package configs

import "testing"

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