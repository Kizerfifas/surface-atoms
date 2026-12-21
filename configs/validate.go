package configs

import (
	"fmt"
	"strings"
)

const (
	BlockedHopDesorb = "desorb"
	BlockedHopStay   = "stay"
)

// NormalizeBlockedHop returns blocked-hop handling; empty means legacy default (desorb).
func NormalizeBlockedHop(blockedHop string) string {
	bh := strings.ToLower(strings.TrimSpace(blockedHop))
	if bh == "" {
		return BlockedHopDesorb
	}
	return bh
}

// EffectiveBlockedHop returns blocked-hop handling; empty means legacy default (desorb).
func (s Simulating) EffectiveBlockedHop() string {
	return NormalizeBlockedHop(s.BlockedHop)
}

// Validate checks config fields after load.
func (c *Config) Validate() error {
	bh := strings.ToLower(strings.TrimSpace(c.Simulating.BlockedHop))
	if bh == "" {
		return nil
	}
	if bh != BlockedHopDesorb && bh != BlockedHopStay {
		return fmt.Errorf("simulating.blockedHop: want %q or %q, got %q", BlockedHopDesorb, BlockedHopStay, c.Simulating.BlockedHop)
	}
	return nil
}