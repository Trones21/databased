package store

import (
	"context"
	"fmt"
	"time"
)

// RowCountRow is one flat snapshot row returned by the API.
type RowCountRow struct {
	CapturedAt     time.Time `json:"captured_at"`
	ProjectName    string    `json:"project_name"`
	SourceName     string    `json:"source_name"`
	DatabaseName   string    `json:"database_name"`
	SchemaName     string    `json:"schema_name"`
	TableName      string    `json:"table_name"`
	RowCount       int64     `json:"row_count"`
	RowCountSource string    `json:"row_count_source"`
}

// Project groups a project with its source names.
type Project struct {
	ProjectName string   `json:"project_name"`
	Sources     []string `json:"sources"`
}

// ListProjects returns distinct projects and their source names.
func (s *Store) ListProjects(ctx context.Context) ([]Project, error) {
	rows, err := s.pool.Query(ctx, `
select project_name, array_agg(distinct source_name order by source_name)
from table_row_counts
group by project_name
order by project_name`)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()

	var out []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ProjectName, &p.Sources); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RowCounts returns flat snapshot rows within the given window, optionally
// filtered to a single project. since is an absolute lower bound on captured_at.
func (s *Store) RowCounts(ctx context.Context, since time.Time, project string) ([]RowCountRow, error) {
	query := `
select captured_at, project_name, source_name, database_name,
       schema_name, table_name, row_count, row_count_source
from table_row_counts
where captured_at >= $1
  and ($2 = '' or project_name = $2)
order by project_name, source_name, schema_name, table_name, captured_at`

	rows, err := s.pool.Query(ctx, query, since, project)
	if err != nil {
		return nil, fmt.Errorf("row counts: %w", err)
	}
	defer rows.Close()

	var out []RowCountRow
	for rows.Next() {
		var r RowCountRow
		if err := rows.Scan(
			&r.CapturedAt, &r.ProjectName, &r.SourceName, &r.DatabaseName,
			&r.SchemaName, &r.TableName, &r.RowCount, &r.RowCountSource,
		); err != nil {
			return nil, fmt.Errorf("scan row count: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SummaryRow is a per-table summary with derived growth deltas.
type SummaryRow struct {
	ProjectName  string `json:"project_name"`
	SourceName   string `json:"source_name"`
	DatabaseName string `json:"database_name"`
	SchemaName   string `json:"schema_name"`
	TableName    string `json:"table_name"`
	LatestCount  int64  `json:"latest_row_count"`
	Delta24h     *int64 `json:"delta_24h"`
	Delta7d      *int64 `json:"delta_7d"`
	Delta30d     *int64 `json:"delta_30d"`
}

// Summary computes, per table, the latest count and deltas vs the earliest
// snapshot at/after each lookback horizon. Deltas are null when there is no
// snapshot old enough to compare against.
func (s *Store) Summary(ctx context.Context, now time.Time) ([]SummaryRow, error) {
	// For each table we pick the latest row, then the earliest row at-or-after
	// (now - horizon) to use as the baseline for that horizon's delta.
	query := `
with latest as (
    select distinct on (source_name, database_name, schema_name, table_name)
        project_name, source_name, database_name, schema_name, table_name,
        row_count as latest_count
    from table_row_counts
    order by source_name, database_name, schema_name, table_name, captured_at desc
),
baseline as (
    select distinct on (source_name, database_name, schema_name, table_name, horizon)
        source_name, database_name, schema_name, table_name, horizon, row_count
    from (
        select t.*, h.horizon
        from table_row_counts t
        cross join (values ('24h', interval '24 hours'),
                           ('7d',  interval '7 days'),
                           ('30d', interval '30 days')) as h(horizon, span)
        where t.captured_at >= $1::timestamptz - h.span
    ) x
    order by source_name, database_name, schema_name, table_name, horizon, captured_at asc
)
select
    l.project_name, l.source_name, l.database_name, l.schema_name, l.table_name,
    l.latest_count,
    l.latest_count - b24.row_count as delta_24h,
    l.latest_count - b7.row_count  as delta_7d,
    l.latest_count - b30.row_count as delta_30d
from latest l
left join baseline b24 on (b24.source_name, b24.database_name, b24.schema_name, b24.table_name, b24.horizon)
    = (l.source_name, l.database_name, l.schema_name, l.table_name, '24h')
left join baseline b7 on (b7.source_name, b7.database_name, b7.schema_name, b7.table_name, b7.horizon)
    = (l.source_name, l.database_name, l.schema_name, l.table_name, '7d')
left join baseline b30 on (b30.source_name, b30.database_name, b30.schema_name, b30.table_name, b30.horizon)
    = (l.source_name, l.database_name, l.schema_name, l.table_name, '30d')
order by l.project_name, l.source_name, l.schema_name, l.table_name`

	rows, err := s.pool.Query(ctx, query, now)
	if err != nil {
		return nil, fmt.Errorf("summary: %w", err)
	}
	defer rows.Close()

	var out []SummaryRow
	for rows.Next() {
		var r SummaryRow
		if err := rows.Scan(
			&r.ProjectName, &r.SourceName, &r.DatabaseName, &r.SchemaName, &r.TableName,
			&r.LatestCount, &r.Delta24h, &r.Delta7d, &r.Delta30d,
		); err != nil {
			return nil, fmt.Errorf("scan summary: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
