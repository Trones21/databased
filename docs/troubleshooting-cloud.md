# Cloud deployment troubleshooting (AWS Lambda)

Problems deploying or running the scheduled collector on AWS (the
`deploy/terraform/aws` module + `deploy/lambda/build.sh`). For the local Docker
stack, see [troubleshooting-local.md](troubleshooting-local.md).

---

## Where to look first: CloudWatch Logs

The collector logs structured JSON to CloudWatch under the log group
`/aws/lambda/<name>` (default `/aws/lambda/databased-collector`). Tail it:

```bash
aws logs tail /aws/lambda/databased-collector --follow
```

A successful run ends with `"msg":"run complete","status":"ok"`. Most failures
below show up here with a clear `error` field.

You can also invoke the function on demand instead of waiting for the schedule:

```bash
aws lambda invoke --function-name databased-collector /dev/stdout
```

---

## The collector can't reach the database (connection timeouts)

```
collect: connect: failed to connect ... i/o timeout
```

The Lambda has no network route to your database. Two common causes:

- **The DB is inside a VPC and the Lambda isn't.** Set `subnet_ids` (private
  subnets with a route to the DB) and `security_group_ids` in
  `terraform.tfvars`. With `subnet_ids` empty, the Lambda runs outside any VPC
  and the database must be **publicly reachable**.
- **Security group doesn't allow the Lambda in.** The DB's security group must
  allow inbound on the Postgres port (5432) from the Lambda's security group.

If you put the Lambda in private subnets, it also needs a route to reach
Secrets Manager — either a NAT gateway or a Secrets Manager VPC endpoint.

---

## "AccessDenied" reading a secret

```
secretsmanager:GetSecretValue ... is not authorized
```

The Lambda's role is only granted read access to the specific secret ARNs you
declare. Make sure every secret the collector touches is listed:

- `central_db_secret_arn` — the central metrics DB URL
- `sources_secret_arn` — the sources JSON (if you store the config in a secret)
- `source_secret_arns` — **every** `secret_id` referenced by your sources config

A missing entry in `source_secret_arns` is the usual culprit — the config
references a secret the role was never granted. Add it and re-`terraform apply`.

---

## "all N sources failed" but the Lambda itself succeeded

The collector continues past individual source failures by design, then reports
the tally. Check the per-source `error` lines in CloudWatch just above the
`run complete` line. Each names the `project`/`source` and the underlying cause
(auth, timeout, missing role) — triage them the same way as a local source
failure. A run only fails outright when **every** source fails.

---

## Build problems

`deploy/lambda/build.sh` produces `deploy/lambda/collector.zip`. The Terraform
Lambda is configured for **`arm64` / `provided.al2023`** with handler
`bootstrap`, so:

- The zip must contain a binary named `bootstrap`.
- Build for Linux/arm64 (`GOOS=linux GOARCH=arm64`) — a binary built for your
  laptop's OS/arch will fail to start with an exec-format or `Runtime.InvalidEntrypoint`
  error.
- If you change `architectures` in `main.tf`, rebuild for the matching arch.

After rebuilding, re-run `terraform apply` — `source_code_hash` changes, so the
new zip is uploaded.

---

## The schedule isn't firing

- Check the EventBridge rule `<name>-schedule` exists and is enabled.
- `schedule_expression` defaults to `rate(1 hour)`. For testing, invoke manually
  (see above) rather than waiting.
- Confirm the `aws_lambda_permission` allowing `events.amazonaws.com` to invoke
  the function is present (it's created by the module; a manual edit can remove it).

---

## Dashboard auth issues (Clerk)

These are configuration, not deployment, problems — see the **Auth** section of
the [README](../README.md). The most common: the API returns 401 because the
session token has no `email` claim. Add a Clerk JWT template mapping
`{{user.primary_email_address}}` → `email`, or set `CLERK_EMAIL_CLAIM`.
