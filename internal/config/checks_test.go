package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadChecksExample(t *testing.T) {
	checks, err := LoadChecks("../../checks.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) == 0 {
		t.Fatal("expected checks in checks.example.yaml")
	}
}

func TestLoadChecksInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "checks.yaml")
	if err := os.WriteFile(path, []byte("checks:\n  - name: x\n    type: icmp\n    target: h\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadChecks(path); err == nil {
		t.Fatal("expected an error for an unknown type")
	}
}
