# Local troubleshooting (Docker Compose)

Problems running the local stack (`docker compose up --build`). For deploying to
AWS, see [troubleshooting-cloud.md](troubleshooting-cloud.md).

---

## "port is already allocated" / "address already in use"

```
Error response from daemon: ... failed to bind host port 0.0.0.0:5432/tcp:
address already in use
```

```
Error response from daemon: ... Bind for 0.0.0.0:8080 failed: port is already
allocated
```

This always means the same thing: **something else on your machine is already
using that port.** The stack publishes three host ports by default — `5432`
(central database), `8080` (API), and `5173` (dashboard) — and any of them can
collide with another program or, more often, another Docker container you forgot
was running.

### Step 1 — see what's running

```bash
docker ps
```

This lists every running container and its port mappings (the `PORTS` column,
e.g. `0.0.0.0:8080->80/tcp`). Look for whatever is publishing the port in the
error. A local Postgres install commonly owns `5432`; an unrelated web app
commonly owns `8080`.

### Step 2 — free the port

**Option A — stop the one container that's holding it.** Use the name or ID from
the `docker ps` output:

```bash
docker stop <name-or-id>     # stop it (can be restarted later)
docker rm <name-or-id>       # remove it entirely
```

**Option B — clear out every container** (use when you just want a clean slate
and don't care about other running containers):

```bash
docker stop $(docker ps -q)    # stop all running containers
docker rm $(docker ps -aq)     # remove all containers (running or stopped)
```

> ⚠️ Option B affects **all** Docker containers on your machine, not just this
> project's. If you run other things in Docker, prefer Option A.

If the port is held by a non-Docker program (e.g. a Postgres you installed
directly), stop that service instead — `sudo systemctl stop postgresql` on
Linux, `brew services stop postgresql` on macOS — or find it with
`lsof -i :5432`.

Then bring the stack back up:

```bash
docker compose up --build
```

### Step 3 (alternative) — move the stack's port instead of freeing it

If you'd rather leave the other thing running, point the stack at a different
host port. All three are overridable:

```bash
CENTRAL_HOST_PORT=5433 docker compose up --build   # central DB
API_HOST_PORT=8081     docker compose up --build    # API (dashboard follows automatically)
WEB_HOST_PORT=5174     docker compose up --build    # dashboard (open that port instead of 5173)
```

You can combine them. The dashboard automatically targets whatever
`API_HOST_PORT` you set, so the browser → API call keeps working.

---

## `role "metrics_reader" does not exist` / `password authentication failed`

In the collector logs:

```
source failed ... failed SASL auth: FATAL: password authentication failed for
user "metrics_reader"
```

…and the source-db logs say:

```
PostgreSQL Database directory appears to contain a database; Skipping initialization
```

The sample source databases are seeded **only once** — the first time their data
volume is created. That seed creates the demo tables *and* the `metrics_reader`
login the collector uses. If you have a leftover volume from an older version of
the stack, the new seed never runs, so the role is missing.

Wipe the volumes and start fresh:

```bash
docker compose down -v      # -v removes the seeded data volumes
docker compose up --build
```

`down -v` only deletes this project's local sample data; it is re-seeded on the
next start.

---

## Start completely clean

When in doubt, tear the whole stack down (containers **and** volumes) and rebuild:

```bash
docker compose down -v
docker compose up --build
```

---

## `EACCES: permission denied` running the dashboard locally

```
Error: EACCES: permission denied, rmdir '.../web/node_modules/.vite/deps'
```

You ran the dashboard **both** in Docker and directly on your host. The Docker
`web` container runs as root and used to write `node_modules` into the
bind-mounted `./web`, leaving **root-owned** files (`.vite/`, an Alpine/musl
`@rollup/...` build) that your local `vite` (running as you) can't remove.

Fix — delete the root-owned bits and reinstall locally:

```bash
sudo rm -rf web/node_modules       # or just web/node_modules/.vite for the quick case
cd web && npm install
```

The compose `web` service now keeps its `node_modules` in an anonymous volume, so
this won't recur — but existing root-owned files from before that change still
need the one-time cleanup above.

## "Cannot connect to the Docker daemon"

Docker isn't running. Start Docker Desktop (macOS/Windows) or
`sudo systemctl start docker` (Linux), then retry.
