package source

import (
	"net/url"
	"testing"

	"github.com/databased/databased/internal/config"
	"github.com/databased/databased/internal/secrets"
)

// A password with URL-significant characters (e.g. from `openssl rand -base64`,
// which can emit "/" and "+") must not break connection-string parsing.
func TestDSNEncodesSpecialCharsInPassword(t *testing.T) {
	src := config.Source{Host: "db.example.com", Port: 5432, DatabaseName: "app", SSLMode: "require"}
	creds := secrets.Credentials{Username: "reader", Password: "ab/cd@ef:gh+ij"}

	got := dsn(src, creds)

	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("dsn is not a parseable URL: %v (%q)", err, got)
	}
	if pw, _ := u.User.Password(); pw != creds.Password {
		t.Errorf("password round-trip = %q, want %q", pw, creds.Password)
	}
	if u.User.Username() != creds.Username {
		t.Errorf("username = %q, want %q", u.User.Username(), creds.Username)
	}
	if u.Host != "db.example.com:5432" {
		t.Errorf("host = %q, want db.example.com:5432", u.Host)
	}
	if u.Path != "/app" {
		t.Errorf("path = %q, want /app", u.Path)
	}
	if u.Query().Get("sslmode") != "require" {
		t.Errorf("sslmode = %q, want require", u.Query().Get("sslmode"))
	}
}
