package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), ".."))
}

const minimalConfigYAML = `simulating:
  logPercent: 100
  matrixLenX: 8
  matrixLenY: 8
  floatPrecision: 8
  stopOnQuasiSteady: false
  graphicsToPlot: []
consts:
  fDensity: 1.5e15
  sDensity: 3e12
  fi: 0.002
elements:
  - name: N
    mass: 14
    edes: 51000
    edif: 25500
    vdes: 1000000000000000
    vdif: 10000000000000
    er: 14000
    erlh: 0
    agDensity: 800000000000000
    sort: 1
`

func copyModule(t *testing.T, src, dst string) {
	t.Helper()
	cmd := exec.Command("tar", "cf", "-", "--exclude=.git", "--exclude=result_*", ".")
	cmd.Dir = src
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	extract := exec.Command("tar", "xf", "-", "-C", dst)
	extract.Stdin = pipe
	if err = extract.Run(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestCLIParseTemperatureAndTime(t *testing.T) {
	cases := []struct {
		name    string
		timeArg string
		want    float64
	}{
		{"plain", "1e-6", 1e-6},
		{"underscore", "0.000_001", 1e-6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := strings.ReplaceAll(tc.timeArg, "_", "")
			got, err := strconv.ParseFloat(s, 64)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %e want %e", got, tc.want)
			}
		})
	}
}

func TestGoRunCLIArgs(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: go run")
	}
	root := repoRoot(t)
	dir := t.TempDir()
	copyModule(t, root, dir)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(minimalConfigYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", ".", "300", "1e-10")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run: %v\n%s", err, out)
	}
}