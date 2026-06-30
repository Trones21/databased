-- User-defined cross-database comparison views. Each view names a set of table
-- "members" to chart together, so the same logical table (e.g. users) can be
-- compared across databases — or different tables can be lined up side by side.
--
-- members is a JSON array of objects:
--   [{"source_name":..,"database_name":..,"schema_name":..,"table_name":..}, ...]
-- Each element points at one table in one source; the dashboard plots each as a
-- series on a single chart. Snapshot data still lives in table_row_counts — this
-- table only stores the saved selection.
create table if not exists comparison_views (
    id         bigserial   primary key,
    name       text        not null,
    members    jsonb       not null,
    created_at timestamptz not null default now()
);
