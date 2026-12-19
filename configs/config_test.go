package configs

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestLoadConfigYamlFromRepoRoot(t *testing.T) {
	root := filepath.Join("..")
	wd, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Simulating.MatrixLenX != 1000 {
		t.Fatalf("matrix len: %d", cfg.Simulating.MatrixLenX)
	}
	if !cfg.Simulating.StopOnQuasiSteady {
		t.Fatal("expected stopOnQuasiSteady in default config")
	}
}

func TestCLIParseUnderscoreInTime(t *testing.T) {
	// main.go strips underscores as thousands separators (see README 1e_6 example)
	s := strings.ReplaceAll("0.000_001", "_", "")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v != 1e-6 {
		t.Fatalf("parse: %v %e", err, v)
	}
}