variable "aws_region" {
  description = "Region where the project will be deploy"
  type        = string
}

variable "project_name" {
  type    = string
  default = "notification-system"
}

variable "environment" {
  description = "Envrionment (dev, stage, prod)"
  type        = string
}

variable "lambda_runtime" {
  type    = string
  default = "provided.al2023"
}

variable "lambda_handler" {
  type    = string
  default = "bootstrap"
}

variable "lambda_architecture" {
  type    = string
  default = "arm64"
}

variable "lambda_role_arn" {
  description = "ARN from role used for lambdas"
  type        = string
}

variable "lambda_timeout_seconds" {
  type    = number
  default = 10
}

variable "lambda_memory_mb" {
  type    = number
  default = 128
}

variable "notification_email" {
  type = string
}
