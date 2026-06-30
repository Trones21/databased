-- Central metrics table: append-only row-count snapshots from all sources.
-- One row per (run, table). Never UPDATE or DELETE; each run INSERTs fresh rows.
create table if not exists table_row_counts (
    captured_at      timestamptz not null,
    project_name     text        not null,
    source_name      text        not null,
    database_name    text        not null,
    schema_name      text        not null,
    table_name       text        not null,
    row_count        bigint      not null,
    row_count_source text        not null default 'estimated',

    primary key (
        captured_at,
        source_name,
        database_name,
        schema_name,
        table_name
    )
);

-- Fast lookups for the project dashboard view.
create index if not exists idx_table_row_counts_project_time
    on table_row_counts (project_name, captured_at);

-- Fast lookups for a single table's time series.
create index if not exists idx_table_row_counts_table_time
    on table_row_counts (
        source_name,
        database_name,
        schema_name,
        table_name,
        captured_at
    );
