// Package config loads the collector's list of source databases.
package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// CollectionMode controls how a source's row counts are read.
const (
	ModeDirectStats       = "direct_stats"       // query pg_stat_user_tables directly
	ModeInstalledFunction = "installed_function" // call internal_metrics.get_table_row_counts()
)

// Source is one database the collector should snapshot. Credentials come from
// either SecretID (resolved via the secrets package) or inline Username/Password
// (convenient for local dev only).
type Source struct {
	ProjectName    string `json:"project_name"`
	SourceName     string `json:"source_name"`
	DatabaseName   string `json:"database_name"`
	Host           string `json:"host"`
	Port           int    `json:"port"`
	SecretID       string `json:"secret_id,omitempty"`
	Engine         string `json:"engine"`
	CollectionMode string `json:"collection_mode"`

	// Inline credentials — local dev convenience. Prefer SecretID in production.
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	SSLMode  string `json:"sslmode,omitempty"`
}

// Validate fills defaults and checks required fields.
func (s *Source) Validate() error {
	// Credential fields may reference environment variables, e.g.
	// "password": "${APP1_READER_PW}". This lets a committed config stay free of
	// secrets: you export the values at runtime (from `pass`, a CI secret, etc.).
	// Expanded here so both -validate and a real run see the resolved values.
	s.Username = os.ExpandEnv(s.Username)
	s.Password = os.ExpandEnv(s.Password)
	s.SecretID = os.ExpandEnv(s.SecretID)

	if s.SourceName == "" {
		return fmt.Errorf("source is missing source_name")
	}
	if s.Host == "" {
		return fmt.Errorf("source %q is missing host", s.SourceName)
	}
	if s.Port == 0 {
		s.Port = 5432
	}
	if s.Engine == "" {
		s.Engine = "postgres"
	}
	if s.Engine != "postgres" {
		return fmt.Errorf("source %q: unsupported engine %q (only postgres for now)", s.SourceName, s.Engine)
	}
	if s.CollectionMode == "" {
		s.CollectionMode = ModeDirectStats
	}
	if s.SSLMode == "" {
		s.SSLMode = "require"
	}
	return nil
}

// Load reads and validates a JSON array of sources from path.
func Load(path string) ([]Source, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	return Parse(raw)
}

// Parse decodes and validates a JSON array of sources.
func Parse(raw []byte) ([]Source, error) {
	var sources []Source
	if err := json.Unmarshal(raw, &sources); err != nil {
		return nil, fmt.Errorf("parse sources config: %w", err)
	}
	if len(sources) == 0 {
		return nil, fmt.Errorf("sources config is empty")
	}
	for i := range sources {
		if err := sources[i].Validate(); err != nil {
			return nil, err
		}
	}
	return sources, nil
}
