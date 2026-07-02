# Production deploy

A step-by-step guide to running Databased against your **real** databases,
assuming no prior Terraform / AWS / Clerk experience. The guiding principle is
**fail loud**: every misconfiguration should surface as a clear, actionable
message — you should never have to guess what went wrong.

If you just want to see it work locally with the sample data, that's the
[Quick start](../README.md#quick-start-local-no-aws-no-auth) — you don't need any
of this. This page is for pointing it at databases you actually run.

---

## How it works (architecture)

```
  Your source databases                    You run these
  (bring your own)                          (this repo builds them)
 ┌─────────────────┐
 │  app_db_1        │◀───┐
 ├─────────────────┤    │   reads row-count estimates      ┌──────────────────┐
 │  app_db_2        │◀───┼── (read-only role) ──────────────│    collector     │
 ├─────────────────┤    │                                  │  runs on a       │
 │  app_db_3        │◀───┘                                  │  schedule, exits │
 └─────────────────┘                                        └────────┬─────────┘
                                                     writes snapshots │
                                                                      ▼
                                                        ┌──────────────────────┐
                                                        │  central metrics DB   │
                                                        │  (Postgres you run)   │
                                                        └───────────┬───────────┘
                                                          reads      │
                                                                     ▼
                                                ┌──────────────┐   ┌──────────────┐
                                                │  API         │──▶│  dashboard   │
                                                │ (you host)   │   │  (you host)  │
                                                └──────────────┘   └──────────────┘
```

Four moving parts:

1. **Source databases** — the databases you want to track. You don't install
   anything on them except a **read-only role** ([reader-roles.md](reader-roles.md)).
2. **Collector** (`databased-collector`) — a short-lived Go program. It reads
   your list of sources, connects to each, reads row-count estimates, writes
   them to the central DB, and exits. It runs on a schedule.
3. **Central metrics DB** — a Postgres database **you provide** (e.g. a small
   RDS instance). It stores the append-only snapshot history.
4. **API + dashboard** — the read side. **You host these** wherever you like.

**What the Terraform module does and doesn't do.** `deploy/terraform/aws`
provisions **only the collector** — an AWS Lambda on an EventBridge schedule,
plus its IAM role. It does **not** create your central database and does **not**
host the API or dashboard. Those are bring-your-own (a container, a small VM,
Fly/Render/ECS — anything that can run a Go binary and serve static files). This
keeps the module pointed at infrastructure you already own.

You can also skip Terraform entirely and run the collector from cron, a
container, or a CI job — it just needs `CENTRAL_DB_URL` and a sources config.

---

## Step by step

### 1. Stand up the central metrics DB

This is a Postgres database **you own**, where snapshots are stored. Any
Postgres 14+ works.

**a. Provision a Postgres server** (skip if you already have one). Use a managed
instance (AWS RDS, Cloud SQL, etc.) or any Postgres you run. On RDS: create a
PostgreSQL instance and note its **endpoint** (host), **master username**, and
**password**, and make sure your machine can reach it
([Network access](#network-access)).

**b. Create the `databased` database.** You can't connect to a database that
doesn't exist yet, so connect to the built-in `postgres` maintenance database
first. Replace `HOST` / `MASTER_USER` / `PASSWORD` with your own values.

Either with the `createdb` helper:

```bash
createdb -h HOST -p 5432 -U MASTER_USER databased
```

…or from inside `psql`:

```bash
psql "postgres://MASTER_USER:PASSWORD@HOST:5432/postgres?sslmode=require"
```
```sql
CREATE DATABASE databased;
\c databased      -- switch your session to the new database
```

**c. Apply the schema (the migration files).** The master credentials are used
for **setup only** (creating the database, migrations, and the app role in the
next step) — the running app will connect as a lesser user. Use an admin
connection string for these steps:

```bash
ADMIN_URL='postgres://MASTER_USER:PASSWORD@HOST:5432/databased?sslmode=require'
```

Then run all four migrations, **either** from your shell:

```bash
psql "$ADMIN_URL" -f migrations/001_create_table_row_counts.sql
psql "$ADMIN_URL" -f migrations/002_create_collection_runs.sql
psql "$ADMIN_URL" -f migrations/003_create_deltas_view.sql
psql "$ADMIN_URL" -f migrations/004_create_comparison_views.sql
```

**…or**, if you're **already at a `psql` prompt** connected to the `databased`
database, run them with `\i`:

```sql
\i migrations/001_create_table_row_counts.sql
\i migrations/002_create_collection_runs.sql
\i migrations/003_create_deltas_view.sql
\i migrations/004_create_comparison_views.sql
```

> `\i` paths are relative to the directory you launched `psql` from. Start `psql`
> from the repo root, use absolute paths, or `\cd /path/to/databased` inside psql
> first. Run `\dt` afterward — you should see `table_row_counts`,
> `collection_runs`, and friends.

**d. Create the app role the collector and API connect as.** Don't run the app
as the master/superuser. Create a dedicated, non-superuser role that can read and
write the app's own tables (but not alter them). Run this **after** the
migrations, as the master user — edit the password in the file first:

```bash
psql "$ADMIN_URL" -f examples/central-app-role.sql   # creates role "databased_app"
```

From here on, **`CENTRAL_DB_URL` (what the collector and API use) is the *app*
role's connection string**, not the master's — store it as a secret
([secrets.md](secrets.md)):

```
postgres://databased_app:APP_PASSWORD@HOST:5432/databased?sslmode=require
```

(The read-only source roles in step 2 are the mirror of this: sources get
read-only access, the central DB gets this read/write app role — neither is your
master user.)

### 2. Create a read-only role on each source database

Follow **[reader-roles.md](reader-roles.md)** — one role per source DB. This
isn't a blocker to the rest of the setup; it just has to be true before the
collector can read a given database. Keep track of the username + password you
set; you'll put them in a secret next.

> If several source databases share one instance, decide role naming **before**
> you start: PostgreSQL roles are cluster-wide, so you can't reuse
> `databased_reader` with different passwords on the same instance. Use one shared
> role, or distinct per-database names — the trade-off is spelled out in
> [reader-roles.md](reader-roles.md#multiple-databases-on-one-instance-decide-role-naming-first).

### 3. Store credentials as secrets

The collector needs the **central DB URL** and, per source, the **reader login**
(username + password matching the role from step 2). **Never put these in the
repo** — see **[secrets.md](secrets.md)** for generating passwords and keeping
them in your shell env, [`pass`](https://www.passwordstore.org/), or AWS Secrets
Manager.

- **Production:** store each reader login in AWS Secrets Manager as
  `{"username","password"}` and reference it by ARN (`secret_id`).
- **Local / testing:** reference an environment variable from the config
  (`"password": "${MYAPP_READER_PW}"`) and export it at run time — no secret ever
  touches the config file.

### 4. Write your sources config

A JSON array, one object per source database. **Copy** an example to your own
location and fill it in — `-config` takes any path, so your real config can live
in a separate directory outside this repo (handy since this is also an
open-source repo). Nothing secret goes in it — credentials are `${ENV}` refs or
`secret_id` — but keeping your source list out of the repo keeps things tidy.

```bash
cp examples/config.aws.example.json ~/databased/sources.json   # then edit it
```

Fields ([examples/config.aws.example.json](../examples/config.aws.example.json)):

| Field | Required | Notes |
| --- | --- | --- |
| `project_name` | yes | display name grouping in the dashboard |
| `source_name` | yes | unique id for this source |
| `database_name` | yes | the DB to connect to |
| `host`, `port` | yes / defaults 5432 | |
| `secret_id` | prod | Secrets Manager ARN of the `{username,password}` secret |
| `username`, `password` | local dev | inline instead of `secret_id` |
| `collection_mode` | defaults `direct_stats` | or `installed_function` |
| `sslmode` | defaults `require` | managed DBs usually need `require` |

`username`, `password`, and `secret_id` may use `${ENV_VAR}` references
(expanded at load — see [secrets.md](secrets.md)); other fields are literal.

### 5. Validate the config (no deploy yet)

Build the binary and run the built-in check — it parses the config, confirms
required fields, and confirms every source has credentials, **without connecting
to anything**:

```bash
go build -o databased-collector ./cmd/collector
./databased-collector -validate -config ~/databased/sources.json
# → "config valid — all sources have required fields and credentials"
```

Fix anything it flags before going further.

### 6. (Recommended) dry-run locally against the real databases

Before deploying to Lambda, run the collector **from your machine** pointed at the
real central DB and real sources. This proves your credentials, reader roles, and
`sslmode` are right — with secrets pulled from env/`pass`, never the repo:

```bash
source examples/load-secrets.sh    # pulls passwords from pass, builds CENTRAL_DB_URL
./databased-collector -config ~/databased/sources.json
```

Watch the logs: `run complete status=ok` means every source connected and was
written. A `source failed` line names the source and the reason. Full recipe (env
vs `pass` vs AWS, and pointing the dashboard at real data too):
**[secrets.md](secrets.md)**.

> **Important caveat:** a successful local run proves your **credentials and
> roles**, but **not** that the deployed collector can reach the databases — your
> laptop's network access (IP allowlist / VPN / VPC) is different from the
> Lambda's. See [Network access](#network-access).

### 7. Deploy the collector (AWS Lambda via Terraform)

```bash
./deploy/lambda/build.sh                          # builds deploy/lambda/collector.zip
cd deploy/terraform/aws
cp terraform.example.tfvars terraform.tfvars      # then fill it in
# (see pre-deploy checks below before applying)
terraform init && terraform apply
```

`terraform.tfvars` needs: `central_db_secret_arn`, `sources_secret_arn` (or
inline `sources_config`), `source_secret_arns` (every `secret_id` your config
references — a missing one causes `AccessDenied`), and, if the databases are in a
private VPC, `subnet_ids` + `security_group_ids`.

Invoke it once instead of waiting for the schedule:

```bash
aws lambda invoke --function-name databased-collector /dev/stdout
aws logs tail /aws/lambda/databased-collector --follow
```

### 8. Deploy the API and dashboard

Host `databased-api` (needs `CENTRAL_DB_URL`) and the built dashboard (needs
`VITE_API_BASE_URL`) wherever you like. Choose an auth mode —
**[auth-setup.md](auth-setup.md)** covers no-auth (for testing), Clerk, and
proxy-based protection.

### 9. Verify — see the checklist below.

---

## Network access

The collector has to open a TCP connection to each source. In the cloud this
almost always requires **explicit access you must grant** — and it's the most
common reason a setup that worked from a laptop fails once deployed:

- **Security group / firewall** — allow inbound on the Postgres port from the
  collector's source (the Lambda's security group in a VPC, or its NAT/egress IP
  if the DB is public).
- **IP allowlist** — if a managed DB restricts by IP, add the collector's egress
  IP. Your laptop being allowlisted does **not** allowlist the Lambda.
- **VPC** — a privately-reachable DB needs the Lambda in the VPC (`subnet_ids` +
  `security_group_ids`) with a route to Secrets Manager (NAT or VPC endpoint).
- **SSL** — set `sslmode` per source; managed DBs often reject `disable`.

---

## Pre-deploy checks

Quick things to run so a deploy doesn't fail on something you could have caught:

- **Config** — `./databased-collector -validate -config your-sources.json`
  (step 5).
- **tfvars placeholders** — make sure you actually replaced the example values:
  ```bash
  grep -nE 'XXXXXX|111122223333|CHANGE-ME|your_database' deploy/terraform/aws/terraform.tfvars
  ```
  Any hits mean a value is still a placeholder.
- **Lambda zip exists** — `ls -l deploy/lambda/collector.zip` after
  `build.sh`.

---

## Verify — the fail-loud checklist

Confirm each line produces a clear result, not a silent one:

- ☐ **Config validates** — `-validate` passes (step 5).
- ☐ **Local dry-run** — collector run from your machine ends `status=ok` (step 6).
- ☐ **Per-source connectivity** — every source connects and returns ≥1 table.
- ☐ **Auth failures are obvious** — a wrong password fails with an auth error, not
  a hang.
- ☐ **Network failures are obvious** — a blocked security group surfaces as a
  timeout, ideally with a "check network access" hint (see roadmap).
- ☐ **Central DB** — collector writes; `GET /api/health` is green; the dashboard
  loads.
- ☐ **Partial failure** — with one source deliberately broken, the others still
  collect (continue-on-failure) **and** the failure is visible.
- ☐ **Schedule** — EventBridge rule enabled and firing (or invoke manually).

---

## Roadmap — fail-loud work still to build

The collector continues-on-failure and logs each `source failed` with a wrapped
reason, and records per-source outcomes to `collection_source_runs`. What's still
missing to make setup effortless:

1. **Preflight `doctor` command** — `databased-collector -check` that actually
   *connects* per source and prints PASS/FAIL, categorizing the failure into an
   action: timeout → network/allowlist/VPC; `password authentication failed` →
   role/secret; `permission denied` / no rows → grants or `installed_function`;
   SSL required → `sslmode`; unknown database → `database_name`. (`-validate`
   today is the static, no-network subset of this.)
2. **Surface run health in the dashboard** — `collection_runs` /
   `collection_source_runs` are recorded but invisible. Add a read endpoint and a
   banner: "last run: 3/4 sources OK — `fxf_prod` failed: timeout (check network)".
3. **Shared error-categorization helper** used by both the doctor and the banner.
