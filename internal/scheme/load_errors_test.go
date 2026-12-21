package scheme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFunctionNames(t *testing.T) {
	names := FunctionNames()
	if len(names) < 10 {
		t.Fatalf("expected function list, got %v", names)
	}
}

func TestLoad_errors(t *testing.T) {
	_, err := Load(filepath.Join("..", "..", "does-not-exist.yaml"))
	if err == nil || !strings.Contains(err.Error(), "read scheme file") {
		t.Fatalf("missing file: %v", err)
	}

	dir := t.TempDir()
	badYAML := filepath.Join(dir, "bad.yaml")
	_ = os.WriteFile(badYAML, []byte("rates: ["), 0o644)
	_, err = Load(badYAML)
	if err == nil || !strings.Contains(err.Error(), "parse scheme YAML") {
		t.Fatalf("bad yaml: %v", err)
	}

	invalid := filepath.Join(dir, "invalid.yaml")
	_ = os.WriteFile(invalid, []byte(`rates:
  - id: r1
    expr: "1"
events:
  - event_type: adsorption_F
    rate_id: missing
`), 0o644)
	_, err = Load(invalid)
	if err == nil || !strings.Contains(err.Error(), "validation") {
		t.Fatalf("invalid scheme: %v", err)
	}
}

func TestExprFunctions_wrongArity(t *testing.T) {
	fn := exprFunctions["exp"]
	if _, err := fn(); err == nil {
		t.Fatal("exp wants 1 arg")
	}
	fnPi := exprFunctions["pi"]
	if _, err := fnPi(1.0); err == nil {
		t.Fatal("pi wants 0 args")
	}
}