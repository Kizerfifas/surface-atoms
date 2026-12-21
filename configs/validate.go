package configs

import (
	"fmt"
	"log/slog"
	"math"
	"strings"
)

const densityConsistencyRelativeTol = 0.02

const (
	BlockedHopDesorb = "desorb"
	BlockedHopStay   = "stay"
)

// NormalizeCenterPlacement returns "random" or "uniform".
func NormalizeCenterPlacement(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "uniform":
		return "uniform"
	default:
		return "random"
	}
}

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

// ApplyDerivedSiteDensities recomputes fDensity and sDensity from fi and their sum when enabled.
func (c *Config) ApplyDerivedSiteDensities() {
	if !c.Constants.DeriveSiteDensitiesFromFi {
		return
	}
	total := c.Constants.FDensity + c.Constants.SDensity
	if total <= 0 || c.Constants.Fi <= 0 || c.Constants.Fi >= 1 {
		return
	}
	c.Constants.SDensity = c.Constants.Fi * total
	c.Constants.FDensity = (1 - c.Constants.Fi) * total
}

// WarnIfDensityInconsistent logs when sDensity and fDensity disagree with fi (total = F + S, S = fi × total).
func WarnIfDensityInconsistent(c Config) {
	total := c.Constants.FDensity + c.Constants.SDensity
	if total <= 0 {
		slog.Warn("site densities: fDensity+sDensity must be positive")
		return
	}
	expectS := c.Constants.Fi * total
	expectF := (1 - c.Constants.Fi) * total
	relS := relativeDiff(c.Constants.SDensity, expectS)
	relF := relativeDiff(c.Constants.FDensity, expectF)
	if relS > densityConsistencyRelativeTol || relF > densityConsistencyRelativeTol {
		slog.Warn("site densities inconsistent with fi",
			"fi", c.Constants.Fi,
			"fDensity", c.Constants.FDensity,
			"sDensity", c.Constants.SDensity,
			"expected_fDensity", expectF,
			"expected_sDensity", expectS,
			"relative_tolerance", densityConsistencyRelativeTol,
			"hint", "use deriveSiteDensitiesFromFi: true to set S=fi×(F+S) and F=(1−fi)×(F+S) keeping the sum",
		)
	}
}

func relativeDiff(actual, expected float64) float64 {
	if expected == 0 {
		if actual == 0 {
			return 0
		}
		return math.Inf(1)
	}
	return math.Abs(actual-expected) / math.Abs(expected)
}

// DensityConsistencyMessage returns a human-readable check result (for tests).
func DensityConsistencyMessage(c Constants) string {
	total := c.FDensity + c.SDensity
	expectS := c.Fi * total
	expectF := (1 - c.Fi) * total
	relS := relativeDiff(c.SDensity, expectS)
	relF := relativeDiff(c.FDensity, expectF)
	if relS > densityConsistencyRelativeTol || relF > densityConsistencyRelativeTol {
		return fmt.Sprintf("inconsistent: relS=%.4g relF=%.4g", relS, relF)
	}
	return "ok"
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