# Databased — Build Spec

## Concept

**Databased** is an open-source, database-backed telemetry dashboard for tracking usage and growth signals across many projects.

The idea is simple: one person might now have 5, 10, or 30 small SaaS products, internal tools, experiments, side projects, or client apps. Each app may have its own database, auth provider, admin panel, frontend analytics, and logs. Checking each project individually does not scale.

Databased provides one centralized dashboard that shows database-derived usage signals across all projects.

Frontend analytics tell you what users do in the browser. Request logs tell you what hits your servers. Auth providers tell you who signed up. Databased gives another angle: **the database’s perspective**.

The initial MVP should focus on **table row counts over time**.

Example questions Databased should help answer:

```text
Which projects are growing?
Which tables are growing?
Which app has the most users?
Which app has the most events/clicks/applications/orders?
Which side project is quietly starting to take off?
Which projects look dead?
How do user counts compare across all my apps?
```

## Name

Project name:

```text
Databased
```

Repo name:

```text
databased
```

Suggested one-liner:

```text
Database-backed telemetry for all your projects.
```

Alternative tagline:

```text
See which of your projects are alive, directly from the database.
```

## Core MVP

The MVP should collect row-count snapshots from multiple Postgres databases and show them in a frontend dashboard.

The system should support many unrelated source databases. These databases do not need to know about each other. They may belong to completely different apps/projects. The only requirement is that Databased can connect and query metadata or a controlled function/view.

Initial source database type:

```text
Postgres / AWS RDS Postgres
```

Future source databases can be added later.

## Architecture

Recommended initial architecture:

```text
Many source Postgres databases
        |
        | scheduled Go collector
        v
central Databased metrics database
        |
        | API/backend
        v
frontend dashboard
```

The collector should be written in **Go**.

The frontend should be part of the repo.

The system can be deployed in different ways, but a natural AWS deployment is:

```text
EventBridge schedule
        |
        v
Go Lambda collector
        |
        v
Central RDS Postgres metrics database
        |
        v
Backend/API + frontend
```

The MVP does not need to be AWS-only, though. Keep the architecture flexible enough that the collector could also run as:

```text
cron job
Docker container
ECS scheduled task
local CLI
GitHub Action
```

## Main Components

### 1. Collector

A Go service/CLI/Lambda that:

1. Loads configured source database targets.
2. Connects to each source database.
3. Collects table-level row counts.
4. Writes snapshots into the central metrics database.
5. Logs success/failure per source.

The collector should be config-driven.

Example source config:

```json
[
  {
    "project_name": "Apres Apply",
    "source_name": "apres_apply_prod",
    "database_name": "apres_apply_prod",
    "host": "example-rds-hostname",
    "port": 5432,
    "secret_id": "aws-secrets-manager-secret-id",
    "engine": "postgres",
    "collection_mode": "direct_stats"
  },
  {
    "project_name": "Frame by Frame Social",
    "source_name": "fxf_prod",
    "database_name": "fxf_prod",
    "host": "example-rds-hostname",
    "port": 5432,
    "secret_id": "aws-secrets-manager-secret-id",
    "engine": "postgres",
    "collection_mode": "direct_stats"
  }
]
```

Config fields:

```text
project_name      Human-friendly project grouping name.
source_name       Stable identifier for this database source.
database_name     Actual source database name.
host              Source database host.
port              Source database port.
secret_id         Secret reference for credentials.
engine            Initially "postgres".
collection_mode   How metrics are collected from this source.
```

The collector should use one shared `captured_at` timestamp per run, so all tables collected from a database in a run share the same timestamp.

### 2. Central Metrics Database

A central Postgres database/table stores all snapshots from all projects/databases.

Initial schema:

```sql
create table table_row_counts (
    captured_at timestamptz not null,
    project_name text not null,
    source_name text not null,
    database_name text not null,
    schema_name text not null,
    table_name text not null,
    row_count bigint not null,
    row_count_source text not null default 'estimated',

    primary key (
        captured_at,
        source_name,
        database_name,
        schema_name,
        table_name
    )
);

create index idx_table_row_counts_project_time
on table_row_counts (project_name, captured_at);

create index idx_table_row_counts_table_time
on table_row_counts (
    source_name,
    database_name,
    schema_name,
    table_name,
    captured_at
);
```

Field meanings:

```text
captured_at       Time this snapshot was collected.
project_name      Human-friendly grouping, e.g. "Apres Apply".
source_name       Stable configured source identifier, e.g. "apres_apply_prod".
database_name     Actual source database name.
schema_name       Schema name, e.g. "public".
table_name        Table name.
row_count         Estimated or exact row count.
row_count_source  "estimated", "exact", "custom", etc.
```

The table should be **append-only**.

Do not update previous rows. Do not store only deltas. Each collection run should insert a new row for each observed table.

This is the correct source of truth for time-series charts.

Example data:

```text
2026-06-29 00:00 | Apres Apply | apres_apply_prod | public | users        | 100
2026-06-29 00:00 | Apres Apply | apres_apply_prod | public | applications | 250
2026-06-29 01:00 | Apres Apply | apres_apply_prod | public | users        | 104
2026-06-29 01:00 | Apres Apply | apres_apply_prod | public | applications | 263
2026-06-29 02:00 | Apres Apply | apres_apply_prod | public | users        | 109
2026-06-29 02:00 | Apres Apply | apres_apply_prod | public | applications | 280
```

### 3. API / Backend

The backend should expose endpoints for the frontend.

Initial endpoints:

```text
GET /api/projects
GET /api/row-counts?range=30d
GET /api/row-counts?project=Apres%20Apply&range=30d
GET /api/summary?range=30d
```

Simple MVP endpoint can return flat data:

```sql
select
    captured_at,
    project_name,
    source_name,
    database_name,
    schema_name,
    table_name,
    row_count,
    row_count_source
from table_row_counts
where captured_at >= now() - interval '30 days'
order by project_name, source_name, schema_name, table_name, captured_at;
```

The frontend can group rows by project and table.

Potential response shape:

```json
[
  {
    "captured_at": "2026-06-29T00:00:00Z",
    "project_name": "Apres Apply",
    "source_name": "apres_apply_prod",
    "database_name": "apres_apply_prod",
    "schema_name": "public",
    "table_name": "users",
    "row_count": 100,
    "row_count_source": "estimated"
  }
]
```

Derived metrics can be calculated in the backend or frontend:

```text
latest_row_count
previous_row_count
delta_since_previous
delta_24h
delta_7d
delta_30d
percent_growth_24h
percent_growth_7d
percent_growth_30d
```

Optional SQL view for deltas:

```sql
create view table_row_count_deltas as
select
    curr.project_name,
    curr.source_name,
    curr.database_name,
    curr.schema_name,
    curr.table_name,
    curr.captured_at,
    curr.row_count,
    curr.row_count - lag(curr.row_count) over (
        partition by curr.source_name, curr.database_name, curr.schema_name, curr.table_name
        order by curr.captured_at
    ) as delta_since_previous
from table_row_counts curr;
```

### 4. Frontend Dashboard

The frontend should be part of the repo.

The dashboard should show all projects at a glance.

Primary UI:

```text
Databased Dashboard

Filters:
- time range: 24h / 7d / 30d / all
- project
- source database
- table/search

Project: Apres Apply
  line chart:
    public.users
    public.applications
    public.companies
    public.redirects
    public.clicks

  summary table:
    table name
    latest row count
    delta since previous
    24h delta
    7d delta
    30d delta

Project: Frame by Frame Social
  line chart:
    public.users
    public.films
    public.scenes
    public.captures
    public.guesses

  summary table:
    table name
    latest row count
    delta since previous
    24h delta
    7d delta
    30d delta
```

Each project should get its own section. The user should be able to scroll from one project to the next.

The main chart behavior:

```text
x-axis: captured_at
y-axis: row_count
line series: source_name.schema_name.table_name
```

For example:

```text
apres_apply_prod.public.users
apres_apply_prod.public.applications
fxf_prod.public.users
fxf_prod.public.captures
```

Charting library is flexible.

Good options:

```text
ECharts
Chart.js
Recharts if React
```

If using Vue/Quasar, ECharts is a good fit.

The frontend should support at least:

```text
time range selector
project grouping
line charts
latest counts
growth deltas
mobile-friendly display
```

The user wants to be able to open the dashboard on a phone and quickly see what is happening across projects.

### 5. Auth

The dashboard is internal/private.

Preferred auth option:

```text
Clerk
```

Initial auth requirement:

```text
Restrict dashboard access to one or a small number of specific allowed users.
```

The simplest model:

```text
Use Clerk authentication.
Allow only configured email addresses or Clerk user IDs.
Reject all others.
```

Environment variable example:

```text
ALLOWED_EMAILS=me@example.com,other@example.com
```

The frontend should require login before showing dashboard data.

The backend/API should also enforce auth, not only the frontend.

## Collection Modes

Databased should support multiple ways to collect metrics from source databases.

### Mode 1: Direct Stats Query

This is the easiest mode.

The collector connects to the source database and runs a read-only stats query.

For Postgres row counts:

```sql
select
    schemaname as schema_name,
    relname as table_name,
    n_live_tup::bigint as row_count
from pg_stat_user_tables
where schemaname not in ('pg_catalog', 'information_schema')
order by schemaname, relname;
```

Benefits:

```text
No DDL required on source database.
Fast setup.
Good MVP default.
Works well for approximate table growth trends.
```

Tradeoffs:

```text
Uses approximate counts.
Depends on Postgres statistics freshness.
May require permissions depending on setup.
```

This mode should set:

```text
row_count_source = "estimated"
```

### Mode 2: Installed Function / Controlled Query Surface

This mode requires DDL on the source database.

Create a schema/function on each source database:

```sql
create schema internal_metrics;

create or replace function internal_metrics.get_table_row_counts()
returns table (
    schema_name text,
    table_name text,
    row_count bigint
)
language sql
security definer
as $$
    select
        schemaname::text,
        relname::text,
        n_live_tup::bigint
    from pg_stat_user_tables
    where schemaname not in ('pg_catalog', 'information_schema')
    order by schemaname, relname;
$$;

grant usage on schema internal_metrics to metrics_reader;
grant execute on function internal_metrics.get_table_row_counts() to metrics_reader;
```

Then the collector runs:

```sql
select * from internal_metrics.get_table_row_counts();
```

Benefits:

```text
Cleaner security boundary.
Collector only needs execute permission on a function.
Database owner controls exactly what Databased can see.
Good for least-privilege environments.
```

Tradeoffs:

```text
Requires DDL on each source database.
Slightly more setup.
```

### Mode 3: Custom Metric Query Mode

Future/near-future extension.

Instead of only collecting table row counts, allow each source to define custom SQL metrics.

Example metrics:

```sql
select count(*) from users;

select count(distinct user_id) from sessions
where created_at >= now() - interval '24 hours';

select count(*) from redirect_clicks;

select count(*) from applications
where created_at >= current_date;

select count(distinct session_id) from events
where created_at >= now() - interval '24 hours';
```

This changes the project from only row-count tracking into general database-backed portfolio telemetry.

Suggested future table:

```sql
create table metric_snapshots (
    captured_at timestamptz not null,
    project_name text not null,
    source_name text not null,
    database_name text not null,
    metric_name text not null,
    metric_value numeric not null,
    metric_unit text null,
    query_name text null,

    primary key (
        captured_at,
        source_name,
        database_name,
        metric_name
    )
);
```

Example metrics:

```text
users_total
logins_24h
sessions_24h
redirect_clicks_total
applications_total
orders_total
events_24h
distinct_users_7d
```

But do not overbuild this in the first MVP. Start with `table_row_counts`.

## Snapshot vs Incremental Storage

Use **append-only snapshots** as the source of truth.

Do not store only incremental deltas.

Reason:

```text
The dashboard is time-series-based.
Line charts need historical points.
Deltas can always be derived from snapshots.
Snapshots are easier to debug.
Snapshots preserve historical truth.
```

Incremental reporting can be added as:

```text
SQL view
materialized view
API-computed fields
frontend-computed fields
```

Example:

```text
delta_since_previous = current row_count - previous row_count
delta_24h = current row_count - row_count around 24h ago
delta_7d = current row_count - row_count around 7d ago
```

The raw table should remain append-only.

## Exact Counts vs Estimated Counts

Default to estimated counts.

Postgres estimated row counts can be collected cheaply from:

```sql
pg_stat_user_tables.n_live_tup
```

This is good enough for the main use case: trend lines and relative growth.

Do not run `count(*)` across every table by default. That can become expensive on large databases and many sources.

Later, support optional exact counts per table or per source.

Possible config:

```json
{
  "collection_mode": "direct_stats",
  "count_mode": "estimated"
}
```

Future exact count config:

```json
{
  "collection_mode": "exact_counts",
  "include_tables": ["public.users", "public.orders"]
}
```

Exact counts should be opt-in.

## Permissions

Each source database should use a low-privilege user.

Suggested user:

```text
metrics_reader
```

For direct stats query mode, try to avoid broad table read permissions.

For installed function mode, grant only:

```sql
grant usage on schema internal_metrics to metrics_reader;
grant execute on function internal_metrics.get_table_row_counts() to metrics_reader;
```

The central metrics database should have a write user for the collector and a read-only user for the API/dashboard if desired.

Example roles:

```text
databased_collector_writer
databased_api_reader
```

## Scheduling

Recommended collection frequency for MVP:

```text
hourly
```

Alternatives:

```text
every 6 hours
daily
```

Hourly is probably cheap if using estimated stats and gives better charts.

AWS deployment:

```text
EventBridge rule -> Lambda collector
```

## Error Handling

The collector should not fail the entire run because one source database fails.

Desired behavior:

```text
For each source:
  attempt collection
  log success/failure
  continue to next source
```

Consider adding a collection run table:

```sql
create table collection_runs (
    id bigserial primary key,
    started_at timestamptz not null default now(),
    finished_at timestamptz null,
    status text not null,
    sources_attempted int not null default 0,
    sources_succeeded int not null default 0,
    sources_failed int not null default 0,
    error_message text null
);
```

Optional per-source status table:

```sql
create table collection_source_runs (
    id bigserial primary key,
    collection_run_id bigint not null references collection_runs(id),
    project_name text not null,
    source_name text not null,
    started_at timestamptz not null default now(),
    finished_at timestamptz null,
    status text not null,
    error_message text null
);
```

This is useful but can be optional for MVP.

## Repo Structure

Suggested monorepo:

```text
databased/
  README.md
  docker-compose.yml
  .env.example

  collector/
    go.mod
    go.sum
    cmd/
      databased-collector/
        main.go
    internal/
      config/
      postgres/
      metrics/
      secrets/
      collector/

  api/
    go.mod
    go.sum
    cmd/
      databased-api/
        main.go
    internal/
      db/
      auth/
      handlers/

  web/
    package.json
    src/
      pages/
      components/
      charts/
      api/

  migrations/
    001_create_table_row_counts.sql
    002_create_collection_runs.sql

  examples/
    config.local.json
    source-function-postgres.sql
```

Alternative: one Go binary can expose both collector and API subcommands:

```text
databased collect
databased serve
```

This might be simpler.

## Local Development

Use Docker Compose for local development.

Services:

```text
central metrics Postgres
sample source Postgres 1
sample source Postgres 2
API/backend
frontend
```

The sample source databases should include fake tables and seed data so the dashboard works immediately.

Example sample projects:

```text
Apres Apply
Frame by Frame Social
Demo Shop
```

## README Positioning

README opening should explain the product clearly:

```text
# Databased

Databased is an open-source dashboard for tracking database-backed usage signals across all your projects.

Frontend analytics tell you what users do in the browser. Request logs tell you what hits your servers. Auth providers tell you who signed up. Databased gives you another angle: the database’s perspective.

Connect your databases, collect simple time-series metrics, and see which projects are growing, quiet, or unexpectedly active.

The first version focuses on table row counts over time. Each configured database is queried on a schedule, and the results are stored in a central metrics database. The dashboard then shows project-by-project charts so you can quickly compare growth across apps, side projects, SaaS products, experiments, and internal tools.
```

## Relationship to Prior Project

This is conceptually related to an older project called `sql-data-quality`, but it is not the same thing.

Prior project focus:

```text
database profiling
data quality
null counts
blank counts
distinct counts
completeness
uniqueness
table/column-level profiling
outputs for Tableau/PowerBI
```

Databased initial focus:

```text
multi-project telemetry
many unrelated databases
centralized time-series snapshots
row counts over time
dashboard-first
database-backed usage/growth signals
```

Future versions can borrow ideas from the data-quality project, such as:

```text
null counts
blank counts
distinct counts
column-level completeness
uniqueness
schema profiling
```

But the MVP should stay focused on row-count time series.

## MVP Implementation Plan

### Phase 1: Database schema

Create central metrics database migrations:

```text
table_row_counts
optional collection_runs
optional collection_source_runs
```

### Phase 2: Go collector

Build collector that:

```text
loads source config
connects to central metrics DB
connects to each source Postgres DB
runs estimated row-count query
inserts snapshots
logs results
continues on source failure
```

### Phase 3: API

Build API endpoint:

```text
GET /api/row-counts?range=30d
GET /api/projects
GET /api/summary?range=30d
```

Initially, `/api/row-counts` can return flat rows.

### Phase 4: Frontend

Build dashboard:

```text
login page if auth enabled
time range filter
project sections
line chart per project
summary table per project
mobile-friendly layout
```

### Phase 5: Auth

Add Clerk.

Restrict access to allowed emails/user IDs.

Auth should protect both frontend routes and API responses.

### Phase 6: Deployment docs

Document deployment options:

```text
local Docker Compose
Go collector as cron
AWS Lambda + EventBridge
API/frontend deployment
central Postgres configuration
source database permissions
```

## Important Design Principles

Keep the MVP simple.

Do:

```text
Use append-only snapshots.
Use estimated counts by default.
Use Go for collector.
Make source databases config-driven.
Make frontend part of repo.
Group charts by project.
Support many unrelated databases.
Make auth easy for a single owner.
```

Do not:

```text
Do not overbuild event analytics in MVP.
Do not require DDL on source databases for the default mode.
Do not run exact count(*) on every table by default.
Do not assume all databases belong to the same app.
Do not make users build separate admin dashboards per project.
```

## Longer-Term Ideas

After MVP:

```text
custom SQL metrics
exact count opt-in
materialized views for expensive source metrics
multi-engine support: MySQL, SQLite, SQL Server
schema drift tracking
data quality checks
null/blank/distinct counts
project health score
alerts when table growth spikes
alerts when table growth stops
mobile PWA
GitHub Actions deployment template
Terraform/AWS deployment template
public demo mode
```

## Product Summary

Databased is for builders running many small projects.

Instead of logging into every project dashboard, every auth provider, every analytics tool, and every database, Databased gives one centralized, database-backed view of project activity.

The first version answers the simplest useful question:

```text
Which tables, in which projects, are growing over time?
```

The system does this by collecting row-count snapshots from many databases and charting them in one private dashboard.
