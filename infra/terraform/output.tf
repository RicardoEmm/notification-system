output "api_url" {
  description = "BASE API URL"
  value       = aws_apigatewayv2_stage.this.invoke_url
}

output "endpoint_urls" {
  value = [
    for name, route in local.lambdas : {
      name   = name
      method = route.method
      path   = route.path
      url    = "${aws_apigatewayv2_stage.this.invoke_url}${route.path}"
    }
  ]
}

output "sns_topic_arn" {
  value = aws_sns_topic.user_registered.arn
}
