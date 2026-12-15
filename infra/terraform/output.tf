output "api_url" {
  description = "BASE API URL"
  value       = aws_apigatewayv2_stage.this.invoke_url
}

output "endpoint_urls" {
  value = [
    for name, route in local.lambas : {
      name   = name
      method = route.method
      path   = route.path
      url    = "${aws_apigatewayv2_stage.this.invoke_url}${route.path}"
    }
  ]
}
