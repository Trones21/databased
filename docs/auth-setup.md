# Dashboard authentication

The dashboard is meant to be private. Auth is enforced **independently** by the
API (it verifies a token on every request) and the frontend (it requires
sign-in). This guide covers three paths, from "just make it work" to "locked
down with Clerk".

Pick based on where you are:

| You want to… | Do this |
| --- | --- |
| Verify the pipeline works, nothing exposed publicly | [No auth](#option-a-no-auth-fastest-for-testing) |
| Ship it privately to real users | [Clerk](#option-b-clerk-recommended-for-real-use) |
| Protect it without adding Clerk | [Put a proxy in front](#option-c-protect-without-clerk) |

---

## Option A: No auth (fastest, for testing)

The API runs **open when `CLERK_JWKS_URL` is not set** — no login required. This
is the quickest way to confirm the whole chain (collector → central DB → API →
dashboard) works before layering auth on top.

- **API:** don't set `CLERK_JWKS_URL`. On startup it logs
  `auth disabled: set CLERK_JWKS_URL to require login` — that warning is expected.
- **Frontend:** don't set `VITE_CLERK_PUBLISHABLE_KEY`.

> ⚠️ Open means **anyone who can reach the URL can read your dashboard.** Fine on
> localhost or a private network; do **not** expose an open instance to the
> public internet. Use it to isolate problems ("is it the pipeline or the auth?"),
> then switch to Option B or C.

## Option B: Clerk (recommended for real use)

[Clerk](https://clerk.com) handles sign-in; the API verifies Clerk's tokens. No
prior Clerk experience needed:

1. **Create a Clerk account and application** at clerk.com (free tier is fine).
   In the dashboard, create an application — this gives you an "instance".
2. **Get your frontend key.** In **API Keys**, copy the **Publishable key**
   (`pk_test_…` or `pk_live_…`). This goes to the dashboard as
   `VITE_CLERK_PUBLISHABLE_KEY`.
3. **Get your JWKS URL.** It's your instance's
   `https://<your-subdomain>.clerk.accounts.dev/.well-known/jwks.json` (Clerk
   shows your instance domain under **API Keys / Domains**). This goes to the API
   as `CLERK_JWKS_URL`. The API downloads Clerk's public keys from here to verify
   tokens — no secret key needed on the server.
4. **Expose an email claim.** Clerk's default session token has **no email
   field**, but the API identifies users by email. Add a
   [JWT template](https://clerk.com/docs/backend-requests/making/jwt-templates)
   that maps `{{user.primary_email_address}}` → a claim named `email`. (If you
   name the claim something else, set `CLERK_EMAIL_CLAIM` to that name.)
5. **Restrict who's allowed (optional but recommended).** Set `ALLOWED_EMAILS` on
   the API to a comma-separated list; anyone else gets `403` even if they sign in:
   ```bash
   ALLOWED_EMAILS='me@example.com,teammate@example.com'
   ```

Environment summary:

```bash
# API (databased-api)
CLERK_JWKS_URL='https://your-subdomain.clerk.accounts.dev/.well-known/jwks.json'
ALLOWED_EMAILS='me@example.com'          # optional allowlist
CLERK_EMAIL_CLAIM='email'                # optional; only if you named the claim differently

# Dashboard (web) — build/serve time
VITE_CLERK_PUBLISHABLE_KEY='pk_test_...'
```

**Verify:** open the dashboard — it should require sign-in. Signed in as an
allowed email → data loads. As a non-allowed email → the API returns 403.

## Option C: Protect without Clerk

The app itself only implements "Clerk or open" — there's no built-in
password/basic-auth. If you want simple protection without Clerk, run the API
**open** (Option A) and put access control in front of it with infrastructure you
likely already have:

- a reverse proxy (nginx/Caddy) with HTTP basic auth,
- an IP allowlist / security group so only your office/VPN can reach it, or
- an identity proxy like Cloudflare Access or Tailscale.

This keeps the app simple and lets you separate "does it work" from "who can see
it."

---

## Deploying the API and dashboard

Note the Terraform module deploys **only the collector**. The API
(`databased-api`, a long-running HTTP server) and the dashboard (static files
built from `web/`) are yours to host — a container on ECS/Fly/Render, a small VM,
etc. Both just need `CENTRAL_DB_URL` (API) / `VITE_API_BASE_URL` (dashboard),
plus whichever auth env vars above. See [production-deploy.md](production-deploy.md).
