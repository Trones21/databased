# Creating the read-only database role

Databased connects to each of your databases to read **row-count estimates
only**. To do that it logs in as a database user. This guide creates a
dedicated, **read-only** user for it, with exact `psql` commands.

You run this **once per source database** you want to track. It is **not a build
step or a dependency** of the deploy — it's just something that has to be true on
each database for the collector to connect. You can do it before or after
setting up the rest; the deploy will simply fail to read a database until its
role exists.

**The one thing that must line up:** the username + password you create here must
be the **same** username + password you give the application (in a secret, or
inline for local dev — see [step: credentials](#where-this-password-goes)). If
the passwords don't match, the collector gets an authentication error.

---

## Before you start

You need to connect to the database as a user that is **allowed to create roles**
— typically an admin / "master" user (on AWS RDS, the master user you created the
instance with). If you don't have such a user, you can't create roles — **send
this page to whoever administers the database** and ask them to run it.

You'll also need the `psql` command-line tool installed locally
(`brew install libpq` on macOS, `apt install postgresql-client` on Debian/Ubuntu),
or any SQL client you already use.

---

## Multiple databases on one instance? Decide role naming first

**Read this before creating any roles.** PostgreSQL **roles are cluster-wide, not
per-database** — there's one list of roles for the whole instance. So if several
of the databases you want to track live on the **same** instance, you **cannot**
create a second `databased_reader` with a different password — the name is already
taken, and the second `CREATE ROLE` fails with `role "databased_reader" already
exists`. Pick one approach up front:

- **One shared reader role for the instance** (simplest). Create `databased_reader`
  once, then `GRANT CONNECT` on each database. Every source on that instance uses
  the **same** username and password in its config.
  *Trade-off:* no per-database isolation — that one login can reach every database
  you granted it.

- **One reader role per database, with distinct names** (isolation). Name them per
  database, e.g. `databased_reader_myapp`, `databased_reader_other` — each with its
  own password, each granted `CONNECT` only on its own database.
  *Trade-off:* more values to get right — you must set the matching `username` on
  each source in your config — but a leaked credential only reaches its one
  database.

Either works: each source in the config carries its own `username` +
`password`/`secret_id`, so roles can share a name or all differ. (Separate
*instances* are unaffected — reusing `databased_reader` with a different password
on a different instance is fine; they're separate role lists.)

---

## Worked example

Suppose you want to track a database with these details (these are **made-up
values — you replace them with your own**):

| Placeholder used below | What it is | Example value |
| --- | --- | --- |
| `DB_HOST`             | the database's hostname | `myapp-prod.abc123.us-east-1.rds.amazonaws.com` |
| `DB_PORT`             | the port (usually 5432) | `5432` |
| `YOUR_DATABASE`       | the database name to track | `myapp_prod` |
| `ADMIN_USER`          | a user allowed to create roles | `postgres` |
| `ADMIN_PASSWORD`      | that user's password | `••••••` |
| `READER_PASSWORD`     | a **new** strong password you invent for the reader | `a-long-random-string` |

### 1. Connect as the admin user

```bash
psql "postgres://ADMIN_USER:ADMIN_PASSWORD@DB_HOST:DB_PORT/YOUR_DATABASE?sslmode=require"
```

If that connects, you'll get a `YOUR_DATABASE=#` prompt. (If it hangs or times
out, that's a **network** problem — the machine you're on can't reach the
database. See [production-deploy.md](production-deploy.md#network-access).)

### 2. Create the read-only role (default `direct_stats` mode)

Paste these two lines, replacing `YOUR_DATABASE` and `READER_PASSWORD`:

```sql
CREATE ROLE databased_reader LOGIN PASSWORD 'READER_PASSWORD';
GRANT CONNECT ON DATABASE YOUR_DATABASE TO databased_reader;
```

If this database shares an instance with others you're tracking, use the role
name from the naming decision above — `databased_reader` for the one-shared-role
approach (create it once, only `GRANT CONNECT` on the rest), or a per-database
name like `databased_reader_myapp` for the isolated approach. Whatever you pick,
that exact name goes in the source's `username`.

That's **all** that's needed. With only `CONNECT`, this role can read row-count
estimates and table names from PostgreSQL's built-in statistics, but **cannot
read any of your actual data** — `SELECT * FROM some_table` returns
`permission denied`. (There's a copy-paste version at
[examples/source-reader-role.sql](../examples/source-reader-role.sql).)

### 3. Verify it works — as the reader itself

Disconnect (`\q`) and reconnect using the **reader** credentials you just made:

```bash
psql "postgres://databased_reader:READER_PASSWORD@DB_HOST:DB_PORT/YOUR_DATABASE?sslmode=require" \
  -c "select schemaname, relname, n_live_tup from pg_stat_user_tables order by n_live_tup desc limit 5;"
```

You should see up to five of your tables with their estimated row counts. If you
do, the role is ready. As a sanity check that it's truly read-only, this should
**fail** with `permission denied` (replace with a real table name):

```bash
psql "postgres://databased_reader:READER_PASSWORD@DB_HOST:DB_PORT/YOUR_DATABASE?sslmode=require" \
  -c "select * from SOME_TABLE limit 1;"
```

---

## Where this password goes

The `READER_PASSWORD` (and username `databased_reader`) is what the collector
authenticates with. You give it to the app in one of two ways:

- **Production (recommended): a secret.** Store it in AWS Secrets Manager as
  exactly this JSON, and reference the secret's ARN via `secret_id` in your
  sources config:
  ```json
  {"username": "databased_reader", "password": "READER_PASSWORD"}
  ```
- **Local dev: inline.** Put `username`/`password` directly in the sources config
  file (fine for testing against a dev database; avoid for real secrets).

Either way — **the password stored there must equal the `READER_PASSWORD` you set
in step 2.** That match is the whole point of this page.

See [production-deploy.md](production-deploy.md) for how the sources config and
secrets fit into the full deploy.

---

## Even less access: `installed_function` mode

If granting "can connect to the whole database" is more than you want, use
`installed_function` mode instead. You install one function and grant the reader
`EXECUTE` on just that function — no database-wide connect-and-read-stats. See
[examples/source-function-postgres.sql](../examples/source-function-postgres.sql),
then set `"collection_mode": "installed_function"` on that source.

## If the reader sees zero tables

Rare, but on hardened clusters that restrict statistics visibility, grant the
built-in stats role:

```sql
GRANT pg_read_all_stats TO databased_reader;
```
