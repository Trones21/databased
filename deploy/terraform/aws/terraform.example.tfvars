# Copy to terraform.tfvars and fill in. See variables.tf for all options.

region              = "us-east-1"
name                = "databased-collector"
schedule_expression = "rate(1 hour)"

# Built by deploy/lambda/build.sh
lambda_zip_path = "../../lambda/collector.zip"

# Where snapshots are written. Prefer a Secrets Manager secret over an inline URL.
central_db_secret_arn = "arn:aws:secretsmanager:us-east-1:111122223333:secret:databased/central-db-XXXXXX"

# The list of source databases. Prefer a secret over inline JSON.
sources_secret_arn = "arn:aws:secretsmanager:us-east-1:111122223333:secret:databased/sources-XXXXXX"

# Per-source DB credential secrets referenced by secret_id in your sources config.
source_secret_arns = [
  "arn:aws:secretsmanager:us-east-1:111122223333:secret:databased/sources/apres_apply_prod-XXXXXX",
  "arn:aws:secretsmanager:us-east-1:111122223333:secret:databased/sources/fxf_prod-XXXXXX",
]

# Required only if the databases live in a private VPC.
# subnet_ids         = ["subnet-aaaa", "subnet-bbbb"]
# security_group_ids = ["sg-cccc"]
