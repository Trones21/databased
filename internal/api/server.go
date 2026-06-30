// Package api serves the dashboard's read endpoints over the central store.
package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/databased/databased/internal/store"
)

// Server holds the API dependencies.
type Server struct {
	Store         *store.Store
	Auth          Authenticator
	AllowedEmails map[string]bool // lowercased; empty means "any authenticated user"
	Log           *slog.Logger
}

// Handler builds the HTTP routes with auth + CORS applied.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/projects", s.protected(s.handleProjects))
	mux.HandleFunc("GET /api/row-counts", s.protected(s.handleRowCounts))
	mux.HandleFunc("GET /api/summary", s.protected(s.handleSummary))
	mux.HandleFunc("GET /api/comparisons", s.protected(s.handleListComparisons))
	mux.HandleFunc("POST /api/comparisons", s.protected(s.handleCreateComparison))
	mux.HandleFunc("DELETE /api/comparisons/{id}", s.protected(s.handleDeleteComparison))
	return cors(mux)
}

// protected wraps a handler with authentication + allowlist authorization.
func (s *Server) protected(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Auth.Enabled() {
			next(w, r)
			return
		}
		email, err := s.Auth.Authenticate(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, err.Error())
			return
		}
		if len(s.AllowedEmails) > 0 && !s.AllowedEmails[email] {
			writeError(w, http.StatusForbidden, "email not allowed")
			return
		}
		ctx := context.WithValue(r.Context(), emailKey, email)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := s.Store.ListProjects(r.Context())
	if err != nil {
		s.fail(w, "list projects", err)
		return
	}
	writeJSON(w, http.StatusOK, projects)
}

func (s *Server) handleRowCounts(w http.ResponseWriter, r *http.Request) {
	since := sinceFromRange(r.URL.Query().Get("range"))
	project := r.URL.Query().Get("project")
	rows, err := s.Store.RowCounts(r.Context(), since, project)
	if err != nil {
		s.fail(w, "row counts", err)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Store.Summary(r.Context(), time.Now().UTC())
	if err != nil {
		s.fail(w, "summary", err)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) fail(w http.ResponseWriter, what string, err error) {
	s.Log.Error("request failed", "what", what, "error", err)
	writeError(w, http.StatusInternalServerError, what+" failed")
}

// sinceFromRange maps a range token (24h/7d/30d/all) to an absolute lower bound.
func sinceFromRange(r string) time.Time {
	now := time.Now().UTC()
	switch strings.ToLower(r) {
	case "24h", "1d":
		return now.Add(-24 * time.Hour)
	case "7d":
		return now.Add(-7 * 24 * time.Hour)
	case "all":
		return time.Unix(0, 0)
	case "30d", "":
		fallthrough
	default:
		return now.Add(-30 * 24 * time.Hour)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// cors permits the dashboard origin to call the API with an Authorization header.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
