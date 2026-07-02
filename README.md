# Databased

Databased is an open-source dashboard for tracking database-backed usage signals across all your projects.

Frontend analytics tell you what users do in the browser. Request logs tell you what hits your servers. Auth providers tell you who signed up. Databased gives you another angle: the database**s** perspective.

Connect your databases, collect simple time-series metrics, and see which projects are growing, quiet, or unexpectedly active.

The first version focuses on **table row counts over time**. Each configured database is queried on a schedule, and the results are stored in a central metrics database. The dashboard then shows project-by-project charts so you can quickly compare growth across apps, side projects, SaaS products, experiments, and internal tools.

---

## How it works

```
Many source Postgres databases
        │  scheduled Go collector (CLI / cron / Docker / Lambda)
        ▼
Central Databased metrics database (append-only snapshots)
        │  Go API
        ▼
Vue dashboard (charts grouped by project)
```

- **Append-only snapshots** are the source of truth. Each run inserts a new row per table; nothing is updated or deleted. Deltas are derived on read.
- **Estimated counts by default** (`pg_stat_user_tables.n_live_tup`) — cheap, no `count(*)`, good enough for trend lines.
- **Many unrelated databases**, config-driven. They don't need to know about each other.

## Repository layout

```
cmd/
  collector/        CLI entrypoint — one collection pass, then exit
  api/              dashboard read API
  lambda/           AWS Lambda entrypoint (same collector core)
internal/
  config/           source config loading + validation
  secrets/          credential resolution (AWS Secrets Manager / inline)
  source/           connect to a source DB, read row counts
  store/            central DB: write snapshots, read time series
  collector/        per-run orchestration (continue-on-failure)
  api/              HTTP handlers + Clerk auth
migrations/         central DB schema
web/                Vue 3 + ECharts dashboard
deploy/
  lambda/           build the Lambda zip
  terraform/aws/    EventBridge + Lambda + IAM (bring-your-own-DB)
docker/             seed data for the 4 sample source DBs + central demo history
examples/           example configs + the installed-function SQL
```

## Quick start (local, no AWS, no auth)

```bash
docker compose up --build
# open http://localhost:5173
```

This launches the central metrics DB, four seeded sample source databases
("Apres Apply", "Frame by Frame Social", "Talktopus", and "Insights Mesh" — the
last two modeled on real app schemas, Talktopus spanning `public` + `marketing`
schemas), the API, the dashboard, and the collector looping every 60s. The
dashboard comes up pre-populated with ~45 days of history (see
[docker/central-seed.sql](docker/central-seed.sql)).

Hitting an error? See [docs/troubleshooting-local.md](docs/troubleshooting-local.md)
(port conflicts, stale data, Docker not running).

## Deploying to your own databases (overview)

The quick start runs everything in Docker with sample data. To point Databased at
databases you actually run, it helps to see the whole shape first:

```
your source DBs ──(read-only role)──▶ collector ──▶ central metrics DB ──▶ API ──▶ dashboard
 (bring your own)   reads row counts   (scheduled)   (Postgres you run)    (you host these)
```

The **collector** is a short-lived program that reads a list of your databases,
connects to each with a **read-only** login, writes row-count snapshots to a
**central** Postgres database, and exits — on a schedule. The **API + dashboard**
read that central DB. You bring the databases; the Terraform module deploys
**only the collector** (as an AWS Lambda). The central DB and the API/dashboard
are yours to host (or just run the collector from cron/a container).

The basic steps:

1. Stand up a **central Postgres** DB and apply `migrations/`.
2. Create a **read-only role** on each source DB — [docs/reader-roles.md](docs/reader-roles.md).
3. Put the reader logins + central DB URL in **secrets** (env / `pass` / AWS —
   never in the repo) — [docs/secrets.md](docs/secrets.md).
4. Write your **sources config** (which databases to track).
5. **Validate** it: `databased-collector -validate -config your-sources.json`.
6. Optionally **dry-run locally** against the real DBs to confirm credentials.
7. **Deploy the collector** (Terraform → Lambda), then the **API + dashboard**.
8. Choose an **auth** mode (none for testing / Clerk / a proxy) — [docs/auth-setup.md](docs/auth-setup.md).

Full walkthrough, assuming no Terraform/AWS/Clerk experience:
**[docs/production-deploy.md](docs/production-deploy.md)**.

## Running the collector yourself

The collector reads a JSON list of sources and writes snapshots to the central DB.

```bash
# copy an example, fill in your sources, and keep it wherever you like —
# -config takes any path, so your real config can live outside the repo.
cp examples/config.aws.example.json ~/databased/sources.json
export CENTRAL_DB_URL='postgres://user:pass@host:5432/databased?sslmode=require'
go run ./cmd/collector -config ~/databased/sources.json
```

It runs once and exits — schedule it with whatever you already use (cron, a
container, an ECS scheduled task, a GitHub Action, or AWS Lambda).

### Source config

```json
[
  {
    "project_name": "Apres Apply",
    "source_name": "apres_apply_prod",
    "database_name": "apres_apply_prod",
    "host": "example-rds-hostname",
    "port": 5432,
    "secret_id": "databased/sources/apres_apply_prod",
    "engine": "postgres",
    "collection_mode": "direct_stats"
  }
]
```

Credentials resolve from `secret_id` (AWS Secrets Manager, a `{"username","password"}`
JSON secret) or from inline `username`/`password` (local dev only).

### Collection modes

| Mode | DDL on source? | How |
| --- | --- | --- |
| `direct_stats` (default) | none | reads `pg_stat_user_tables` directly |
| `installed_function` | one function | calls `internal_metrics.get_table_row_counts()` — least privilege, see [examples/source-function-postgres.sql](examples/source-function-postgres.sql) |

Both produce estimated counts (`row_count_source = "estimated"`). Exact counts are a planned opt-in.

## Dashboard

Two tabs:

- **By database** — each project's tables over time, as cumulative totals or
  new-per-day.
- **Compare** — line up tables *across* databases on one chart. Tables sharing a
  name across two or more databases (e.g. `users`) are detected automatically;
  you can also build and save your own, picking specific tables that may have
  **different names** in each database (e.g. `clicks` vs `analytics_events` vs
  `events`). Saved views live in the central DB (`comparison_views`).

## API

| Endpoint | Description |
| --- | --- |
| `GET /api/projects` | distinct projects and their sources |
| `GET /api/row-counts?range=30d` | flat snapshot rows (`range` = `24h`/`7d`/`30d`/`all`) |
| `GET /api/row-counts?project=Apres%20Apply&range=7d` | filtered to one project |
| `GET /api/summary` | per-table latest count + 24h/7d/30d deltas |
| `GET /api/comparisons` | saved cross-database comparison views |
| `POST /api/comparisons` | save a view (`{name, members:[{source_name,database_name,schema_name,table_name}, …]}`) |
| `DELETE /api/comparisons/{id}` | delete a saved view |
| `GET /api/health` | liveness |

```bash
export CENTRAL_DB_URL='postgres://...'
go run ./cmd/api   # listens on :8080
```

## Auth

The dashboard is private, and auth is enforced **independently** by both the API
and the frontend. It's **off unless you turn it on** — with no Clerk key the API
runs open (dev only). Three paths — no-auth for testing, Clerk, or a proxy — with
full Clerk-from-scratch setup are in **[docs/auth-setup.md](docs/auth-setup.md)**.

Quick reference (Clerk): API `CLERK_JWKS_URL` + optional `ALLOWED_EMAILS` /
`CLERK_EMAIL_CLAIM`; frontend `VITE_CLERK_PUBLISHABLE_KEY`.

## Deployment

**Start here: [docs/production-deploy.md](docs/production-deploy.md)** — a
step-by-step walkthrough that assumes no Terraform / AWS / Clerk experience. See
also the [overview above](#deploying-to-your-own-databases-overview).

Two things worth knowing going in:

- Each source database needs a **read-only role** for the collector to log in as.
  It's not a build step or a hard dependency — it just has to exist, and its
  password has to match what you give the app. Exact `psql` commands:
  [docs/reader-roles.md](docs/reader-roles.md).
- Auth is **off unless you turn it on** (no Clerk key = open API), so you can
  deploy and verify the pipeline first, then lock it down:
  [docs/auth-setup.md](docs/auth-setup.md).

### AWS: scheduled Lambda (recommended)

The collector is bursty and short-lived, so a scheduled Lambda fits — no
always-on instance. The Terraform module provisions **EventBridge + Lambda +
IAM only** and points at databases you already run (bring-your-own-DB).

```bash
./deploy/lambda/build.sh                 # builds deploy/lambda/collector.zip
cd deploy/terraform/aws
cp terraform.example.tfvars terraform.tfvars   # fill in DB + secret ARNs
terraform init && terraform apply
```

The same Go binary is the portable core. If you're on GCP or Azure, schedule
that binary with Cloud Scheduler + Cloud Functions or Azure Functions; only the
IaC wrapper changes.

Deployment issues (Lambda can't reach the DB, secret access denied, build/arch
errors)? See [docs/troubleshooting-cloud.md](docs/troubleshooting-cloud.md).

### Other options

Cron, a Docker container, an ECS scheduled task, or a GitHub Action all work —
the collector just needs `CENTRAL_DB_URL` and a sources config, then runs once.

## Database schema

See [migrations/](migrations/). The core table is append-only:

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
    primary key (captured_at, source_name, database_name, schema_name, table_name)
);
```

## Roadmap

Custom SQL metrics · exact-count opt-in · multi-engine (MySQL/SQLite/SQL Server) ·
schema drift · data-quality checks · growth alerts · public demo mode.

See [spec.md](spec.md) for the full design.
