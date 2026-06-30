package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/databased/databased/internal/store"
)

func (s *Server) handleListComparisons(w http.ResponseWriter, r *http.Request) {
	views, err := s.Store.ListComparisons(r.Context())
	if err != nil {
		s.fail(w, "list comparisons", err)
		return
	}
	writeJSON(w, http.StatusOK, views)
}

func (s *Server) handleCreateComparison(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string                   `json:"name"`
		Members []store.ComparisonMember `json:"members"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if len(body.Members) < 2 {
		writeError(w, http.StatusBadRequest, "a comparison needs at least two members")
		return
	}
	for _, m := range body.Members {
		if m.SourceName == "" || m.DatabaseName == "" || m.SchemaName == "" || m.TableName == "" {
			writeError(w, http.StatusBadRequest, "each member needs source_name, database_name, schema_name and table_name")
			return
		}
	}

	view, err := s.Store.CreateComparison(r.Context(), body.Name, body.Members)
	if err != nil {
		s.fail(w, "create comparison", err)
		return
	}
	writeJSON(w, http.StatusCreated, view)
}

func (s *Server) handleDeleteComparison(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	deleted, err := s.Store.DeleteComparison(r.Context(), id)
	if err != nil {
		s.fail(w, "delete comparison", err)
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "comparison not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
