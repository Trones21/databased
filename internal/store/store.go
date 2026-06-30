// Package store talks to the central metrics database: it writes snapshots and
// run audit rows (collector), and reads time series (API).
package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/databased/databased/internal/model"
)

// Store is a pooled connection to the central metrics database.
type Store struct {
	pool *pgxpool.Pool
}

// Open creates a pooled connection from a postgres URL.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("open central db: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping central db: %w", err)
	}
	return &Store{pool: pool}, nil
}

// Close releases the pool.
func (s *Store) Close() { s.pool.Close() }

// InsertSnapshots writes a batch of snapshots in one transaction. Conflicts on
// the natural primary key are ignored so a retried run is idempotent.
func (s *Store) InsertSnapshots(ctx context.Context, snaps []model.Snapshot) error {
	if len(snaps) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, sn := range snaps {
		batch.Queue(`
insert into table_row_counts (
    captured_at, project_name, source_name, database_name,
    schema_name, table_name, row_count, row_count_source
) values ($1,$2,$3,$4,$5,$6,$7,$8)
on conflict (captured_at, source_name, database_name, schema_name, table_name)
do nothing`,
			sn.CapturedAt, sn.ProjectName, sn.SourceName, sn.DatabaseName,
			sn.SchemaName, sn.TableName, sn.RowCount, sn.RowCountSource,
		)
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range snaps {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("insert snapshot: %w", err)
		}
	}
	return nil
}

// StartRun inserts a collection_runs row in "running" state and returns its id.
func (s *Store) StartRun(ctx context.Context) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx,
		`insert into collection_runs (status) values ('running') returning id`,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("start run: %w", err)
	}
	return id, nil
}

// FinishRun marks a run complete with aggregate counts.
func (s *Store) FinishRun(ctx context.Context, runID int64, status string, attempted, succeeded, failed int, errMsg string) error {
	var msg *string
	if errMsg != "" {
		msg = &errMsg
	}
	_, err := s.pool.Exec(ctx, `
update collection_runs
set finished_at = now(), status = $2,
    sources_attempted = $3, sources_succeeded = $4, sources_failed = $5,
    error_message = $6
where id = $1`,
		runID, status, attempted, succeeded, failed, msg)
	if err != nil {
		return fmt.Errorf("finish run: %w", err)
	}
	return nil
}

// RecordSourceRun inserts a per-source outcome row for a run.
func (s *Store) RecordSourceRun(ctx context.Context, runID int64, project, source, status string, tables int, errMsg string) error {
	var msg *string
	if errMsg != "" {
		msg = &errMsg
	}
	_, err := s.pool.Exec(ctx, `
insert into collection_source_runs (
    collection_run_id, project_name, source_name, finished_at, status, tables_collected, error_message
) values ($1,$2,$3,now(),$4,$5,$6)`,
		runID, project, source, status, tables, msg)
	if err != nil {
		return fmt.Errorf("record source run: %w", err)
	}
	return nil
}
