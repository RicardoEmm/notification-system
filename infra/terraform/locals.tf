locals {
  prefix = "${var.project_name}-${var.environment}"

  lambdas = {
    health = {
      method      = "ANY",
      path        = "/health"
      environment = {}
    }
    register = {
      method = "POST"
      path   = "/register"
      environment = {
        TOPIC_ARN = aws_sns_topic.user_registered.arn
      }
    }
    subscriber = {
      method      = null
      path        = null
      environment = {}
    }
  }

  api_lambdas = { for k, v in local.lambdas : k => v if v.path != null }
}
