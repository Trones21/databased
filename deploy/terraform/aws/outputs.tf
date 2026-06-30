output "lambda_function_name" {
  description = "Name of the collector Lambda."
  value       = aws_lambda_function.collector.function_name
}

output "lambda_function_arn" {
  description = "ARN of the collector Lambda."
  value       = aws_lambda_function.collector.arn
}

output "schedule_rule" {
  description = "EventBridge rule driving the collector."
  value       = aws_cloudwatch_event_rule.schedule.name
}

output "role_arn" {
  description = "Execution role ARN for the collector Lambda."
  value       = aws_iam_role.lambda.arn
}
