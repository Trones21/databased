package config

import "testing"

func TestParseExpandsEnvInCredentials(t *testing.T) {
	t.Setenv("TEST_READER_PW", "s3cret-from-env")
	src, err := Parse([]byte(`[{"source_name":"s1","host":"h","database_name":"d","username":"reader","password":"${TEST_READER_PW}"}]`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if src[0].Password != "s3cret-from-env" {
		t.Errorf("password = %q, want expanded env value", src[0].Password)
	}
}

func TestParseDefaults(t *testing.T) {
	src, err := Parse([]byte(`[{"source_name":"s1","host":"h","database_name":"d"}]`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(src) != 1 {
		t.Fatalf("want 1 source, got %d", len(src))
	}
	s := src[0]
	if s.Port != 5432 {
		t.Errorf("default port = %d, want 5432", s.Port)
	}
	if s.Engine != "postgres" {
		t.Errorf("default engine = %q, want postgres", s.Engine)
	}
	if s.CollectionMode != ModeDirectStats {
		t.Errorf("default mode = %q, want %q", s.CollectionMode, ModeDirectStats)
	}
	if s.SSLMode != "require" {
		t.Errorf("default sslmode = %q, want require", s.SSLMode)
	}
}

func TestParseRejectsEmpty(t *testing.T) {
	if _, err := Parse([]byte(`[]`)); err == nil {
		t.Fatal("expected error for empty config")
	}
}

func TestParseRejectsMissingHost(t *testing.T) {
	if _, err := Parse([]byte(`[{"source_name":"s1"}]`)); err == nil {
		t.Fatal("expected error for missing host")
	}
}

func TestParseRejectsUnsupportedEngine(t *testing.T) {
	if _, err := Parse([]byte(`[{"source_name":"s1","host":"h","engine":"mysql"}]`)); err == nil {
		t.Fatal("expected error for unsupported engine")
	}
}
