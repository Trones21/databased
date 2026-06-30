// Command databased-api serves the dashboard's read endpoints.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/databased/databased/internal/api"
	"github.com/databased/databased/internal/store"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	centralURL := os.Getenv("CENTRAL_DB_URL")
	if centralURL == "" {
		log.Error("CENTRAL_DB_URL is required")
		os.Exit(1)
	}
	addr := envOr("API_ADDR", ":8080")

	ctx := context.Background()
	st, err := store.Open(ctx, centralURL)
	if err != nil {
		log.Error("open central db", "error", err)
		os.Exit(1)
	}
	defer st.Close()

	srv := &api.Server{
		Store:         st,
		Auth:          buildAuth(log),
		AllowedEmails: parseAllowed(os.Getenv("ALLOWED_EMAILS")),
		Log:           log,
	}

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Info("api listening", "addr", addr, "auth", srv.Auth.Enabled())
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// buildAuth enables Clerk auth when CLERK_JWKS_URL is set; otherwise auth is off
// (development only).
func buildAuth(log *slog.Logger) api.Authenticator {
	jwks := os.Getenv("CLERK_JWKS_URL")
	if jwks == "" {
		log.Warn("auth disabled: set CLERK_JWKS_URL to require login")
		return api.DisabledAuth{}
	}
	return api.NewClerkAuth(jwks, os.Getenv("CLERK_EMAIL_CLAIM"))
}

func parseAllowed(s string) map[string]bool {
	out := map[string]bool{}
	for _, e := range strings.Split(s, ",") {
		e = strings.ToLower(strings.TrimSpace(e))
		if e != "" {
			out[e] = true
		}
	}
	return out
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
