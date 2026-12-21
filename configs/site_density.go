package configs

import (
	"log/slog"
	"math"
	"strings"
)

// ApplyDerivedSiteDensities recomputes fDensity/sDensity from fi when enabled.
func (c *Config) ApplyDerivedSiteDensities() {
	if !c.Constants.DeriveSiteDensitiesFromFi {
		return
	}
	sum := c.Constants.FDensity + c.Constants.SDensity
	c.Constants.SDensity = c.Constants.Fi * sum
	c.Constants.FDensity = (1 - c.Constants.Fi) * sum
}

// WarnIfDensityInconsistent logs when fi disagrees with f/s densities by more than 2%.
func WarnIfDensityInconsistent(cfg Config) {
	sum := cfg.Constants.FDensity + cfg.Constants.SDensity
	if sum <= 0 {
		return
	}
	fiFromDensity := cfg.Constants.SDensity / sum
	rel := math.Abs(fiFromDensity-cfg.Constants.Fi) / cfg.Constants.Fi
	if cfg.Constants.Fi > 0 && rel > 0.02 {
		slog.Warn("config density inconsistency",
			"fi", cfg.Constants.Fi,
			"fi_from_densities", fiFromDensity,
			"relative_error", rel,
		)
	}
}

// NormalizeCenterPlacement returns lower-case placement; empty → "random".
func NormalizeCenterPlacement(placement string) string {
	p := strings.ToLower(strings.TrimSpace(placement))
	if p == "" {
		return "random"
	}
	return p
}