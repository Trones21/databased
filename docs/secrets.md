# Secrets & running against real databases

Where the passwords live and how they reach the app — plus how to run the whole
thing **locally against your real databases** before deploying anything.

**The one rule: never put a real secret in the repo.** Not in a committed file,
not in a `.gitignore`d file, not "just for a minute." Instead, keep secrets in
your shell env, a password store like [`pass`](https://www.passwordstore.org/),
or a cloud secrets manager, and have the app read them at runtime.

Databased supports that with **environment-variable references in the config**.
This is **not** a JSON feature — JSON has no concept of variables. Rather, after
the collector parses the file, it runs `os.ExpandEnv` on the credential fields, so
a `${VAR}` (or `$VAR`) written in **`username`, `password`, or `secret_id`** is
replaced with that environment variable's value at load time. So a committed
config contains only placeholders:

```json
{ "username": "databased_reader", "password": "${MYAPP_READER_PW}", "sslmode": "require" }
```

and the actual password is supplied from the environment at run time. See
[examples/config.local-real.example.json](../examples/config.local-real.example.json)
(copy it to your own location and fill in your databases).

> Only those three fields are expanded. `host`, `port`, `database_name`, etc. are
> taken **literally** — a `${...}` there is not substituted. (`CENTRAL_DB_URL` is
> a separate plain environment variable the collector/API read directly, not a
> config field.)

---

## Generate a strong password

```bash
openssl rand -hex 24           # portable, no extra install
# or
pwgen -s 32 1                  # if you have pwgen
```

Use one of these when you `CREATE ROLE ... PASSWORD '…'` (on a source database,
[reader-roles.md](reader-roles.md), or the central app role,
[examples/central-app-role.sql](../examples/central-app-role.sql)). Store the
same value in one of the places below — it must match.

> Special characters are fine. These passwords end up inside
> `postgres://user:PASSWORD@host/db` connection strings, but you don't have to
> avoid `/`, `@`, `+`, etc.: the collector URL-encodes source credentials, and
> `load-secrets.sh` encodes the central password. So `openssl rand -base64` works
> too — `-hex` is just tidier to read.

---

## Where to keep the secret — three options, least to most setup

### Option 1 — Shell environment (simplest, ephemeral)

Export the passwords right before running. Only the **password** is secret — the
host/port/db/user are not, so you can assemble the central DB URL right here:

```bash
export MYAPP_READER_PW='the-password-you-set-on-the-role'
CENTRAL_APP_PW='the-databased_app-password'
export CENTRAL_DB_URL="postgres://databased_app:${CENTRAL_APP_PW}@central-host:5432/databased?sslmode=require"
```

Good for a quick one-off run. The downside: it's gone when you close the shell,
and it's visible in your shell history if you type it inline (prefer reading it
from a store, below).

### Option 2 — `pass` (nice local default)

[`pass`](https://www.passwordstore.org/) is a small GPG-backed password store.
Store **just the passwords** (not full URLs) — the same way the reader roles work
— then pull them into env at runtime, never onto disk in plaintext, never into
the repo:

```bash
# one-time: store each password
pass insert databased/central-app       # the databased_app password
pass insert databased/myapp-reader       # a source reader password
```

Then use the committed helper [examples/load-secrets.sh](../examples/load-secrets.sh),
which pulls those passwords and **builds `CENTRAL_DB_URL` from them plus the
non-secret defaults** (db `databased`, user `databased_app`, sslmode `require` —
you just set the host):

```bash
source examples/load-secrets.sh   # loads CENTRAL_DB_URL + reader passwords into this shell
```

The script is **safe to commit**: it contains only `pass show` calls and
non-secret connection details — `pass` (GPG) protects the actual passwords. Edit
its host and entry paths to match your setup. (Same trick works with any secret
tool — swap `pass show` for `op read`, `aws secretsmanager get-secret-value`, etc.)

### Option 3 — AWS Secrets Manager (production)

This is what the deployed Lambda uses. Store each source's reader login as a
`{"username","password"}` JSON secret, and the central DB URL as its own secret:

```bash
# per-source reader login
aws secretsmanager create-secret \
  --name databased/sources/myapp_prod \
  --secret-string "$(jq -nc --arg u databased_reader --arg p "$MYAPP_READER_PW" '{username:$u,password:$p}')"

# central DB URL
aws secretsmanager create-secret \
  --name databased/central-db \
  --secret-string "$CENTRAL_DB_URL"

# note the returned ARNs — you'll reference them
aws secretsmanager describe-secret --secret-id databased/sources/myapp_prod --query ARN --output text
```

Then in production the collector reads them **by ARN**, not from env: put the ARN
in the source's `secret_id`, and list every such ARN in the Terraform
`source_secret_arns` (see [production-deploy.md](production-deploy.md)). No
`${VAR}` needed in the deployed path — AWS resolves it.

> Rotating a password later = update the role on the DB **and** the stored secret
> (both places, same value). The `${VAR}`/secret indirection is what makes that a
> config change, not a code change.

---

## Run locally against real databases (the useful middle step)

Before deploying to Lambda, run the collector **from your own machine** pointed at
your real central DB and real sources. This proves your reader roles, passwords,
and `sslmode` are correct — with zero AWS and zero secrets in the repo.

```bash
# 0. make your own config from the example (keep it wherever you like)
cp examples/config.local-real.example.json ~/databased/sources.json   # then edit it

# 1. load secrets into this shell (from pass) — see examples/load-secrets.sh
source examples/load-secrets.sh

# 2. validate the config first (no connections)
go run ./cmd/collector -validate -config ~/databased/sources.json

# 3. do a real run — writes real snapshots to the central DB
go run ./cmd/collector -config ~/databased/sources.json
```

Expected output — one `source collected` line per database, then a summary:

```json
{"level":"INFO","msg":"source collected","project":"My App","source":"myapp_prod","tables":8}
{"level":"INFO","msg":"source collected","project":"Other App","source":"other_prod","tables":12}
{"level":"INFO","msg":"run complete","status":"succeeded","attempted":2,"succeeded":2,"failed":0}
```

`"status":"succeeded"` with `"failed":0` means every source connected and was
written. A `source failed` line (with the reason) means that one didn't — the run
continues with the others and exits non-zero.

### View it locally

The snapshots are now in your central DB. To see them, run the API and the
dashboard against the **same** central DB (`CENTRAL_DB_URL` is still exported from
`load-secrets.sh`):

```bash
go run ./cmd/api        # listens on :8080
```

```json
{"level":"WARN","msg":"auth disabled: set CLERK_JWKS_URL to require login"}
{"level":"INFO","msg":"api listening","addr":":8080","auth":false}
```

Auth is off locally — that WARN is expected ([auth-setup.md](auth-setup.md)).
Sanity-check the API before opening the UI:

```bash
curl -s localhost:8080/api/health           # {"status":"ok"}
curl -s localhost:8080/api/projects | jq     # your projects + their sources
```

```json
[
  {"project_name": "My App",    "sources": ["myapp_prod"]},
  {"project_name": "Other App", "sources": ["other_prod"]}
]
```

Then start the dashboard in another terminal and open it:

```bash
cd web && npm install
VITE_API_BASE_URL=http://localhost:8080 npm run dev -- --host 0.0.0.0
# open http://localhost:5173
```

> **One run = one data point.** A single collection gives one snapshot per table,
> so the charts start as single points / flat lines. Run the collector again (or
> put it on a schedule) to build the time series — deltas and growth appear once
> there are a few snapshots over time.

### About network access

The collector connects over the network like any client. **If you've been running
`psql` against these databases from this machine, you already have the access you
need** — same IP allowlist, same VPN/VPC. That's the point of running here first:
it's a network you know works.

Just remember the deployed collector runs from a **different** place (the Lambda),
so it needs its **own** access granted — a local success doesn't prove the Lambda
can reach the DB. See [production-deploy.md](production-deploy.md#network-access).

---

## A gradual path

Each step builds on the last, so you can stop and confirm at each one:

1. **Reader role works** — connect as it with `psql` ([reader-roles.md](reader-roles.md)).
2. **Config validates** — `-validate` passes with secrets loaded from env/`pass`.
3. **Local real run** — collector writes real snapshots from your machine.
4. **Local dashboard on real data** — API + dashboard pointed at the real central DB.
5. **Deploy the collector** — same config, secrets now in AWS, running on a schedule.
6. **Add auth** — [auth-setup.md](auth-setup.md).

If a step fails, you know it's that step — not the five things after it.
