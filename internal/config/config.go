package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	schemaVersion = 1
	maxFileSize   = 1 << 20
)

type Config struct {
	SchemaVersion   int  `json:"schema_version"`
	AllowExternalAI bool `json:"allow_external_ai"`
}

func Defaults() Config {
	return Config{
		SchemaVersion:   schemaVersion,
		AllowExternalAI: false,
	}
}

// Load reads a JSON configuration file. A missing file selects secure defaults.
func Load(path string) (Config, error) {
	if path == "" {
		return Defaults(), nil
	}

	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("open configuration: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return Config{}, fmt.Errorf("stat configuration: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Config{}, errors.New("configuration must be a regular file")
	}

	data, err := io.ReadAll(io.LimitReader(file, maxFileSize+1))
	if err != nil {
		return Config{}, fmt.Errorf("read configuration: %w", err)
	}
	if len(data) > maxFileSize {
		return Config{}, fmt.Errorf("configuration exceeds maximum size of %d bytes", maxFileSize)
	}

	cfg := Defaults()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode configuration: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return Config{}, errors.New("decode configuration: multiple JSON values")
		}
		return Config{}, fmt.Errorf("decode configuration: %w", err)
	}
	if cfg.SchemaVersion != schemaVersion {
		return Config{}, fmt.Errorf("unsupported configuration schema version %d", cfg.SchemaVersion)
	}

	return cfg, nil
}
