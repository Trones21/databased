// Package source connects to a single source Postgres database and reads its
// table-level row counts.
package source

import (
	"context"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5"

	"github.com/databased/databased/internal/config"
	"github.com/databased/databased/internal/model"
	"github.com/databased/databased/internal/secrets"
)

// directStatsQuery reads estimated live-row counts straight from the planner
// statistics. Cheap, no DDL, approximate.
const directStatsQuery = `
select
    schemaname as schema_name,
    relname    as table_name,
    n_live_tup::bigint as row_count
from pg_stat_user_tables
where schemaname not in ('pg_catalog', 'information_schema')
order by schemaname, relname;`

// installedFunctionQuery calls the least-privilege function created by
// examples/source-function-postgres.sql.
const installedFunctionQuery = `select schema_name, table_name, row_count
from internal_metrics.get_table_row_counts();`

// dsn builds a connection string for a source using resolved credentials.
// Built via net/url so credentials are percent-encoded — passwords may contain
// URL-significant characters like "/", "@", ":" (common in generated secrets)
// without breaking connection-string parsing.
func dsn(src config.Source, creds secrets.Credentials) string {
	q := url.Values{}
	q.Set("sslmode", src.SSLMode)
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(creds.Username, creds.Password),
		Host:     fmt.Sprintf("%s:%d", src.Host, src.Port),
		Path:     "/" + src.DatabaseName,
		RawQuery: q.Encode(),
	}
	return u.String()
}

// queryFor returns the read query for a source's collection mode.
func queryFor(mode string) (string, error) {
	switch mode {
	case config.ModeDirectStats:
		return directStatsQuery, nil
	case config.ModeInstalledFunction:
		return installedFunctionQuery, nil
	default:
		return "", fmt.Errorf("unknown collection_mode %q", mode)
	}
}

// Collect connects to the source, runs its mode's query, and returns the raw
// per-table counts. Both supported modes produce estimated counts.
func Collect(ctx context.Context, src config.Source, creds secrets.Credentials) ([]model.TableRowCount, error) {
	query, err := queryFor(src.CollectionMode)
	if err != nil {
		return nil, err
	}

	conn, err := pgx.Connect(ctx, dsn(src, creds))
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	defer conn.Close(ctx)

	rows, err := conn.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	var counts []model.TableRowCount
	for rows.Next() {
		var c model.TableRowCount
		if err := rows.Scan(&c.SchemaName, &c.TableName, &c.RowCount); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		counts = append(counts, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}
	return counts, nil
}
