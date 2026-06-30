package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// ComparisonMember points at one table in one source. A comparison view plots
// each member as its own series, so members may name *different* tables across
// databases (e.g. clicks vs guesses vs events) — not just a shared name.
type ComparisonMember struct {
	SourceName   string `json:"source_name"`
	DatabaseName string `json:"database_name"`
	SchemaName   string `json:"schema_name"`
	TableName    string `json:"table_name"`
}

// ComparisonView is a saved set of members to chart together.
type ComparisonView struct {
	ID        int64              `json:"id"`
	Name      string             `json:"name"`
	Members   []ComparisonMember `json:"members"`
	CreatedAt time.Time          `json:"created_at"`
}

// ListComparisons returns all saved comparison views, newest first.
func (s *Store) ListComparisons(ctx context.Context) ([]ComparisonView, error) {
	rows, err := s.pool.Query(ctx,
		`select id, name, members, created_at from comparison_views order by created_at desc, id desc`)
	if err != nil {
		return nil, fmt.Errorf("list comparisons: %w", err)
	}
	defer rows.Close()

	out := []ComparisonView{}
	for rows.Next() {
		var v ComparisonView
		var members []byte
		if err := rows.Scan(&v.ID, &v.Name, &members, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan comparison: %w", err)
		}
		if err := json.Unmarshal(members, &v.Members); err != nil {
			return nil, fmt.Errorf("decode comparison members: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// CreateComparison saves a new view and returns it with its assigned id.
func (s *Store) CreateComparison(ctx context.Context, name string, members []ComparisonMember) (ComparisonView, error) {
	raw, err := json.Marshal(members)
	if err != nil {
		return ComparisonView{}, fmt.Errorf("encode comparison members: %w", err)
	}
	var v ComparisonView
	err = s.pool.QueryRow(ctx,
		`insert into comparison_views (name, members) values ($1, $2)
		 returning id, name, members, created_at`,
		name, raw,
	).Scan(&v.ID, &v.Name, &raw, &v.CreatedAt)
	if err != nil {
		return ComparisonView{}, fmt.Errorf("create comparison: %w", err)
	}
	if err := json.Unmarshal(raw, &v.Members); err != nil {
		return ComparisonView{}, fmt.Errorf("decode comparison members: %w", err)
	}
	return v, nil
}

// DeleteComparison removes a saved view. Returns true if a row was deleted.
func (s *Store) DeleteComparison(ctx context.Context, id int64) (bool, error) {
	tag, err := s.pool.Exec(ctx, `delete from comparison_views where id = $1`, id)
	if err != nil {
		return false, fmt.Errorf("delete comparison: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}
