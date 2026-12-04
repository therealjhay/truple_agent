package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDefaultsWhenPathIsEmptyOrMissing(t *testing.T) {
	for _, path := range []string{"", filepath.Join(t.TempDir(), "missing.json")} {
		got, err := Load(path)
		if err != nil {
			t.Fatalf("Load(%q) error = %v", path, err)
		}
		if want := Defaults(); got != want {
			t.Fatalf("Load(%q) = %#v, want %#v", path, got, want)
		}
	}
}

func TestLoadValidConfig(t *testing.T) {
	path := writeConfig(t, `{"schema_version":1,"allow_external_ai":true}`)

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.SchemaVersion != 1 || !got.AllowExternalAI {
		t.Fatalf("Load() = %#v, want schema version 1 and external AI enabled", got)
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	tests := map[string]string{
		"malformed":          `{"schema_version":`,
		"unknown field":      `{"schema_version":1,"unexpected":true}`,
		"trailing JSON":      `{"schema_version":1} {"schema_version":1}`,
		"unsupported schema": `{"schema_version":2}`,
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Load(writeConfig(t, content))
			if err == nil {
				t.Fatal("Load() error = nil, want invalid configuration error")
			}
		})
	}
}

func TestLoadRejectsOversizedConfig(t *testing.T) {
	path := writeConfig(t, `{"schema_version":1}`)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.WriteString(strings.Repeat(" ", maxFileSize))
	closeErr := file.Close()
	if writeErr != nil {
		t.Fatal(writeErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("Load() error = nil, want oversized file error")
	}
}

func TestLoadRejectsNonRegularFile(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("Load(directory) error = nil, want non-regular file error")
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
