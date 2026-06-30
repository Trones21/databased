// Package collector orchestrates a single collection run across all sources.
package collector

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/databased/databased/internal/config"
	"github.com/databased/databased/internal/model"
	"github.com/databased/databased/internal/secrets"
	"github.com/databased/databased/internal/source"
	"github.com/databased/databased/internal/store"
)

// rowCountSourceFor maps a collection mode to the row_count_source label stored
// alongside each snapshot. Both current modes produce estimates.
func rowCountSourceFor(mode string) string {
	switch mode {
	case config.ModeInstalledFunction:
		return "estimated"
	default:
		return "estimated"
	}
}

// Result summarizes a run.
type Result struct {
	Attempted int
	Succeeded int
	Failed    int
}

// Run collects from every source and writes snapshots. One source failing does
// not abort the run; failures are logged and recorded, then the run continues.
// A run-wide captured_at is shared by every snapshot in the run.
func Run(ctx context.Context, st *store.Store, resolver secrets.Resolver, sources []config.Source, log *slog.Logger) (Result, error) {
	capturedAt := time.Now().UTC()

	runID, err := st.StartRun(ctx)
	if err != nil {
		// Audit tables are optional; log and keep going without a run id.
		log.Warn("could not start run record (continuing)", "error", err)
	}

	var res Result
	res.Attempted = len(sources)

	for _, src := range sources {
		l := log.With("project", src.ProjectName, "source", src.SourceName)
		tables, err := collectOne(ctx, st, resolver, src, capturedAt, l)
		if err != nil {
			res.Failed++
			l.Error("source failed", "error", err)
			if runID != 0 {
				_ = st.RecordSourceRun(ctx, runID, src.ProjectName, src.SourceName, "failed", 0, err.Error())
			}
			continue
		}
		res.Succeeded++
		l.Info("source collected", "tables", tables)
		if runID != 0 {
			_ = st.RecordSourceRun(ctx, runID, src.ProjectName, src.SourceName, "succeeded", tables, "")
		}
	}

	status := "succeeded"
	switch {
	case res.Failed == res.Attempted:
		status = "failed"
	case res.Failed > 0:
		status = "partial"
	}
	if runID != 0 {
		if err := st.FinishRun(ctx, runID, status, res.Attempted, res.Succeeded, res.Failed, ""); err != nil {
			log.Warn("could not finish run record", "error", err)
		}
	}

	log.Info("run complete", "status", status, "attempted", res.Attempted, "succeeded", res.Succeeded, "failed", res.Failed)
	if res.Failed == res.Attempted && res.Attempted > 0 {
		return res, fmt.Errorf("all %d sources failed", res.Attempted)
	}
	return res, nil
}

// collectOne resolves credentials, reads counts, and writes snapshots for a
// single source. Returns the number of tables collected.
func collectOne(ctx context.Context, st *store.Store, resolver secrets.Resolver, src config.Source, capturedAt time.Time, log *slog.Logger) (int, error) {
	creds, err := resolver.Resolve(ctx, src)
	if err != nil {
		return 0, fmt.Errorf("resolve credentials: %w", err)
	}

	counts, err := source.Collect(ctx, src, creds)
	if err != nil {
		return 0, fmt.Errorf("collect: %w", err)
	}

	rcSource := rowCountSourceFor(src.CollectionMode)
	snaps := make([]model.Snapshot, 0, len(counts))
	for _, c := range counts {
		snaps = append(snaps, model.Snapshot{
			CapturedAt:     capturedAt,
			ProjectName:    src.ProjectName,
			SourceName:     src.SourceName,
			DatabaseName:   src.DatabaseName,
			SchemaName:     c.SchemaName,
			TableName:      c.TableName,
			RowCount:       c.RowCount,
			RowCountSource: rcSource,
		})
	}

	if err := st.InsertSnapshots(ctx, snaps); err != nil {
		return 0, fmt.Errorf("write snapshots: %w", err)
	}
	return len(snaps), nil
}
