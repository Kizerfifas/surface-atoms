package random

import (
	cryptorand "crypto/rand"
	"log/slog"
	"math"
	"math/big"
	mathrand "math/rand"
	"sync"
)

// deterministicRNG is set in tests via EnableDeterministicRNG for reproducible kMC runs.
//
//nolint:gochecknoglobals // test hook; default production path uses crypto/rand.
var (
	deterministicRNG   *mathrand.Rand
	deterministicRNGMu sync.RWMutex
)

// EnableDeterministicRNG switches Float64/Int to a seeded math/rand source (tests only).
func EnableDeterministicRNG(seed int64) {
	deterministicRNGMu.Lock()
	defer deterministicRNGMu.Unlock()
	deterministicRNG = mathrand.New(mathrand.NewSource(seed))
}

// DisableDeterministicRNG restores crypto/rand for production runs.
func DisableDeterministicRNG() {
	deterministicRNGMu.Lock()
	defer deterministicRNGMu.Unlock()
	deterministicRNG = nil
}

// Float64 generate number from [0, 1). Precision is 12
func Float64() float64 {
	deterministicRNGMu.RLock()
	rng := deterministicRNG
	deterministicRNGMu.RUnlock()
	if rng != nil {
		return rng.Float64()
	}

	precision := 12
	randomNumber, err := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(math.Pow10(precision))))
	if err != nil {
		slog.Error("Error generating random number", "error", err)
	}

	return float64(randomNumber.Int64()) / math.Pow10(precision)
}

func Int(n int) int {
	if n <= 0 {
		return 0
	}
	deterministicRNGMu.RLock()
	rng := deterministicRNG
	deterministicRNGMu.RUnlock()
	if rng != nil {
		return rng.Intn(n)
	}

	randomNumber, err := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(n)))
	if err != nil {
		slog.Error("Error generating random number", "error", err)
	}

	return int(randomNumber.Int64())
}
