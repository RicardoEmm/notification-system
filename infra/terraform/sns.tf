# Create User Registered Topic
resource "aws_sns_topic" "user_registered" {
  name = "${local.prefix}-user-registered"
}

resource "aws_sns_topic_subscription" "email" {
  topic_arn = aws_sns_topic.user_registered.arn
  protocol  = "email"
  endpoint  = var.notification_email
}

resource "aws_lambda_permission" "allow_sns" {
  statement_id  = "AllowExecutionFromSNS"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.this["subscriber"].function_name
  principal     = "sns.amazonaws.com"
  source_arn    = aws_sns_topic.user_registered.arn
}

resource "aws_sns_topic_subscription" "lambda" {
  topic_arn = aws_sns_topic.user_registered.arn
  protocol  = "lambda"
  endpoint  = aws_lambda_function.this["subscriber"].arn

  depends_on = [aws_lambda_permission.allow_sns]
}
