variable "region" {
  description = "AWS region to deploy into."
  type        = string
  default     = "us-east-1"
}

variable "name" {
  description = "Name prefix for created resources."
  type        = string
  default     = "databased-collector"
}

variable "lambda_zip_path" {
  description = "Path to the built Lambda deployment zip (see deploy/lambda/build.sh)."
  type        = string
  default     = "../../lambda/collector.zip"
}

variable "schedule_expression" {
  description = "EventBridge schedule for the collector (rate or cron)."
  type        = string
  default     = "rate(1 hour)"
}

# --- Where the collector writes (central metrics DB). Bring your own. ---

variable "central_db_url" {
  description = "Central metrics DB URL. Leave empty to use central_db_secret_arn instead."
  type        = string
  default     = ""
  sensitive   = true
}

variable "central_db_secret_arn" {
  description = "Secrets Manager ARN whose value is the central metrics DB URL. Preferred over central_db_url."
  type        = string
  default     = ""
}

# --- What the collector reads (source list). ---

variable "sources_config" {
  description = "Inline sources JSON. Leave empty to use sources_secret_arn instead."
  type        = string
  default     = ""
}

variable "sources_secret_arn" {
  description = "Secrets Manager ARN whose value is the sources JSON. Preferred over sources_config."
  type        = string
  default     = ""
}

variable "source_secret_arns" {
  description = "ARNs of the per-source credential secrets the collector must read (the secret_id values in your config). Granted GetSecretValue."
  type        = list(string)
  default     = []
}

# --- Networking: required if the databases are only reachable inside a VPC. ---

variable "subnet_ids" {
  description = "Private subnet IDs for the Lambda's VPC config. Empty = no VPC (databases must be publicly reachable)."
  type        = list(string)
  default     = []
}

variable "security_group_ids" {
  description = "Security group IDs allowing the Lambda to reach the databases."
  type        = list(string)
  default     = []
}

# --- Lambda sizing ---

variable "memory_mb" {
  description = "Lambda memory (MB)."
  type        = number
  default     = 256
}

variable "timeout_seconds" {
  description = "Lambda timeout (seconds)."
  type        = number
  default     = 120
}

variable "tags" {
  description = "Tags applied to all resources."
  type        = map(string)
  default     = {}
}
