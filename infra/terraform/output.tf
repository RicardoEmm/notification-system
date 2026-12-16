output "api_gateway_info" {
  description = "API Gateway configuration details"

  value = {
    name          = aws_apigatewayv2_api.notifications.name
    protocol_type = aws_apigatewayv2_api.notifications.protocol_type
    api_endpoint  = aws_apigatewayv2_api.notifications.api_endpoint

    stage = {
      name        = aws_apigatewayv2_stage.this.name
      invoke_url  = aws_apigatewayv2_stage.this.invoke_url
      auto_deploy = aws_apigatewayv2_stage.this.auto_deploy
    }

    cors = {
      allow_origins = aws_apigatewayv2_api.notifications.cors_configuration[0].allow_origins
      allow_methods = aws_apigatewayv2_api.notifications.cors_configuration[0].allow_methods
      allow_headers = aws_apigatewayv2_api.notifications.cors_configuration[0].allow_headers
    }

    access_logging = {
      enabled              = true
      cloudwatch_log_group = aws_cloudwatch_log_group.api_access.name
    }
  }
}

output "endpoint_urls" {
  value = [
    for name, route in local.api_lambdas : {
      name   = name
      method = route.method
      path   = route.path
      url    = "${aws_apigatewayv2_stage.this.invoke_url}${route.path}"
    }
  ]
}

output "sns_topic_info" {
  description = "SNS topic information"

  value = {
    name = aws_sns_topic.user_registered.name
    arn  = aws_sns_topic.user_registered.arn
  }
}
