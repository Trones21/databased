-- Per-run audit trail. Optional but useful: lets the dashboard show when the
-- last collection ran and which sources failed.
create table if not exists collection_runs (
    id                bigserial   primary key,
    started_at        timestamptz not null default now(),
    finished_at       timestamptz null,
    status            text        not null,           -- running | succeeded | partial | failed
    sources_attempted int         not null default 0,
    sources_succeeded int         not null default 0,
    sources_failed    int         not null default 0,
    error_message     text        null
);

-- Per-source outcome within a run.
create table if not exists collection_source_runs (
    id                bigserial   primary key,
    collection_run_id bigint      not null references collection_runs(id) on delete cascade,
    project_name      text        not null,
    source_name       text        not null,
    started_at        timestamptz not null default now(),
    finished_at       timestamptz null,
    status            text        not null,           -- succeeded | failed
    tables_collected  int         not null default 0,
    error_message     text        null
);

create index if not exists idx_collection_source_runs_run
    on collection_source_runs (collection_run_id);
