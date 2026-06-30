// Package model holds types shared across the collector, store, and API.
package model

import "time"

// TableRowCount is a single observed table count, before it is stamped with a
// run-wide captured_at and the owning source's identity.
type TableRowCount struct {
	SchemaName string `json:"schema_name"`
	TableName  string `json:"table_name"`
	RowCount   int64  `json:"row_count"`
}

// Snapshot is a fully-qualified row ready to be written to table_row_counts.
type Snapshot struct {
	CapturedAt     time.Time `json:"captured_at"`
	ProjectName    string    `json:"project_name"`
	SourceName     string    `json:"source_name"`
	DatabaseName   string    `json:"database_name"`
	SchemaName     string    `json:"schema_name"`
	TableName      string    `json:"table_name"`
	RowCount       int64     `json:"row_count"`
	RowCountSource string    `json:"row_count_source"`
}
